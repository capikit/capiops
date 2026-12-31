<script lang="ts">
	import ArrowLeft from '@lucide/svelte/icons/arrow-left';
	import type { Snippet } from 'svelte';
	import { Button } from '#lib/components/ui/button/index.js';

	let {
		title,
		about,
		back,
		actions,
		bar,
		children
	}: {
		title: string;
		about?: string;
		back?: string;
		actions?: Snippet;
		/** The main action of the page: at the thumb on a phone, at the top on a computer. */
		bar?: Snippet;
		children: Snippet;
	} = $props();
</script>

<svelte:head><title>{title} · capiops</title></svelte:head>

<div
	class="mx-auto flex w-full max-w-6xl flex-1 flex-col px-4 pt-4 md:grid md:grid-cols-[minmax(0,1fr)_auto] md:grid-rows-[auto_1fr] md:gap-x-4 md:px-8 md:pt-8"
>
	<header class="mb-4 flex items-start gap-2 md:mb-6">
		{#if back}
			<Button variant="ghost" size="icon" href={back} aria-label="Back" class="-ml-2 shrink-0">
				<ArrowLeft />
			</Button>
		{/if}
		<div class="min-w-0 flex-1 self-center">
			<h1 class="text-xl font-semibold break-words md:text-2xl">{title}</h1>
			{#if about}<p class="text-sm wrap-anywhere text-muted-foreground">{about}</p>{/if}
		</div>
		{@render actions?.()}
	</header>
	<div class="flex-1 pb-6 md:col-span-2 md:row-start-2">{@render children()}</div>
	{#if bar}
		<div
			class="sticky bottom-(--nav) z-10 -mx-4 flex flex-wrap gap-2 border-t bg-background p-3 *:min-w-fit *:flex-1 md:static md:col-start-2 md:row-start-1 md:mx-0 md:flex-nowrap md:items-start md:border-0 md:p-0 md:*:flex-none"
		>
			{@render bar()}
		</div>
	{/if}
</div>
