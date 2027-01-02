<script lang="ts">
	import Search from '@lucide/svelte/icons/search';
	import { Input } from '#lib/components/ui/input/index.js';

	// The search of a list, in the line of its title.
	let {
		value = $bindable(),
		placeholder,
		label = placeholder
	}: {
		value: string;
		placeholder: string;
		/** For a screen reader, when it is not the placeholder. */
		label?: string;
	} = $props();
</script>

<div class="relative w-full md:w-44 xl:w-64">
	<Search
		class="pointer-events-none absolute top-1/2 left-3 size-4 -translate-y-1/2 text-muted-foreground"
		aria-hidden="true"
	/>
	<Input bind:value type="search" {placeholder} aria-label={label} class="h-10 pl-9" />
</div>
