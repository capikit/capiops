<script lang="ts">
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import CalendarClock from '@lucide/svelte/icons/calendar-clock';
	import Play from '@lucide/svelte/icons/play';
	import Plus from '@lucide/svelte/icons/plus';
	import { get } from '#lib/api.js';
	import { here, link } from '#lib/here.js';
	import { canRun, condition, fleet, runsOfTask } from '#lib/fleet.svelte.js';
	import { reach } from '#lib/format.js';
	import { ask, isAdmin, session } from '#lib/session.svelte.js';
	import { addStep } from '#lib/writing.js';
	import type { File, Task } from '#lib/types.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import FileEditor from '#lib/components/FileEditor.svelte';
	import AddStep from '#lib/components/AddStep.svelte';
	import Lamp from '#lib/components/Lamp.svelte';
	import RunList from '#lib/components/RunList.svelte';
	import ScheduleDialog from '#lib/components/ScheduleDialog.svelte';
	import Steps from '#lib/components/Steps.svelte';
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

	async function load() {
		const all = await get<Task[]>(here('/tasks')).catch(() => []);
		const there = all.find((t) => (t.name || t.file) === name);
		task = there?.error ? undefined : there;
		// Its name can change while it is open.
		if (!there && !file) {
			view = 'yaml';
			const from = page.url.searchParams.get('from') ?? 'empty';
			template = await get<File>(
				here(`/templates/${encodeURIComponent(from)}?as=${encodeURIComponent(name)}`)
			).then(
				(f) => f.text,
				() => `- name: ${name}\n  steps:\n    - name: how long it is on\n      run: uptime\n`
			);
		}
		file ||= there?.file ?? `tasks/${name.replaceAll(' ', '-')}.yaml`;
	}
	$effect(() => {
		void name;
		file = '';
		load();
	});
</script>

{#if file}
	<FileEditor
		bind:this={editor}
		name={file}
		title={name}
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
					<Play />
					{dirty ? 'Save to run' : 'Run'}
				</Button>
			{/if}
		{/snippet}
	</FileEditor>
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
	<div class="grid gap-8 lg:grid-cols-[minmax(0,1fr)_19rem]">
		<div class="min-w-0">
			{#if task?.description}<p class="mb-4 max-w-prose">{task.description}</p>{/if}
			<Steps steps={task?.steps ?? []} onpick={(s) => show(s.line)} />
			{#if isAdmin()}
				<Button variant="outline" class="mt-1" onclick={() => (adding = true)}>
					<Plus /> Add a step
				</Button>
			{/if}
		</div>
		<aside class="min-w-0 space-y-6 text-sm">
			<section>
				<h2 class="mb-2 text-base font-medium">Where it runs</h2>
				{#if task?.hosts?.length}
					<ul class="flex flex-wrap gap-2">
						{#each reach(fleet.hosts ?? [], task.hosts) as h (h.name)}
							<li>
								<Button
									variant="outline"
									size="sm"
									href={link(`/hosts/${encodeURIComponent(h.name)}`)}
								>
									<Lamp light={condition(h.name).light} />{h.name}
								</Button>
							</li>
						{/each}
					</ul>
				{:else}
					<p class="text-muted-foreground">
						It does not say. Other tasks use it, or you choose the hosts when it runs.
					</p>
				{/if}
				{#if task?.sudo}<p class="mt-2 text-muted-foreground">As root, with sudo.</p>{/if}
				{#if task?.name && isAdmin() && session.me?.central}
					<Button variant="outline" class="mt-3" onclick={() => (scheduling = true)}>
						<CalendarClock /> Schedule
					</Button>
				{/if}
			</section>
			{#if Object.keys(task?.vars ?? {}).length}
				<section>
					<h2 class="mb-2 text-base font-medium">Variables</h2>
					<dl class="divide-y rounded-lg border bg-card px-3">
						{#each Object.entries(task?.vars ?? {}) as [k, v] (k)}
							<div class="flex justify-between gap-4 py-2">
								<dt class="font-mono">{k}</dt>
								<dd class="min-w-0 text-right wrap-anywhere text-muted-foreground">
									{task?.needs?.includes(k) ? 'asked for each time' : v}
								</dd>
							</div>
						{/each}
					</dl>
				</section>
			{/if}
		</aside>
	</div>
{/snippet}

{#snippet history()}
	{const runs = $derived(runsOfTask(name))}
	{#if runs.length}
		<RunList {runs} />
	{:else}
		<p class="py-10 text-center text-muted-foreground">This task has not run yet.</p>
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
