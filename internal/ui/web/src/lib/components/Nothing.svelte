<script lang="ts">
	import type { Snippet } from 'svelte';
	import Mascot, { type MascotPose } from './Mascot.svelte';

	// What a page shows in the place of what it does not have: why, and what to do.
	let {
		title,
		text,
		pose,
		children
	}: { title: string; text?: string; pose?: MascotPose; children?: Snippet } = $props();
</script>

<div
	class="flex flex-col items-center rounded-xl border border-dashed px-5 py-10 text-center sm:py-14"
>
	{#if pose}<Mascot {pose} class="mb-5 w-28" />{/if}
	<h2 class="max-w-prose text-[15px] font-semibold text-balance wrap-anywhere">{title}</h2>
	{#if text}
		<p class="mt-1.5 max-w-md text-sm text-balance wrap-anywhere text-muted-foreground">{text}</p>
	{/if}
	{#if children}<div class="mt-5 flex flex-wrap justify-center gap-2.5">
			{@render children()}
		</div>{/if}
</div>
