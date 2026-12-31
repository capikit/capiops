<script lang="ts">
	import CircleCheck from '@lucide/svelte/icons/circle-check';
	import CircleX from '@lucide/svelte/icons/circle-x';
	import { page } from '$app/state';
	import { api, get, message } from '#lib/api.js';
	import { session } from '#lib/session.svelte.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Skeleton } from '#lib/components/ui/skeleton/index.js';
	import { Spinner } from '#lib/components/ui/spinner/index.js';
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
	<div class="max-w-xl">
		{#if done}
			<div class="flex items-start gap-3 rounded-xl border bg-card p-5" role="status">
				{#if done === 'approved'}
					<CircleCheck class="mt-0.5 size-5 shrink-0 text-success" aria-hidden="true" />
					<div>
						<p class="font-medium">Allowed. You can go back to the terminal.</p>
						<p class="mt-1 text-sm text-muted-foreground">
							To take it back one day, delete its key in <a
								href="/settings"
								class="underline underline-offset-4"
							>
								Settings
							</a>.
						</p>
					</div>
				{:else}
					<CircleX class="mt-0.5 size-5 shrink-0 text-muted-foreground" aria-hidden="true" />
					<p class="font-medium">Refused. That terminal got nothing.</p>
				{/if}
			</div>
		{:else if asking}
			<section class="overflow-hidden rounded-xl border bg-card" aria-labelledby="asks">
				<div class="p-5">
					<h2 id="asks" class="text-[15px] font-semibold">Is this the code in your terminal?</h2>
					<p class="mt-3 font-mono text-3xl font-semibold tracking-widest">{asking.code}</p>
				</div>
				<dl
					class="flex flex-wrap gap-x-8 gap-y-3 border-t px-5 py-4 text-sm [&_dd]:wrap-anywhere [&_dt]:text-xs [&_dt]:text-muted-foreground"
				>
					<div>
						<dt>Computer</dt>
						<dd>{asking.name}</dd>
					</div>
					<div>
						<dt>Address</dt>
						<dd>{asking.address}</dd>
					</div>
				</dl>
				<div class="flex flex-col gap-4 border-t p-5 text-sm">
					<p>
						It will do everything that {session.me?.owner ? 'the owner' : session.me?.name} can do here.
						If you did not run <code>cops login</code> now, refuse it.
					</p>
					<Problem text={error} />
					{#if session.me?.read_only}
						<p class="text-muted-foreground">
							You came in with a key that only sees, so you cannot allow it.
						</p>
					{/if}
					<div class="flex justify-end gap-2.5 max-sm:*:flex-1">
						<Button variant="outline" disabled={busy} onclick={() => answer(false)}>Refuse</Button>
						<Button disabled={busy || session.me?.read_only} onclick={() => answer(true)}>
							{#if busy}<Spinner data-icon="inline-start" />{/if} Allow
						</Button>
					</div>
				</div>
			</section>
		{:else if error}
			<Problem text={error} />
		{:else}
			<Skeleton class="h-72 rounded-xl" />
			<p class="sr-only" role="status">Loading</p>
		{/if}
	</div>
</Page>
