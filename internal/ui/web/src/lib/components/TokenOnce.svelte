<script lang="ts">
	import type { Snippet } from 'svelte';
	import Check from '@lucide/svelte/icons/check';
	import Copy from '@lucide/svelte/icons/copy';
	import { copyText } from '#lib/copy.js';
	import { t } from '#lib/i18n/text.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import * as Dialog from '#lib/components/ui/dialog/index.js';

	// What opens the door and is shown only this time. A click outside does not
	// close it, so nobody loses it by accident.
	let {
		value = $bindable(),
		title,
		about,
		copy,
		children
	}: {
		/** Closed when there is none. */
		value: string;
		title: string;
		about: string;
		/** What the button says. */
		copy: string;
		children?: Snippet;
	} = $props();

	let copied = $state(false);
	async function take() {
		await copyText(value);
		copied = true;
	}
</script>

<Dialog.Root bind:open={() => !!value, (o) => !o && ((value = ''), (copied = false))}>
	<Dialog.Content interactOutsideBehavior="ignore" class="gap-4 sm:max-w-lg">
		<Dialog.Header class="pr-8 text-left">
			<Dialog.Title class="wrap-anywhere">{title}</Dialog.Title>
			<Dialog.Description class="wrap-anywhere">{about}</Dialog.Description>
		</Dialog.Header>
		<code
			class="block rounded-lg border bg-background px-3 py-2.5 text-sm wrap-anywhere select-all"
		>
			{value}
		</code>
		{@render children?.()}
		<Dialog.Footer>
			<Button variant="outline" onclick={() => ((value = ''), (copied = false))}>
				{t('Close')}
			</Button>
			<Button onclick={take}>
				{#if copied}<Check data-icon="inline-start" />{:else}<Copy data-icon="inline-start" />{/if}
				{copy}
			</Button>
		</Dialog.Footer>
	</Dialog.Content>
</Dialog.Root>
