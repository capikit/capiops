<script lang="ts" generics="T">
	// A filter with few choices, all in sight.
	let {
		value = $bindable(),
		options,
		label
	}: { value: T; options: [T, string][]; label: string } = $props();
</script>

<div class="flex h-10 items-center rounded-lg border p-1" role="group" aria-label={label}>
	{#each options as [one, text] (one)}
		<button
			type="button"
			aria-pressed={value === one}
			onclick={() => (value = one)}
			class="h-full rounded-md px-3 text-sm font-medium text-muted-foreground hover:text-foreground aria-pressed:bg-accent aria-pressed:text-foreground"
		>
			{text}
		</button>
	{/each}
</div>
