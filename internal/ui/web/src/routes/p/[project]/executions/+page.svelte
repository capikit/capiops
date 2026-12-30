<script lang="ts">
	import SquareTerminal from '@lucide/svelte/icons/square-terminal';
	import { fleet, light, type Light } from '#lib/fleet.svelte.js';
	import { runName } from '#lib/format.js';
	import { ask, commands, isAdmin } from '#lib/session.svelte.js';
	import type { Run } from '#lib/types.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import Page from '#lib/components/Page.svelte';
	import Problem from '#lib/components/Problem.svelte';
	import RunList from '#lib/components/RunList.svelte';

	let search = $state('');
	let only = $state<Light | ''>('');
	const filters: [Light, string][] = [
		['failed', 'Failed'],
		['changed', 'Changed something'],
		['running', 'Running']
	];
	const shown = $derived(
		(fleet.runs ?? []).filter(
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
	<Problem text={fleet.error} />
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
			{#each filters as [value, label] (value)}
				<Button
					variant="outline"
					aria-pressed={only === value}
					onclick={() => (only = only === value ? '' : value)}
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
				<p class="py-10 text-center text-muted-foreground">No execution like this.</p>
			{/each}
		</div>
	{/if}
</Page>
