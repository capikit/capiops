<script lang="ts">
	import { signIn } from '#lib/session.svelte.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import { Spinner } from '#lib/components/ui/spinner/index.js';
	import FormField from './FormField.svelte';
	import Mascot from './Mascot.svelte';

	let token = $state('');
	let error = $state('');
	let busy = $state(false);

	async function enter(e: SubmitEvent) {
		e.preventDefault();
		busy = true;
		error = await signIn(token);
		busy = false;
	}
</script>

<svelte:head><title>Sign in · capiops</title></svelte:head>

<main class="mx-auto flex min-h-dvh w-full max-w-md flex-col justify-center px-4 py-8">
	<div class="rounded-xl border bg-card p-6 sm:p-8">
		<Mascot pose="waving" class="mb-5 w-24" />
		<h1 class="text-[22px] font-semibold tracking-tight">Sign in to capiops</h1>
		<p class="mt-2 text-sm text-pretty text-muted-foreground">
			The easy way is a link: the one that <code>cops ui</code> opens, or the one that you were given.
			With only the token, paste it here.
		</p>
		<form class="mt-6 flex flex-col gap-5" onsubmit={enter}>
			<FormField id="token" label="Token" {error}>
				{#snippet children(p)}
					<Input
						{...p}
						type="password"
						bind:value={token}
						oninput={() => (error = '')}
						autocomplete="off"
						class="h-10"
						required
					/>
				{/snippet}
			</FormField>
			<Button type="submit" size="lg" class="w-full" disabled={busy}>
				{#if busy}<Spinner data-icon="inline-start" />{/if} Sign in
			</Button>
		</form>
	</div>
</main>
