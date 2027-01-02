<script lang="ts">
	import type { Snippet } from 'svelte';
	import { t, type Vars } from './text';

	// A sentence with something inside that is not only text, like a link or a code:
	//
	//   <Rich text={'Read {guide} before.'} {guide} />
	//
	// Each language puts it in its own place. What is not a snippet goes in vars.
	let {
		text,
		vars,
		...inside
	}: { text: string; vars?: Vars } & Record<string, Snippet | string | Vars | undefined> = $props();

	const parts = $derived(t(text, vars).split(/\{(\w+)\}/g));
</script>

{#each parts as part, i (i)}{#if i % 2}{const show = $derived(
			inside[part] as Snippet | undefined
		)}{@render show?.()}{:else}{part}{/if}{/each}
