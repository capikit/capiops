<script lang="ts">
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import CalendarClock from '@lucide/svelte/icons/calendar-clock';
	import Play from '@lucide/svelte/icons/play';
	import Plus from '@lucide/svelte/icons/plus';
	import { untrack } from 'svelte';
	import { get, message } from '#lib/api.js';
	import { here, link } from '#lib/here.js';
	import { canRun, condition, fleet, runsOfTask, type Condition } from '#lib/fleet.svelte.js';
	import { reach, reachesHere } from '#lib/format.js';
	import { ask, isAdmin, session } from '#lib/session.svelte.js';
	import { addStep } from '#lib/writing.js';
	import type { File, Task } from '#lib/types.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import FileEditor from '#lib/components/FileEditor.svelte';
	import AddStep from '#lib/components/AddStep.svelte';
	import LoadFailed from '#lib/components/LoadFailed.svelte';
	import Nothing from '#lib/components/Nothing.svelte';
	import Page from '#lib/components/Page.svelte';
	import RunList from '#lib/components/RunList.svelte';
	import ScheduleDialog from '#lib/components/ScheduleDialog.svelte';
	import Section from '#lib/components/Section.svelte';
	import StateDot, { type Tone } from '#lib/components/StateDot.svelte';
	import Steps from '#lib/components/Steps.svelte';
	import { Skeleton } from '#lib/components/ui/skeleton/index.js';
	import * as Tabs from '#lib/components/ui/tabs/index.js';

	const name = $derived(page.params.name!);
	let task = $state<Task>();
	let file = $state('');
	let template = $state('');
	const line = Number(page.url.searchParams.get('line')) || 0;
	// A problem and a new task are for the text.
	let view = $state(line ? 'yaml' : 'steps');
	let adding = $state(false);
	let scheduling = $state(false);
	let editor = $state<FileEditor>();

	function show(line: number) {
		view = 'yaml';
		editor?.goTo(line);
	}

	let error = $state('');
	/** There is no task with this name, and nobody asked for a new one. */
	let missing = $state(false);
	/** The tasks of this file, to see when this one gets another name. */
	let before: string[] = [];

	async function load() {
		let all: Task[];
		error = '';
		try {
			all = await get<Task[]>(here('/tasks'));
		} catch (e) {
			error = message(e);
			return;
		}
		const there = all.find((t) => (t.name || t.file) === name);
		const from = page.url.searchParams.get('from');
		if (!there && file) {
			const news = all.filter((t) => t.file === file && t.name && !before.includes(t.name));
			if (before.length && news.length === 1)
				return goto(link(`/tasks/${encodeURIComponent(news[0].name)}`), { replace: true });
		}
		task = there?.error ? undefined : there;
		if (!task) view = 'yaml';
		if (!there && !file) {
			if (!from || !isAdmin()) return (missing = true);
			template = await get<File>(
				here(`/templates/${encodeURIComponent(from)}?as=${encodeURIComponent(name)}`)
			).then(
				(f) => f.text,
				() => `- name: ${name}\n  steps:\n    - name: how long it is on\n      run: uptime\n`
			);
		}
		file ||= there?.file ?? `tasks/${name.replaceAll(' ', '-')}.yaml`;
		before = all.filter((t) => t.file === file).map((t) => t.name);
	}
	$effect(() => {
		void name;
		file = '';
		missing = false;
		untrack(load);
	});

	const FEW = 8;
	let every = $state(false);
	const hosts = $derived(task?.hosts?.length ? reach(fleet.hosts ?? [], task.hosts) : []);
	const tones: Record<Condition['light'], Tone> = {
		ok: 'off',
		unknown: 'off',
		failed: 'bad',
		running: 'busy'
	};
	const vars = $derived(Object.entries(task?.vars ?? {}));
</script>

