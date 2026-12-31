<script lang="ts">
	import KeyRound from '@lucide/svelte/icons/key-round';
	import Pencil from '@lucide/svelte/icons/pencil';
	import Plus from '@lucide/svelte/icons/plus';
	import Trash2 from '@lucide/svelte/icons/trash-2';
	import Users from '@lucide/svelte/icons/users';
	import { toast } from 'svelte-sonner';
	import { api, ApiError, get, message } from '#lib/api.js';
	import { ago } from '#lib/format.js';
	import { names } from '#lib/overview.js';
	import { hereIn } from '#lib/here.js';
	import { isAdmin } from '#lib/session.svelte.js';
	import type { Access, Host, Project, Role, Task, User } from '#lib/types.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import * as Field from '#lib/components/ui/field/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import * as Select from '#lib/components/ui/select/index.js';
	import { Spinner } from '#lib/components/ui/spinner/index.js';
	import * as Table from '#lib/components/ui/table/index.js';
	import Blank from '#lib/components/Blank.svelte';
	import Confirm from '#lib/components/Confirm.svelte';
	import FormField from '#lib/components/FormField.svelte';
	import HostPicker from '#lib/components/HostPicker.svelte';
	import ListBox, { cell, first, row, small } from '#lib/components/ListBox.svelte';
	import ListWaiting from '#lib/components/ListWaiting.svelte';
	import LoadFailed from '#lib/components/LoadFailed.svelte';
	import Page from '#lib/components/Page.svelte';
	import Panel from '#lib/components/Panel.svelte';
	import RowActions from '#lib/components/RowActions.svelte';
	import TaskPicker from '#lib/components/TaskPicker.svelte';
	import TokenOnce from '#lib/components/TokenOnce.svelte';

	const roles: [Role, string][] = [
		['viewer', 'Sees the hosts, the tasks and what has run, with the outputs.'],
		[
			'operator',
			'Also runs the tasks that exist: all, or only the ones that you choose, on the hosts that you choose.'
		],
		[
			'admin',
			'Does everything there: commands, files and passwords. Their tasks can also run commands on the server itself, so give it only to who you trust with all of it.'
		]
	];

	let users = $state<User[]>();
	let error = $state('');
	let editing = $state(false);
	let old = $state<User>();
	let name = $state('');
	let access = $state<Access[]>([]);
	let projects = $state<string[]>([]);
	/** Of each project, to choose where an operator runs. */
	let hosts = $state<Record<string, Host[]>>({});
	let tasks = $state<Record<string, string[]>>({});
	let formError = $state('');
	let nameError = $state('');
	/** Saved once, so what is missing is said beside it. */
	let tried = $state(false);
	let busy = $state(false);
	/** The one that a window is about. */
	let who = $state('');
	/** The link that opens the door, shown only once. */
	let given = $state('');
	let deleting = $state(false);
	let renewing = $state(false);

	const linkOf = (token: string) => `${location.origin}/#token=${token}`;
	const here = ['127.0.0.1', 'localhost', '[::1]'].includes(location.hostname);

	async function load() {
		if (!isAdmin()) return;
		try {
			const [people, all] = await Promise.all([get<User[]>('/users'), get<Project[]>('/projects')]);
			users = people;
			projects = all.map((p) => p.name);
			error = '';
		} catch (e) {
			error = message(e);
		}
	}
	load();

	function edit(u?: User) {
		old = u;
		name = u?.name ?? '';
		access = u
			? $state.snapshot(u.access).map((a) => ({
					...a,
					on: a.on ?? [],
					tasks: a.tasks ?? ['all']
				}))
			: [];
		if (!u) more();
		for (const a of access) read(a.project);
		formError = nameError = '';
		tried = false;
		editing = true;
	}

	const free = $derived(['all', ...projects].filter((p) => !access.some((a) => a.project === p)));
	const called = (p: string) => (p === 'all' ? 'All projects' : p);

	/** Another project where they can do something. */
	function more() {
		const next = projects.find((p) => free.includes(p)) ?? 'all';
		access.push({ project: next, role: 'viewer', on: [], tasks: ['all'] });
		read(next);
	}

	async function read(name: string) {
		if (name === 'all' || hosts[name]) return;
		const [h, t] = await Promise.all([
			get<Host[]>(hereIn(name, '/hosts')).catch(() => []),
			get<Task[]>(hereIn(name, '/tasks')).catch(() => [])
		]);
		hosts[name] = h;
		tasks[name] = t.map((x) => x.name);
	}

	const nowhere = (a: Access) => a.role === 'operator' && a.project !== 'all' && !a.on?.length;

	async function save() {
		formError = nameError = '';
		tried = true;
		if (access.some(nowhere)) return;
		busy = true;
		const body = {
			access: access.map((a) => ({
				project: a.project,
				role: a.role,
				on: a.role !== 'operator' ? [] : a.project === 'all' ? ['all'] : a.on,
				...(a.role === 'operator' && { tasks: a.project === 'all' ? ['all'] : a.tasks })
			}))
		};
		try {
			if (old) {
				await api('PUT', '/users/' + encodeURIComponent(old.name), body);
				toast.success(`Saved ${old.name}`);
			} else {
				const { token } = await api<{ token: string }>('POST', '/users', { name, ...body });
				who = name;
				given = linkOf(token);
			}
			editing = false;
			await load();
		} catch (e) {
			if (e instanceof ApiError && e.code === 'exists') nameError = message(e);
			else formError = message(e);
		} finally {
			busy = false;
		}
	}

	const at = (name: string) => '/users/' + encodeURIComponent(name);
	async function remove() {
		await api('DELETE', at(who));
		toast.success(`Deleted ${who}`);
		await load();
	}
	async function renew() {
		const { token } = await api<{ token: string }>('POST', at(who) + '/token');
		given = linkOf(token);
		load();
	}

	const capital = (s: string) => s[0].toUpperCase() + s.slice(1);
	/** What an operator is limited to: on web, only the tasks site and disk. */
	const limits = (a: Access) =>
		a.role !== 'operator' || a.project === 'all'
			? ''
			: [
					a.on?.includes('all') ? 'on all hosts' : `on ${names(a.on ?? [])}`,
					a.tasks?.includes('all') ? 'all tasks' : `only ${names(a.tasks ?? []) || 'no task'}`
				].join(', ');
