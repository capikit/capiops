<script lang="ts">
	import SquareTerminal from '@lucide/svelte/icons/square-terminal';
	import ListChecks from '@lucide/svelte/icons/list-checks';
	import { light, type Light } from '#lib/fleet.svelte.js';
	import { link } from '#lib/here.js';
	import { ago, outcome, runBy, runName, took } from '#lib/format.js';
	import { commands } from '#lib/session.svelte.js';
	import type { Run } from '#lib/types.js';
	import StateDot, { type Tone } from './StateDot.svelte';
	import * as Table from '#lib/components/ui/table/index.js';
	import { Badge } from '#lib/components/ui/badge/index.js';

	// The executions as a table, with a name on each column as in every list.
	/** host says that only that one matters. */
	let { runs, host }: { runs: Run[]; host?: string } = $props();

	const tones: Record<Light, Tone> = {
		ok: 'ok',
		missed: 'off',
		stopped: 'off',
		changed: 'changed',
		failed: 'bad',
		running: 'busy'
	};
	function where(r: Run) {
		return r.hosts.length > 3
			? `${r.hosts.slice(0, 2).join(', ')} and ${r.hosts.length - 2} more`
			: r.hosts.join(', ');
	}
	function result(r: Run) {
		const all = outcome(r);
		const now = light(r, host);
		if (now === 'running' || now === 'missed' || now === 'stopped' || r.state === 'lost')
			return all.text;
		if (now === 'failed') return host ? 'Failed' : all.text;
		const of = (r.summary?.hosts ?? []).filter((h) => !host || h.host === host);
		const n = of.reduce((sum, h) => sum + h.changed, 0);
		if (n) return `${n} ${r.check ? 'would change' : 'changed'}`;
		const ran = r.check ? of.reduce((sum, h) => sum + h.ran, 0) : 0;
		return ran ? `${ran} would run` : 'Worked';
	}
</script>

{#snippet icon(r: Run)}
	{#if r.task === 'exec'}<SquareTerminal class="size-4 shrink-0 text-muted-foreground" />
	{:else}<ListChecks class="size-4 shrink-0 text-muted-foreground" />{/if}
{/snippet}
{#snippet name(r: Run)}
	<a
		href={link(`/executions/${r.id}`)}
		class="truncate font-medium after:absolute after:inset-0 hover:underline"
	>
		{commands.get(r.id) ?? runName(r)}
	</a>
	{#if r.check}<Badge variant="secondary">check only</Badge>{/if}
{/snippet}

<ul class="divide-y overflow-hidden rounded-xl border bg-card text-sm sm:hidden">
	{#each runs as r (r.id)}
		<li class="relative flex min-h-14 items-center gap-3 px-4 py-2.5 active:bg-muted/60">
			{@render icon(r)}
			<div class="min-w-0 flex-1">
				<p class="flex items-center gap-2">{@render name(r)}</p>
				<p class="truncate text-xs text-muted-foreground">{host ? `#${r.id}` : where(r)}</p>
			</div>
			<div class="shrink-0 text-right">
				<StateDot tone={tones[light(r, host)]} label={result(r)} />
				<span class="block text-xs text-muted-foreground">{ago(r.started)}</span>
			</div>
		</li>
	{/each}
</ul>
<div class="hidden overflow-x-auto rounded-xl border bg-card sm:block">
	<Table.Root class="text-[13px]">
		<Table.Header class="list-head">
			<Table.Row>
				<Table.Head class="px-4">Name</Table.Head>
				<Table.Head>State</Table.Head>
				{#if !host}<Table.Head>Hosts</Table.Head>{/if}
				<Table.Head class="max-md:hidden">Who</Table.Head>
				<Table.Head>When</Table.Head>
				<Table.Head class="pr-4 text-right">Took</Table.Head>
			</Table.Row>
		</Table.Header>
		<Table.Body>
			{#each runs as r (r.id)}
				<Table.Row class="relative h-11">
					<Table.Cell class="w-2/5 max-w-0 px-4">
						<div class="flex items-center gap-3">{@render icon(r)}{@render name(r)}</div>
					</Table.Cell>
					<Table.Cell><StateDot tone={tones[light(r, host)]} label={result(r)} /></Table.Cell>
					{#if !host}
						<Table.Cell class="max-w-56 truncate text-muted-foreground">{where(r)}</Table.Cell>
					{/if}
					<Table.Cell class="text-muted-foreground max-md:hidden">{runBy(r) || 'you'}</Table.Cell>
					<Table.Cell class="text-muted-foreground">{ago(r.started)}</Table.Cell>
					<Table.Cell class="pr-4 text-right text-muted-foreground tabular-nums">
						{r.summary ? took(r.summary.took_ns) : ''}
					</Table.Cell>
				</Table.Row>
			{/each}
		</Table.Body>
	</Table.Root>
</div>
