<script lang="ts">
	import TriangleAlert from '@lucide/svelte/icons/triangle-alert';
	import { session } from '#lib/session.svelte.js';
	import type { Secret } from '#lib/types.js';
	import { ending } from '#lib/vault.js';

	// Until when a secret is good. It only stands out when somebody has to look.
	let { secret, none = '' }: { secret: Secret; none?: string } = $props();
	const end = $derived(ending(secret.expires, session.me?.zone));
</script>

{#if !end}
	{none}
{:else if end.state === 'good'}
	{end.text}
{:else}
	<span
		class={[
			'inline-flex items-center gap-1.5 font-medium',
			end.state === 'ended' ? 'text-destructive' : 'text-warning'
		]}
	>
		<TriangleAlert class="size-3.5 shrink-0" aria-hidden="true" />
		{end.text}
	</span>
{/if}
