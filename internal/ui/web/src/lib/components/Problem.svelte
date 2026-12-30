<script lang="ts">
	let { text, warning = false }: { text: string; warning?: boolean } = $props();
</script>

<div aria-live="polite">
	{#if text}
		<p
			class="rounded-md border px-3 py-2 text-sm break-words {warning
				? 'border-warning/40 bg-warning/10'
				: 'border-destructive/40 bg-destructive/10'}"
		>
			{text}
		</p>
	{/if}
</div>
