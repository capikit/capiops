<script lang="ts">
	import { toast } from 'svelte-sonner';
	import { api, message, withVault } from '#lib/api.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import { Label } from '#lib/components/ui/label/index.js';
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
					? 'Everything is back, with the users and the master password'
					: `Restored: ${out.projects.join(', ')}`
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
	title="Restore a backup"
	about="It never replaces a project that is here."
	onsubmit={restore}
>
	<div class="space-y-2">
		<Label for="restore-file">The file, that ends in .tar.gz.age</Label>
		<Input id="restore-file" type="file" bind:files accept=".age" required />
	</div>
	<div class="space-y-2">
		<Label for="restore-password">The master password that you had when you made it</Label>
		<Input
			id="restore-password"
			type="password"
			bind:value={password}
			autocomplete="current-password"
			required
		/>
	</div>
	<div class="space-y-2">
		<Label for="restore-only">Only one project (leave it empty to bring all)</Label>
		<Input id="restore-only" bind:value={only} autocapitalize="off" autocomplete="off" />
	</div>
	{#snippet footer()}
		<Button type="submit" disabled={busy}>{busy ? 'Bringing it back' : 'Restore'}</Button>
	{/snippet}
</Panel>
