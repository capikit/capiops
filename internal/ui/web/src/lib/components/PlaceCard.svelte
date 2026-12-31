<script lang="ts">
	import type { Component } from 'svelte';
	import ChevronRight from '@lucide/svelte/icons/chevron-right';
	import StateDot, { type Tone } from './StateDot.svelte';

	// A place of the menu in the overview, as in capibox: how many there are, how
	// they are and what it is for. It opens the page. In one line when brief.
	let {
		href,
		icon: Icon,
		label,
		help,
		count,
		states = [],
		none = 'none yet',
		brief = false
	}: {
		href: string;
		icon: Component<{ class?: string }>;
		label: string;
		help: string;
		/** Undefined while it is not known. */
		count?: number;
		states?: { tone: Tone; label: string }[];
		none?: string;
		brief?: boolean;
	} = $props();
</script>

{#snippet mark()}
	<span class="grid size-8 shrink-0 place-items-center rounded-md bg-muted text-foreground">
		<Icon class="size-4" />
	</span>
{/snippet}
{#snippet arrow()}
	<ChevronRight
		class="ms-auto size-4 shrink-0 text-muted-foreground transition-transform group-hover:translate-x-0.5"
		aria-hidden="true"
	/>
{/snippet}

<a
	{href}
	class={[
		'group rounded-lg border bg-card transition-colors hover:border-primary/50 hover:bg-muted/30 focus-visible:outline-2 focus-visible:outline-ring',
		brief
			? 'flex min-h-12 items-center gap-3 px-3 py-2.5 max-sm:px-4'
			: 'grid grid-cols-[2rem_minmax(0,1fr)] content-start gap-x-3 gap-y-1.5 p-4'
	]}
>
	{@render mark()}
	{#if brief}
		<span class="min-w-0 truncate text-sm font-medium">{label}</span>
		{#if count !== undefined}
			<span class={['text-sm tabular-nums', count ? 'font-semibold' : 'text-muted-foreground']}>
				{count}
			</span>
		{/if}
		{#each states as s (s.label)}<StateDot {...s} />{/each}
		{@render arrow()}
	{:else}
		<span class="flex min-w-0 items-center gap-2">
			<span class="truncate font-medium">{label}</span>{@render arrow()}
		</span>
		<span class="col-start-2 flex items-center gap-3">
			<span class="text-2xl font-semibold tabular-nums">{count ?? ''}</span>
			{#if count === 0}
				<span class="text-xs text-muted-foreground">{none}</span>
			{:else}
				<span class="flex flex-wrap gap-x-3 gap-y-1">
					{#each states as s (s.label)}<StateDot {...s} />{/each}
				</span>
			{/if}
		</span>
		<span class="col-start-2 text-xs text-pretty text-muted-foreground">{help}</span>
	{/if}
</a>
