<script lang="ts">
	let { class: className = '' }: { class?: string } = $props();
</script>

<!-- The mark of the panel: a C around what it looks after, in the accent colour. -->
<svg viewBox="0 0 20 20" class={['text-primary', className]} aria-hidden="true">
	<path
		d="M16.2 5.4A7.6 7.6 0 1 0 16.2 14.6"
		fill="none"
		stroke="currentColor"
		stroke-width="2.6"
	/>
	<rect x="8" y="8" width="4" height="4" fill="currentColor" />
</svg>
