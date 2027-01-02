<script lang="ts">
	import { goto } from '$app/navigation';
	import ListX from '@lucide/svelte/icons/list-x';
	import { t } from '#lib/i18n/text.js';
	import { said } from '#lib/i18n/said.js';
	import { api, ApiError, get, message } from '#lib/api.js';
	import { light, readProject, tint } from '#lib/fleet.svelte.js';
	import { ago, many, outcome, runName } from '#lib/format.js';
	import { isNew } from '#lib/guide.svelte.js';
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
	import FirstSteps from '#lib/components/FirstSteps.svelte';
	import FormField from '#lib/components/FormField.svelte';
	import ListBox, { cell, first, last, row, small, title } from '#lib/components/ListBox.svelte';
	import ListWaiting from '#lib/components/ListWaiting.svelte';
	import LoadFailed from '#lib/components/LoadFailed.svelte';
	import MasterPassword from '#lib/components/MasterPassword.svelte';
	import Nothing from '#lib/components/Nothing.svelte';
	import { welcome } from '#lib/welcome/welcome.svelte.js';
	import ListPage from '#lib/components/ListPage.svelte';
	import Page from '#lib/components/Page.svelte';
	import Panel from '#lib/components/Panel.svelte';
	import Problem from '#lib/components/Problem.svelte';
	import Restore from '#lib/components/Restore.svelte';
	import SearchBox from '#lib/components/SearchBox.svelte';

	let projects = $state<Project[]>();
	let vault = $state<Vault>();
	let search = $state('');
	const shown = $derived(
		(projects ?? []).filter((p) => p.name.toLowerCase().includes(search.trim().toLowerCase()))
	);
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

	$effect(() => {
		welcome.first = begins;
		return () => (welcome.first = false);
	});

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
			await goto(linkIn(name, start && !isNew() ? '/hosts/new' : '/'));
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
		toast.success(t('{name} is not in the list anymore', { name: gone!.name }));
		await load();
	}

	function start() {
		name = dir = formError = nameError = '';
		elsewhere = false;
		creating = true;
	}

	const capital = (x: string) => x[0].toUpperCase() + x.slice(1);
	const how = (r: Run) =>
		light(r) === 'ok' ? t('Worked') : light(r) === 'changed' ? t('changed') : outcome(r).text;

	const restored = () => (readProject(), load());
</script>

<svelte:window onfocus={load} />

