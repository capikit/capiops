<script lang="ts">
	import { get, message } from '#lib/api.js';
	import { fleet } from '#lib/fleet.svelte.js';
	import { here, link } from '#lib/here.js';
	import { isAdmin } from '#lib/session.svelte.js';
	import type { Approval } from '#lib/types.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import ApprovalList from '#lib/components/ApprovalList.svelte';
	import Page from '#lib/components/Page.svelte';
	import Problem from '#lib/components/Problem.svelte';

	let all = $state<Approval[]>();
	let error = $state('');

	$effect(() => {
		void fleet.waiting; // one more, or one that has its answer
		get<Approval[]>(here('/approvals?limit=200')).then(
			(a) => ((all = a), (error = '')),
			(e) => (error = message(e))
		);
	});
	const waiting = $derived((all ?? []).filter((a) => a.state === 'waiting'));
	const rest = $derived((all ?? []).filter((a) => a.state !== 'waiting'));
</script>

<Page
	title="Approvals"
	about="What waits for another person before it runs on the protected hosts."
>
	<Problem text={error} />
	{#if all?.length === 0}
		<div class="mx-auto max-w-md space-y-4 py-10 text-center text-muted-foreground">
			<p>
				Nothing was asked yet. What runs on the hosts of the setting <code>approval</code> comes here
				first, and an admin who did not ask for it says yes or no.
			</p>
			{#if isAdmin()}<Button variant="outline" href={link('/settings')}>
					Choose the hosts
				</Button>{/if}
		</div>
	{:else if all}
		<div class="space-y-6">
			<section>
				<h2 class="mb-2 text-sm font-medium text-muted-foreground">Waiting</h2>
				{#if waiting.length}
					<ApprovalList all={waiting} />
				{:else}
					<p>Nothing waits now.</p>
				{/if}
			</section>
			{#if rest.length}
				<section>
					<h2 class="mb-2 text-sm font-medium text-muted-foreground">Answered</h2>
					<ApprovalList all={rest} />
				</section>
			{/if}
		</div>
	{/if}
</Page>
