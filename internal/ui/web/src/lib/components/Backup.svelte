<script lang="ts">
	import Download from '@lucide/svelte/icons/download';
	import { toast } from 'svelte-sonner';
	import { download, get, message } from '#lib/api.js';
	import { session } from '#lib/session.svelte.js';
	import type { Vault } from '#lib/types.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import { Label } from '#lib/components/ui/label/index.js';
	import Panel from './Panel.svelte';
	import Problem from './Problem.svelte';

	/** Only this one. Without it, all of them. */
	let { project = '' }: { project?: string } = $props();

	let open = $state(false);
	let vault = $state<Vault>();
	let password = $state('');
	let again = $state('');
	let error = $state('');
	let busy = $state(false);
	/** The vault has a password, that is also the one of the backup. */
	const master = $derived(vault?.exists && !vault.alone);

	async function start() {
		password = again = error = '';
		try {
			vault = await get<Vault>('/vault');
			open = true;
		} catch (e) {
			toast.error(message(e));
		}
	}

	async function save() {
		error = '';
		if (!master && password !== again) {
			error = 'The two passwords are different.';
			return;
		}
		busy = true;
		try {
			await download('/backup', { password, project });
			open = false;
			password = again = '';
			toast.success('Backup made and checked');
		} catch (e) {
			error = message(e);
		} finally {
			busy = false;
		}
	}
</script>

<section class="space-y-3">
	<div>
		<h2 class="text-sm font-medium">Backup</h2>
		<p class="text-sm text-muted-foreground">
			{project
				? 'The files, the history and the passwords of this project, in one encrypted file.'
				: `All projects, with their files, history and passwords${session.me?.central ? ', and the users' : ''}, in one encrypted file.`}
			To bring it back, use Restore a backup in the page of the projects.
		</p>
	</div>
	<Button variant="outline" onclick={start}><Download /> Download a backup</Button>
</section>

<Panel
	bind:open
	title="Download a backup"
	about={master
		? 'The master password will also open the backup.'
		: 'Choose a password for this file. Without it, the backup cannot be opened.'}
	onsubmit={save}
>
	<div class="space-y-2">
		<Label for="backup-password">
			{master ? 'Master password' : 'Password, with at least 10 characters'}
		</Label>
		<Input
			id="backup-password"
			type="password"
			bind:value={password}
			autocomplete={master ? 'current-password' : 'new-password'}
			minlength={master ? undefined : 10}
			required
		/>
	</div>
	{#if !master}
		<div class="space-y-2">
			<Label for="backup-again">Again</Label>
			<Input
				id="backup-again"
				type="password"
				bind:value={again}
				autocomplete="new-password"
				required
			/>
		</div>
	{/if}
	<Problem text={error} />
	{#snippet footer()}
		<Button type="submit" disabled={busy}>{busy ? 'Making it' : 'Download'}</Button>
	{/snippet}
</Panel>
