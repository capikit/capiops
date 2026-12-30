<script lang="ts">
	import { api, message } from '#lib/api.js';
	import { session } from '#lib/session.svelte.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import { Label } from '#lib/components/ui/label/index.js';
	import Panel from './Panel.svelte';
	import Problem from './Problem.svelte';

	let password = $state('');
	let error = $state('');
	let busy = $state(false);

	function end(opened: boolean) {
		session.unlock?.(opened);
		session.unlock = null;
		password = error = '';
	}

	async function unlock() {
		busy = true;
		try {
			await api('POST', '/vault/open', { password });
			end(true);
		} catch (e) {
			error = message(e);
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
		: 'It stays open until you close cops ui.'}
	onsubmit={unlock}
>
	<div class="space-y-2">
		<Label for="master">Master password</Label>
		<Input
			id="master"
			type="password"
			bind:value={password}
			autocomplete="current-password"
			required
		/>
	</div>
	<Problem text={error} />
	{#snippet footer()}<Button type="submit" disabled={busy}>Open</Button>{/snippet}
</Panel>
