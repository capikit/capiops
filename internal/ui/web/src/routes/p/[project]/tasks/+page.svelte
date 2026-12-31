<script lang="ts">
	import { goto } from '$app/navigation';
	import Blocks from '@lucide/svelte/icons/blocks';
	import CalendarClock from '@lucide/svelte/icons/calendar-clock';
	import Play from '@lucide/svelte/icons/play';
	import Plus from '@lucide/svelte/icons/plus';
	import { get, message } from '#lib/api.js';
	import { here, link } from '#lib/here.js';
	import { ago, many, outcome } from '#lib/format.js';
	import { canRun, fleet, light, readProject, readRuns, runsOfTask } from '#lib/fleet.svelte.js';
	import { ask, isAdmin, session } from '#lib/session.svelte.js';
	import type { Run, Task, Template } from '#lib/types.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import { Label } from '#lib/components/ui/label/index.js';
	import { Skeleton } from '#lib/components/ui/skeleton/index.js';
	import Lights from '#lib/components/Lights.svelte';
	import LoadFailed from '#lib/components/LoadFailed.svelte';
	import Nothing from '#lib/components/Nothing.svelte';
	import Page from '#lib/components/Page.svelte';
	import Panel from '#lib/components/Panel.svelte';
	import Problems from '#lib/components/Problems.svelte';
	import StateDot from '#lib/components/StateDot.svelte';

	let search = $state('');
	let creating = $state(false);
	let name = $state('');
	let nameError = $state('');
	let templates = $state<Template[]>();
	let from = $state('empty');

	const all = $derived(fleet.tasks ?? []);
	const kinds = (t: Task) => [...new Set((t.steps ?? []).map((s) => s.module))];
	const shown = $derived(
		all.filter((t) =>
			`${t.name} ${t.description ?? ''} ${t.file} ${kinds(t).join(' ')}`
				.toLowerCase()
				.includes(search.trim().toLowerCase())
		)
	);
	function how(r: Run) {
		const now = light(r);
		if (now === 'running') return { tone: 'busy', label: 'Running' } as const;
		if (now === 'failed')
			return { tone: 'bad', label: r.summary ? 'Failed' : 'Stopped halfway' } as const;
		return { tone: 'off', label: now === 'stopped' ? 'Stopped' : 'Worked' } as const;
	}

	function start() {
		name = nameError = '';
		from = 'empty';
		creating = true;
		get<Template[]>(here('/templates')).then(
			// The empty one comes first: it is the one that is always right.
			(t) =>
				(templates = t
					.filter((x) => !x.error)
					.sort((a, b) => Number(b.name === 'empty') - Number(a.name === 'empty'))),
			(e) => (nameError = message(e))
		);
	}

	function create() {
		name = name.trim();
		if (!/^[\p{L}\p{N}][\p{L}\p{N} ._-]*$/u.test(name))
			return (nameError = 'Use letters, numbers, spaces, dots, hyphens or _.');
		if (all.some((t) => t.name === name))
			return (nameError = 'There is already a task with this name.');
		goto(link(`/tasks/${encodeURIComponent(name)}?from=${encodeURIComponent(from)}`));
	}
</script>

