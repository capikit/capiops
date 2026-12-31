<script lang="ts">
	import Check from '@lucide/svelte/icons/check';
	import Copy from '@lucide/svelte/icons/copy';
	import { copyText } from '#lib/copy.js';
	import { Button } from '#lib/components/ui/button/index.js';

	let {
		value,
		label,
		class: className = ''
	}: { value: string; label: string; class?: string } = $props();
	let done = $state(false);

	async function copy() {
		await copyText(value);
		done = true;
		setTimeout(() => (done = false), 1500);
	}
</script>

<Button variant="ghost" size="icon-sm" aria-label={label} class={className} onclick={copy}>
	{#if done}<Check />{:else}<Copy />{/if}
</Button>
