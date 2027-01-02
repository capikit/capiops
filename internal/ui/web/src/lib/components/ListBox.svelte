<script lang="ts" module>
	/** The box of a list. */
	export const box = 'overflow-hidden rounded-xl bg-card';
	// A row of the table on a computer and, on a phone, a block: the name and its
	// actions in the first line, and the rest below.
	export const row =
		'relative max-md:grid max-md:grid-cols-[minmax(0,1fr)_auto] max-md:items-center max-md:gap-x-3 max-md:gap-y-0.5 max-md:px-4 max-md:py-3 md:h-12';
	export const cell = 'whitespace-normal leading-5 max-md:col-span-2 max-md:p-0 md:px-4 md:py-2';
	/** The first line of a phone: the name, and what can be done. */
	export const first = `${cell} max-md:col-span-1 max-md:row-start-1`;
	/** What a row is about. */
	export const title = 'font-medium wrap-anywhere';
	export const small = `${cell} text-muted-foreground`;
	/** What can be done with a row, in its last cell. */
	export const last =
		'whitespace-nowrap py-0 pr-3 pl-0 max-md:relative max-md:z-10 max-md:col-start-2 max-md:row-start-1 max-md:-my-2.5 max-md:-mr-2 max-md:p-0 md:w-0';
</script>

<script lang="ts">
	import type { Snippet } from 'svelte';
	import * as Table from '#lib/components/ui/table/index.js';

	// One box for a list: a table that becomes blocks on a phone.
	let {
		label,
		heads,
		children
	}: {
		label: string;
		/** The titles of the columns, with a class or not. One that starts with "." is only for a screen reader. */
		heads: (string | [string, string])[];
		children: Snippet;
	} = $props();
</script>

<div class={box}>
	<Table.Root class="text-[14.5px] max-md:block" aria-label={label}>
		<Table.Header class="list-head max-md:hidden">
			<Table.Row class="hover:bg-transparent">
				{#each heads.map((h) => (typeof h === 'string' ? [h, ''] : h)) as [h, hides] (h)}
					<Table.Head class={['px-4', hides]}>
						{#if h.startsWith('.')}<span class="sr-only">{h.slice(1)}</span>{:else}{h}{/if}
					</Table.Head>
				{/each}
			</Table.Row>
		</Table.Header>
		<Table.Body class="max-md:block">{@render children()}</Table.Body>
	</Table.Root>
</div>
