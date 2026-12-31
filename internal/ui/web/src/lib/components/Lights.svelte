<script lang="ts">
	import { light, type Light } from '#lib/fleet.svelte.js';
	import type { Run } from '#lib/types.js';

	/** The last executions, the newest at the right. */
	let { runs, host, last = 12 }: { runs: Run[]; host?: string; last?: number } = $props();
	const shown = $derived(runs.slice(0, last).reverse());
	const failed = $derived(shown.filter((r) => light(r, host) === 'failed').length);
	const colors: Record<Light, string> = {
		ok: 'bg-done',
		changed: 'bg-changed',
		failed: 'bg-destructive',
		missed: 'bg-todo',
		stopped: 'bg-done/40',
		running: 'bg-warning motion-safe:animate-pulse'
	};
</script>

<span class="flex items-center gap-[3px]">
	<span class="sr-only">
		{shown.length ? `${failed} of the last ${shown.length} executions failed` : 'No executions'}
	</span>
	{#each { length: last - shown.length } as _, i (i)}
		<span class="h-4 w-1.5 rounded-[2px] bg-todo"></span>
	{/each}
	{#each shown as r (r.id)}
		<span class="h-4 w-1.5 rounded-[2px] {colors[light(r, host)]} {r.check ? 'opacity-50' : ''}"
		></span>
	{/each}
</span>
