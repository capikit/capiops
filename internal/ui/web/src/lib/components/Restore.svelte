<script lang="ts">
	import { toast } from 'svelte-sonner';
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
	typed
	onsubmit={restore}
>
	<Field.Group class="gap-6">
		<FormField id="restore-file" label="The file" help="It ends in .tar.gz.age">
			{#snippet children(p)}
				<Input {...p} type="file" bind:files accept=".age" required />
			{/snippet}
		</FormField>
		<FormField
			id="restore-password"
			label="Its password"
			help="The one that you gave when you made it, or the master password of that time."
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
		<FormField id="restore-only" label="Only one project" help="Empty, all of them come back.">
			{#snippet children(p)}
				<Input {...p} bind:value={only} placeholder="All" autocapitalize="off" autocomplete="off" />
			{/snippet}
		</FormField>
	</Field.Group>
	{#snippet footer()}
		<Button variant="outline" onclick={() => (open = false)}>Cancel</Button>
		<Button type="submit" disabled={busy}>
			{#if busy}<Spinner data-icon="inline-start" /> Bringing it back{:else}Restore{/if}
		</Button>
	{/snippet}
</Panel>
