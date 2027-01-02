<script lang="ts">
	import type { Snippet } from 'svelte';

	// A page of a list: at the side, the parts that it has; at the top, in one line,
	// what is shown, the search and what can be done.
	let {
		title,
		heading = title,
		count,
		side,
		tools,
		children
	}: {
		/** Of the page. */
		title: string;
		/** What is shown now, when it is a part. */
		heading?: string;
		/** How many there are, when no part at the side says it. */
		count?: number;
		side?: Snippet;
		tools?: Snippet;
		children: Snippet;
	} = $props();
</script>

<svelte:head><title>{title} · capiops</title></svelte:head>

<div class="page-width flex flex-1 flex-col lg:flex-row lg:gap-8">
	{@render side?.()}
	<div class="min-w-0 flex-1 pt-5 pb-12 lg:pt-7">
		<div
			class="mb-4 flex flex-wrap items-center justify-end gap-2.5 *:data-[slot=button]:h-10 *:data-[slot=button]:px-4 max-md:*:data-[slot=button]:flex-1"
		>
			<h1
				class="mr-auto text-2xl leading-8 font-semibold tracking-tight wrap-anywhere max-md:w-full"
			>
				{heading}{#if count}<span
						class="ml-2.5 text-lg font-normal text-muted-foreground tabular-nums"
					>
						{count}
					</span>{/if}
			</h1>
			{@render tools?.()}
		</div>
		{@render children()}
	</div>
</div>
