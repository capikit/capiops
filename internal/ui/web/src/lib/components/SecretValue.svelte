<script lang="ts">
	import FileUp from '@lucide/svelte/icons/file-up';
	import { t } from '#lib/i18n/text.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import { Textarea } from '#lib/components/ui/textarea/index.js';
	import FormField from './FormField.svelte';

	// Something secret to type: in one line, that shows only dots, or a whole file,
	// to paste or to choose.
	let {
		id,
		label,
		help = '',
		error = $bindable(''),
		value = $bindable(),
		lines = false,
		required = false,
		placeholder = ''
	}: {
		id: string;
		label: string;
		help?: string;
		error?: string;
		value: string;
		lines?: boolean;
		required?: boolean;
		placeholder?: string;
	} = $props();

	let file = $state<HTMLInputElement>();
	const MOST = 512 * 1024;
	async function choose() {
		const one = file?.files?.[0];
		if (!one) return;
		if (one.size > MOST) error = t('This file is too big for the vault, that takes up to 512 KB.');
		else ((value = await one.text()), (error = ''));
		if (file) file.value = ''; // the same one can be chosen again
	}
</script>

<FormField {id} {label} {help} {error}>
	{#snippet children(p)}
		{#if lines}
			<Textarea
				{...p}
				bind:value
				oninput={() => (error = '')}
				class="max-h-48 min-h-28 font-mono text-xs"
				autocomplete="off"
				autocapitalize="off"
				spellcheck={false}
				wrap="off"
				{placeholder}
				{required}
			/>
			<input bind:this={file} type="file" class="hidden" onchange={choose} aria-hidden="true" />
			<Button
				variant="ghost"
				size="sm"
				class="-ml-2 w-fit! self-start text-foreground"
				onclick={() => file?.click()}
			>
				<FileUp data-icon="inline-start" />
				{t('Choose a file')}
			</Button>
		{:else}
			<Input
				{...p}
				type="password"
				bind:value
				oninput={() => (error = '')}
				autocomplete="new-password"
				{placeholder}
				{required}
			/>
		{/if}
	{/snippet}
</FormField>
