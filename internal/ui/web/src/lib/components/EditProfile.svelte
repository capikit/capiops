<script lang="ts">
	import { toast } from 'svelte-sonner';
	import { api } from '#lib/api.js';
	import { t } from '#lib/i18n/text.js';
	import { readMe } from '#lib/me.js';
	import { session } from '#lib/session.svelte.js';
	import { wrongIn } from '#lib/signin.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Spinner } from '#lib/components/ui/spinner/index.js';
	import Panel from './Panel.svelte';
	import ProfileFields from './ProfileFields.svelte';

	// Who is in changes how they are called, and their e-mail.
	let { open = $bindable(false) }: { open: boolean } = $props();

	let full = $state('');
	let email = $state('');
	let wrong = $state<Record<string, string>>({});
	let busy = $state(false);

	$effect(() => {
		if (!open) return;
		full = session.me?.full_name ?? '';
		email = session.me?.email ?? '';
		wrong = {};
	});

	async function save() {
		wrong = {};
		busy = true;
		try {
			const name = session.me?.name ?? '';
			await api('PUT', `/users/${encodeURIComponent(name)}/profile`, { full_name: full, email });
			await readMe();
			open = false;
			toast.success(t('Your data was saved'));
		} catch (e) {
			wrong = wrongIn(e, ['full_name', 'email']);
		} finally {
			busy = false;
		}
	}
</script>

<Panel bind:open title={t('Edit your data')} error={wrong.form ?? ''} typed onsubmit={save}>
	<ProfileFields bind:full bind:email {wrong} typed={() => (wrong = {})} mine />
	{#snippet footer()}
		<Button variant="outline" onclick={() => (open = false)}>{t('Cancel')}</Button>
		<Button type="submit" disabled={busy}>
			{#if busy}<Spinner data-icon="inline-start" />{/if}
			{t('Save')}
		</Button>
	{/snippet}
</Panel>
