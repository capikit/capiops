<script lang="ts">
	import { signIn } from '#lib/session.svelte.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import { Label } from '#lib/components/ui/label/index.js';
	import Mascot from './Mascot.svelte';
	import Problem from './Problem.svelte';

	let token = $state('');
	let error = $state('');

	async function enter(e: SubmitEvent) {
		e.preventDefault();
		error = '';
		error = await signIn(token);
	}
</script>

<svelte:head><title>Sign in · capiops</title></svelte:head>

<main class="mx-auto flex min-h-dvh max-w-sm flex-col justify-center gap-6 p-6">
	<div class="space-y-2">
		<Mascot pose="waving" class="mb-4 w-28" />
		<h1 class="text-2xl font-semibold">capiops</h1>
		<p class="text-sm text-muted-foreground">
			Open it with <code>cops ui</code> in the terminal, or with the link that you were given. Or paste
			the token here.
		</p>
	</div>
	<form class="space-y-4" onsubmit={enter}>
		<div class="space-y-2">
			<Label for="token">Token</Label>
			<Input id="token" type="password" bind:value={token} autocomplete="off" required />
		</div>
		<Problem text={error} />
		<Button type="submit" class="w-full">Sign in</Button>
	</form>
</main>
