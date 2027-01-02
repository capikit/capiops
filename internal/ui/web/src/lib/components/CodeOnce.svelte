<script lang="ts">
	import Check from '@lucide/svelte/icons/check';
	import Copy from '@lucide/svelte/icons/copy';
	import { copyText } from '#lib/copy.js';
	import { now, t } from '#lib/i18n/text.js';
	import { called } from '#lib/people.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import * as Dialog from '#lib/components/ui/dialog/index.js';

	// The invitation of a user, shown only this time: where to go, the name and the
	// code. A click outside does not close it, so nobody loses it by accident.
	let {
		value = $bindable(),
		name,
		here
	}: {
		/** Closed when there is none. */
		value: { code: string; expires: string } | undefined;
		name: string;
		/** This address only opens on the server itself. */
		here: boolean;
	} = $props();

	let copied = $state(false);
	const until = $derived(
		value &&
			new Date(value.expires).toLocaleString(now.locale(), {
				dateStyle: 'medium',
				timeStyle: 'short'
			})
	);
	const once = $derived(t('The code works only once, until {when}.', { when: until ?? '' }));
	const lines = $derived([
		[t('Address'), location.origin],
		[t('Username'), name],
		[t('Code'), value?.code ?? '']
	]);
	async function take() {
		await copyText(
			`${lines.map((l) => l.join(': ')).join('\n')}\n\n${t('Open the address, choose "I have a code", and choose your password.')} ${once}`
		);
		copied = true;
	}
	const close = () => ((value = undefined), (copied = false));
</script>

<Dialog.Root bind:open={() => !!value, (o) => !o && close()}>
	<Dialog.Content interactOutsideBehavior="ignore" class="gap-4 sm:max-w-lg">
		<Dialog.Header class="pr-8 text-left">
			<Dialog.Title class="wrap-anywhere">
				{t('Invitation of {name}', { name: called(name) })}
			</Dialog.Title>
			<Dialog.Description class="text-pretty">
				{t(
					'Send this to them, in a private way. They open the address, choose “I have a code”, and choose a password that only they know. It is shown only now.'
				)}
			</Dialog.Description>
		</Dialog.Header>
		<dl
			class="grid grid-cols-[auto_1fr] gap-x-4 gap-y-2 rounded-lg border bg-background p-4 text-sm"
		>
			{#each lines as [label, text] (label)}
				<dt class="text-muted-foreground">{label}</dt>
				<dd class="font-mono wrap-anywhere select-all">{text}</dd>
			{/each}
		</dl>
		<p class="text-sm text-muted-foreground">{once}</p>
		{#if here}
			<p class="text-sm text-pretty text-muted-foreground">
				{t(
					'This address only opens on the server itself. For another device, change the listen address in Settings, and send the address of the network.'
				)}
			</p>
		{/if}
		<Dialog.Footer>
			<Button variant="outline" onclick={close}>{t('Close')}</Button>
			<Button onclick={take}>
				{#if copied}<Check data-icon="inline-start" />{:else}<Copy data-icon="inline-start" />{/if}
				{t('Copy the invitation')}
			</Button>
		</Dialog.Footer>
	</Dialog.Content>
</Dialog.Root>
