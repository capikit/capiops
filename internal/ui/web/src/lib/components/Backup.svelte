<script lang="ts">
	import Download from '@lucide/svelte/icons/download';
	import { toast } from 'svelte-sonner';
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
			different = 'The two passwords are different.';
			return;
		}
		busy = true;
		try {
			await download('/backup', { password, project });
			open = false;
			password = again = '';
			toast.success('Backup made and checked');
		} catch (e) {
			if (e instanceof ApiError && e.code === 'wrong_password') wrong = message(e);
			else error = message(e);
		} finally {
			busy = false;
		}
	}
</script>

<Section title="Backup">
	<div
		class="flex flex-wrap items-center justify-between gap-x-6 gap-y-3 rounded-xl border bg-card p-4"
	>
		<p class="min-w-0 flex-1 basis-60 text-sm text-pretty text-muted-foreground">
			{project
				? 'The files, the history and the passwords of this project, in one encrypted file.'
				: `All projects, with their files, history and passwords${session.me?.central ? ', and the users' : ''}, in one encrypted file.`}
			To bring it back, use Restore a backup in the page of the projects.
		</p>
		<Button variant="outline" onclick={start}>
			<Download data-icon="inline-start" /> Download a backup
		</Button>
	</div>
</Section>

<Panel
	bind:open
	title="Download a backup"
	about={master
		? 'The master password will also open the backup.'
		: 'Choose a password for this file. Without it, the backup cannot be opened.'}
	{error}
	typed={!!password}
	onsubmit={save}
>
	<Field.Group class="gap-6">
		<FormField
			id="backup-password"
			label={master ? 'Master password' : 'Password'}
			help={master ? '' : 'With at least 10 characters'}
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
			<FormField id="backup-again" label="Again" error={different}>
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
		<Button variant="outline" onclick={() => (open = false)}>Cancel</Button>
		<Button type="submit" disabled={busy}>
			{#if busy}<Spinner data-icon="inline-start" /> Making it{:else}Download{/if}
		</Button>
	{/snippet}
</Panel>
