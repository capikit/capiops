<script lang="ts">
	import { t } from '#lib/i18n/text.js';
	import CopyButton from './CopyButton.svelte';

	// A command to type in a terminal: whole on any screen, with a button that
	// copies it.
	let { command }: { command: string } = $props();
</script>

<div class="flex items-center gap-2 rounded-lg border bg-background py-1 pr-1 pl-3">
	<!-- An option is never cut after its dashes. -->
	<code class="min-w-0 flex-1 py-1 text-xs">
		{#each command.split(' ') as word, i (i)}{i ? ' ' : ''}<span
				class="inline-block max-w-full wrap-anywhere"
			>
				{word}
			</span>{/each}
	</code>
	<CopyButton value={command} label={t('Copy the command')} />
</div>
