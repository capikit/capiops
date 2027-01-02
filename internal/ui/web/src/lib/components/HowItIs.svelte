<script lang="ts" module>
	import type { Snippet } from 'svelte';

	export type Fact = {
		label: string;
		value: string;
		/** Where the value leads. */
		href?: string;
		/** It needs a person. */
		tone?: 'bad' | 'busy';
	};
</script>

<script lang="ts">
	import { inWords } from '#lib/light.js';

	// What is known of something, one part below the other. Only what needs a
	// person has a colour.
	let { facts, children }: { facts: Fact[]; children?: Snippet } = $props();
</script>

<div class="rounded-xl bg-card px-4 py-1.5 text-sm">
	<dl class="divide-y">
		{#each facts as f (f.label)}
			<div class="py-2.5">
				<dt class="text-[13px] text-muted-foreground">{f.label}</dt>
				<dd class={['mt-0.5 wrap-anywhere', f.tone && inWords[f.tone]]}>
					{#if f.href}
						<a href={f.href} class="touch-area relative underline-offset-4 hover:underline">
							{f.value}
						</a>
					{:else}{f.value}{/if}
				</dd>
			</div>
		{/each}
	</dl>
	{#if children}<div class="border-t py-3">{@render children()}</div>{/if}
</div>
