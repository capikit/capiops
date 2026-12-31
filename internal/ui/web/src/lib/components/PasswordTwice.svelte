<script lang="ts">
	import { Input } from '#lib/components/ui/input/index.js';
	import FormField from './FormField.svelte';

	// A new password, typed two times because nobody sees what they typed.
	let {
		value = $bindable(''),
		again = $bindable(''),
		label = 'Password',
		error = '',
		different = '',
		typed
	}: {
		value: string;
		again: string;
		label?: string;
		error?: string;
		different?: string;
		/** Something changed, so what was wrong may not be anymore. */
		typed: () => void;
	} = $props();
</script>

<FormField id="new-password" {label} help="With at least 10 characters" {error}>
	{#snippet children(p)}
		<Input
			{...p}
			type="password"
			bind:value
			oninput={typed}
			autocomplete="new-password"
			minlength={10}
			class="h-10"
			required
		/>
	{/snippet}
</FormField>
<FormField id="new-password-again" label="The same password again" error={different}>
	{#snippet children(p)}
		<Input
			{...p}
			type="password"
			bind:value={again}
			oninput={typed}
			autocomplete="new-password"
			class="h-10"
			required
		/>
	{/snippet}
</FormField>
