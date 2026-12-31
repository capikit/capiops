<script lang="ts">
	import { Input } from '#lib/components/ui/input/index.js';
	import type { Host } from '#lib/types.js';

	let {
		hosts,
		only = hosts,
		value = $bindable()
	}: {
		hosts: Host[];
		/** The ones that can be chosen, when they are not all. */
		only?: Host[];
		value: string[];
	} = $props();

	let search = $state('');
	const names = $derived(new Set(only.map((h) => h.name)));
	// A group with a host that cannot be chosen would be refused.
	const groups = $derived(
		[...new Set(hosts.flatMap((h) => h.groups))]
			.filter((g) => hosts.every((h) => !h.groups.includes(g) || names.has(h.name)))
			.sort()
	);
	// What a task asks for, like web+production: seen, so it can be taken out.
	const both = $derived(value.filter((v) => v.includes('+') && !groups.includes(v)));
	const shown = $derived(
		only.filter(
			(h) => value.includes(h.name) || h.name.toLowerCase().includes(search.toLowerCase())
		)
	);

	function toggle(name: string) {
		if (value.includes(name)) value = value.filter((v) => v !== name);
		else if (name === 'all') value = ['all'];
		else value = [...value.filter((v) => v !== 'all'), name];
	}
</script>

{#snippet chip(name: string, label: string)}
	<button
		type="button"
		aria-pressed={value.includes(name)}
		onclick={() => toggle(name)}
		class="min-h-11 rounded-md border border-input px-3 text-sm transition-colors hover:bg-accent aria-pressed:border-primary aria-pressed:bg-primary/15 aria-pressed:font-medium md:min-h-8"
	>
		{label}
	</button>
{/snippet}

<div class="space-y-3">
	<div class="flex flex-wrap gap-2">
		{#if only.length === hosts.length}{@render chip('all', 'All')}{/if}
		{#each groups as g (g)}{@render chip(g, `group ${g}`)}{/each}
		{#each both as b (b)}{@render chip(b, b)}{/each}
	</div>
	{#if hosts.length > 12}
		<Input bind:value={search} placeholder="Search hosts" aria-label="Search hosts" />
	{/if}
	<div class="flex max-h-60 flex-wrap gap-2 overflow-y-auto">
		{#each shown as h (h.name)}{@render chip(h.name, h.name)}{/each}
	</div>
</div>
