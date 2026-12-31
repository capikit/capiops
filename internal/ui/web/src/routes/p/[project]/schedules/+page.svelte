<script lang="ts">
	import Pause from '@lucide/svelte/icons/pause';
	import Pencil from '@lucide/svelte/icons/pencil';
	import Play from '@lucide/svelte/icons/play';
	import Plus from '@lucide/svelte/icons/plus';
	import Trash2 from '@lucide/svelte/icons/trash-2';
	import { api, get, message } from '#lib/api.js';
	import { fleet } from '#lib/fleet.svelte.js';
	import { stateOf } from '#lib/approval.js';
	import { ago, outcome, when } from '#lib/format.js';
	import { here, link } from '#lib/here.js';
	import { isAdmin } from '#lib/session.svelte.js';
	import type { Schedule } from '#lib/types.js';
	import * as AlertDialog from '#lib/components/ui/alert-dialog/index.js';
	import { Badge } from '#lib/components/ui/badge/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import Page from '#lib/components/Page.svelte';
	import Problem from '#lib/components/Problem.svelte';
	import ScheduleDialog from '#lib/components/ScheduleDialog.svelte';

	let schedules = $state<Schedule[]>();
	let error = $state('');
	let editing = $state(false);
	let old = $state<Schedule>();
	let sure = $state('');

	async function load() {
		try {
			schedules = await get<Schedule[]>(here('/schedules'));
		} catch (e) {
			error = message(e);
		}
	}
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

	async function change(does: () => Promise<unknown>) {
		error = '';
		try {
			await does();
			await load();
		} catch (e) {
			error = message(e);
		}
	}
	// Saved as it is, one that was not approved is asked again.
	const save = (s: Schedule, paused: boolean) =>
		change(() =>
			api('PUT', at(s.name), {
				task: s.task,
				hosts: s.hosts,
				vars: s.vars,
				when: s.when,
				paused
			})
		);
	function remove() {
		const name = sure;
		sure = ''; // the window does not close by itself
		change(() => api('DELETE', at(name)));
	}
</script>

<Page
	title="Schedules"
	about="Tasks that the server runs by itself, at the time that you say."
	bar={isAdmin() ? bar : undefined}
>
	<Problem text={error} />
	{#if schedules?.length === 0}
		<p class="mx-auto max-w-md py-10 text-center text-muted-foreground">
			Nothing runs by itself yet. A schedule is good for a backup every night, for example.
		</p>
	{:else if schedules}
		<ul class="divide-y rounded-lg border bg-card {error ? 'mt-3' : ''}">
			{#each schedules as s (s.name)}
				<li
					class="grid items-center gap-x-6 gap-y-2 px-3 py-3 md:grid-cols-[minmax(0,1fr)_9rem_10rem_auto] md:px-4"
				>
					<div class="min-w-0">
						<p class="flex flex-wrap items-center gap-2">
							<span class="font-medium wrap-anywhere">{s.name}</span>
							{#if s.paused}<Badge variant="secondary">paused</Badge>{/if}
							{#if s.approval && s.approval.state !== 'approved'}
								<Badge
									variant="outline"
									href={link(`/approvals/${s.approval.id}`)}
									class="underline underline-offset-4"
								>
									{s.approval.state === 'waiting'
										? 'waits for approval'
										: `approval ${stateOf(s.approval)}`}
								</Badge>
								{#if s.approval.state !== 'waiting' && !s.paused && isAdmin()}
									<Button variant="outline" size="sm" onclick={() => save(s, false)}>
										Ask again
									</Button>
								{/if}
							{/if}
						</p>
						<p class="text-sm wrap-anywhere text-muted-foreground">
							<a
								href={link(`/tasks/${encodeURIComponent(s.task)}`)}
								class="underline underline-offset-4 hover:text-foreground"
							>
								{s.task}
							</a>{s.hosts?.length ? ` on ${s.hosts.join(', ')}` : ''}, {s.when}
						</p>
					</div>
					<p class="text-sm max-md:flex max-md:gap-2">
						<span class="block text-muted-foreground max-md:w-10">Next</span>
						{s.next ? when(s.next) : 'Not while paused'}
					</p>
					<p class="text-sm max-md:flex max-md:gap-2">
						<span class="block text-muted-foreground max-md:w-10">Last</span>
						{#if s.last}
							<a
								href={link(`/executions/${s.last.id}`)}
								class="underline underline-offset-4 hover:text-muted-foreground"
							>
								{outcome(s.last).text}, {ago(s.last.started)}
							</a>
						{:else}
							Never
						{/if}
					</p>
					{#if isAdmin()}
						<div class="flex max-md:-ml-2.5">
							<Button
								variant="ghost"
								size="icon"
								aria-label="Edit {s.name}"
								onclick={() => edit(s)}
							>
								<Pencil />
							</Button>
							<Button
								variant="ghost"
								size="icon"
								aria-label="{s.paused ? 'Resume' : 'Pause'} {s.name}"
								title={s.paused ? 'Resume' : 'Pause'}
								onclick={() => save(s, !s.paused)}
							>
								{#if s.paused}<Play />{:else}<Pause />{/if}
							</Button>
							<Button
								variant="ghost"
								size="icon"
								aria-label="Delete {s.name}"
								onclick={() => (sure = s.name)}
							>
								<Trash2 />
							</Button>
						</div>
					{/if}
				</li>
			{/each}
		</ul>
	{/if}
</Page>

{#snippet bar()}
	<Button onclick={() => edit()}><Plus /> New schedule</Button>
{/snippet}

<ScheduleDialog bind:open={editing} {old} onsaved={load} />

<AlertDialog.Root bind:open={() => !!sure, (o) => !o && (sure = '')}>
	<AlertDialog.Content>
		<AlertDialog.Header>
			<AlertDialog.Title>Delete {sure}?</AlertDialog.Title>
			<AlertDialog.Description>
				The task does not run at this time anymore. What it ran stays in the history.
			</AlertDialog.Description>
		</AlertDialog.Header>
		<AlertDialog.Footer>
			<AlertDialog.Cancel>Cancel</AlertDialog.Cancel>
			<AlertDialog.Action variant="destructive" onclick={remove}>Delete</AlertDialog.Action>
		</AlertDialog.Footer>
	</AlertDialog.Content>
</AlertDialog.Root>
