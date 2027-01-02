<script lang="ts">
	import type { Component } from 'svelte';

	// The picture at the start of a row: an icon, or the letters of a person.
	let {
		icon: Icon,
		letters,
		tone
	}: {
		icon?: Component<{ class?: string }>;
		letters?: string;
		/** Only when somebody has to look. */
		tone?: 'bad' | 'warning';
	} = $props();
</script>

<span
	class={[
		'flex size-9 shrink-0 items-center justify-center border',
		letters ? 'rounded-full text-xs font-semibold' : 'rounded-lg',
		tone === 'bad'
			? 'border-destructive/40 bg-destructive/10 text-destructive'
			: tone === 'warning'
				? 'border-warning/40 bg-warning/10 text-warning'
				: 'bg-muted text-muted-foreground'
	]}
	aria-hidden="true"
>
	{#if letters}{letters}{:else if Icon}<Icon class="size-4" />{/if}
</span>
