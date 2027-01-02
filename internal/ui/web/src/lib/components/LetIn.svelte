<script lang="ts">
	import Rich from '#lib/i18n/Rich.svelte';
	import { t } from '#lib/i18n/text.js';
	import { letIn } from '#lib/vault.js';
	import CommandLine from './CommandLine.svelte';

	// How a person lets an SSH key of capiops into a host: one command to paste.
	let {
		publicKey,
		user = '',
		many = false,
		next = ''
	}: {
		publicKey: string;
		/** Who gets in there. */
		user?: string;
		/** It is for several hosts, and not only for one. */
		many?: boolean;
		/** The button of this page that comes after it. */
		next?: string;
	} = $props();
</script>

{#snippet who()}<b>{user}</b>{/snippet}
{#snippet button()}<b>{next}</b>{/snippet}

<ol class="list-decimal space-y-3 pl-5 text-sm marker:text-muted-foreground">
	<li>
		{#if user && many}
			<Rich text={'Open a terminal on each host as {user}, the way you always do.'} user={who} />
		{:else if user}
			<Rich text={'Open a terminal on the host as {user}, the way you always do.'} user={who} />
		{:else if many}
			{t('Open a terminal on each host as the user that gets in, the way you always do.')}
		{:else}
			{t('Open a terminal on the host as the user that gets in, the way you always do.')}
		{/if}
	</li>
	<li>
		<p class="mb-2">{t('Paste this there, and press Enter:')}</p>
		<CommandLine command={letIn(publicKey)} />
	</li>
	{#if next}<li><Rich text={'Come back here and press {button}.'} {button} /></li>{/if}
</ol>
