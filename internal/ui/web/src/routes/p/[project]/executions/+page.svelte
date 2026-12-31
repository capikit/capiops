<script lang="ts">
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import Play from '@lucide/svelte/icons/play';
	import Plus from '@lucide/svelte/icons/plus';
	import SquareTerminal from '@lucide/svelte/icons/square-terminal';
	import { fleet, light, readProject, readRuns, type Light } from '#lib/fleet.svelte.js';
	import { get, message } from '#lib/api.js';
	import { here, link } from '#lib/here.js';
	import { runName } from '#lib/format.js';
	import { noneOf, readFilter, writeFilter, type Filter } from '#lib/history.js';
	import { ask, commands, isAdmin } from '#lib/session.svelte.js';
	import type { Run } from '#lib/types.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import { Skeleton } from '#lib/components/ui/skeleton/index.js';
	import * as Select from '#lib/components/ui/select/index.js';
	import LoadFailed from '#lib/components/LoadFailed.svelte';
	import Nothing from '#lib/components/Nothing.svelte';
	import Page from '#lib/components/Page.svelte';
	import RunList from '#lib/components/RunList.svelte';
	import Section from '#lib/components/Section.svelte';
	import Waiting from '#lib/components/Waiting.svelte';

	let search = $state('');
	let only = $state<Light | ''>('');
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
	const called = (task: string) => (task === 'exec' ? 'Commands' : task || 'All tasks');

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

	const day = new Intl.DateTimeFormat('en', { weekday: 'long', month: 'long', day: 'numeric' });
	function dayOf(iso: string) {
		const at = new Date(iso);
		const back = (n: number) => {
			const d = new Date();
			d.setDate(d.getDate() - n);
			return d.toDateString();
		};
		if (at.toDateString() === back(0)) return 'Today';
		return at.toDateString() === back(1) ? 'Yesterday' : day.format(at);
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

{#snippet tools()}
	<Button onclick={() => ask({})}>
		<SquareTerminal data-icon="inline-start" /> Run a command
	</Button>
{/snippet}

<Page title="Executions" tools={isAdmin() && fleet.hosts?.length ? tools : undefined}>
	<LoadFailed
		text={fleet.error || error}
		retry={() => (readProject(), readRuns(), tries++)}
		class="mb-6"
	/>
	<Waiting />
	{#if fleet.runs?.length === 0}
		<Nothing
			pose="waving"
			title="Nothing has run yet"
			text={isAdmin()
				? 'Start with a command that only looks: it also reads the system, the memory and the disk of each host.'
				: 'What runs on the hosts of this project stays here, with what each one answered.'}
		>
			{#if isAdmin() && fleet.hosts?.length}
				<Button variant="outline" onclick={() => ask({ command: 'uptime', hosts: ['all'] })}>
					<Play data-icon="inline-start" /> Try with uptime
				</Button>
			{:else if isAdmin() && fleet.hosts}
				<Button variant="outline" href={link('/hosts/new')}>
					<Plus data-icon="inline-start" /> Add a host first
				</Button>
			{/if}
		</Nothing>
	{:else if fleet.runs}
		<div class="mb-6 grid grid-cols-2 gap-2 md:flex">
			<Input
				bind:value={search}
				type="search"
				placeholder="Name, host or number"
				aria-label="Search executions"
				class="max-md:col-span-2 md:w-64"
			/>
			<Select.Root type="single" value={filter.task} onValueChange={(task) => choose({ task })}>
				<Select.Trigger class="w-full md:w-44" aria-label="Task">
					<span class="truncate">{called(filter.task)}</span>
				</Select.Trigger>
				<Select.Content>
					{#each ['', ...tasks, 'exec'] as t (t)}
						<Select.Item value={t} class="min-h-10">{called(t)}</Select.Item>
					{/each}
				</Select.Content>
			</Select.Root>
			<Select.Root
				type="single"
				value={result}
				onValueChange={(v) => chooseResult(v as Light | '')}
			>
				<Select.Trigger class="w-full md:w-44" aria-label="Result">
					<span class="truncate">{results.find(([v]) => v === result)?.[1]}</span>
				</Select.Trigger>
				<Select.Content>
					{#each results as [value, label] (value)}
						<Select.Item {value} class="min-h-10">{label}</Select.Item>
					{/each}
				</Select.Content>
			</Select.Root>
		</div>
		<div class="flex flex-col gap-7">
			{#each days as d (d.name + d.runs[0].id)}
				<Section title={d.name}><RunList runs={d.runs} /></Section>
			{:else}
				{#if runs}
					<Nothing title={search.trim() || only ? 'No execution like this' : noneOf(filter)}>
						<Button variant="outline" onclick={clear}>Take the filters out</Button>
					</Nothing>
				{:else if !error}
					{@render loading()}
				{/if}
			{/each}
		</div>
		{#if (runs?.length ?? 0) >= 200}
			<p class="mt-6 text-center text-xs text-muted-foreground">
				Only the newest 200 are here. Choose a task to look further back.
			</p>
		{/if}
	{:else if !fleet.error}
		{@render loading()}
	{/if}
</Page>

{#snippet loading()}
	<Skeleton class="h-96 rounded-xl" aria-hidden="true" />
	<p class="sr-only" role="status">Loading</p>
{/snippet}
