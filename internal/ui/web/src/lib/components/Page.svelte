<script lang="ts">
	import type { Snippet } from 'svelte';
	import { MediaQuery } from 'svelte/reactivity';
	import { page } from '$app/state';
	import { project } from '#lib/here.js';
	import { placeOf } from '#lib/places.js';
	import PageHeader from './PageHeader.svelte';

	let {
		title,
		count,
		about,
		back,
		section,
		actions,
		tools,
		bar,
		thumb = false,
		children
	}: {
		title: string;
		/** How many things it lists, beside the title. */
		count?: number;
		about?: string;
		back?: string;
		/** The name of the page that back opens. Without it, the one of the menu. */
		section?: string;
		/** Beside the title, like a badge. */
		actions?: Snippet;
		/** What can be done, at the right of the title. */
		tools?: Snippet;
		/** The same, that on a phone stays at the thumb, for a form or an editor. */
		bar?: Snippet;
		/** On a phone the tools also stay at the thumb, for an editor. */
		thumb?: boolean;
		children: Snippet;
	} = $props();

	const phone = new MediaQuery('max-width: 767px');
	const low = $derived(bar ?? (thumb && phone.current ? tools : undefined));
	const place = $derived(placeOf(project(), page.url.pathname));
</script>

<svelte:head><title>{title} · capiops</title></svelte:head>

<div class="flex page-frame flex-1 flex-col max-md:pb-0">
	<PageHeader
		icon={place?.icon}
		section={section ||
			(back ? placeOf(project(), back.split('?')[0])?.label : project()) ||
			'capiops'}
		{back}
		{title}
		count={count || null}
		lead={about}
		extra={actions}
		tools={thumb && phone.current ? undefined : tools}
	/>
	{#if low}
		<div
			class="z-10 flex flex-wrap items-center gap-2.5 max-md:sticky max-md:bottom-(--nav) max-md:order-last max-md:-mx-4 max-md:border-t max-md:bg-background max-md:p-3 max-md:*:min-w-fit max-md:*:flex-1 md:mt-6"
		>
			{@render low()}
		</div>
	{/if}
	<div class="mt-6 flex-1 max-md:pb-8">{@render children()}</div>
</div>
