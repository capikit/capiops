<script lang="ts">
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import Play from '@lucide/svelte/icons/play';
	import Plus from '@lucide/svelte/icons/plus';
	import {
		fleet,
		light,
		readProject,
		readRuns,
		runsOfTask,
		type Light
	} from '#lib/fleet.svelte.js';
	import { get, message } from '#lib/api.js';
	import { here, link } from '#lib/here.js';
	import { runName } from '#lib/format.js';
	import { noneOf, readFilter, writeFilter, type Filter } from '#lib/history.js';
	import { ask, commands, isAdmin } from '#lib/session.svelte.js';
	import type { Run } from '#lib/types.js';
	import { now, t } from '#lib/i18n/text.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import * as Select from '#lib/components/ui/select/index.js';
	import ListWaiting from '#lib/components/ListWaiting.svelte';
	import LoadFailed from '#lib/components/LoadFailed.svelte';
	import Nothing from '#lib/components/Nothing.svelte';
	import ListPage from '#lib/components/ListPage.svelte';
	import RunList from '#lib/components/RunList.svelte';
	import SearchBox from '#lib/components/SearchBox.svelte';
	import SideList, { type Part } from '#lib/components/SideList.svelte';

	let search = $state('');
	let only = $state<Light | ''>('');
	// In English: t() is for where they are shown.
	const results: [Light | '', string][] = [
		['', 'Any result'],
		['failed', 'Failed'],
		['changed', 'Changed something'],
		['stopped', 'Stopped'],
		['running', 'Running']
	];

	// The API looks for these in the whole history, and not only in what is already here.
	const filter = $derived(readFilter(page.url.searchParams));
	const query = $derived(writeFilter(filter));
	const path = $derived(here(`/runs?limit=200&${query}`));
	let found = $state<{ path: string; runs: Run[] }>();
	let error = $state('');
	let tries = $state(0);
	const runs = $derived(!query ? fleet.runs : found?.path === path ? found.runs : undefined);

	$effect(() => {
		void tries;
		void fleet.error; // again when the connection is back
		error = '';
		if (!query || !fleet.runs) return; // and again when something runs or ends
		const mine = path;
		let late = false;
		get<Run[]>(mine).then(
			(runs) => late || (found = { path: mine, runs }),
			(e) => late || (error = message(e))
		);
		return () => (late = true);
	});

	const tasks = $derived(
		[
			...new Set([
				...(fleet.tasks ?? []).map((t) => t.name),
				...(fleet.runs ?? []).map((r) => r.task), // one that was deleted
				filter.task
			])
		]
			.filter((t) => t && t !== 'exec')
			.sort()
	);
	/** Only the failed ones are looked for by the API, in the whole history. */
	const result = $derived(filter.failed ? 'failed' : only);
	function chooseResult(value: Light | '') {
		only = value === 'failed' ? '' : value;
		if (filter.failed !== (value === 'failed')) choose({ failed: value === 'failed' });
	}
	const called = (task: string) => (task === 'exec' ? t('Commands') : task || t('All executions'));
	/** Without how many: the history can have more than what is here. */
	const side = $derived<Part[]>([
		{ id: '', label: called(''), plain: true },
		{ id: 'exec', label: called('exec'), plain: true },
		...tasks.map((id) => {
			const last = runsOfTask(id)[0];
			return { id, label: id, bad: !!last && light(last) === 'failed' };
		})
	]);

	function choose(change: Partial<Filter>) {
		const to = writeFilter({ ...filter, ...change });
		return goto(link('/executions') + (to && '?' + to), {
			replace: true,
			reset: false
		});
	}
	function clear() {
		search = only = '';
		choose({ task: '', failed: false });
	}

	const shown = $derived(
		(runs ?? []).filter(
			(r) =>
				(!only || light(r) === only) &&
				`${commands.get(r.id) ?? runName(r)} ${r.hosts.join(' ')} #${r.id}`
					.toLowerCase()
					.includes(search.trim().toLowerCase())
		)
	);

	const day = $derived(
		new Intl.DateTimeFormat(now.locale(), { weekday: 'long', month: 'long', day: 'numeric' })
	);
	const capital = (s: string) => s[0].toUpperCase() + s.slice(1);
	function dayOf(iso: string) {
		const at = new Date(iso);
		const back = (n: number) => {
			const d = new Date();
			d.setDate(d.getDate() - n);
			return d.toDateString();
		};
		if (at.toDateString() === back(0)) return t('Today');
		return at.toDateString() === back(1) ? t('Yesterday') : capital(day.format(at));
	}
	const days = $derived.by(() => {
		const out: { name: string; runs: Run[] }[] = [];
		for (const r of shown) {
			const name = dayOf(r.started);
			if (out.at(-1)?.name === name) out.at(-1)!.runs.push(r);
			else out.push({ name, runs: [r] });
		}
		return out;
	});
