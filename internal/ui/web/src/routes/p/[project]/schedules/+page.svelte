<script lang="ts">
	import Pause from '@lucide/svelte/icons/pause';
	import Pencil from '@lucide/svelte/icons/pencil';
	import Play from '@lucide/svelte/icons/play';
	import Trash2 from '@lucide/svelte/icons/trash-2';
	import { toast } from 'svelte-sonner';
	import { api, get, message } from '#lib/api.js';
	import { stateOf } from '#lib/approval.js';
	import { fleet, light, tint } from '#lib/fleet.svelte.js';
	import { ago, outcome, when } from '#lib/format.js';
	import { here, link } from '#lib/here.js';
	import { names, until } from '#lib/overview.js';
	import { isAdmin } from '#lib/session.svelte.js';
	import { timesText } from '#lib/times.js';
	import type { Schedule } from '#lib/types.js';
	import Rich from '#lib/i18n/Rich.svelte';
	import { t } from '#lib/i18n/text.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import * as Table from '#lib/components/ui/table/index.js';
	import Nothing from '#lib/components/Nothing.svelte';
	import Confirm from '#lib/components/Confirm.svelte';
	import ListBox, { cell, first, last, row, small, title } from '#lib/components/ListBox.svelte';
	import ListWaiting from '#lib/components/ListWaiting.svelte';
	import LoadFailed from '#lib/components/LoadFailed.svelte';
	import ListPage from '#lib/components/ListPage.svelte';
	import Problem from '#lib/components/Problem.svelte';
	import RowActions from '#lib/components/RowActions.svelte';
	import ScheduleDialog from '#lib/components/ScheduleDialog.svelte';
	import SearchBox from '#lib/components/SearchBox.svelte';

	let schedules = $state<Schedule[]>();
	let search = $state('');
	const shown = $derived(
		(schedules ?? []).filter((s) =>
			`${s.name} ${s.task} ${(s.hosts ?? []).join(' ')}`
				.toLowerCase()
				.includes(search.trim().toLowerCase())
		)
	);
	let failed = $state(''); // to load
	let error = $state(''); // of a button
	let busy = $state(false);
	let editing = $state(false);
	let old = $state<Schedule>();
	let deleting = $state(false);
	let gone = $state('');

	const load = () =>
		get<Schedule[]>(here('/schedules')).then(
			(s) => ((schedules = s), (failed = '')),
			(e) => (failed = message(e))
		);
	// What runs, or is missed, also changes the next time.
	$effect(() => {
		void fleet.runs;
		void fleet.waiting;
		load();
	});

	function edit(s?: Schedule) {
		old = s;
		error = '';
		editing = true;
	}

	const at = (name: string) => here('/schedules/' + encodeURIComponent(name));
	// Saved as it is, one that was not approved is asked again.
	async function save(s: Schedule, paused: boolean, said: string) {
		error = '';
		busy = true;
		try {
			const { task, hosts, vars, when } = s;
			await api('PUT', at(s.name), { task, hosts, vars, when, paused });
			toast.success(said);
			await load();
		} catch (e) {
			error = message(e);
		} finally {
			busy = false;
		}
	}
	async function remove() {
		await api('DELETE', at(gone));
		toast.success(t('Deleted {name}', { name: gone }));
		load();
	}

	const actions = (s: Schedule) => [
		{ label: t('Edit'), icon: Pencil, run: () => edit(s) },
		s.paused
			? {
					label: t('Resume'),
					icon: Play,
					tip: t('Resume: it runs again at its times'),
					run: () => save(s, false, t('{name} runs again at its times', { name: s.name }))
				}
			: {
					label: t('Pause'),
					icon: Pause,
					tip: t('Pause: it does not run until you resume it'),
					run: () => save(s, true, t('{name} is paused', { name: s.name }))
				},
		{
			label: t('Delete'),
			icon: Trash2,
			danger: true,
			run: () => ((gone = s.name), (deleting = true))
		}
	];
	const capital = (x: string) => x[0].toUpperCase() + x.slice(1);
	const under = 'touch-area relative hover:underline';
</script>

