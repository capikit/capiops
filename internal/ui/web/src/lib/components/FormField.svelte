<script lang="ts">
	import type { Snippet } from 'svelte';
	import * as Field from '#lib/components/ui/field/index.js';

	// A field of a form: its name, what is typed, what helps to fill it in and,
	// beside it, what is wrong. The control gets what a screen reader needs.
	let {
		id,
		label,
		help = '',
		error = '',
		children
	}: {
		id: string;
		label: string;
		help?: string;
		error?: string;
		children: Snippet<
			[{ id: string; 'aria-invalid'?: 'true'; 'aria-describedby'?: string; [x: string]: unknown }]
		>;
	} = $props();
	const about = $derived([help && `${id}-help`, error && `${id}-error`].filter(Boolean).join(' '));
</script>

<Field.Field class="gap-2" data-invalid={error ? 'true' : undefined}>
	<Field.Label for={id}>{label}</Field.Label>
	{@render children({
		id,
		'aria-invalid': error ? 'true' : undefined,
		'aria-describedby': about || undefined
	})}
	{#if help}<Field.Description id="{id}-help">{help}</Field.Description>{/if}
	{#if error}<Field.Error id="{id}-error" class="wrap-anywhere">{error}</Field.Error>{/if}
</Field.Field>
