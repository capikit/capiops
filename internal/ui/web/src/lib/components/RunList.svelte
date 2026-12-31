<script lang="ts">
	import SquareTerminal from '@lucide/svelte/icons/square-terminal';
	import ListChecks from '@lucide/svelte/icons/list-checks';
	import { light, type Light } from '#lib/fleet.svelte.js';
	import { link } from '#lib/here.js';
	import { ago, outcome, runBy, runName, took } from '#lib/format.js';
	import { commands } from '#lib/session.svelte.js';
	import type { Run } from '#lib/types.js';
	import StateDot, { type Tone } from './StateDot.svelte';
	import { Badge } from '#lib/components/ui/badge/index.js';

	/** compact is for a narrow column; host says that only that one matters. */
	let { runs, compact = false, host }: { runs: Run[]; compact?: boolean; host?: string } = $props();

	const tones: Record<Light, Tone> = {
		ok: 'off',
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
		if (now === 'failed') return host ? 'failed' : all.text;
		const of = (r.summary?.hosts ?? []).filter((h) => !host || h.host === host);
		const n = of.reduce((sum, h) => sum + h.changed, 0);
		if (n) return `${n} ${r.check ? 'would change' : 'changed'}`;
		const ran = r.check ? of.reduce((sum, h) => sum + h.ran, 0) : 0;
		return ran ? `${ran} would run` : 'ok';
	}
</script>

<ul class="divide-y overflow-hidden rounded-xl border bg-card">
	{#each runs as r (r.id)}
		{const now = $derived(light(r, host))}
		<li>
			<a
				href={link(`/executions/${r.id}`)}
				class="flex min-h-14 items-center gap-3 px-4 py-2.5 hover:bg-muted/60"
			>
				<span class="text-muted-foreground">
					{#if r.task === 'exec'}<SquareTerminal class="size-4" />{:else}<ListChecks
							class="size-4"
						/>{/if}
				</span>
				<span class="min-w-0 flex-1">
					<span class="flex items-center gap-2">
						<span class="truncate text-sm font-medium">{commands.get(r.id) ?? runName(r)}</span>
						{#if r.check}<Badge variant="secondary">check only</Badge>{/if}
					</span>
					<span class="block truncate text-xs text-muted-foreground">
						{compact
							? ago(r.started)
							: [host ? `#${r.id}` : where(r), runBy(r) && `by ${runBy(r)}`]
									.filter(Boolean)
									.join(', ')}
					</span>
				</span>
				{#if !compact}
					<span class="text-xs text-muted-foreground max-md:hidden">{ago(r.started)}</span>
					<span class="w-16 text-right text-xs text-muted-foreground tabular-nums max-md:hidden">
						{r.summary ? took(r.summary.took_ns) : ''}
					</span>
				{/if}
				<span class={['shrink-0 text-sm', compact ? 'text-right' : 'max-md:text-right md:w-36']}>
					<StateDot tone={tones[now]} label={result(r)} />
					{#if !compact}<span class="block text-right text-xs text-muted-foreground md:hidden">
							{ago(r.started)}
						</span>{/if}
				</span>
			</a>
		</li>
	{/each}
</ul>
