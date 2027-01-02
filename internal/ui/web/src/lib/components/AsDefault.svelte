<script lang="ts">
	import { toast } from 'svelte-sonner';
	import { api, get, withVault } from '#lib/api.js';
	import { readProject } from '#lib/fleet.svelte.js';
	import { here } from '#lib/here.js';
	import { t } from '#lib/i18n/text.js';
	import { isAdmin } from '#lib/session.svelte.js';
	import type { File } from '#lib/types.js';
	import { withDefault } from '#lib/vault.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import Confirm from './Confirm.svelte';

	// Offers one credential for all the hosts, which is one line in hosts.yaml. It
	// shows nothing when the project has one, or the file has to be changed by hand.
	let { name, done = () => {} }: { name: string; done?: () => void } = $props();

	const route = here('/files/hosts.yaml');
	let can = $state(false);
	let asking = $state(false);
	$effect(() => {
		can = false;
		if (!isAdmin()) return;
		const of = name;
		get<File>(route).then(
			(f) => (can = of === name && !!withDefault(f.text, of)),
			() => {}
		);
	});

	async function save() {
		const f = await get<File>(route); // the one of now
		const text = withDefault(f.text, name);
		if (!text) throw new Error(t('The file of the hosts changed. Edit it in Hosts.'));
		if (!(await withVault(() => api('PUT', route, { text, mark: f.mark })))) return;
		can = false;
		toast.success(t('The hosts of this project get in with {name}', { name }));
		readProject();
		done();
	}
</script>

{#if can}
	<Button variant="outline" onclick={() => (asking = true)}>{t('Use it for all hosts')}</Button>
{/if}
<Confirm
	bind:open={asking}
	title={t('Use {name} for all the hosts?', { name })}
	action={t('Use it for all')}
	run={save}
>
	{t(
		'Every host of this project that does not have its own credential, key or password gets in with it, and the next ones too. Check before that it is good for the ones that you have already.'
	)}
</Confirm>
