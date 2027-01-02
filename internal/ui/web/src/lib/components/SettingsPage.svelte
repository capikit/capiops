<script lang="ts">
	import type { Snippet } from 'svelte';
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { t } from '#lib/i18n/text.js';
	import ListPage from './ListPage.svelte';
	import SideList from './SideList.svelte';

	// The settings, one part at a time. Which one is in the address, so that other
	// pages can lead to it.
	let {
		parts,
		tools,
		children
	}: {
		parts: { id: string; label: string }[];
		tools?: Snippet;
		children: Snippet<[part: string]>;
	} = $props();

	const asked = $derived(page.url.searchParams.get('part'));
	const part = $derived(parts.find((p) => p.id === asked) ?? parts[0]);
	const show = (id: string) =>
		goto(page.url.pathname + (id === parts[0].id ? '' : `?part=${id}`), {
			replace: true,
			reset: false
		});
</script>

{#snippet side()}
	<SideList
		bind:value={() => part.id, show}
		parts={parts.map((p) => ({ ...p, plain: true }))}
		label={t('Settings')}
	/>
{/snippet}

<ListPage
	title={t('Settings')}
	heading={parts.length > 1 ? part.label : t('Settings')}
	side={parts.length > 1 ? side : undefined}
	{tools}
>
	<div class="flex flex-col gap-7">{@render children(part.id)}</div>
</ListPage>
