<script lang="ts">
	import { toast } from 'svelte-sonner';
	import { t } from '#lib/i18n/text.js';
	import { api, message, withVault } from '#lib/api.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import * as Field from '#lib/components/ui/field/index.js';
	import { Spinner } from '#lib/components/ui/spinner/index.js';
	import FormField from './FormField.svelte';
	import Panel from './Panel.svelte';

	let { open = $bindable(), done }: { open: boolean; done: () => unknown } = $props();

	let files = $state<FileList>();
	let password = $state('');
	let only = $state('');
	let error = $state('');
	let busy = $state(false);

	async function restore() {
		error = '';
		busy = true;
		// The file is the last one: the API reads it as it arrives.
		const form = new FormData();
		form.append('password', password);
		form.append('project', only.trim());
		form.append('file', files![0]);
		try {
			const out = await withVault(() =>
				api<{ projects: string[]; whole: boolean }>('POST', '/restore', form)
			);
			if (!out) return;
			open = false;
			password = only = '';
			toast.success(
				out.whole
					? t('Everything is back, with the users and the master password')
					: t('Restored: {projects}', { projects: out.projects.join(', ') })
			);
			done();
		} catch (e) {
			error = message(e);
		} finally {
			busy = false;
		}
	}
</script>

<Panel
	bind:open
	{error}
	title={t('Restore a backup')}
	about={t('It never replaces a project that is here.')}
	typed
	onsubmit={restore}
>
	<Field.Group class="gap-6">
		<FormField
			id="restore-file"
			label={t('The file')}
			help={t('It ends in {end}', { end: '.tar.gz.age' })}
		>
			{#snippet children(p)}
				<Input {...p} type="file" bind:files accept=".age" required />
			{/snippet}
		</FormField>
		<FormField
			id="restore-password"
			label={t('Its password')}
			help={t('The one that you gave when you made it, or the master password of that time.')}
		>
			{#snippet children(p)}
				<Input
					{...p}
					type="password"
					bind:value={password}
					autocomplete="current-password"
					required
				/>
			{/snippet}
		</FormField>
		<FormField
			id="restore-only"
			label={t('Only one project')}
			help={t('Empty, all of them come back.')}
		>
			{#snippet children(p)}
				<Input
					{...p}
					bind:value={only}
					placeholder={t('All')}
					autocapitalize="off"
					autocomplete="off"
				/>
			{/snippet}
		</FormField>
	</Field.Group>
	{#snippet footer()}
		<Button variant="outline" onclick={() => (open = false)}>{t('Cancel')}</Button>
		<Button type="submit" disabled={busy}>
			{#if busy}<Spinner data-icon="inline-start" /> {t('Bringing it back')}{:else}{t(
					'Restore'
				)}{/if}
		</Button>
	{/snippet}
</Panel>
