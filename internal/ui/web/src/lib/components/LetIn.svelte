<script lang="ts">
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

<ol class="list-decimal space-y-3 pl-5 text-sm marker:text-muted-foreground">
	<li>
		Open a terminal on {many ? 'each host' : 'the host'}
		{#if user}as <b>{user}</b>{:else}as the user that gets in{/if}, the way you always do.
	</li>
	<li>
		<p class="mb-2">Paste this there, and press Enter:</p>
		<CommandLine command={letIn(publicKey)} />
	</li>
	{#if next}<li>Come back here and press <b>{next}</b>.</li>{/if}
</ol>
