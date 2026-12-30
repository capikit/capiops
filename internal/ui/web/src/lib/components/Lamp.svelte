<script lang="ts">
	import type { Condition } from '#lib/fleet.svelte.js';

	let { light }: { light: Condition['light'] } = $props();
	const colors = {
		ok: 'bg-success',
		failed: 'bg-destructive',
		running: 'bg-changed motion-safe:animate-pulse',
		unknown: 'border border-muted-foreground'
	};
</script>

<span class="size-2.5 shrink-0 rounded-full {colors[light]}" aria-hidden="true"></span>
