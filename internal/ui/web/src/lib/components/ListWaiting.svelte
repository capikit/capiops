<script lang="ts">
	import { Skeleton } from '#lib/components/ui/skeleton/index.js';

	// The place of a list that has not arrived yet, with the size that it will have.
	let { rows = 4, head = true }: { rows?: number; head?: boolean } = $props();
</script>

<div class="divide-y overflow-hidden rounded-xl border bg-card" aria-hidden="true">
	{#if head}<div class="h-11 bg-muted max-md:hidden"></div>{/if}
	{#each { length: rows }, i (i)}
		<div class="flex h-14 items-center gap-6 px-4 max-md:h-18">
			<Skeleton class="h-4 w-32 bg-accent" />
			<Skeleton class="h-3 max-w-xs flex-1 bg-accent" />
		</div>
	{/each}
</div>
<p class="sr-only" role="status">Loading</p>
