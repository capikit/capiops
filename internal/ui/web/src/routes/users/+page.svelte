<script lang="ts">
	import Copy from '@lucide/svelte/icons/copy';
	import KeyRound from '@lucide/svelte/icons/key-round';
	import Pencil from '@lucide/svelte/icons/pencil';
	import Plus from '@lucide/svelte/icons/plus';
	import Trash2 from '@lucide/svelte/icons/trash-2';
	import { toast } from 'svelte-sonner';
	import { api, get, message } from '#lib/api.js';
	import { ago } from '#lib/format.js';
	import { hereIn } from '#lib/here.js';
	import { isAdmin } from '#lib/session.svelte.js';
	import type { Access, Host, Project, Role, Task, User } from '#lib/types.js';
	import * as AlertDialog from '#lib/components/ui/alert-dialog/index.js';
	import { Badge } from '#lib/components/ui/badge/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import { Label } from '#lib/components/ui/label/index.js';
	import * as Select from '#lib/components/ui/select/index.js';
	import HostPicker from '#lib/components/HostPicker.svelte';
	import Page from '#lib/components/Page.svelte';
	import Panel from '#lib/components/Panel.svelte';
	import Problem from '#lib/components/Problem.svelte';
	import TaskPicker from '#lib/components/TaskPicker.svelte';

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
	let busy = $state(false);
	let given = $state<{ name: string; token: string }>();
	let sure = $state<{ what: 'delete' | 'token'; name: string }>();

	const link = $derived(given ? `${location.origin}/#token=${given.token}` : '');
	const here = ['127.0.0.1', 'localhost', '[::1]'].includes(location.hostname);

	async function load() {
		if (!isAdmin()) return (error = 'Only an admin sees the users.');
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
		formError = '';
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

	async function save() {
		busy = true;
		formError = '';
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
				toast.success('Saved');
			} else {
				const { token } = await api<{ token: string }>('POST', '/users', { name, ...body });
				given = { name, token };
			}
			editing = false;
			await load();
		} catch (e) {
			formError = message(e);
		} finally {
			busy = false;
		}
	}

	async function go() {
		const now = sure;
		sure = undefined; // the window does not close by itself
		if (!now) return;
		const path = '/users/' + encodeURIComponent(now.name);
		try {
			if (now.what === 'delete') await api('DELETE', path);
			else given = { name: now.name, ...(await api<{ token: string }>('POST', path + '/token')) };
			await load();
		} catch (e) {
			error = message(e);
		}
	}

	async function copy() {
		try {
			await navigator.clipboard.writeText(link);
			toast.success('Copied');
		} catch {
			toast.error('The browser did not let it copy. Select the text instead.');
		}
	}
</script>

<Page
	title="Users"
	about="A person or a device that uses this page or the API with a token of its own."
	bar={isAdmin() ? bar : undefined}