{#snippet create()}
	<Button onclick={() => edit()}>{t('New schedule')}</Button>
{/snippet}

{#snippet tools()}
	<SearchBox
		bind:value={search}
		placeholder={t('Name, task or host')}
		label={t('Search schedules')}
	/>
	{#if isAdmin()}{@render create()}{/if}
{/snippet}

<ListPage
	title={t('Schedules')}
	count={schedules?.length}
	tools={schedules?.length ? tools : undefined}
>
	<LoadFailed text={failed} retry={load} class="mb-6" />
	{#if error}<div class="mb-4"><Problem text={error} /></div>{/if}
	{#if schedules?.length === 0}
		<Nothing
			title={t('Nothing runs by itself yet')}
			text={t(
				'Choose a task and a time, like a backup every night at 03:00. The server runs it, and how it went stays in the executions.'
			)}
		>
			{#if isAdmin()}{@render create()}{/if}
		</Nothing>
	{:else if schedules}
		{#if shown.length}
			<ListBox
				label={t('Schedules')}
				heads={[
					t('Schedule'),
					t('Task'),
					t('When'),
					t('Next time'),
					t('Last time'),
					...(isAdmin() ? ['.' + t('Actions')] : [])
				]}
			>
				{#each shown as s (s.name)}
					{const blocked = $derived(s.approval && s.approval.state !== 'approved')}
					{#snippet task()}
						<a href={link(`/tasks/${encodeURIComponent(s.task)}`)} class={under}>{s.task}</a>
					{/snippet}
					<Table.Row class={row}>
						<Table.Cell class={[isAdmin() ? first : cell, title]}>{s.name}</Table.Cell>
						<Table.Cell class={[small, 'wrap-anywhere']}>
							{#if s.hosts?.length}
								<Rich text={'{task} on {hosts}'} vars={{ hosts: names(s.hosts) }} {task} />
							{:else}{@render task()}{/if}
						</Table.Cell>
						<Table.Cell class={small}>
							<span class="block first-letter:uppercase">{timesText(s.when)}</span>
						</Table.Cell>
						<Table.Cell class={cell}>
							<span class="text-muted-foreground md:hidden">{t('Next:')} </span>
							{#if s.paused}
								<span class={['text-muted-foreground', blocked && 'mr-3']}>{t('Paused')}</span>
							{:else if s.next && !blocked}
								<span class="whitespace-nowrap" title={when(s.next)}>{until(s.next)}</span>
							{/if}
							{#if blocked}
								<span class="inline-flex flex-wrap items-center gap-x-3 gap-y-1 align-middle">
									<a href={link(`/approvals/${s.approval!.id}`)} class={[under, tint.running]}>
										{s.approval!.state === 'waiting'
											? t('Waits for approval')
											: t('Approval {state}', { state: stateOf(s.approval!) })}
									</a>
									{#if s.approval!.state !== 'waiting' && !s.paused && isAdmin()}
										<Button
											variant="outline"
											size="sm"
											disabled={busy}
											aria-label={t('Ask again to approve {name}', { name: s.name })}
											onclick={() => save(s, false, t('Asked again'))}
										>
											{t('Ask again')}
										</Button>
									{/if}
								</span>
							{/if}
						</Table.Cell>
						<Table.Cell class={[cell, !s.last && 'max-md:hidden']}>
							<span class="text-muted-foreground md:hidden">{t('Last:')} </span>
							{#if s.last}
								<a href={link(`/executions/${s.last.id}`)} class={[under, tint[light(s.last)]]}>
									{light(s.last) === 'ok' ? t('Worked') : capital(outcome(s.last).text)}
								</a>
								<span class="whitespace-nowrap text-muted-foreground">{ago(s.last.started)}</span>
							{:else}
								<span class="text-muted-foreground">{t('Never')}</span>
							{/if}
						</Table.Cell>
						{#if isAdmin()}
							<Table.Cell class={last}>
								<RowActions of={s.name} actions={actions(s)} disabled={busy} />
							</Table.Cell>
						{/if}
					</Table.Row>
				{/each}
			</ListBox>
		{:else}
			<Nothing title={t('No schedule like this')}>
				<Button variant="outline" onclick={() => (search = '')}>{t('Take the filters out')}</Button>
			</Nothing>
		{/if}
	{:else if !failed}
		<ListWaiting />
	{/if}
</ListPage>

<ScheduleDialog bind:open={editing} {old} onsaved={load} />

<Confirm
	bind:open={deleting}
	title={t('Delete {name}?', { name: gone })}
	action={t('Delete')}
	danger
	run={remove}
>
	{t('The task does not run at this time anymore. What it ran stays in the executions.')}
</Confirm>
