<script lang="ts">
	import { t } from '#lib/i18n/text.js';
	import { Skeleton } from '#lib/components/ui/skeleton/index.js';
	import { box } from './ListBox.svelte';

	// The place of a list that has not arrived yet, with the size that it will have.
	let { rows = 5 }: { rows?: number } = $props();
</script>

<div class="divide-y {box}" aria-hidden="true">
	{#each { length: rows }, i (i)}
		<div class="flex h-12 items-center gap-6 px-4">
			<Skeleton class="h-4 w-32 bg-accent" />
			<Skeleton class="h-3 max-w-xs flex-1 bg-accent" />
		</div>
	{/each}
</div>
<p class="sr-only" role="status">{t('Loading')}</p>
