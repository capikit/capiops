<script lang="ts">
	import { goto } from '$app/navigation';
	import Play from '@lucide/svelte/icons/play';
	import Plus from '@lucide/svelte/icons/plus';
	import { get, message } from '#lib/api.js';
	import { here, link } from '#lib/here.js';
	import { ago, many, outcome } from '#lib/format.js';
	import {
		canRun,
		fleet,
		light,
		readProject,
		readRuns,
		runsOfTask,
		tint
	} from '#lib/fleet.svelte.js';
	import { ask, isAdmin } from '#lib/session.svelte.js';
	import type { Run, Task, Template } from '#lib/types.js';
	import { t } from '#lib/i18n/text.js';
	import { said } from '#lib/i18n/said.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import { Label } from '#lib/components/ui/label/index.js';
	import { Skeleton } from '#lib/components/ui/skeleton/index.js';
	import * as Table from '#lib/components/ui/table/index.js';
	import Lights from '#lib/components/Lights.svelte';
	import ListBox, { cell, first, last, row, small, title } from '#lib/components/ListBox.svelte';
	import ListWaiting from '#lib/components/ListWaiting.svelte';
	import LoadFailed from '#lib/components/LoadFailed.svelte';
	import Nothing from '#lib/components/Nothing.svelte';
	import ListPage from '#lib/components/ListPage.svelte';
	import Panel from '#lib/components/Panel.svelte';
	import Problems from '#lib/components/Problems.svelte';
	import Segments from '#lib/components/Segments.svelte';
	import SearchBox from '#lib/components/SearchBox.svelte';

	let search = $state('');
	/** Only the ones with a problem. */
	let bad = $state(false);
	let creating = $state(false);
	let name = $state('');
	let nameError = $state('');
	let templates = $state<Template[]>();
	let from = $state('empty');

	const all = $derived(fleet.tasks ?? []);
	const kinds = (t: Task) => [...new Set((t.steps ?? []).map((s) => s.module))];
	/** With a mistake in its file, or that failed the last time. */
	function broken(t: Task) {
		const last = t.name ? runsOfTask(t.name)[0] : undefined;
		return !!t.error || (!!last && light(last) === 'failed');
	}
	const shown = $derived(
		all.filter(
			(t) =>
				(!bad || broken(t)) &&
				`${t.name} ${t.description ?? ''} ${t.file} ${kinds(t).join(' ')}`
					.toLowerCase()
					.includes(search.trim().toLowerCase())
		)
	);
	function how(r: Run) {
		const now = light(r);
		if (now === 'running') return t('Running');
		if (now === 'failed') return r.summary ? t('Failed') : t('Stopped halfway');
		return now === 'stopped' ? t('Stopped') : t('Worked');
	}
	/** What is wrong with it, or what it is for. */
	const about = (x: Task) =>
		(x.error && said(x.error)) ||
		(x.description ??
			(x.hosts?.length
				? t('On {hosts}', { hosts: x.hosts.join(', ') })
				: t('Used by other tasks')));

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
			return (nameError = t('Use letters, numbers, spaces, dots, hyphens or _.'));
		if (all.some((t) => t.name === name))
			return (nameError = t('There is already a task with this name.'));
		goto(link(`/tasks/${encodeURIComponent(name)}?from=${encodeURIComponent(from)}`));
	}
</script>

