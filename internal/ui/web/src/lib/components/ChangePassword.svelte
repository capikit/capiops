<script lang="ts">
	import { toast } from 'svelte-sonner';
	import { api } from '#lib/api.js';
	import { t } from '#lib/i18n/text.js';
	import { session } from '#lib/session.svelte.js';
	import { differ, wrongIn } from '#lib/signin.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import * as Field from '#lib/components/ui/field/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import { Spinner } from '#lib/components/ui/spinner/index.js';
	import FormField from './FormField.svelte';
	import Panel from './Panel.svelte';
	import PasswordTwice from './PasswordTwice.svelte';

	let { open = $bindable(false) }: { open: boolean } = $props();

	let current = $state('');
	let password = $state('');
	let again = $state('');
	let wrong = $state<Record<string, string>>({});
	let busy = $state(false);

	$effect(() => {
		if (!open) {
			current = password = again = '';
			wrong = {};
		}
	});

	async function save() {
		wrong = {};
		if (password !== again) {
			wrong = { again: t(differ) };
			return;
		}
		busy = true;
		try {
			await api('PUT', '/auth/password', { current, password });
			open = false;
			toast.success(t('Your password is another one now'));
		} catch (e) {
			wrong = wrongIn(e, ['current', 'password']);
		} finally {
			busy = false;
		}
	}
</script>

<Panel
	bind:open
	title={t('Change your password')}
	about={t(
		'Your other browsers have to sign in again. The keys of your terminals and programs go on.'
	)}
	error={wrong.form ?? ''}
	typed
	onsubmit={save}
>
	<Field.Group class="gap-6">
		<!-- For password managers to know whose password this is. -->
		<input class="hidden" autocomplete="username" value={session.me?.name} readonly />
		<FormField id="current" label={t('Your current password')} error={wrong.current}>
			{#snippet children(p)}
				<Input
					{...p}
					type="password"
					bind:value={current}
					oninput={() => (wrong = {})}
					autocomplete="current-password"
					class="h-10"
					required
				/>
			{/snippet}
		</FormField>
		<PasswordTwice
			bind:value={password}
			bind:again
			label={t('New password')}
			error={wrong.password}
			different={wrong.again}
			typed={() => (wrong = {})}
		/>
	</Field.Group>
	{#snippet footer()}
		<Button variant="outline" onclick={() => (open = false)}>{t('Cancel')}</Button>
		<Button type="submit" disabled={busy}>
			{#if busy}<Spinner data-icon="inline-start" />{/if}
			{t('Change it')}
		</Button>
	{/snippet}
</Panel>
