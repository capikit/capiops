<script lang="ts">
	import { light, type Light } from '#lib/fleet.svelte.js';
	import { many } from '#lib/format.js';
	import type { Run } from '#lib/types.js';

	/** The last executions, the newest at the right. */
	let { runs, host, last = 12 }: { runs: Run[]; host?: string; last?: number } = $props();
	const shown = $derived(runs.slice(0, last).reverse());
	const failed = $derived(shown.filter((r) => light(r, host) === 'failed').length);
	const text = $derived(
		shown.length ? `${failed} of the last ${many(shown.length, 'execution')} failed` : ''
	);
	const colors: Record<Light, string> = {
		ok: 'bg-done',
		changed: 'bg-changed',
		failed: 'bg-destructive',
		missed: 'bg-todo',
		stopped: 'bg-done/40',
		running: 'bg-warning motion-safe:animate-pulse'
	};
</script>

<span class="flex h-3.5 items-stretch gap-[3px]" title={text || undefined}>
	<span class="sr-only">{text || 'No executions'}</span>
	{#each shown as r (r.id)}
		<span class={['w-1 rounded-full', colors[light(r, host)], r.check && 'opacity-50']}></span>
	{/each}
</span>
