<script lang="ts">
	import { get, message } from '#lib/api.js';
	import { fleet } from '#lib/fleet.svelte.js';
	import { here, link } from '#lib/here.js';
	import { isAdmin } from '#lib/session.svelte.js';
	import type { Approval } from '#lib/types.js';
	import { t } from '#lib/i18n/text.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import ApprovalList from '#lib/components/ApprovalList.svelte';
	import Nothing from '#lib/components/Nothing.svelte';
	import ListWaiting from '#lib/components/ListWaiting.svelte';
	import LoadFailed from '#lib/components/LoadFailed.svelte';
	import ListPage from '#lib/components/ListPage.svelte';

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

<ListPage title={t('Approvals')} count={waiting.length}>
	<LoadFailed text={error} retry={load} class="mb-6" />
	{#if all?.length === 0}
		<Nothing
			title={t('Nothing was asked yet')}
			text={t(
				'Say which hosts are important, like the ones of production. What runs on them waits here until an admin who did not ask for it says yes.'
			)}
		>
			{#if isAdmin()}
				<Button variant="outline" href={link('/settings?part=protection')}>
					{t('Choose the protected hosts')}
				</Button>
			{/if}
		</Nothing>
	{:else if all}
		{#if !waiting.length}
			<p class="mb-5 text-[14.5px] text-muted-foreground">{t('Nothing waits now.')}</p>
		{/if}
		<ApprovalList
			parts={[
				{ title: t('Waiting'), all: waiting },
				{ title: t('Answered'), all: every ? rest : rest.slice(0, FEW) }
			].filter((x) => x.all.length)}
		/>
		{#if rest.length > FEW}
			<Button variant="ghost" class="mt-2" onclick={() => (every = !every)}>
				{every ? t('Show fewer') : t('Show {n} more', { n: rest.length - FEW })}
			</Button>
		{/if}
	{:else if !error}
		<ListWaiting />
	{/if}
</ListPage>
