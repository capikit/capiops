<script lang="ts">
	import { api, ApiError, message } from '#lib/api.js';
	import { session } from '#lib/session.svelte.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import { Spinner } from '#lib/components/ui/spinner/index.js';
	import FormField from './FormField.svelte';
	import Panel from './Panel.svelte';

	let password = $state('');
	let error = $state('');
	let wrong = $state('');
	let busy = $state(false);

	function end(opened: boolean) {
		session.unlock?.(opened);
		session.unlock = null;
		password = error = wrong = '';
	}

	async function unlock() {
		busy = true;
		error = wrong = '';
		try {
			await api('POST', '/vault/open', { password });
			end(true);
		} catch (e) {
			if (e instanceof ApiError && e.code === 'wrong_password') wrong = message(e);
			else error = message(e);
		} finally {
			busy = false;
		}
	}
</script>

<Panel
	bind:open={() => session.unlock !== null, (o) => !o && end(false)}
	title="Open the vault"
	about={session.me?.central
		? 'It is the last time: from now on, this server opens it alone.'
		: 'It stays open until you close it, in the page of the vault, or end cops ui.'}
	{error}
	onsubmit={unlock}
>
	<FormField id="master" label="Master password" error={wrong}>
		{#snippet children(p)}
			<Input
				{...p}
				type="password"
				bind:value={password}
				oninput={() => (wrong = '')}
				autocomplete="current-password"
				required
			/>
		{/snippet}
	</FormField>
	{#snippet footer()}
		<Button variant="outline" onclick={() => end(false)}>Cancel</Button>
		<Button type="submit" disabled={busy}>
			{#if busy}<Spinner data-icon="inline-start" />{/if} Open
		</Button>
	{/snippet}
</Panel>
