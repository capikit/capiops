<script lang="ts">
	import CalendarClock from '@lucide/svelte/icons/calendar-clock';
	import Pause from '@lucide/svelte/icons/pause';
	import Pencil from '@lucide/svelte/icons/pencil';
	import Play from '@lucide/svelte/icons/play';
	import Plus from '@lucide/svelte/icons/plus';
	import ShieldCheck from '@lucide/svelte/icons/shield-check';
	import Trash2 from '@lucide/svelte/icons/trash-2';
	import { toast } from 'svelte-sonner';
	import { api, get, message } from '#lib/api.js';
	import { stateOf } from '#lib/approval.js';
	import { fleet, light } from '#lib/fleet.svelte.js';
	import { ago, outcome, when } from '#lib/format.js';
	import { here, link } from '#lib/here.js';
	import { names, until } from '#lib/overview.js';
	import { isAdmin } from '#lib/session.svelte.js';
	import type { Schedule } from '#lib/types.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import * as Table from '#lib/components/ui/table/index.js';
	import Blank from '#lib/components/Blank.svelte';
	import Confirm from '#lib/components/Confirm.svelte';
	import ListBox, { cell, first, row, small } from '#lib/components/ListBox.svelte';
	import ListWaiting from '#lib/components/ListWaiting.svelte';
	import LoadFailed from '#lib/components/LoadFailed.svelte';
	import Page from '#lib/components/Page.svelte';
	import Problem from '#lib/components/Problem.svelte';
	import RowActions from '#lib/components/RowActions.svelte';
	import ScheduleDialog from '#lib/components/ScheduleDialog.svelte';
	import StateDot from '#lib/components/StateDot.svelte';

	let schedules = $state<Schedule[]>();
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
		toast.success(`Deleted ${gone}`);
		load();
	}

	const actions = (s: Schedule) => [
		{ label: 'Edit', icon: Pencil, run: () => edit(s) },
		s.paused
			? {
					label: 'Resume',
					icon: Play,
					tip: 'Resume: it runs again at its times',
					run: () => save(s, false, `${s.name} runs again at its times`)
				}
			: {
					label: 'Pause',
					icon: Pause,
					tip: 'Pause: it does not run until you resume it',
					run: () => save(s, true, `${s.name} is paused`)
				},
		{
			label: 'Delete',
			icon: Trash2,
			danger: true,
			run: () => ((gone = s.name), (deleting = true))
		}
	];
	const tones = {
		ok: 'off',
		missed: 'off',
		stopped: 'off',
		changed: 'changed',
		failed: 'bad',
		running: 'busy'
	} as const;
	const under = 'touch-area relative hover:underline';
</script>

{#snippet tools()}
	<Button onclick={() => edit()}><Plus data-icon="inline-start" /> New schedule</Button>
{/snippet}

<Page
	title="Schedules"
	count={schedules?.length}
	about="Tasks that the server runs by itself, at the time that you say."
	tools={isAdmin() && schedules?.length ? tools : undefined}
>
	<LoadFailed text={failed} retry={load} class="mb-6" />
	{#if error}<div class="mb-4"><Problem text={error} /></div>{/if}
	{#if schedules?.length === 0}
		<Blank
			icon={CalendarClock}
			title="Nothing runs by itself yet"
			text="Choose a task and a time, like a backup every night at 03:00. The server runs it, and how it went stays in the executions."
		>
			{#if isAdmin()}{@render tools()}{/if}
		</Blank>
	{:else if schedules}
		<ListBox
			label="Schedules"
			heads={['Schedule', 'When', 'Next time', 'Last time', ...(isAdmin() ? ['.Actions'] : [])]}
		>
			{#each schedules as s (s.name)}
				{const blocked = $derived(s.approval && s.approval.state !== 'approved')}
				<Table.Row class={row}>
					<Table.Cell class="{isAdmin() ? first : cell} md:max-w-64">
						<span class="block text-sm font-medium wrap-anywhere">{s.name}</span>
						<span class="text-xs wrap-anywhere text-muted-foreground">
							<a href={link(`/tasks/${encodeURIComponent(s.task)}`)} class={under}>{s.task}</a>{s
								.hosts?.length
								? ` on ${names(s.hosts)}`
								: ''}
						</span>
					</Table.Cell>
					<Table.Cell class={small}>
						<span class="block first-letter:uppercase">{s.when}</span>
					</Table.Cell>
					<Table.Cell class={cell}>
						<span class="text-muted-foreground md:hidden">Next: </span>
						{#if s.paused}
							<span class={['font-medium', blocked && 'mr-3']}>Paused</span>
						{:else if s.next && !blocked}
							<span class="font-medium">{until(s.next)}</span>
							<span class="text-xs text-muted-foreground md:block">{when(s.next)}</span>
						{/if}
						{#if blocked}
							<span class="inline-flex flex-wrap items-center gap-x-3 gap-y-1 align-middle">
								<a
									href={link(`/approvals/${s.approval!.id}`)}
									class="touch-area relative inline-flex items-center gap-1.5 text-xs hover:underline"
								>
									<ShieldCheck class="size-3.5 text-warning" aria-hidden="true" />
									{s.approval!.state === 'waiting'
										? 'Waits for approval'
										: `Approval ${stateOf(s.approval!)}`}
								</a>
								{#if s.approval!.state !== 'waiting' && !s.paused && isAdmin()}
									<Button
										variant="outline"
										size="sm"
										disabled={busy}
										aria-label="Ask again to approve {s.name}"
										onclick={() => save(s, false, 'Asked again')}
									>
										Ask again
									</Button>
								{/if}
							</span>
						{/if}
					</Table.Cell>
					<Table.Cell class="{cell} {s.last ? '' : 'max-md:hidden'}">
						<span class="text-muted-foreground md:hidden">Last: </span>
						{#if s.last}
							<a href={link(`/executions/${s.last.id}`)} class="{under} inline-flex">
								<StateDot tone={tones[light(s.last)]} label={outcome(s.last).text} />
							</a>
							<span class="ml-1 text-xs text-muted-foreground md:ml-0 md:block">
								{ago(s.last.started)}
							</span>
						{:else}
							<span class="text-muted-foreground">Never</span>
						{/if}
					</Table.Cell>
					{#if isAdmin()}
						<Table.Cell class="{first} max-md:-mr-2 md:w-32">
							<RowActions of={s.name} actions={actions(s)} disabled={busy} />
						</Table.Cell>
					{/if}
				</Table.Row>
			{/each}
		</ListBox>
	{:else if !failed}
		<ListWaiting />
	{/if}
</Page>

<ScheduleDialog bind:open={editing} {old} onsaved={load} />

<Confirm bind:open={deleting} title="Delete {gone}?" action="Delete" danger run={remove}>
	The task does not run at this time anymore. What it ran stays in the executions.
</Confirm>
