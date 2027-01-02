<script lang="ts">
	import KeyRound from '@lucide/svelte/icons/key-round';
	import Pencil from '@lucide/svelte/icons/pencil';
	import Plus from '@lucide/svelte/icons/plus';
	import Trash2 from '@lucide/svelte/icons/trash-2';
	import Users from '@lucide/svelte/icons/users';
	import { toast } from 'svelte-sonner';
	import { api, get, message } from '#lib/api.js';
	import { t } from '#lib/i18n/text.js';
	import { ago } from '#lib/format.js';
	import { readMe } from '#lib/me.js';
	import { names } from '#lib/overview.js';
	import { hereIn } from '#lib/here.js';
	import { isAdmin } from '#lib/session.svelte.js';
	import { wrongIn } from '#lib/signin.js';
	import type { Access, Host, Project, Role, Task, User } from '#lib/types.js';
	import { Badge } from '#lib/components/ui/badge/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Checkbox } from '#lib/components/ui/checkbox/index.js';
	import * as Field from '#lib/components/ui/field/index.js';
	import * as Select from '#lib/components/ui/select/index.js';
	import { Spinner } from '#lib/components/ui/spinner/index.js';
	import * as Table from '#lib/components/ui/table/index.js';
	import Nothing from '#lib/components/Nothing.svelte';
	import CodeOnce from '#lib/components/CodeOnce.svelte';
	import Confirm from '#lib/components/Confirm.svelte';
	import FormField from '#lib/components/FormField.svelte';
	import HostPicker from '#lib/components/HostPicker.svelte';
	import ListBox, { cell, first, last, row, small, title } from '#lib/components/ListBox.svelte';
	import ListWaiting from '#lib/components/ListWaiting.svelte';
	import LoadFailed from '#lib/components/LoadFailed.svelte';
	import ListPage from '#lib/components/ListPage.svelte';
	import Panel from '#lib/components/Panel.svelte';
	import ProfileFields from '#lib/components/ProfileFields.svelte';
	import RowActions from '#lib/components/RowActions.svelte';
	import TaskPicker from '#lib/components/TaskPicker.svelte';
	import SearchBox from '#lib/components/SearchBox.svelte';

	const roles: [Role, string][] = [
		['viewer', 'Sees the hosts, the tasks and what has run, with the outputs.'],
		[
			'operator',
			'Also runs the tasks that exist: all, or only the ones that you choose, on the hosts that you choose.'
		],
		[
			'admin',
			'Does everything there: commands, files and the vault. Their tasks can also run commands on the server itself, so give it only to who you trust with all of it.'
		]
	];

	type Invitation = { code: string; expires: string };

	let users = $state<User[]>();
	let search = $state('');
	const shown = $derived(
		(users ?? []).filter((u) =>
			`${u.full_name ?? ''} ${u.name} ${u.email ?? ''}`
				.toLowerCase()
				.includes(search.trim().toLowerCase())
		)
	);
	let error = $state('');
	let editing = $state(false);
	let old = $state<User>();
	let name = $state('');
	let full = $state('');
	let email = $state('');
	let access = $state<Access[]>([]);
	let projects = $state<string[]>([]);
	/** Of each project, to choose where an operator runs. */
	let hosts = $state<Record<string, Host[]>>({});
	let tasks = $state<Record<string, string[]>>({});
	let formError = $state('');
	let wrong = $state<Record<string, string>>({});
	/** Saved once, so what is missing is said beside it. */
	let tried = $state(false);
	let busy = $state(false);
	/** The one that a window is about. */
	let who = $state('');
	const whom = $derived(users?.find((u) => u.name === who)?.full_name || who);
	/** The invitation, shown only once. */
	let given = $state<Invitation>();
	let deleting = $state(false);
	let inviting = $state(false);
	/** They have a password, that another invitation ends. */
	let had = $state(false);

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
		full = u?.full_name ?? '';
		email = u?.email ?? '';
		access = u
			? $state.snapshot(u.access).map((a) => ({
					...a,
					on: a.on ?? [],
					tasks: a.tasks ?? ['all']
				}))
			: [];
		if (!u) more();
		for (const a of access) read(a.project);
		formError = '';
		wrong = {};
		tried = false;
		editing = true;
	}

	/** Only the owner comes in. */
	const alone = $derived(!users?.some((u) => !u.owner));
	const free = $derived(['all', ...projects].filter((p) => !access.some((a) => a.project === p)));
	const called = (p: string) => (p === 'all' ? t('All projects') : p);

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
		formError = '';
		wrong = {};
		tried = true;
		if (access.some(nowhere)) return;
		busy = true;
		const body = {
			access: access.map((a) => ({
				project: a.project,
				role: a.role,
				on: a.role !== 'operator' ? [] : a.project === 'all' ? ['all'] : a.on,
				// An admin always does. For the others it is said: without it, it stays as it was.
				...(a.role !== 'admin' && { vault: !!a.vault }),
				...(a.role === 'operator' && { tasks: a.project === 'all' ? ['all'] : a.tasks })
			}))
		};
		try {
			if (old) {
				if (full !== (old.full_name ?? '') || email !== (old.email ?? ''))
					await api('PUT', at(old.name) + '/profile', { full_name: full, email });
				await api('PUT', at(old.name), body);
				toast.success(t('Saved {name}', { name: full || old.name }));
			} else {
				const invitation = await api<Invitation>('POST', '/users', {
					name,
					full_name: full,
					email,
					...body
				});
				who = name;
				given = invitation;
			}
			editing = false;
			await load();
			readMe().catch(() => {}); // the names that the other pages show
		} catch (e) {
			wrong = wrongIn(e, ['name', 'full_name', 'email']);
			formError = wrong.form ?? '';
		} finally {
			busy = false;
		}
	}

	const at = (name: string) => '/users/' + encodeURIComponent(name);
	async function remove() {
		await api('DELETE', at(who));
		toast.success(t('Deleted {name}', { name: whom }));
		await load();
	}
	async function invite() {
		given = await api<Invitation>('POST', at(who) + '/invitation');
		load();
	}

	const capital = (s: string) => s[0].toUpperCase() + s.slice(1);
	/** What an operator is limited to: on web, only the tasks site and disk. */
	const limits = (a: Access) =>
		a.role !== 'operator' || a.project === 'all'
			? ''
			: [
					a.on?.includes('all') ? t('on all hosts') : t('on {names}', { names: names(a.on ?? []) }),
					a.tasks?.includes('all')
						? t('all tasks')
						: a.tasks?.length
							? t('only {names}', { names: names(a.tasks) })
							: t('only no task')
				].join(', ');
