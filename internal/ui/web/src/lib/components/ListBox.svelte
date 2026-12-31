<script lang="ts" module>
	// A row of the table on a computer and, on a phone, a block: the name and its
	// actions in the first line, and the rest below.
	export const row =
		'relative max-md:grid max-md:grid-cols-[minmax(0,1fr)_auto] max-md:items-center max-md:gap-x-3 max-md:gap-y-1 max-md:px-4 max-md:py-3 md:h-14';
	export const cell =
		'whitespace-normal max-md:col-span-2 max-md:p-0 md:px-3 md:first:pl-4 md:last:pr-4';
	/** The first line of a phone: the name, and what can be done. */
	export const first = `${cell} max-md:col-span-1 max-md:row-start-1`;
	/** A cell that says what it is on a phone, where there is no line of titles. */
	export const small = `${cell} max-md:text-xs text-muted-foreground`;
</script>

<script lang="ts">
	import type { Snippet } from 'svelte';
	import * as Table from '#lib/components/ui/table/index.js';

	// One box for a list: a table that becomes rows on a phone.
	let {
		label,
		heads,
		children
	}: {
		label: string;
		/** The titles of the columns. One that starts with "." is only for a screen reader. */
		heads: string[];
		children: Snippet;
	} = $props();
</script>

<div class="overflow-hidden rounded-xl border bg-card">
	<Table.Root class="text-[13px] max-md:block" aria-label={label}>
		<Table.Header class="list-head max-md:hidden">
			<Table.Row>
				{#each heads as h (h)}
					<Table.Head class="px-3 first:pl-4 last:pr-4">
						{#if h.startsWith('.')}<span class="sr-only">{h.slice(1)}</span>{:else}{h}{/if}
					</Table.Head>
				{/each}
			</Table.Row>
		</Table.Header>
		<Table.Body class="max-md:block">{@render children()}</Table.Body>
	</Table.Root>
</div>
