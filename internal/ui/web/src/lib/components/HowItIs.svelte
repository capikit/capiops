<script lang="ts" module>
	import type { Component } from 'svelte';
	import type { Tone } from './StateDot.svelte';

	export type Fact = {
		icon: Component<{ class?: string }>;
		label: string;
		value: string;
		/** Where the value leads. */
		href?: string;
		state?: { tone: Tone; label: string };
	};
</script>

<script lang="ts">
	import StateDot from './StateDot.svelte';

	// Whether something is well, one line for each part of it: capibox tells the
	// path to a container in the same way.
	let { facts }: { facts: Fact[] } = $props();
</script>

<dl class="grid gap-y-1 rounded-xl border bg-card px-4 py-2.5 text-sm">
	{#each facts as f (f.label)}
		<div class="flex min-h-8 items-start gap-3 py-1.5">
			<dt class="flex w-28 shrink-0 items-center gap-3 text-muted-foreground sm:w-32">
				<f.icon class="size-4 shrink-0" />{f.label}
			</dt>
			<dd class="flex min-w-0 flex-1 items-start justify-between gap-x-4">
				{#if f.href}
					<a href={f.href} class="touch-area relative min-w-0 wrap-anywhere hover:underline">
						{f.value}
					</a>
				{:else}
					<span class="min-w-0 wrap-anywhere">{f.value}</span>
				{/if}
				{#if f.state}<span class="flex h-5 shrink-0 items-center">
						<StateDot {...f.state} />
					</span>{/if}
			</dd>
		</div>
	{/each}
</dl>
