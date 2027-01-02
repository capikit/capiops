<script lang="ts">
	import type { Snippet } from 'svelte';
	import { MediaQuery } from 'svelte/reactivity';
	import { t } from '#lib/i18n/text.js';
	import { project } from '#lib/here.js';
	import { placeOf } from '#lib/places.js';
	import ChevronLeft from '@lucide/svelte/icons/chevron-left';

	let {
		title,
		about,
		lead,
		back,
		section,
		actions,
		tools,
		bar,
		thumb = false,
		narrow = false,
		children
	}: {
		title: string;
		about?: string;
		/** In the place of about, when it has a link. */
		lead?: Snippet;
		back?: string;
		/** The name of the page that back opens. Without it, the one of the menu. */
		section?: string;
		/** Beside the title: how it is, in words. */
		actions?: Snippet;
		/** What can be done, at the right of the title. */
		tools?: Snippet;
		/** The same, that on a phone stays at the thumb, for a form or an editor. */
		bar?: Snippet;
		/** On a phone the tools also stay at the thumb, for an editor. */
		thumb?: boolean;
		/** Only text to read, one thing below the other. */
		narrow?: boolean;
		children: Snippet;
	} = $props();

	const phone = new MediaQuery('max-width: 767px');
	const low = $derived(bar ?? (thumb && phone.current ? tools : undefined));
	const before = $derived(back && placeOf(project(), back.split('?')[0]));
</script>

<svelte:head><title>{title} · capiops</title></svelte:head>

<div class={['page-frame flex flex-1 flex-col max-md:pb-0', narrow && 'max-w-3xl!']}>
	{#if back}
		<a
			href={back}
			class="touch-area relative mb-3 flex w-fit items-center gap-1.5 text-sm text-muted-foreground hover:text-foreground hover:underline"
		>
			<ChevronLeft class="-ml-1 size-4" />{section || (before && t(before.label)) || 'capiops'}
		</a>
	{/if}
	<header class="flex flex-wrap items-start justify-between gap-x-8 gap-y-4">
		<div class="min-w-0 max-md:basis-full md:flex-[1_1_20rem]">
			<div class="flex min-h-10 flex-wrap items-center gap-x-4 gap-y-1">
				<h1 class="min-w-0 page-title wrap-anywhere">{title}</h1>
				{@render actions?.()}
			</div>
			{#if lead || about}
				<p class="page-lead">
					{#if lead}{@render lead()}{:else}{about}{/if}
				</p>
			{/if}
		</div>
		{#if tools && !(thumb && phone.current)}
			<div
				class="flex flex-wrap items-center gap-2.5 *:data-[slot=button]:h-10 *:data-[slot=button]:px-4 max-md:w-full max-md:*:data-[slot=button]:flex-1"
			>
				{@render tools()}
			</div>
		{/if}
	</header>
	{#if low}
		<div
			class="z-10 flex flex-wrap items-center gap-2.5 max-md:sticky max-md:bottom-0 max-md:order-last max-md:-mx-4 max-md:border-t max-md:bg-background max-md:p-3 max-md:pb-[max(0.75rem,env(safe-area-inset-bottom))] max-md:*:min-w-fit max-md:*:flex-1 md:mt-6"
		>
			{@render low()}
		</div>
	{/if}
	<div class="mt-5 flex-1 max-md:pb-8">{@render children()}</div>
</div>
