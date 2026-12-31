<script lang="ts" module>
	export type Tone = 'ok' | 'busy' | 'bad' | 'changed' | 'off';
</script>

<script lang="ts">
	// A colored dot and, when there is one, the label of a state. Green is only
	// for the one place of a page that says that all went well.
	let { tone, label = '' }: { tone: Tone; label?: string } = $props();
	const colors: Record<Tone, string> = {
		ok: 'bg-success',
		busy: 'bg-warning motion-safe:animate-pulse',
		bad: 'bg-destructive',
		changed: 'bg-changed',
		off: 'bg-done'
	};
</script>

<span class="inline-flex shrink-0 items-center gap-1.5 text-xs font-medium">
	<span class={['size-2 shrink-0 rounded-full', colors[tone]]} aria-hidden="true"></span>{label}
</span>
