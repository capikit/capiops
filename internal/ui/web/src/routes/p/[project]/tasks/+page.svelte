<script lang="ts">
	import { goto } from '$app/navigation';
	import Blocks from '@lucide/svelte/icons/blocks';
	import CalendarClock from '@lucide/svelte/icons/calendar-clock';
	import Play from '@lucide/svelte/icons/play';
	import Plus from '@lucide/svelte/icons/plus';
	import { get, message } from '#lib/api.js';
	import { here, link } from '#lib/here.js';
	import { many } from '#lib/format.js';
	import { canRun, fleet, runsOfTask } from '#lib/fleet.svelte.js';
	import { ask, isAdmin, session } from '#lib/session.svelte.js';
	import type { Template } from '#lib/types.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import { Label } from '#lib/components/ui/label/index.js';
	import Lights from '#lib/components/Lights.svelte';
	import ModuleIcon from '#lib/components/ModuleIcon.svelte';
	import Page from '#lib/components/Page.svelte';
	import Panel from '#lib/components/Panel.svelte';
	import Problem from '#lib/components/Problem.svelte';
	import Problems from '#lib/components/Problems.svelte';

	let search = $state('');
	let creating = $state(false);
	let name = $state('');
	let nameError = $state('');
	let templates = $state<Template[]>([]);
	let from = $state('empty');

	const shown = $derived(
		(fleet.tasks ?? []).filter((t) =>
			`${t.name} ${t.description ?? ''} ${t.file}`
				.toLowerCase()
				.includes(search.trim().toLowerCase())
		)
	);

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
		if (fleet.tasks?.some((t) => t.name === name))
			return (nameError = 'There is already a task with this name.');
		goto(link(`/tasks/${encodeURIComponent(name)}?from=${encodeURIComponent(from)}`));
	}
</script>

<Page title="Tasks">
	{#snippet bar()}
		{#if session.me?.central}
			<!-- On a computer it is in the menu. -->
			<Button variant="outline" class="md:hidden" href={link('/schedules')}>
				<CalendarClock /> Schedules
			</Button>
		{/if}
		<Button variant="outline" href={link('/modules')}><Blocks /> Modules</Button>
		{#if isAdmin()}<Button onclick={start}><Plus /> New task</Button>{/if}
	{/snippet}
	<Problem text={fleet.error} />
	<Problems />
	{#if fleet.tasks?.length === 0}
		<p class="py-10 text-center text-muted-foreground">
			No tasks yet. A new one can start from a template.
		</p>
	{/if}
	{#if (fleet.tasks?.length ?? 0) > 5}
		<Input
			bind:value={search}
			type="search"
			placeholder="Search tasks"
			aria-label="Search tasks"
			class="mb-4 md:w-64"
		/>
	{/if}
	{#if shown.length}
		<ul class="divide-y overflow-hidden rounded-lg border bg-card">
			{#each shown as t (t.file + t.line)}
				{const kinds = $derived([...new Set((t.steps ?? []).map((s) => s.module))])}
				{const runs = $derived(t.name ? runsOfTask(t.name) : [])}
				<li class="relative flex items-center gap-3 px-3 py-3 hover:bg-accent md:px-4">
					<div
						class="grid min-w-0 flex-1 items-center gap-x-6 gap-y-2 md:grid-cols-[minmax(0,1fr)_9rem_auto]"
					>
						<div class="min-w-0">
							<a
								href={link(`/tasks/${encodeURIComponent(t.name || t.file)}`)}
								class="font-medium after:absolute after:inset-0"
							>
								{t.name || t.file}
							</a>
							<p
								class="text-sm break-words {t.error ? 'text-destructive' : 'text-muted-foreground'}"
							>
								{t.error ??
									t.description ??
									(t.hosts?.length ? `On ${t.hosts.join(', ')}` : 'Used by other tasks')}
							</p>
						</div>
						<div class="flex items-center gap-2 text-sm text-muted-foreground">
							{#if t.steps?.length}
								{#each kinds.slice(0, 4) as m (m)}<ModuleIcon module={m} />{/each}
								<span>{many(t.steps.length, 'step')}</span>
							{/if}
						</div>
						{#if !t.error}<Lights {runs} />{/if}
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
	{:else if search}
		<p class="py-10 text-center text-muted-foreground">No task like this.</p>
	{/if}
</Page>

<Panel error={nameError} bind:open={creating} title="New task" onsubmit={create}>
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
		<div class="grid gap-2">
			{#each templates as t (t.name)}
				<Button
					variant="outline"
					aria-pressed={from === t.name}
					class="h-auto min-h-11 flex-col items-start gap-0.5 py-2 text-left whitespace-normal"
					onclick={() => (from = t.name)}
				>
					<span>{t.name}{t.mine ? ' (yours)' : ''}</span>
					<span class="text-sm font-normal text-muted-foreground">{t.description}</span>
				</Button>
			{/each}
		</div>
	</fieldset>
	{#snippet footer()}<Button type="submit">Create</Button>{/snippet}
</Panel>
