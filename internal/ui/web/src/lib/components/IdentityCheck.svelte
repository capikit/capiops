<script lang="ts">
	import ShieldQuestion from '@lucide/svelte/icons/shield-question-mark';
	import { session } from '#lib/session.svelte.js';
	import type { Identity } from '#lib/types.js';
	import Problem from './Problem.svelte';

	/** Who a host says it is, for a person to compare. */
	let { identity, name }: { identity: Identity; name: string } = $props();
</script>

{#if identity.changed}
	<Problem
		text="This server has another identity than the one that was known. It can have been installed again, or somebody can be in the middle. Nothing was sent to it."
	/>
	<p class="text-sm text-muted-foreground">
		If you installed it again, forget the old identity in the terminal{session.me?.central
			? ' of the capiops server'
			: ''}, and try once more:
	</p>
	{#each identity.forget ?? [] as command (command)}
		<code class="block rounded-md bg-muted px-3 py-2 text-sm wrap-anywhere select-all">
			{command}
		</code>
	{/each}
{:else}
	<div class="flex gap-3">
		<ShieldQuestion class="mt-0.5 size-5 shrink-0 text-changed" aria-hidden="true" />
		<div class="space-y-1">
			<h2 class="font-medium">Is this your server?</h2>
			<p class="text-sm text-muted-foreground">
				It is the first time that {session.me?.central ? 'the capiops server' : 'this computer'} talks
				to
				{name}. Every server has a number of its own, like a fingerprint. If you confirm it, capiops
				warns you when another one answers in its place.
			</p>
		</div>
	</div>
	<div class="rounded-md bg-muted px-3 py-2 text-sm">
		<p class="text-muted-foreground">{identity.type}</p>
		<p class="font-mono wrap-anywhere select-all">{identity.fingerprint}</p>
	</div>
	<details class="text-sm text-muted-foreground">
		<summary class="cursor-pointer py-1">How do I check it?</summary>
		<p class="pt-1">
			In your house or on a rented server that you have just created, it is common to only confirm.
			To be sure, open the console of the server in the page of who rents it, and see if this shows
			the same one:
		</p>
		<code class="mt-2 block rounded-md bg-muted px-3 py-2 wrap-anywhere select-all">
			for k in /etc/ssh/ssh_host_*_key.pub; do ssh-keygen -lf $k; done
		</code>
	</details>
{/if}