{#snippet tools()}
	{#if session.me?.central}
		<!-- On a computer it is in the menu. -->
		<Button variant="outline" class="md:hidden" href={link('/schedules')}>
			<CalendarClock data-icon="inline-start" /> Schedules
		</Button>
	{/if}
	<Button variant="outline" href={link('/modules')}>
		<Blocks data-icon="inline-start" /> Modules
	</Button>
	{#if isAdmin() && all.length}
		<Button onclick={start}><Plus data-icon="inline-start" /> New task</Button>
	{/if}
{/snippet}

<Page title="Tasks" count={all.length || undefined} {tools}>
	<LoadFailed text={fleet.error} retry={() => (readProject(), readRuns())} class="mb-6" />
	<Problems />
	{#if !fleet.tasks || !fleet.runs}
		{#if !fleet.error}
			<Skeleton class="h-80 rounded-xl" aria-hidden="true" />
			<p class="sr-only" role="status">Loading</p>
		{/if}
	{:else if !all.length}
		<Nothing
			pose="waving"
			title="No tasks yet"
			text="A task is what you do more than once on your hosts, written step by step.{isAdmin()
				? ' It can start from a ready one.'
				: ' Who is an admin of this project can write them.'}"
		>
			{#if isAdmin()}
				<Button onclick={start}><Plus data-icon="inline-start" /> New task</Button>
			{/if}
		</Nothing>
	{:else}
		{#if all.length > 5}
			<Input
				bind:value={search}
				type="search"
				placeholder="Name, description or module"
				aria-label="Search tasks"
				class="mb-4 md:w-72"
			/>
		{/if}
		{#if shown.length}
			<ul class="divide-y overflow-hidden rounded-xl border bg-card">
				{#each shown as t (t.file + t.line)}
					{const runs = $derived(t.name ? runsOfTask(t.name) : [])}
					<li class="relative flex min-h-16 items-center gap-2 py-2.5 pr-2 pl-4 hover:bg-muted/60">
						<div
							class="grid min-w-0 flex-1 items-center gap-x-6 gap-y-1.5 md:grid-cols-[minmax(0,1fr)_10rem_9.5rem_5rem]"
						>
							<div class="min-w-0">
								<a
									href={link(`/tasks/${encodeURIComponent(t.name || t.file)}`)}
									class="block truncate text-sm font-medium after:absolute after:inset-0"
								>
									{t.name || t.file}
								</a>
								<p class="line-clamp-2 text-xs wrap-anywhere text-muted-foreground">
									{t.error ??
										t.description ??
										(t.hosts?.length ? `On ${t.hosts.join(', ')}` : 'Used by other tasks')}
								</p>
							</div>
							{#if t.error}
								<span class="md:col-span-3"><StateDot tone="bad" label="It has a mistake" /></span>
							{:else}
								<p class="min-w-0 text-xs text-muted-foreground max-md:hidden">
									<span class="block">{many(t.steps?.length ?? 0, 'step')}</span>
									<span class="block truncate">{kinds(t).join(', ')}</span>
								</p>
								<p class="text-xs text-muted-foreground">
									{#if runs[0]}
										<StateDot {...how(runs[0])} />
										<span class="ml-1" title={outcome(runs[0]).text}>{ago(runs[0].started)}</span>
									{:else}
										Never ran
									{/if}
									<span class="ml-3 md:hidden">{many(t.steps?.length ?? 0, 'step')}</span>
								</p>
								<span class="max-md:hidden"><Lights {runs} /></span>
							{/if}
						</div>
						{#if !t.error && canRun(t)}
							<Button
								variant="ghost"
								size="icon"
								class="relative z-10"
								aria-label="Run {t.name}"
								onclick={() => ask({ task: t })}
							>
								<Play />
							</Button>
						{/if}
					</li>
				{/each}
			</ul>
		{:else}
			<Nothing title="No task like this">
				<Button variant="outline" onclick={() => (search = '')}>See all tasks</Button>
			</Nothing>
		{/if}
	{/if}
</Page>

<Panel
	error={nameError}
	bind:open={creating}
	title="New task"
	onsubmit={create}
	typed={!!name.trim()}
>
	<div class="space-y-2">
		<Label for="name">Name</Label>
		<Input
			id="name"
			bind:value={name}
			placeholder="site"
			autocapitalize="off"
			autocomplete="off"
			required
		/>
	</div>
	<fieldset>
		<legend class="mb-2 text-sm font-medium">Start from</legend>
		{#if templates}
			<div class="divide-y overflow-hidden rounded-xl border bg-card">
				{#each templates as t (t.name)}
					<label
						class="flex min-h-14 cursor-pointer items-center gap-3 px-4 py-2.5 hover:bg-muted/60 has-checked:bg-primary/10"
					>
						<input
							type="radio"
							name="from"
							value={t.name}
							bind:group={from}
							class="size-4 shrink-0 accent-primary"
						/>
						<span class="min-w-0">
							<span class="block text-sm font-medium">{t.name}{t.mine ? ' (yours)' : ''}</span>
							<span class="block text-xs text-muted-foreground">{t.description}</span>
						</span>
					</label>
				{/each}
			</div>
		{:else if !nameError}
			<Skeleton class="h-56 rounded-xl" aria-hidden="true" />
		{/if}
	</fieldset>
	{#snippet footer()}
		<Button variant="outline" onclick={() => (creating = false)}>Cancel</Button>
		<Button type="submit">Create</Button>
	{/snippet}
</Panel>
