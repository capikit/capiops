<script lang="ts">
	import { page } from '$app/state';
	import { t } from '#lib/i18n/text.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import Nothing from '#lib/components/Nothing.svelte';
</script>

{const title = $derived(
	page.status === 404 ? t('This page does not exist') : t('Something went wrong')
)}

<svelte:head><title>{title} · capiops</title></svelte:head>

<div class="page-frame">
	<Nothing
		pose="oops"
		{title}
		text={page.status === 404 ? t('There is nothing at this address.') : page.error?.message}
	>
		<Button href="/">{t('Go to the projects')}</Button>
	</Nothing>
</div>
