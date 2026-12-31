<script lang="ts">
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import SquareTerminal from '@lucide/svelte/icons/square-terminal';
	import { fleet, light, type Light } from '#lib/fleet.svelte.js';
	import { get, message } from '#lib/api.js';
	import { here, link } from '#lib/here.js';
	import { runName } from '#lib/format.js';
	import { noneOf, readFilter, writeFilter, type Filter } from '#lib/history.js';
	import { ask, commands, isAdmin } from '#lib/session.svelte.js';
	import type { Run } from '#lib/types.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import * as Select from '#lib/components/ui/select/index.js';
	import Page from '#lib/components/Page.svelte';
	import Problem from '#lib/components/Problem.svelte';
	import RunList from '#lib/components/RunList.svelte';
	import Waiting from '#lib/components/Waiting.svelte';

	let search = $state('');
	let only = $state<Light | ''>('');
	const filters: [Light, string][] = [
		['changed', 'Changed something'],
		['running', 'Running']
	];

	// The API looks for these in the whole history, and not only in what is already here.
	const filter = $derived(readFilter(page.url.searchParams));
	const query = $derived(writeFilter(filter));
	const path = $derived(here(`/runs?limit=200&${query}`));
	let found = $state<{ path: string; runs: Run[] }>();
	let error = $state('');
	const runs = $derived(!query ? fleet.runs : found?.path === path ? found.runs : undefined);

	$effect(() => {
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

<Page title="Executions">
	{#snippet bar()}
		{#if isAdmin()}<Button onclick={() => ask({})}><SquareTerminal /> Run a command</Button>{/if}
	{/snippet}
	<Problem text={fleet.error || error} />
	<Waiting />
	{#if fleet.runs?.length === 0}
		<p class="py-10 text-center text-muted-foreground">
			Nothing has run yet. Start with a command that only looks, like <code>uptime</code>.
		</p>
	{:else if fleet.runs}
		<div class="mb-5 flex flex-wrap gap-2">
			<Input
				bind:value={search}
				type="search"
				placeholder="Task or host"
				aria-label="Search executions"
				class="md:w-64"
			/>
			<Select.Root type="single" value={filter.task} onValueChange={(task) => choose({ task })}>
				<Select.Trigger class="w-full md:w-48" aria-label="Task">
					<span class="truncate">{called(filter.task)}</span>
				</Select.Trigger>
				<Select.Content>
					{#each ['', ...tasks, 'exec'] as t (t)}
						<Select.Item value={t} class="min-h-10">{called(t)}</Select.Item>
					{/each}
				</Select.Content>
			</Select.Root>
			<Button
				variant="outline"
				aria-pressed={filter.failed}
				onclick={() => {
					only = '';
					choose({ failed: !filter.failed });
				}}
			>
				Only failed
			</Button>
			{#each filters as [value, label] (value)}
				<Button
					variant="outline"
					aria-pressed={only === value}
					onclick={() => {
						only = only === value ? '' : value;
						if (filter.failed) choose({ failed: false });
					}}
				>
					{label}
				</Button>
			{/each}
		</div>
		<div class="space-y-6">
			{#each days as d (d.name + d.runs[0].id)}
				<section>
					<h2 class="mb-2 text-sm font-medium text-muted-foreground">{d.name}</h2>
					<RunList runs={d.runs} />
				</section>
			{:else}
				{#if runs}
					<div class="space-y-3 py-10 text-center">
						<p class="wrap-anywhere text-muted-foreground">
							{search.trim() || only ? 'No execution like this.' : noneOf(filter)}
						</p>
						<Button variant="outline" onclick={clear}>Take the filters out</Button>
					</div>
				{/if}
			{/each}
		</div>
	{/if}
</Page>