</script>

{#snippet tools()}
	<Button onclick={() => edit()}><Plus data-icon="inline-start" /> New user</Button>
{/snippet}

<Page
	title="Users"
	count={users?.length}
	about="Who else comes in: a person, or a device of yours. Each one has a link of their own."
	tools={isAdmin() && users?.length ? tools : undefined}
>
	<LoadFailed text={error} retry={load} class="mb-6" />
	{#if !isAdmin()}
		<Blank icon={Users} title="Only an admin of all projects sees the users" />
	{:else if users?.length === 0}
		<Blank
			icon={Users}
			title="Only you come in"
			text="Create a user for each person, with what they can do in each project. And one for your phone: if you lose it, you delete only that one."
		>
			{@render tools()}
		</Blank>
	{:else if users}
		<ListBox label="Users" heads={['User', 'What they can do', 'Last used', '.Actions']}>
			{#each users as u (u.name)}
				<Table.Row class={row}>
					<Table.Cell class="{first} text-sm font-medium wrap-anywhere md:w-60">
						{u.name}
					</Table.Cell>
					<Table.Cell class="{cell} md:py-2.5">
						<ul class="flex flex-col gap-0.5">
							{#each u.access as a (a.project)}
								<li class="wrap-anywhere">
									<span class="font-medium">{capital(a.role)}</span>
									<span class="text-muted-foreground">
										{a.project === 'all' ? 'of all projects' : `of ${a.project}`}{limits(a)
											? `, ${limits(a)}`
											: ''}
									</span>
								</li>
							{/each}
						</ul>
					</Table.Cell>
					<Table.Cell class="{small} md:w-36">
						{#if u.used}<span class="md:hidden">Last used</span>
							{ago(u.used)}{:else}Not used yet{/if}
					</Table.Cell>
					<Table.Cell class="{first} max-md:-mr-2 md:w-32">
						<RowActions
							of={u.name}
							actions={[
								{ label: 'Edit', icon: Pencil, run: () => edit(u) },
								{
									label: 'New link',
									icon: KeyRound,
									tip: 'New link: the one of now stops working',
									run: () => ((who = u.name), (renewing = true))
								},
								{
									label: 'Delete',
									icon: Trash2,
									danger: true,
									run: () => ((who = u.name), (deleting = true))
								}
							]}
						/>
					</Table.Cell>
				</Table.Row>
			{/each}
		</ListBox>
	{:else if !error}
		<ListWaiting />
	{/if}
</Page>

<Panel
	bind:open={editing}
	title={old ? `Edit ${old.name}` : 'New user'}
	about={old ? 'What changes here is worth at once.' : 'You get a link for them, shown only once.'}
	error={formError}
	typed
	onsubmit={save}
>
	{#if !old}
		<FormField
			id="user-name"
			label="Name"
			help="Lowercase letters, numbers and _"
			error={nameError}
		>
			{#snippet children(p)}
				<Input
					{...p}
					bind:value={name}
					oninput={() => (nameError = '')}
					placeholder="maria"
					pattern="[a-z_][a-z0-9_]*"
					title="Lowercase letters, numbers and _"
					autocapitalize="off"
					autocomplete="off"
					spellcheck={false}
					required
				/>
			{/snippet}
		</FormField>
	{/if}
	{#each access as a, i (a.project)}
		<Field.Set class="gap-4 rounded-lg border p-4">
			<Field.Legend class="sr-only">{called(a.project)}</Field.Legend>
			<div class="flex items-end gap-2">
				<FormField id="in-{i}" label="Where">
					{#snippet children(p)}
						<Select.Root
							type="single"
							value={a.project}
							onValueChange={(v) => {
								access[i] = { project: v, role: a.role, on: [], tasks: ['all'] };
								read(v);
							}}
						>
							<Select.Trigger {...p} class="h-10 w-full min-w-0">
								<span class="truncate">{called(a.project)}</span>
							</Select.Trigger>
							<Select.Content class="max-h-72">
								<Select.Group>
									{#each [a.project, ...free] as x (x)}
										<Select.Item value={x} class="min-h-10">{called(x)}</Select.Item>
									{/each}
								</Select.Group>
							</Select.Content>
						</Select.Root>
					{/snippet}
				</FormField>
				<FormField id="role-{i}" label="Role">
					{#snippet children(p)}
						<Select.Root
							type="single"
							value={a.role}
							onValueChange={(v) => (access[i].role = v as Role)}
						>
							<Select.Trigger {...p} class="h-10 w-full min-w-0">{capital(a.role)}</Select.Trigger>
							<Select.Content>
								<Select.Group>
									{#each roles as [value] (value)}
										<Select.Item {value} class="min-h-10">{capital(value)}</Select.Item>
									{/each}
								</Select.Group>
							</Select.Content>
						</Select.Root>
					{/snippet}
				</FormField>
				{#if access.length > 1}
					<Button
						variant="ghost"
						size="icon-lg"
						aria-label="Remove {called(a.project)}"
						onclick={() => access.splice(i, 1)}
					>
						<Trash2 />
					</Button>
				{/if}
			</div>
			<Field.Description>
				{a.project === 'all' && a.role === 'admin'
					? 'Does everything, like you: also creates projects and users, and makes backups.'
					: roles.find(([r]) => r === a.role)?.[1]}
			</Field.Description>
			{#if a.role === 'operator' && a.project !== 'all'}
				<Field.Set class="gap-3">
					<Field.Legend variant="label" class="mb-0">Where they can run</Field.Legend>
					<HostPicker
						hosts={hosts[a.project] ?? []}
						bind:value={() => a.on ?? [], (v) => (access[i].on = v)}
					/>
					{#if tried && nowhere(a)}
						<Field.Error>Choose where they can run: a host, a group or all.</Field.Error>
					{/if}
				</Field.Set>
				<Field.Set class="gap-3">
					<Field.Legend variant="label" class="mb-0">Tasks they can run</Field.Legend>
					{#if tasks[a.project]}
						<TaskPicker
							tasks={tasks[a.project]}
							bind:value={() => a.tasks ?? [], (v) => (access[i].tasks = v)}
						/>
					{/if}
				</Field.Set>
			{/if}
		</Field.Set>
	{/each}
	{#if free.length}
		<Button variant="outline" onclick={more}>
			<Plus data-icon="inline-start" /> Another project
		</Button>
	{/if}
	{#snippet footer()}
		<Button variant="outline" onclick={() => (editing = false)}>Cancel</Button>
		<Button type="submit" disabled={busy}>
			{#if busy}<Spinner data-icon="inline-start" />{/if}
			{old ? 'Save' : 'Create'}
		</Button>
	{/snippet}
</Panel>

<TokenOnce
	bind:value={given}
	title="Link of {who}"
	about="Whoever has it comes in as {who}. It is shown only now."
	copy="Copy the link"
>
	{#if here}
		<p class="text-sm text-muted-foreground">
			This address only opens on the server itself. For another device, change the listen address in
			Settings and put the address of the network in the link.
		</p>
	{/if}
</TokenOnce>

<Confirm bind:open={renewing} title="New link for {who}?" action="Make a new link" run={renew}>
	All the keys that they have now stop working at once, also in their browsers.
</Confirm>
<Confirm bind:open={deleting} title="Delete {who}?" action="Delete" danger run={remove}>
	Their keys stop working at once. What they ran stays in the executions.
</Confirm>
