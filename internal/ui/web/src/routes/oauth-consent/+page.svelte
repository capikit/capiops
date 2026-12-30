<script lang="ts">
	import Bot from '@lucide/svelte/icons/bot';
	import CircleCheck from '@lucide/svelte/icons/circle-check';
	import CircleX from '@lucide/svelte/icons/circle-x';
	import { page } from '$app/state';
	import { api, get, message } from '#lib/api.js';
	import { session } from '#lib/session.svelte.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Checkbox } from '#lib/components/ui/checkbox/index.js';
	import { Label } from '#lib/components/ui/label/index.js';
	import Page from '#lib/components/Page.svelte';
	import Problem from '#lib/components/Problem.svelte';

	// An AI agent opened this page. It gets a key of its own, that this page
	// never sees.
	type Asking = {
		name: string;
		address: string;
		here: boolean;
		most: 'admin' | 'operator' | 'viewer' | '';
		expires: string;
	};

	const wrong: Record<string, string> = {
		agent:
			'This server does not know the agent. Take its login away in the agent, and connect again.',
		address:
			'The agent asked for the answer in an address that it did not say before, so it was refused.'
	};
	const failed = page.url.searchParams.get('error');
	const at = `/oauth/requests/${encodeURIComponent(page.url.searchParams.get('request') ?? '')}`;
	let asking = $state<Asking>();
	let error = $state(failed ? (wrong[failed] ?? 'The agent could not come in.') : '');
	let readOnly = $state(false);
	let busy = $state(false);
	let done = $state<'approved' | 'denied'>();

	const who = $derived(session.me?.owner ? 'the owner' : session.me?.name);
	const looks = $derived(readOnly || asking?.most === 'viewer');

	if (!failed)
		get<Asking>(at).then(
			(a) => (asking = a),
			() => (error = 'No agent waits here. It lasts 10 minutes: connect again in the agent.')
		);

	async function answer(approve: boolean) {
		busy = true;
		error = '';
		try {
			const { redirect } = await api<{ redirect: string }>('POST', at, {
				approve,
				read_only: readOnly
			});
			done = approve ? 'approved' : 'denied';
			location.assign(redirect);
		} catch (e) {
			error = message(e);
		} finally {
			busy = false;
		}
	}
</script>

<Page title="Allow an AI agent">
	<div class="max-w-lg">
		{#if done}
			<div class="flex items-start gap-3" role="status">
				{#if done === 'approved'}
					<CircleCheck class="mt-0.5 size-5 shrink-0 text-success" />
					<div>
						<p class="font-medium">Allowed. You can go back to the agent.</p>
						<p class="mt-1 text-sm text-muted-foreground">
							To take it back one day, delete its key in <a href="/settings" class="underline">
								Settings
							</a>.
						</p>
					</div>
				{:else}
					<CircleX class="mt-0.5 size-5 shrink-0 text-muted-foreground" />
					<p class="font-medium">Refused. The agent got nothing.</p>
				{/if}
			</div>
		{:else if asking}
			<section class="rounded-lg border bg-card p-5">
				<h2 class="flex items-start gap-2 text-lg font-medium wrap-anywhere">
					<Bot class="mt-1 size-5 shrink-0" aria-hidden="true" />
					{asking.name}
				</h2>
				<p class="mt-1 text-sm text-muted-foreground">
					This is the name that it says. Nobody checked it.
				</p>
				<p class="mt-4 text-sm">
					The answer goes to
					<code class="wrap-anywhere">{asking.address}</code>{asking.here
						? ', a program in this computer.'
						: ', a site on the internet. Allow it only if you know this site.'}
				</p>
				<p class="mt-4 text-sm">
					{#if looks}
						It will see everything that {who} can see here, and change nothing.
					{:else if asking.most === 'operator'}
						It will do what {who} can do here, up to running the tasks that exist. The admin of this server
						does not let agents do more.
					{:else}
						It will do everything that {who} can do here, also run commands on the hosts.
					{/if}
					If you did not connect an agent now, refuse it.
				</p>
				{#if asking.most !== 'viewer'}
					<Label class="mt-4 min-h-11 font-normal md:min-h-0">
						<Checkbox bind:checked={readOnly} /> Read-only
					</Label>
				{/if}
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