>
	<Problem text={error} />
	{#if users?.length === 0}
		<p class="mx-auto max-w-md py-10 text-center text-muted-foreground">
			Only you, with the token of the terminal. Create one for your phone, for example: if you lose
			it, you delete only that one.
		</p>
	{:else if users}
		<ul class="divide-y rounded-lg border bg-card">
			{#each users as u (u.name)}
				<li class="flex min-h-16 flex-wrap items-center gap-x-3 gap-y-1 px-3 py-3 md:px-4">
					<div class="min-w-0 flex-1 basis-48">
						<p class="flex flex-wrap items-center gap-2">
							<span class="font-medium wrap-anywhere">{u.name}</span>
							{#each u.access as a (a.project)}
								<Badge variant="secondary">{a.role} of {called(a.project).toLowerCase()}</Badge>
							{/each}
						</p>
						<p class="text-sm wrap-anywhere text-muted-foreground">
							{u.used ? `Last used ${ago(u.used)}.` : 'Not used yet.'}
						</p>
					</div>
					<div class="flex">
						<Button variant="ghost" size="icon" aria-label="Edit {u.name}" onclick={() => edit(u)}>
							<Pencil />
						</Button>
						<Button
							variant="ghost"
							size="icon"
							aria-label="New token for {u.name}"
							onclick={() => (sure = { what: 'token', name: u.name })}
						>
							<KeyRound />
						</Button>
						<Button
							variant="ghost"
							size="icon"
							aria-label="Delete {u.name}"
							onclick={() => (sure = { what: 'delete', name: u.name })}
						>
							<Trash2 />
						</Button>
					</div>
				</li>
			{/each}
		</ul>
	{/if}
</Page>

{#snippet bar()}
	<Button onclick={() => edit()}><Plus /> New user</Button>
{/snippet}

<Panel
	bind:open={editing}
	title={old ? `Edit ${old.name}` : 'New user'}
	error={formError}
	onsubmit={save}
>
	{#if !old}
		<div class="space-y-2">
			<Label for="name">Name, with lowercase letters, numbers and _</Label>
			<Input
				id="name"
				bind:value={name}
				placeholder="phone"
				pattern="[a-z_][a-z0-9_]*"
				autocapitalize="off"
				autocomplete="off"
				required
			/>
		</div>
	{/if}
	{#each access as a, i (a.project)}
		<fieldset class="space-y-3 rounded-lg border p-3">
			<legend class="sr-only">{called(a.project)}</legend>
			<div class="flex items-end gap-2">
				<div class="min-w-0 flex-1 space-y-2">
					<Label for="in-{i}">Where</Label>
					<Select.Root
						type="single"
						value={a.project}
						onValueChange={(v) => {
							access[i] = { project: v, role: a.role, on: [], tasks: ['all'] };
							read(v);
						}}
					>
						<Select.Trigger id="in-{i}" class="h-10 w-full">{called(a.project)}</Select.Trigger>
						<Select.Content>
							{#each [a.project, ...free] as p (p)}
								<Select.Item value={p} class="min-h-10">{called(p)}</Select.Item>
							{/each}
						</Select.Content>
					</Select.Root>
				</div>
				<div class="min-w-0 flex-1 space-y-2">
					<Label for="role-{i}">What they can do</Label>
					<Select.Root
						type="single"
						value={a.role}
						onValueChange={(v) => (access[i].role = v as Role)}
					>
						<Select.Trigger id="role-{i}" class="h-10 w-full">{a.role}</Select.Trigger>
						<Select.Content>
							{#each roles as [value] (value)}
								<Select.Item {value} class="min-h-10">{value}</Select.Item>
							{/each}
						</Select.Content>
					</Select.Root>
				</div>
				{#if access.length > 1}
					<Button
						variant="ghost"
						size="icon"
						aria-label="Remove {called(a.project)}"
						onclick={() => access.splice(i, 1)}
					>
						<Trash2 />
					</Button>
				{/if}
			</div>
			<p class="text-sm text-muted-foreground">
				{a.project === 'all' && a.role === 'admin'
					? 'Does everything, like you: also creates projects and users, and makes backups.'
					: roles.find(([r]) => r === a.role)?.[1]}
			</p>
			{#if a.role === 'operator' && a.project !== 'all'}
				<div>
					<p class="mb-2 text-sm font-medium">Where they can run</p>
					<HostPicker
						hosts={hosts[a.project] ?? []}
						bind:value={() => a.on ?? [], (v) => (access[i].on = v)}
					/>
				</div>
				<div>
					<p class="mb-2 text-sm font-medium">Tasks they can run</p>
					{#if tasks[a.project]}
						<TaskPicker
							tasks={tasks[a.project]}
							bind:value={() => a.tasks ?? [], (v) => (access[i].tasks = v)}
						/>
					{/if}
				</div>
			{/if}
		</fieldset>
	{/each}
	{#if free.length}
		<Button variant="outline" onclick={more}><Plus /> Another project</Button>
	{/if}
	{#snippet footer()}
		<Button type="submit" disabled={busy}>{old ? 'Save' : 'Create'}</Button>
	{/snippet}
</Panel>

<Panel
	bind:open={() => !!given, (o) => !o && (given = undefined)}
	title="Link of {given?.name}"
	about="Whoever has it enters as {given?.name}. It is not shown again."
	onsubmit={copy}
>
	<code class="block rounded-md bg-muted px-3 py-2 text-sm wrap-anywhere select-all">{link}</code>
	{#if here}
		<p class="text-sm text-muted-foreground">
			This address only opens on the server itself. For another device, change the listen address in
			Settings and put the address of the network in the link.
		</p>
	{/if}
	{#snippet footer()}
		<Button variant="outline" onclick={() => (given = undefined)}>Close</Button>
		<Button type="submit"><Copy /> Copy the link</Button>
	{/snippet}
</Panel>

<AlertDialog.Root bind:open={() => !!sure, (o) => !o && (sure = undefined)}>
	<AlertDialog.Content>
		<AlertDialog.Header>
			<AlertDialog.Title>
				{sure?.what === 'delete' ? `Delete ${sure.name}?` : `Another token for ${sure?.name}?`}
			</AlertDialog.Title>
			<AlertDialog.Description>
				{sure?.what === 'delete'
					? 'Their keys stop working at once. What they ran stays in the history.'
					: 'All the keys that they have now stop working at once.'}
			</AlertDialog.Description>
		</AlertDialog.Header>
		<AlertDialog.Footer>
			<AlertDialog.Cancel>Cancel</AlertDialog.Cancel>
			<AlertDialog.Action
				variant={sure?.what === 'delete' ? 'destructive' : 'default'}
				onclick={go}
			>
				{sure?.what === 'delete' ? 'Delete' : 'Make another'}
			</AlertDialog.Action>
		</AlertDialog.Footer>
	</AlertDialog.Content>
</AlertDialog.Root>