</script>

{#snippet create()}
	<Button onclick={() => edit()}>{t('New user')}</Button>
{/snippet}

{#snippet tools()}
	<SearchBox
		bind:value={search}
		placeholder={t('Name, username or e-mail')}
		label={t('Search users')}
	/>
	{@render create()}
{/snippet}

<ListPage
	title={t('Users')}
	count={users?.length}
	tools={isAdmin() && users && !alone ? tools : undefined}
>
	<LoadFailed text={error} retry={load} class="mb-6" />
	{#if !isAdmin()}
		<Nothing title={t('Only an admin of all projects sees the users')} />
	{:else if users && alone}
		<Nothing
			title={t('Only you come in')}
			text={t(
				'Create a user for each person, with what they can do in each project. You give them a code, and they choose their own password.'
			)}
		>
			{@render create()}
		</Nothing>
	{:else if users}
		{#if shown.length}
			<ListBox
				label={t('Users')}
				heads={[
					t('Name'),
					t('Username and e-mail'),
					t('What they can do'),
					t('Last used'),
					'.' + t('Actions')
				]}
			>
				{#each shown as u (u.name)}
					<Table.Row class={row}>
						<Table.Cell class={[first, 'md:w-1/4']}>
							<span class={title}>{u.full_name || u.name}</span>
							{#if u.company && !u.has_password}
								<Badge variant="outline" class="ml-1.5">{t('Company')}</Badge>
							{:else if !u.owner && !u.has_password}
								<Badge variant="outline" class="ml-1.5">
									{u.invited ? t('Invited') : t('No password')}
								</Badge>
							{/if}
						</Table.Cell>
						<Table.Cell
							class={[small, 'wrap-anywhere', !u.full_name && !u.email && 'max-md:hidden']}
						>
							{[u.name, u.email].filter(Boolean).join(', ')}
						</Table.Cell>
						<Table.Cell class={cell}>
							{#if u.owner}
								<span class="font-medium">{t('Owner')}</span>
								<span class="text-muted-foreground">{t('of this server, does everything')}</span>
							{/if}
							<ul class="flex flex-col gap-0.5">
								{#each u.access as a (a.project)}
									<li class="wrap-anywhere">
										<span class="font-medium">{capital(t(a.role))}</span>
										<span class="text-muted-foreground">
											{[
												a.project === 'all'
													? t('of all projects')
													: t('of {project}', { project: a.project }),
												limits(a),
												a.vault && t('looks after the vault')
											]
												.filter(Boolean)
												.join(', ')}
										</span>
									</li>
								{/each}
							</ul>
						</Table.Cell>
						<Table.Cell class={[small, 'md:w-40']}>
							{#if u.used}<span class="md:hidden">{t('Last used')}</span>
								{ago(u.used)}{:else}{t('Not used yet')}{/if}
						</Table.Cell>
						<Table.Cell class={last}>
							{#if !u.owner}
								<RowActions
									of={u.full_name || u.name}
									actions={[
										{ label: t('Edit'), icon: Pencil, run: () => edit(u) },
										{
											label: t('Invite again'),
											icon: KeyRound,
											tip: t('Invite again: another code to choose a password'),
											run: () => ((who = u.name), (had = u.has_password), (inviting = true))
										},
										{
											label: t('Delete'),
											icon: Trash2,
											danger: true,
											run: () => ((who = u.name), (deleting = true))
										}
									]}
								/>
							{/if}
						</Table.Cell>
					</Table.Row>
				{/each}
			</ListBox>
		{:else}
			<Nothing title={t('No user like this')}>
				<Button variant="outline" onclick={() => (search = '')}>{t('Take the filters out')}</Button>
			</Nothing>
		{/if}
	{:else if !error}
		<ListWaiting />
	{/if}
</ListPage>

<Panel
	bind:open={editing}
	title={old ? t('Edit {name}', { name: old.full_name || old.name }) : t('New user')}
	about={old
		? t('What changes here is worth at once.')
		: t('You get a code for them, shown only once.')}
	error={formError}
	typed
	onsubmit={save}
>
	{#if old}
		<ProfileFields bind:full bind:email {wrong} typed={() => (wrong = {})} />
	{:else}
		<ProfileFields bind:full bind:name bind:email {wrong} typed={() => (wrong = {})} />
	{/if}
	{#each access as a, i (a.project)}
		<Field.Set class="gap-4 rounded-lg border p-4">
			<Field.Legend class="sr-only">{called(a.project)}</Field.Legend>
			<div class="flex items-end gap-2">
				<FormField id="in-{i}" label={t('Where')}>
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
				<FormField id="role-{i}" label={t('Role')}>
					{#snippet children(p)}
						<Select.Root
							type="single"
							value={a.role}
							onValueChange={(v) => (access[i].role = v as Role)}
						>
							<Select.Trigger {...p} class="h-10 w-full min-w-0">
								{capital(t(a.role))}
							</Select.Trigger>
							<Select.Content>
								<Select.Group>
									{#each roles as [value] (value)}
										<Select.Item {value} class="min-h-10">{capital(t(value))}</Select.Item>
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
						aria-label={t('Remove {name}', { name: called(a.project) })}
						onclick={() => access.splice(i, 1)}
					>
						<Trash2 />
					</Button>
				{/if}
			</div>
			<Field.Description>
				{a.project === 'all' && a.role === 'admin'
					? t('Does everything, like you: also creates projects and users, and makes backups.')
					: t(roles.find(([r]) => r === a.role)?.[1] ?? '')}
			</Field.Description>
			{#if a.role === 'operator' && a.project !== 'all'}
				<Field.Set class="gap-3">
					<Field.Legend variant="label" class="mb-2">{t('Where they can run')}</Field.Legend>
					<HostPicker
						hosts={hosts[a.project] ?? []}
						bind:value={() => a.on ?? [], (v) => (access[i].on = v)}
					/>
					{#if tried && nowhere(a)}
						<Field.Error>{t('Choose where they can run: a host, a group or all.')}</Field.Error>
					{/if}
				</Field.Set>
				<Field.Set class="gap-3">
					<Field.Legend variant="label" class="mb-2">{t('Tasks they can run')}</Field.Legend>
					{#if tasks[a.project]}
						<TaskPicker
							tasks={tasks[a.project]}
							bind:value={() => a.tasks ?? [], (v) => (access[i].tasks = v)}
						/>
					{/if}
				</Field.Set>
			{/if}
			{#if a.role !== 'admin'}
				<Field.Field orientation="horizontal">
					<Checkbox id="vault-{i}" bind:checked={() => !!a.vault, (on) => (access[i].vault = on)} />
					<Field.Content>
						<Field.Label for="vault-{i}">{t('Can look after the vault')}</Field.Label>
						<Field.Description>
							{t('Creates and replaces credentials, and never sees a value.')}
						</Field.Description>
					</Field.Content>
				</Field.Field>
			{/if}
		</Field.Set>
	{/each}
	{#if free.length}
		<Button variant="outline" onclick={more}>
			<Plus data-icon="inline-start" />
			{t('Another project')}
		</Button>
	{/if}
	{#snippet footer()}
		<Button variant="outline" onclick={() => (editing = false)}>{t('Cancel')}</Button>
		<Button type="submit" disabled={busy}>
			{#if busy}<Spinner data-icon="inline-start" />{/if}
			{old ? t('Save') : t('Create')}
		</Button>
	{/snippet}
</Panel>

<CodeOnce bind:value={given} name={who} {here} />

<Confirm
	bind:open={inviting}
	title={t('Invite {name} again?', { name: whom })}
	action={t('Make a new code')}
	danger={had}
	run={invite}
>
	{#if had}
		{t(
			'For who lost the password. The current password stops working at once, with all their keys and browsers, and they choose another with the new code.'
		)}
	{:else}
		{t('They get another code to choose a password. The code before stops working.')}
	{/if}
</Confirm>
<Confirm
	bind:open={deleting}
	title={t('Delete {name}?', { name: whom })}
	action={t('Delete')}
	danger
	run={remove}
>
	{t('Their password and their keys stop working at once. What they ran stays in the executions.')}
</Confirm>