{#if file}
	{#key file}
		<FileEditor
			bind:this={editor}
			name={file}
			title={name}
			about={task?.description}
			back={link('/tasks')}
			{template}
			{line}
			onsaved={load}
			tabs={task ? tabs : undefined}
			instead={task && view !== 'yaml' ? (view === 'steps' ? steps : history) : undefined}
		>
			{#snippet extra(dirty)}
				{#if task && canRun(task)}
					<Button
						variant={dirty ? 'outline' : 'default'}
						disabled={dirty}
						onclick={() => ask({ task })}
					>
						<Play data-icon="inline-start" />
						{dirty ? 'Save to run' : 'Run'}
					</Button>
				{/if}
			{/snippet}
		</FileEditor>
	{/key}
{:else}
	<Page title={name} back={link('/tasks')}>
		{#if missing}
			<Nothing
				pose="oops"
				title="There is no task called {name}"
				text="It can have another name now, or its file was deleted."
			>
				<Button variant="outline" href={link('/tasks')}>See all tasks</Button>
			</Nothing>
		{:else if error}
			<LoadFailed text={error} retry={load} />
		{:else}
			<Skeleton class="h-80 rounded-xl" aria-hidden="true" />
			<p class="sr-only" role="status">Loading</p>
		{/if}
	</Page>
{/if}

{#snippet tabs()}
	<Tabs.Root bind:value={view} class="mb-5">
		<Tabs.List variant="line" class="w-full justify-start border-b *:flex-none *:px-3">
			<Tabs.Trigger value="steps">Steps</Tabs.Trigger>
			<Tabs.Trigger value="yaml">YAML</Tabs.Trigger>
			<Tabs.Trigger value="history">History</Tabs.Trigger>
		</Tabs.List>
	</Tabs.Root>
{/snippet}

{#snippet steps()}
	<div class="grid gap-x-8 gap-y-7 lg:grid-cols-[minmax(0,1fr)_18rem]">
		<div class="min-w-0">
			<Steps steps={task?.steps ?? []} onpick={(s) => show(s.line)} />
			<div class="mt-3 flex flex-wrap items-center justify-between gap-3">
				{#if isAdmin()}
					<Button variant="outline" onclick={() => (adding = true)}>
						<Plus data-icon="inline-start" /> Add a step
					</Button>
				{/if}
				<p class="text-xs wrap-anywhere text-muted-foreground">Written in {file}</p>
			</div>
		</div>
		<aside class="flex min-w-0 flex-col gap-7">
			<Section title="Where it runs">
				{#if hosts.length}
					<ul class="divide-y overflow-hidden rounded-xl border bg-card">
						{#each hosts.slice(0, every ? undefined : FEW) as h (h.name)}
							{const now = $derived(condition(h.name))}
							<li>
								<a
									href={link(`/hosts/${encodeURIComponent(h.name)}`)}
									class="flex min-h-11 items-center gap-3 px-4 py-2 text-sm hover:bg-muted/60 md:min-h-10"
								>
									<StateDot tone={tones[now.light]} />
									<span class="min-w-0 flex-1 truncate font-medium">{h.name}</span>
									{#if now.light === 'failed' || now.light === 'running'}
										<span class="text-xs text-muted-foreground">
											{now.light === 'failed' ? 'Failed last time' : 'Running'}
										</span>
									{/if}
								</a>
							</li>
						{/each}
					</ul>
					{#if hosts.length > FEW}
						<Button variant="ghost" size="sm" class="mt-2" onclick={() => (every = !every)}>
							{every ? 'Show fewer' : `Show ${hosts.length - FEW} more`}
						</Button>
					{/if}
				{:else}
					<p class="text-sm text-pretty text-muted-foreground">
						{reachesHere(fleet.hosts ?? [], task?.hosts ?? [])
							? `On ${session.me?.central ? 'the server of capiops' : 'this computer'}, without SSH.`
							: task?.hosts?.length
								? `No host is in ${task.hosts.join(', ')} now.`
								: 'It does not say. Other tasks use it, or you choose the hosts when it runs.'}
					</p>
				{/if}
				{#if task?.sudo}
					<p class="mt-2 text-xs text-muted-foreground">As root, with sudo.</p>
				{/if}
				{#if task?.name && isAdmin() && session.me?.central}
					<Button variant="outline" class="mt-3" onclick={() => (scheduling = true)}>
						<CalendarClock data-icon="inline-start" /> Schedule
					</Button>
				{/if}
			</Section>
			{#if vars.length}
				<Section title="Variables">
					<dl class="divide-y overflow-hidden rounded-xl border bg-card text-sm">
						{#each vars as [k, v] (k)}
							<div class="flex justify-between gap-4 px-4 py-2.5">
								<dt class="font-mono text-[13px] wrap-anywhere">{k}</dt>
								<dd class="min-w-0 text-right wrap-anywhere text-muted-foreground">
									{task?.needs?.includes(k) ? 'asked for each time' : v}
								</dd>
							</div>
						{/each}
					</dl>
				</Section>
			{/if}
		</aside>
	</div>
{/snippet}

{#snippet history()}
	{const runs = $derived(runsOfTask(name))}
	{#if runs.length}
		<RunList runs={runs.slice(0, 30)} />
		<Button
			variant="ghost"
			size="sm"
			class="mt-2"
			href={link(`/executions?task=${encodeURIComponent(name)}`)}
		>
			See them in Executions
		</Button>
	{:else}
		<Nothing
			title="This task has not run yet"
			text={task && canRun(task) ? 'Press Run, and see first what would change.' : undefined}
		/>
	{/if}
{/snippet}

<ScheduleDialog bind:open={scheduling} task={task?.name} onsaved={() => goto(link('/schedules'))} />

<AddStep
	bind:open={adding}
	onadd={(step) => {
		view = 'yaml';
		editor?.change((text) => addStep(text, name, step));
	}}
/>
