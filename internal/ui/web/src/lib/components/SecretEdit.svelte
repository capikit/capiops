<script lang="ts">
	import { untrack } from 'svelte';
	import { toast } from 'svelte-sonner';
	import { api, withVault } from '#lib/api.js';
	import { here } from '#lib/here.js';
	import { t } from '#lib/i18n/text.js';
	import { session } from '#lib/session.svelte.js';
	import type { Secret } from '#lib/types.js';
	import { dayIn, wrongSecret } from '#lib/vault.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import * as Field from '#lib/components/ui/field/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import { Spinner } from '#lib/components/ui/spinner/index.js';
	import FormField from './FormField.svelte';
	import Panel from './Panel.svelte';

	// What is known of a secret and is not secret.
	let {
		open = $bindable(),
		secret,
		saved
	}: { open: boolean; secret: Secret; saved: (s: Secret) => void } = $props();

	const hasUser = $derived(secret.kind === 'ssh_key' || secret.kind === 'login');
	let user = $state('');
	let description = $state('');
	let expires = $state('');
	let wrong = $state<Record<string, string>>({});
	let busy = $state(false);
	const day = () => (secret.expires ? dayIn(secret.expires, session.me?.zone) : '');
	$effect(() => {
		if (!open) return;
		untrack(() => {
			user = secret.fields.user ?? '';
			description = secret.description ?? '';
			expires = day();
			wrong = {};
		});
	});

	async function save() {
		busy = true;
		wrong = {};
		try {
			const s = await withVault(() =>
				api<Secret>('PUT', here('/secrets/' + encodeURIComponent(secret.name)), {
					description,
					// Only what is different: one that ended can still get a description.
					...(expires === day() ? {} : { expires }),
					...(user === (secret.fields.user ?? '') ? {} : { fields: { user } })
				})
			);
			if (!s) return;
			saved(s);
			open = false;
			toast.success(t('Saved {name}', { name: s.name }));
		} catch (e) {
			wrong = wrongSecret(e, ['user', 'description', 'expires']);
		} finally {
			busy = false;
		}
	}
</script>

<Panel
	bind:open
	title={t('Edit {name}', { name: secret.name })}
	about={t('None of this is secret.')}
	error={wrong.form ?? ''}
	typed
	onsubmit={save}
>
	<Field.Group class="gap-6">
		<FormField id="edit-description" label={t('What it is for')} error={wrong.description}>
			{#snippet children(p)}
				<Input
					{...p}
					bind:value={description}
					oninput={() => (wrong.description = '')}
					maxlength={300}
					autocomplete="off"
				/>
			{/snippet}
		</FormField>
		{#if hasUser}
			<FormField
				id="edit-user"
				label={t('User')}
				help={t('The hosts that do not say another user get in as this one.')}
				error={wrong.user}
			>
				{#snippet children(p)}
					<Input
						{...p}
						bind:value={user}
						oninput={() => (wrong.user = '')}
						autocapitalize="off"
						autocomplete="off"
						spellcheck={false}
						required={secret.kind === 'login'}
					/>
				{/snippet}
			</FormField>
		{/if}
		{#if secret.kind !== 'certificate'}
			<FormField
				id="edit-expires"
				label={t('Last day that it is good')}
				help={t('Empty, it has no end. The vault warns you 30 days before.')}
				error={wrong.expires}
			>
				{#snippet children(p)}
					<Input {...p} type="date" bind:value={expires} oninput={() => (wrong.expires = '')} />
				{/snippet}
			</FormField>
		{/if}
	</Field.Group>
	{#snippet footer()}
		<Button variant="outline" onclick={() => (open = false)}>{t('Cancel')}</Button>
		<Button type="submit" disabled={busy}>
			{#if busy}<Spinner data-icon="inline-start" />{/if}
			{t('Save')}
		</Button>
	{/snippet}
</Panel>
