<script lang="ts">
	import Download from '@lucide/svelte/icons/download';
	import { toast } from 'svelte-sonner';
	import { t } from '#lib/i18n/text.js';
	import { ApiError, download, get, message } from '#lib/api.js';
	import { session } from '#lib/session.svelte.js';
	import type { Vault } from '#lib/types.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import * as Field from '#lib/components/ui/field/index.js';
	import { Spinner } from '#lib/components/ui/spinner/index.js';
	import FormField from './FormField.svelte';
	import Panel from './Panel.svelte';
	import Section from './Section.svelte';

	/** Only this one. Without it, all of them. */
	let { project = '' }: { project?: string } = $props();

	let open = $state(false);
	let vault = $state<Vault>();
	let password = $state('');
	let again = $state('');
	let error = $state('');
	let wrong = $state('');
	let different = $state('');
	let busy = $state(false);
	/** The vault has a password, that is also the one of the backup. */
	const master = $derived(vault?.exists && !vault.alone);

	async function start() {
		password = again = error = wrong = different = '';
		try {
			vault = await get<Vault>('/vault');
			open = true;
		} catch (e) {
			toast.error(message(e));
		}
	}

	async function save() {
		error = wrong = different = '';
		if (!master && password !== again) {
			different = t('The two passwords are different.');
			return;
		}
		busy = true;
		try {
			await download('/backup', { password, project });
			open = false;
			password = again = '';
			toast.success(t('Backup made and checked'));
		} catch (e) {
			if (e instanceof ApiError && e.code === 'wrong_password') wrong = message(e);
			else error = message(e);
		} finally {
			busy = false;
		}
	}
</script>

<Section title={t('Backup')}>
	<div class="flex flex-wrap items-center justify-between gap-x-6 gap-y-3 rounded-xl bg-card p-4">
		<p class="min-w-0 flex-1 basis-60 text-sm text-pretty text-muted-foreground">
			{project
				? t('The files, the history and the vault of this project, in one encrypted file.')
				: t(
						'All projects, with their files, history and vault, and the users, in one encrypted file.'
					)}
			{t('To bring it back, use Restore a backup in the page of the projects.')}
		</p>
		<Button variant="outline" onclick={start}>
			{t('Download a backup')}
		</Button>
	</div>
</Section>

<Panel
	bind:open
	title={t('Download a backup')}
	about={master
		? t('The master password will also open the backup.')
		: t('Choose a password for this file. Without it, the backup cannot be opened.')}
	{error}
	typed={!!password}
	onsubmit={save}
>
	<Field.Group class="gap-6">
		<FormField
			id="backup-password"
			label={master ? t('Master password') : t('Password')}
			help={master ? '' : t('With at least 10 characters')}
			error={wrong}
		>
			{#snippet children(p)}
				<Input
					{...p}
					type="password"
					bind:value={password}
					oninput={() => (wrong = '')}
					autocomplete={master ? 'current-password' : 'new-password'}
					minlength={master ? undefined : 10}
					required
				/>
			{/snippet}
		</FormField>
		{#if !master}
			<FormField id="backup-again" label={t('Again')} error={different}>
				{#snippet children(p)}
					<Input
						{...p}
						type="password"
						bind:value={again}
						oninput={() => (different = '')}
						autocomplete="new-password"
						required
					/>
				{/snippet}
			</FormField>
		{/if}
	</Field.Group>
	{#snippet footer()}
		<Button variant="outline" onclick={() => (open = false)}>{t('Cancel')}</Button>
		<Button type="submit" disabled={busy}>
			{#if busy}<Spinner data-icon="inline-start" /> {t('Making it')}{:else}{t('Download')}{/if}
		</Button>
	{/snippet}
</Panel>
