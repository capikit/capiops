<script lang="ts">
	import CircleAlert from '@lucide/svelte/icons/circle-alert';
	import { t } from '#lib/i18n/text.js';
	import * as Alert from '#lib/components/ui/alert/index.js';
	import { Button } from '#lib/components/ui/button/index.js';

	// What the page asked for and did not get, with the way to ask again.
	let {
		text,
		retry,
		class: className = ''
	}: { text: string; retry: () => void; class?: string } = $props();
</script>

{#if text}
	<Alert.Root variant="destructive" class={className}>
		<CircleAlert />
		<Alert.Title>{t('This could not be loaded')}</Alert.Title>
		<Alert.Description>
			<p class="wrap-anywhere">{text}</p>
			<Button class="mt-2" size="sm" variant="outline" onclick={retry}>{t('Try again')}</Button>
		</Alert.Description>
	</Alert.Root>
{/if}
