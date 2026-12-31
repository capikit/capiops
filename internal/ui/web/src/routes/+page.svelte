<script lang="ts">
	import { goto } from '$app/navigation';
	import FolderInput from '@lucide/svelte/icons/folder-input';
	import ListX from '@lucide/svelte/icons/list-x';
	import Plus from '@lucide/svelte/icons/plus';
	import ShieldCheck from '@lucide/svelte/icons/shield-check';
	import { api, ApiError, get, message } from '#lib/api.js';
	import { light, readProject } from '#lib/fleet.svelte.js';
	import { ago, many, outcome, runName } from '#lib/format.js';
	import { linkIn } from '#lib/here.js';
	import { isAdmin, session } from '#lib/session.svelte.js';
	import type { Project, Run, Vault } from '#lib/types.js';
	import { toast } from 'svelte-sonner';
	import { Button } from '#lib/components/ui/button/index.js';
	import * as Field from '#lib/components/ui/field/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import { Spinner } from '#lib/components/ui/spinner/index.js';
	import * as Table from '#lib/components/ui/table/index.js';
	import Confirm from '#lib/components/Confirm.svelte';
	import RowActions from '#lib/components/RowActions.svelte';
	import FormField from '#lib/components/FormField.svelte';
	import ListBox, { cell, first, row, small } from '#lib/components/ListBox.svelte';
	import ListWaiting from '#lib/components/ListWaiting.svelte';
	import LoadFailed from '#lib/components/LoadFailed.svelte';
	import Mascot from '#lib/components/Mascot.svelte';
	import MasterPassword from '#lib/components/MasterPassword.svelte';
	import Nothing from '#lib/components/Nothing.svelte';
	import Page from '#lib/components/Page.svelte';
	import Panel from '#lib/components/Panel.svelte';
	import Problem from '#lib/components/Problem.svelte';
	import Restore from '#lib/components/Restore.svelte';
	import StateDot, { type Tone } from '#lib/components/StateDot.svelte';

	let projects = $state<Project[]>();
	let vault = $state<Vault>();
	let error = $state('');
	let creating = $state(false);
	let restoring = $state(false);
	let name = $state('');
	let dir = $state('');
	let elsewhere = $state(false);
	let formError = $state('');
	let nameError = $state('');
	let busy = $state(false);
	const begins = $derived(projects?.length === 0 && isAdmin());

	async function load() {
		try {
			[projects, vault] = await Promise.all([get<Project[]>('/projects'), get<Vault>('/vault')]);
			error = '';
			// Who has only one does not need to choose it, when they arrive.
			if (!session.arrived && projects.length === 1)
				await goto(linkIn(projects[0].name), { replaceState: true });
		} catch (e) {
			error = message(e);
		}
		session.arrived = true;
	}
	load();

	async function create() {
		formError = nameError = '';
		busy = true;
		const start = begins;
		try {
			await api('POST', '/projects', { name, dir: dir.trim() });
			await goto(linkIn(name, start ? '/hosts/new' : '/'));
		} catch (e) {
			if (e instanceof ApiError && e.code === 'exists') nameError = message(e);
			else formError = message(e);
		} finally {
			busy = false;
		}
	}

	/** The ones that can leave the list: their files stay where they are. */
	const leaves = (p: Project) => isAdmin('all') && !p.kept;
	const some = $derived(!!projects?.some(leaves));
	let removing = $state(false);
	let gone = $state<Project>();

	async function remove() {
		await api('DELETE', '/projects/' + encodeURIComponent(gone!.name));
		toast.success(`${gone!.name} is not in the list anymore`);
		await load();
	}

	function start() {
		name = dir = formError = nameError = '';
		elsewhere = false;
		creating = true;
	}

	const tones: Record<ReturnType<typeof light>, Tone> = {
		ok: 'off',
		missed: 'off',
		stopped: 'off',
		changed: 'changed',
		failed: 'bad',
		running: 'busy'
	};
	const how = (r: Run) => (light(r) === 'changed' ? 'changed' : outcome(r).text);

	const restored = () => (readProject(), load());
	/** On a server the vault opens by itself, so there is no password to choose. */
	const steps = $derived(vault?.alone ? 2 : 3);
</script>

<svelte:window onfocus={load} />