{#snippet fields()}
	<Field.Group class="gap-6">
		{@render nameField()}
		{@render dirField()}
	</Field.Group>
{/snippet}

{#snippet nameField()}
	<FormField
		id="project-name"
		label={t('Name')}
		help={t('Lowercase letters, numbers, - and _')}
		error={nameError}
	>
		{#snippet children(p)}
			<Input
				{...p}
				bind:value={name}
				oninput={() => (nameError = '')}
				placeholder={t('home')}
				pattern="[a-z0-9][a-z0-9_\-]*"
				title={t('Lowercase letters, numbers, - and _')}
				autocapitalize="off"
				autocomplete="off"
				spellcheck={false}
				required
			/>
		{/snippet}
	</FormField>
{/snippet}

{#snippet dirField()}
	{#if elsewhere}
		<FormField
			id="project-dir"
			label={t('Directory, in the server')}
			help={t(
				'If there is a project there already, it comes in as it is. Empty, it stays with the others.'
			)}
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
			variant="link"
			class="h-auto w-fit! self-start px-0 font-normal text-muted-foreground underline max-md:min-h-10"
			onclick={() => (elsewhere = true)}
		>
			{t('Choose where its files stay')}
		</Button>
	{/if}
{/snippet}

{#snippet tools()}
	<SearchBox bind:value={search} placeholder={t('Search projects')} />
	{#if isAdmin()}
		<Button variant="outline" onclick={() => (restoring = true)}>{t('Restore a backup')}</Button>
		<Button onclick={start}>{t('New project')}</Button>
	{/if}
{/snippet}

{#snippet starter()}
	<form
		class="mt-4 max-w-lg"
		onsubmit={(e) => {
			e.preventDefault();
			create();
		}}
	>
		<Field.Group class="gap-4">
			<div class="flex items-start gap-2.5 max-sm:flex-col sm:*:first:flex-1">
				{@render nameField()}
				<Button type="submit" class="max-sm:w-full sm:mt-7" disabled={busy}>
					{#if busy}<Spinner data-icon="inline-start" />{/if}
					{isNew() ? t('Create the project') : t('Create and add a server')}
				</Button>
			</div>
			{@render dirField()}
			{#if formError}<Problem text={formError} />{/if}
		</Field.Group>
	</form>
{/snippet}

{#snippet before()}
	<p class="mt-3.5 flex flex-wrap items-center gap-x-1.5 text-sm text-muted-foreground">
		{t('Coming from another computer?')}
		<Button
			variant="link"
			class="h-10 px-0 text-foreground underline md:h-8"
			onclick={() => (restoring = true)}
		>
			{t('Restore a backup')}
		</Button>
	</p>
{/snippet}

{#if begins && vault && !vault.exists}
	<Page title={t('Welcome to capiops')} narrow>
		<section class="rounded-xl bg-card p-5 sm:p-8" aria-labelledby="begin">
			<h2 id="begin" class="text-xl font-semibold tracking-tight text-balance">
				{t('Keep your master password')}
			</h2>
			<MasterPassword done={load} />
		</section>
		{@render before()}
	</Page>
{:else if begins && vault}
	<Page
		title={t('First steps')}
		about={t('Connect a server of yours, and see the first task work.')}
		narrow
	>
		<FirstSteps stage={{ step: 1, is: 'project' }} create={starter} other={before} />
	</Page>
{:else}
	<ListPage
		title={t('Projects')}
		count={projects?.length}
		tools={projects?.length ? tools : undefined}
	>
		<LoadFailed text={error} retry={load} class="mb-6" />
		{#if projects?.length === 0}
			<Nothing
				pose="waving"
				title={t('There is no project for you yet')}
				text={t('Ask an admin of this server to let you in one.')}
			/>
		{:else if projects}
			{#if shown.length}
				<ListBox
					label={t('Projects')}
					heads={[
						t('Project'),
						t('Last execution'),
						t('Hosts and tasks'),
						t('Waiting'),
						...(some ? ['.' + t('Actions')] : [])
					]}
				>
					{#each shown as p (p.name)}
						<Table.Row class={row}>
							<Table.Cell class={[p.waiting || leaves(p) ? first : cell, 'md:w-1/4']}>
								<a
									href={linkIn(p.name)}
									class={[title, 'after:absolute after:inset-0 hover:underline']}
								>
									{p.name}
								</a>
							</Table.Cell>
							<Table.Cell class={cell}>
								{#if p.error}
									<span class="wrap-anywhere text-destructive">{said(p.error)}</span>
								{:else if p.last}
									<span class={tint[light(p.last)]}>{capital(how(p.last))}</span>
									<span class="wrap-anywhere text-muted-foreground">
										{runName(p.last)}, {ago(p.last.started)}
									</span>
								{:else}
									<span class="text-muted-foreground">{t('Nothing ran yet')}</span>
								{/if}
							</Table.Cell>
							<Table.Cell class={[small, p.error && 'max-md:hidden']}>
								{#if !p.error}{many(p.hosts, 'host')}, {many(p.tasks, 'task')}{/if}
							</Table.Cell>
							<Table.Cell class={[cell, !p.waiting && 'max-md:hidden']}>
								{#if p.waiting}
									<a
										href={linkIn(p.name, '/approvals')}
										class={['touch-area relative z-10 hover:underline', tint.running]}
									>
										{t('{n} for approval', { n: p.waiting })}
									</a>
								{/if}
							</Table.Cell>
							{#if some}
								<Table.Cell class={[last, !leaves(p) && 'max-md:hidden']}>
									{#if leaves(p)}
										<div class="relative z-10">
											<RowActions
												of={p.name}
												actions={[
													{
														label: t('Take out of the list'),
														icon: ListX,
														tip: t('Take out of the list, without deleting its files'),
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
			{:else}
				<Nothing title={t('No project like this')}>
					<Button variant="outline" onclick={() => (search = '')}>
						{t('Take the filters out')}
					</Button>
				</Nothing>
			{/if}
		{:else if !error}
			<ListWaiting />
		{/if}
	</ListPage>
{/if}

<Panel
	bind:open={creating}
	title={t('New project')}
	about={t('It keeps servers that go together, with their tasks and their vault.')}
	error={formError}
	typed
	onsubmit={create}
>
	{#if creating}{@render fields()}{/if}
	{#snippet footer()}
		<Button variant="outline" onclick={() => (creating = false)}>{t('Cancel')}</Button>
		<Button type="submit" disabled={busy}>
			{#if busy}<Spinner data-icon="inline-start" />{/if}
			{t('Create')}
		</Button>
	{/snippet}
</Panel>

<Confirm
	bind:open={removing}
	title={t('Take {name} out of the list?', { name: gone?.name ?? '' })}
	action={t('Take it out')}
	run={remove}
>
	{#if gone?.dir}
		{t(
			'No file is deleted: they stay in {dir}. To bring it back, make a new project with that directory.',
			{ dir: gone.dir }
		)}
	{:else}
		{t('No file is deleted.')}
	{/if}
</Confirm>

<Restore bind:open={restoring} done={restored} />
