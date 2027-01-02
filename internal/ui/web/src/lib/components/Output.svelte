<script lang="ts">
	import { fold } from '#lib/execution.js';
	import { t } from '#lib/i18n/text.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import CopyButton from './CopyButton.svelte';

	// What a command wrote: as it is, with a button that copies all of it. A
	// long one shows a part, and the rest when it is asked for.
	let { text, failed = false }: { text: string; failed?: boolean } = $props();

	let whole = $state(false);
	const part = $derived(fold(text, failed));
	const shown = $derived(whole ? text.replace(/\n+$/, '') : part.text);
</script>

{#snippet more()}
	{#if part.hidden}
		<Button variant="ghost" size="sm" class="text-xs" onclick={() => (whole = !whole)}>
			{whole ? t('Show less') : t('Show {n} more lines', { n: part.hidden })}
		</Button>
	{/if}
{/snippet}

<div class="relative mt-1.5 rounded-lg border bg-background">
	{#if failed && part.hidden}<div class="px-1 pt-1">{@render more()}</div>{/if}
	<pre
		class="py-2.5 pr-11 pl-3 font-mono text-xs leading-relaxed wrap-anywhere whitespace-pre-wrap">{shown}</pre>
	{#if !failed && part.hidden}<div class="px-1 pb-1">{@render more()}</div>{/if}
	<CopyButton
		value={text}
		label={t('Copy the output')}
		class="absolute top-1 right-1 pointer-coarse:top-0 pointer-coarse:right-0"
	/>
</div>