{#snippet tools()}
	<SearchBox
		bind:value={search}
		placeholder={t('Name, description or module')}
		label={t('Search tasks')}
	/>
	<Segments
		bind:value={bad}
		options={[
			[false, t('All|tasks')],
			[true, t('With a problem')]
		]}
		label={t('Show only')}
	/>
	{#if isAdmin()}<Button onclick={start}>{t('New task')}</Button>{/if}
{/snippet}

<ListPage
	title={t('Tasks')}
	count={all.length}
	tools={fleet.runs && all.length ? tools : undefined}
>
	<LoadFailed text={fleet.error} retry={() => (readProject(), readRuns())} class="mb-6" />
	<Problems />
	{#if !fleet.tasks || !fleet.runs}
		{#if !fleet.error}
			<ListWaiting rows={6} />
		{/if}
	{:else if !all.length}
		<Nothing
			pose="waving"
			title={t('No tasks yet')}
			text={isAdmin()
				? t(
						'A task is what you do more than once on your hosts, written step by step. It can start from a ready one.'
					)
				: t(
						'A task is what you do more than once on your hosts, written step by step. Who is an admin of this project can write them.'
					)}
		>
			{#if isAdmin()}
				<Button onclick={start}><Plus data-icon="inline-start" /> {t('New task')}</Button>
			{/if}
		</Nothing>
	{:else}
		{#if shown.length}
			<ListBox
				label={t('Tasks')}
				heads={[
					t('Task'),
					t('What it does'),
					[t('Steps'), 'max-lg:hidden'],
					t('Last time'),
					[t('Last 12'), 'max-xl:hidden'],
					'.' + t('Actions')
				]}
			>
				{#each shown as task (task.file + task.line)}
					{const runs = $derived(task.name ? runsOfTask(task.name) : [])}
					<Table.Row class={row}>
						<Table.Cell class={[first, 'md:w-1/5']}>
							<a
								href={link(`/tasks/${encodeURIComponent(task.name || task.file)}`)}
								class={[title, 'after:absolute after:inset-0 hover:underline']}
							>
								{task.name || task.file}
							</a>
						</Table.Cell>
						<Table.Cell class={small}>
							<span class="line-clamp-2 wrap-anywhere">{about(task)}</span>
						</Table.Cell>
						<Table.Cell
							class={[small, 'whitespace-nowrap max-lg:hidden']}
							title={kinds(task).join(', ')}
						>
							{#if !task.error}{many(task.steps?.length ?? 0, 'step')}{/if}
						</Table.Cell>
						<Table.Cell class={[cell, 'whitespace-nowrap']}>
							{#if task.error}
								<span class={tint.failed}>{t('It has a mistake')}</span>
							{:else if runs[0]}
								<span class={tint[light(runs[0])]} title={outcome(runs[0]).text}>
									{how(runs[0])}
								</span>
								<span class="text-muted-foreground">{ago(runs[0].started)}</span>
							{:else}
								<span class="text-muted-foreground">{t('Never ran')}</span>
							{/if}
						</Table.Cell>
						<Table.Cell class={[cell, 'max-xl:hidden']}>
							{#if !task.error}<Lights {runs} />{/if}
						</Table.Cell>
						<Table.Cell class={last}>
							{#if !task.error && canRun(task)}
								<Button
									variant="ghost"
									size="icon"
									class="relative z-10 text-muted-foreground max-md:size-10"
									aria-label={t('Run {name}', { name: task.name })}
									onclick={() => ask({ task })}
								>
									<Play />
								</Button>
							{/if}
						</Table.Cell>
					</Table.Row>
				{/each}
			</ListBox>
		{:else}
			<Nothing title={t('No task like this')}>
				<Button variant="outline" onclick={() => ((search = ''), (bad = false))}>
					{t('See all tasks')}
				</Button>
			</Nothing>
		{/if}
	{/if}
</ListPage>

<Panel
	error={nameError}
	bind:open={creating}
	title={t('New task')}
	onsubmit={create}
	typed={!!name.trim()}
>
	<div class="space-y-2">
		<Label for="name">{t('Name')}</Label>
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
		<legend class="mb-2 text-sm font-medium">{t('Start from')}</legend>
		{#if templates}
			<div class="divide-y overflow-hidden rounded-xl border bg-card">
				{#each templates as one (one.name)}
					<label
						class="flex min-h-14 cursor-pointer items-center gap-3 px-4 py-2.5 hover:bg-muted/60 has-checked:bg-primary/10"
					>
						<input
							type="radio"
							name="from"
							value={one.name}
							bind:group={from}
							class="size-4 shrink-0 accent-primary"
						/>
						<span class="min-w-0">
							<span class="block text-sm font-medium">
								{one.mine ? t('{name} (yours)', { name: one.name }) : one.name}
							</span>
							<span class="block text-xs text-muted-foreground">{said(one.description)}</span>
						</span>
					</label>
				{/each}
			</div>
		{:else if !nameError}
			<Skeleton class="h-56 rounded-xl" aria-hidden="true" />
		{/if}
	</fieldset>
	{#snippet footer()}
		<Button variant="outline" onclick={() => (creating = false)}>{t('Cancel')}</Button>
		<Button type="submit">{t('Create')}</Button>
	{/snippet}
</Panel>
