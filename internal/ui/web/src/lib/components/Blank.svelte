<script lang="ts">
	import type { Component, Snippet } from 'svelte';

	// A list with nothing in it: what it is for, and what to do.
	let {
		icon: Icon,
		title,
		text,
		children
	}: {
		icon?: Component<{ class?: string }>;
		title: string;
		text?: string;
		/** What can be done. */
		children?: Snippet;
	} = $props();
</script>

<div
	class={[
		'flex gap-4 rounded-xl border border-dashed p-5 max-sm:flex-col sm:p-6',
		!text && !children && 'sm:items-center'
	]}
>
	{#if Icon}
		<span
			class="grid size-10 shrink-0 place-items-center rounded-lg bg-muted text-muted-foreground"
			aria-hidden="true"
		>
			<Icon class="size-5" />
		</span>
	{/if}
	<div class="min-w-0">
		<p class="text-[15px] font-semibold">{title}</p>
		{#if text}<p class="mt-1 max-w-prose text-sm text-pretty text-muted-foreground">{text}</p>{/if}
		{#if children}<div class="mt-4 flex flex-wrap gap-2.5">{@render children()}</div>{/if}
	</div>
</div>
