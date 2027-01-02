<script lang="ts">
	import { usernameOf } from '#lib/people.js';
	import { t } from '#lib/i18n/text.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import FormField from './FormField.svelte';

	// Who somebody is: the full name, the username when they are new, and the
	// e-mail. The username follows the full name until somebody types another one.
	let {
		full = $bindable(),
		name = $bindable(),
		email = $bindable(),
		wrong,
		typed,
		mine = false
	}: {
		full: string;
		/** Only of who is new: it does not change later. */
		name?: string;
		email: string;
		/** What is wrong, by field. */
		wrong: Record<string, string>;
		typed: () => void;
		/** It is about who types it. */
		mine?: boolean;
	} = $props();

	function called(to: string) {
		if (name !== undefined && name === usernameOf(full)) name = usernameOf(to);
		full = to;
		typed();
	}
</script>

<FormField
	id="full-name"
	label={t('Full name')}
	help={mine ? t('How you show up on the screens') : t('How they show up on the screens')}
	error={wrong.full_name}
>
	{#snippet children(p)}
		<Input
			{...p}
			bind:value={() => full, called}
			autocomplete={mine ? 'name' : 'off'}
			maxlength={100}
			class="h-10"
			required
		/>
	{/snippet}
</FormField>
{#if name !== undefined}
	<FormField
		id="username"
		label={t('Username')}
		help={t('To sign in. Only lowercase letters, numbers and _, and it does not change later')}
		error={wrong.name}
	>
		{#snippet children(p)}
			<Input
				{...p}
				name="username"
				bind:value={() => name, (v) => ((name = v), typed())}
				pattern="[a-z_][a-z0-9_]*"
				title={t('Lowercase letters, numbers and _')}
				autocomplete={mine ? 'username' : 'off'}
				autocapitalize="off"
				spellcheck={false}
				maxlength={40}
				class="h-10"
				required
			/>
		{/snippet}
	</FormField>
{/if}
<FormField
	id="email"
	label={t('E-mail (optional)')}
	help={mine
		? t('You can sign in with it, instead of the username')
		: t('They can sign in with it, instead of the username')}
	error={wrong.email}
>
	{#snippet children(p)}
		<Input
			{...p}
			type="email"
			bind:value={() => email, (v) => ((email = v), typed())}
			autocomplete={mine ? 'email' : 'off'}
			maxlength={100}
			class="h-10"
		/>
	{/snippet}
</FormField>
