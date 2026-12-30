<script lang="ts">
	import CircleCheck from '@lucide/svelte/icons/circle-check';
	import CircleX from '@lucide/svelte/icons/circle-x';
	import Terminal from '@lucide/svelte/icons/terminal';
	import { page } from '$app/state';
	import { api, get, message } from '#lib/api.js';
	import { session } from '#lib/session.svelte.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import Page from '#lib/components/Page.svelte';
	import Problem from '#lib/components/Problem.svelte';

	// `cops login` opened this page. The terminal gets a key of its own, that
	// this page never sees.
	type Asking = { code: string; name: string; address: string; expires: string };

	const at = `/cli-auth/${encodeURIComponent(page.url.searchParams.get('code') ?? '')}`;
	let asking = $state<Asking>();
	let error = $state('');
	let busy = $state(false);
	let done = $state<'approved' | 'denied'>();

	get<Asking>(at).then(
		(a) => (asking = a),
		() => (error = 'Nobody waits with this code. It lasts 10 minutes: run `cops login` again.')
	);

	async function answer(approve: boolean) {
		busy = true;
		error = '';
		try {
			await api('POST', at, { approve });
			done = approve ? 'approved' : 'denied';
		} catch (e) {
			error = message(e);
		} finally {
			busy = false;
		}
	}
</script>

<Page title="Allow a terminal">
	<div class="max-w-lg">
		{#if done}
			<div class="flex items-start gap-3" role="status">
				{#if done === 'approved'}
					<CircleCheck class="mt-0.5 size-5 shrink-0 text-success" />
					<div>
						<p class="font-medium">Allowed. You can go back to the terminal.</p>
						<p class="mt-1 text-sm text-muted-foreground">
							To take it back one day, delete its key in <a href="/settings" class="underline">
								Settings
							</a>.
						</p>
					</div>
				{:else}
					<CircleX class="mt-0.5 size-5 shrink-0 text-muted-foreground" />
					<p class="font-medium">Refused. That terminal got nothing.</p>
				{/if}
			</div>
		{:else if asking}
			<section class="rounded-lg border bg-card p-5">
				<h2 class="mb-4 font-medium">Is this the code in your terminal?</h2>
				<p class="font-mono text-3xl font-semibold tracking-widest">{asking.code}</p>
				<p class="mt-4 flex items-start gap-2 text-sm wrap-anywhere text-muted-foreground">
					<Terminal class="mt-0.5 size-4 shrink-0" aria-hidden="true" />
					<span>From {asking.name}, at {asking.address}</span>
				</p>
				<p class="mt-4 text-sm">
					It will do everything that {session.me?.owner ? 'the owner' : session.me?.name} can do here.
					If you did not run <code>cops login</code> now, refuse it.
				</p>
				<Problem text={error} />
				<div class="mt-5 grid grid-cols-2 gap-2">
					<Button variant="outline" disabled={busy} onclick={() => answer(false)}>Refuse</Button>
					<Button disabled={busy || session.me?.read_only} onclick={() => answer(true)}>
						Allow
					</Button>
				</div>
				{#if session.me?.read_only}
					<p class="mt-3 text-sm text-muted-foreground">
						You came in with a key that only sees, so you cannot allow it.
					</p>
				{/if}
			</section>
		{:else}
			<Problem text={error} />
		{/if}
	</div>
</Page>
