<script lang="ts">
	// Chooses the master password. A strong one comes ready, and it is typed again
	// to be sure that it was kept somewhere.
	import Copy from '@lucide/svelte/icons/copy';
	import { toast } from 'svelte-sonner';
	import { api, get, message } from '#lib/api.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import { Label } from '#lib/components/ui/label/index.js';
	import Problem from './Problem.svelte';

	let { done }: { done: () => unknown } = $props();

	let good = $state('');
	let own = $state(false);
	let mine = $state('');
	let again = $state('');
	let error = $state('');
	let busy = $state(false);
	const chosen = $derived(own ? mine : good);

	get<{ password: string }>('/vault/suggestion').then(
		(s) => (good = s.password),
		() => (own = true)
	);

	async function copy() {
		try {
			await navigator.clipboard.writeText(good);
			toast.success('Copied');
		} catch {
			toast.error('The browser did not let it copy. Select the text instead.');
		}
	}

	async function create(e: SubmitEvent) {
		e.preventDefault();
		error = '';
		if (again !== chosen) {
			error = own
				? 'The two passwords are different.'
				: 'This is not the password above. Copy it, save it, and paste it here.';
			return;
		}
		busy = true;
		try {
			await api('POST', '/vault', { password: chosen });
			good = mine = again = '';
			done();
		} catch (e) {
			error = message(e);
		} finally {
			busy = false;
		}
	}
</script>

<form class="space-y-5" onsubmit={create}>
	<p class="text-sm text-muted-foreground">
		It closes the passwords of your servers, in all projects. Nobody can recover it, not even
		capiops, so save it in a password manager or on paper, in a safe place.
	</p>
	{#if own}
		<div class="space-y-2">
			<Label for="master-own">Your master password, with at least 10 characters</Label>
			<Input
				id="master-own"
				type="password"
				bind:value={mine}
				autocomplete="new-password"
				minlength={10}
				required
			/>
		</div>
	{:else}
		<div class="space-y-2">
			<p class="text-sm font-medium">A strong one, made now for you</p>
			<div class="flex items-center gap-2 rounded-md bg-muted py-1 pr-1 pl-3">
				<code class="min-w-0 flex-1 py-1.5 font-mono wrap-anywhere select-all">{good || '…'}</code>
				<Button variant="ghost" size="icon" aria-label="Copy the password" onclick={copy}>
					<Copy />
				</Button>
			</div>
		</div>
	{/if}
	<div class="space-y-2">
		<Label for="master-again">
			{own ? 'Again' : 'Type or paste it here, after you saved it'}
		</Label>
		<Input
			id="master-again"
			type="password"
			bind:value={again}
			autocomplete="new-password"
			required
		/>
	</div>
	<Problem text={error} />
	<div class="flex flex-wrap gap-2">
		<Button type="submit" disabled={busy || !chosen}>I saved it, continue</Button>
		<Button variant="ghost" onclick={() => ((own = !own), (again = error = ''))} disabled={!good}>
			{own ? 'Use the one made for me' : 'Choose my own'}
		</Button>
	</div>
</form>
