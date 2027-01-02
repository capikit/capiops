<script lang="ts">
	import type { Snippet } from 'svelte';

	// A part of a page: its name, the way to all of it, and what it has.
	let {
		title,
		href,
		more,
		children
	}: { title: string; href?: string; more?: string; children: Snippet } = $props();
	const id = $props.id();
</script>

<section aria-labelledby={id}>
	<div class="mb-2.5 flex items-baseline justify-between gap-4">
		<h2 {id} class="text-base font-semibold">{title}</h2>
		{#if href && more}
			<a
				{href}
				class="touch-area relative text-sm text-muted-foreground hover:text-foreground hover:underline"
			>
				{more}
			</a>
		{/if}
	</div>
	{@render children()}
</section>
