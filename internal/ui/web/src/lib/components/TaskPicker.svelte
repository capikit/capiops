<script lang="ts">
	import { Input } from '#lib/components/ui/input/index.js';
	import Chip from './Chip.svelte';

	let {
		tasks,
		value = $bindable()
	}: {
		/** The names. */
		tasks: string[];
		/** Some of them, or only all. */
		value: string[];
	} = $props();

	let search = $state('');
	// A name that no task has now is still seen, so it can be taken out. One that
	// is called all cannot be given alone: the word is of every task.
	const names = $derived([...new Set([...tasks, ...value])].filter((n) => n && n !== 'all').sort());
	const shown = $derived(
		names.filter((n) => value.includes(n) || n.toLowerCase().includes(search.toLowerCase()))
	);

	function toggle(name: string) {
		if (value.includes(name)) value = value.filter((v) => v !== name);
		else if (name === 'all') value = ['all'];
		else value = [...value.filter((v) => v !== 'all'), name];
	}
</script>

<div class="space-y-3">
	<Chip label="All" on={value.includes('all')} onclick={() => toggle('all')} />
	{#if names.length > 12}
		<Input bind:value={search} placeholder="Search tasks" aria-label="Search tasks" />
	{/if}
	<div class="flex max-h-60 flex-wrap gap-2 overflow-y-auto">
		{#each shown as n (n)}
			<Chip
				label={tasks.includes(n) ? n : `${n} (not there now)`}
				on={value.includes(n)}
				onclick={() => toggle(n)}
			/>
		{/each}
	</div>
</div>