</script>

{#snippet parted()}
	<SideList
		bind:value={() => filter.task, (task) => choose({ task })}
		parts={side}
		label={t('Tasks')}
	/>
{/snippet}

{#snippet tools()}
	<SearchBox
		bind:value={search}
		placeholder={t('Name, host or number')}
		label={t('Search executions')}
	/>
	<Select.Root type="single" value={result} onValueChange={(v) => chooseResult(v as Light | '')}>
		<Select.Trigger class="h-10! max-md:flex-1 md:w-36 xl:w-44" aria-label={t('Result')}>
			<span class="truncate">{t(results.find(([v]) => v === result)?.[1] ?? '')}</span>
		</Select.Trigger>
		<Select.Content>
			{#each results as [value, label] (value)}
				<Select.Item {value} class="min-h-10">{t(label)}</Select.Item>
			{/each}
		</Select.Content>
	</Select.Root>
	{#if isAdmin() && fleet.hosts?.length}
		<Button onclick={() => ask({})}>{t('Run a command')}</Button>
	{/if}
{/snippet}

<ListPage
	title={t('Executions')}
	heading={fleet.runs?.length ? called(filter.task) : t('Executions')}
	side={fleet.runs?.length ? parted : undefined}
	tools={fleet.runs?.length ? tools : undefined}
>
	<LoadFailed
		text={fleet.error || error}
		retry={() => (readProject(), readRuns(), tries++)}
		class="mb-6"
	/>
	{#if fleet.runs?.length === 0}
		<Nothing
			pose="waving"
			title={t('Nothing has run yet')}
			text={isAdmin()
				? t(
						'Start with a command that only looks: it also reads the system, the memory and the disk of each host.'
					)
				: t('What runs on the hosts of this project stays here, with what each one answered.')}
		>
			{#if isAdmin() && fleet.hosts?.length}
				<Button variant="outline" onclick={() => ask({ command: 'uptime', hosts: ['all'] })}>
					<Play data-icon="inline-start" />
					{t('Try with {command}', { command: 'uptime' })}
				</Button>
			{:else if isAdmin() && fleet.hosts}
				<Button variant="outline" href={link('/hosts/new')}>
					<Plus data-icon="inline-start" />
					{t('Add a host first')}
				</Button>
			{/if}
		</Nothing>
	{:else if fleet.runs}
		{#if days.length}
			<RunList {days} />
		{:else if runs}
			<Nothing title={search.trim() || only ? t('No execution like this') : noneOf(filter)}>
				<Button variant="outline" onclick={clear}>{t('Take the filters out')}</Button>
			</Nothing>
		{:else if !error}
			<ListWaiting rows={8} />
		{/if}
		{#if (runs?.length ?? 0) >= 200}
			<p class="mt-6 text-center text-xs text-muted-foreground">
				{t('Only the newest 200 are here. Choose a task to look further back.')}
			</p>
		{/if}
	{:else if !fleet.error}
		<ListWaiting rows={8} />
	{/if}
</ListPage>