{#snippet fields()}
	<Field.Group class="gap-6">
		<FormField
			id="project-name"
			label="Name"
			help="Lowercase letters, numbers, - and _"
			error={nameError}
		>
			{#snippet children(p)}
				<Input
					{...p}
					bind:value={name}
					oninput={() => (nameError = '')}
					placeholder="my-servers"
					pattern="[a-z0-9][a-z0-9_\-]*"
					title="Lowercase letters, numbers, - and _"
					autocapitalize="off"
					autocomplete="off"
					spellcheck={false}
					required
				/>
			{/snippet}
		</FormField>
		{#if elsewhere}
			<FormField
				id="project-dir"
				label="Directory, in {session.me?.central ? 'the server' : 'this computer'}"
				help="If there is a project there already, it comes in as it is. Empty, it stays with the others."
			>
				{#snippet children(p)}
					<Input
						{...p}
						bind:value={dir}
						placeholder="~/work/servers"
						autocapitalize="off"
						autocomplete="off"
						spellcheck={false}
						autofocus
					/>
				{/snippet}
			</FormField>
		{:else}
			<Button
				variant="ghost"
				class="w-fit! self-start text-muted-foreground"
				onclick={() => (elsewhere = true)}
			>
				Choose where its files stay
			</Button>
		{/if}
	</Field.Group>
{/snippet}

{#snippet tools()}
	<Button variant="outline" onclick={() => (restoring = true)}>
		<FolderInput data-icon="inline-start" /> Restore a backup
	</Button>
	<Button onclick={start}><Plus data-icon="inline-start" /> New project</Button>
{/snippet}

{#if begins && vault}
	<Page title="Welcome to capiops">
		<section
			class="grid items-start gap-x-10 gap-y-6 rounded-xl border bg-card p-5 sm:p-8 md:grid-cols-[minmax(0,34rem)_1fr]"
			aria-labelledby="begin"
		>
			<div class="min-w-0">
				<Mascot pose="waving" class="mb-5 w-24 md:hidden" />
				<p class="text-[13px] text-muted-foreground">
					Step {vault.exists ? steps - 1 : 1} of {steps}
				</p>
				<h2 id="begin" class="mt-1 text-xl font-semibold tracking-tight text-balance">
					{vault.exists ? 'Create your first project' : 'Keep your master password'}
				</h2>
				{#if !vault.exists}
					<MasterPassword done={load} />
				{:else}
					<form
						class="flex flex-col gap-6"
						onsubmit={(e) => {
							e.preventDefault();
							create();
						}}
					>
						<p class="mt-2 text-[15px] text-pretty text-muted-foreground">
							A project keeps servers that go together, like the ones of a company or of your house.
							You can have as many as you want.
						</p>
						{@render fields()}
						{#if formError}<Problem text={formError} />{/if}
						<Button type="submit" class="w-fit" disabled={busy}>
							{#if busy}<Spinner data-icon="inline-start" />{/if} Create and add a server
						</Button>
					</form>
				{/if}
				<p
					class="mt-7 flex flex-wrap items-center gap-x-3 gap-y-2 border-t pt-5 text-sm text-muted-foreground"
				>
					Coming from another computer?
					<Button variant="outline" size="sm" onclick={() => (restoring = true)}>
						Restore a backup
					</Button>
				</p>
			</div>
			<Mascot pose="waving" class="mx-auto w-36 max-md:hidden" />
		</section>
	</Page>
{:else}
	<Page title="Projects" count={projects?.length} tools={projects && isAdmin() ? tools : undefined}>
		<LoadFailed text={error} retry={load} class="mb-6" />
		{#if projects?.length === 0}
			<Nothing
				pose="waving"
				title="There is no project for you yet"
				text="Ask an admin of this server to let you in one."
			/>
		{:else if projects}
			<ListBox
				label="Projects"
				heads={[
					'Project',
					'Last execution',
					'Hosts and tasks',
					'Waiting',
					...(some ? ['.Actions'] : [])
				]}
			>
				{#each projects as p (p.name)}
					<Table.Row class="{row} relative">
						<Table.Cell
							class="{p.waiting || leaves(p) ? first : cell} text-sm font-medium md:max-w-72"
						>
							<a href={linkIn(p.name)} class="wrap-anywhere after:absolute after:inset-0">
								{p.name}
							</a>
						</Table.Cell>
						<Table.Cell class={cell}>
							{#if p.error}
								<span class="block text-xs wrap-anywhere text-destructive md:py-1">{p.error}</span>
							{:else if p.last}
								<span class="flex flex-wrap items-center gap-x-3 gap-y-0.5">
									<StateDot tone={tones[light(p.last)]} label={how(p.last)} />
									<span class="max-w-60 truncate text-muted-foreground">{runName(p.last)}</span>
									<span class="text-xs text-muted-foreground max-md:ml-auto">
										{ago(p.last.started)}
									</span>
								</span>
							{:else}
								<span class="text-muted-foreground">Nothing ran yet</span>
							{/if}
						</Table.Cell>
						<Table.Cell class="{small} {p.error ? 'max-md:hidden' : ''}">
							{#if !p.error}{many(p.hosts, 'host')}, {many(p.tasks, 'task')}{/if}
						</Table.Cell>
						<Table.Cell class="{first} max-md:col-start-2 {p.waiting ? '' : 'max-md:hidden'}">
							{#if p.waiting}
								<a
									href={linkIn(p.name, '/approvals')}
									class="touch-area relative z-10 inline-flex items-center gap-1.5 text-xs font-medium hover:underline"
								>
									<ShieldCheck class="size-3.5 text-warning" aria-hidden="true" />
									{p.waiting} for approval
								</a>
							{/if}
						</Table.Cell>
						{#if some}
							<Table.Cell
								class="{first} max-md:col-start-2 max-md:-mr-2 md:w-14 {leaves(p)
									? ''
									: 'max-md:hidden'}"
							>
								{#if leaves(p)}
									<div class="relative z-10">
										<RowActions
											of={p.name}
											actions={[
												{
													label: 'Take out of the list',
													icon: ListX,
													tip: 'Take out of the list, without deleting its files',
													run: () => ((gone = p), (removing = true))
												}
											]}
										/>
									</div>
								{/if}
							</Table.Cell>
						{/if}
					</Table.Row>
				{/each}
			</ListBox>
		{:else if !error}
			<ListWaiting />
		{/if}
	</Page>
{/if}

<Panel
	bind:open={creating}
	title="New project"
	about="It keeps servers that go together, with their tasks and passwords."
	error={formError}
	typed
	onsubmit={create}
>
	{#if creating}{@render fields()}{/if}
	{#snippet footer()}
		<Button variant="outline" onclick={() => (creating = false)}>Cancel</Button>
		<Button type="submit" disabled={busy}>
			{#if busy}<Spinner data-icon="inline-start" />{/if} Create
		</Button>
	{/snippet}
</Panel>

<Confirm
	bind:open={removing}
	title="Take {gone?.name} out of the list?"
	action="Take it out"
	run={remove}
>
	{#if gone?.dir}
		No file is deleted: they stay in {gone.dir}. To bring it back, make a new project with that
		directory.
	{:else}
		No file is deleted.
	{/if}
</Confirm>

<Restore bind:open={restoring} done={restored} />
