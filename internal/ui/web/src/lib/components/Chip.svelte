<script lang="ts">
	let { label, on, onclick }: { label: string; on: boolean; onclick: () => void } = $props();
</script>

<button
	type="button"
	aria-pressed={on}
	{onclick}
	class="min-h-11 rounded-md border border-input px-3 text-sm transition-colors hover:bg-accent aria-pressed:border-primary aria-pressed:bg-primary/15 aria-pressed:font-medium md:min-h-8"
>
	{label}
</button>
