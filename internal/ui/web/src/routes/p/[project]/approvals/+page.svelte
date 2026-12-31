<script lang="ts">
	import ShieldCheck from '@lucide/svelte/icons/shield-check';
	import { get, message } from '#lib/api.js';
	import { fleet } from '#lib/fleet.svelte.js';
	import { here, link } from '#lib/here.js';
	import { isAdmin } from '#lib/session.svelte.js';
	import type { Approval } from '#lib/types.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import ApprovalList from '#lib/components/ApprovalList.svelte';
	import Blank from '#lib/components/Blank.svelte';
	import ListWaiting from '#lib/components/ListWaiting.svelte';
	import LoadFailed from '#lib/components/LoadFailed.svelte';
	import Page from '#lib/components/Page.svelte';
	import Section from '#lib/components/Section.svelte';

	let all = $state<Approval[]>();
	let error = $state('');

	const load = () =>
		get<Approval[]>(here('/approvals?limit=200')).then(
			(a) => ((all = a), (error = '')),
			(e) => (error = message(e))
		);
	$effect(() => {
		void fleet.waiting; // one more, or one that has its answer
		load();
	});
	const waiting = $derived((all ?? []).filter((a) => a.state === 'waiting'));
	const rest = $derived((all ?? []).filter((a) => a.state !== 'waiting'));
	const FEW = 15;
	let every = $state(false);
</script>

<Page
	title="Approvals"
	count={waiting.length}
	about="What waits for another person before it runs on the protected hosts."
>
	<LoadFailed text={error} retry={load} class="mb-6" />
	{#if all?.length === 0}
		<Blank
			icon={ShieldCheck}
			title="Nothing was asked yet"
			text="Say which hosts are important, like the ones of production. What runs on them waits here until an admin who did not ask for it says yes."
		>
			{#if isAdmin()}
				<Button variant="outline" href={link('/settings')}>Choose the protected hosts</Button>
			{/if}
		</Blank>
	{:else if all}
		<div class="flex flex-col gap-7">
			<Section title="Waiting">
				{#if waiting.length}
					<ApprovalList all={waiting} />
				{:else}
					<p class="rounded-xl border border-dashed px-4 py-4 text-sm text-muted-foreground">
						Nothing waits now.
					</p>
				{/if}
			</Section>
			{#if rest.length}
				<Section title="Answered">
					<ApprovalList all={every ? rest : rest.slice(0, FEW)} />
					{#if rest.length > FEW}
						<Button variant="ghost" size="sm" class="mt-2" onclick={() => (every = !every)}>
							{every ? 'Show fewer' : `Show ${rest.length - FEW} more`}
						</Button>
					{/if}
				</Section>
			{/if}
		</div>
	{:else if !error}
		<ListWaiting head={false} />
	{/if}
</Page>
