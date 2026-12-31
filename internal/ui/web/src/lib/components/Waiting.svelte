<script lang="ts">
	import ShieldCheck from '@lucide/svelte/icons/shield-check';
	import { fleet } from '#lib/fleet.svelte.js';
	import { link } from '#lib/here.js';

	// On a phone, the menu has no place for the approvals.
	const n = $derived(fleet.waiting.length);
</script>

{#if n}
	<a
		href={link(n === 1 ? `/approvals/${fleet.waiting[0].id}` : '/approvals')}
		class="mb-4 flex min-h-11 items-center gap-3 rounded-lg border bg-card px-3 py-2.5 text-sm font-medium hover:bg-accent"
	>
		<ShieldCheck class="size-4 shrink-0 text-changed" aria-hidden="true" />
		{n === 1 ? '1 request waits' : `${n} requests wait`} for approval
	</a>
{/if}
