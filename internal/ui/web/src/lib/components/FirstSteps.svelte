<script lang="ts">
	import Check from '@lucide/svelte/icons/check';
	import type { Snippet } from 'svelte';
	import { get, message } from '#lib/api.js';
	import { fleet } from '#lib/fleet.svelte.js';
	import { FIRST, type Stage } from '#lib/guide.js';
	import { end, readSchedules } from '#lib/guide.svelte.js';
	import { here, link, project } from '#lib/here.js';
	import { names } from '#lib/overview.js';
	import { ask, checks, isAdmin } from '#lib/session.svelte.js';
	import type { Task } from '#lib/types.js';
	import { t } from '#lib/i18n/text.js';
	import Rich from '#lib/i18n/Rich.svelte';
	import { Button } from '#lib/components/ui/button/index.js';
	import { toast } from 'svelte-sonner';
	import Mascot from './Mascot.svelte';
	import ScheduleDialog from './ScheduleDialog.svelte';

	// A list of what to do, that leads to the same pages of every day. What is done
	// comes from the project, and not from what was pressed here.
	let {
		stage,
		create,
		other
	}: {
		stage: Stage;
		/** What creates the project, in the first step. */
		create?: Snippet;
		/** What to offer under the list, instead of skipping it. */
		other?: Snippet;
	} = $props();

	let scheduling = $state(false);
	/** They do not want a schedule now. */
	let enough = $state(false);
	const step = $derived(enough && stage.step === 4 ? 5 : stage.step);
	const hosts = $derived(names((fleet.hosts ?? []).map((h) => h.name)));

	async function simulate(name: string) {
		try {
			const task = (await get<Task[]>(here('/tasks'))).find((x) => x.name === name);
			if (task) ask({ task });
		} catch (e) {
			toast.error(message(e));
		}
	}
	const now = 'bg-primary font-semibold text-primary-foreground';
</script>

{#snippet item(n: number, title: string, body: Snippet)}
	<li class="flex gap-3.5 px-4 py-4 sm:px-5" aria-current={n === step ? 'step' : undefined}>
		<span
			class={[
				'grid size-7 shrink-0 place-items-center rounded-full text-[13px] tabular-nums',
				n < step
					? 'border border-success/40 text-success'
					: n === step
						? now
						: 'border text-muted-foreground'
			]}
		>
			{#if n < step}<Check class="size-3.5" aria-hidden="true" /><span class="sr-only">
					{t('Done')}
				</span>{:else}{n}{/if}
		</span>
		<div class="min-w-0 flex-1">
			<h2
				class={[
					'leading-7 font-semibold text-balance',
					n === step ? 'text-lg' : 'text-[15px]',
					n > step && 'text-muted-foreground'
				]}
			>
				{title}
			</h2>
			<div class="max-w-prose text-sm text-pretty text-muted-foreground">{@render body()}</div>
		</div>
	</li>
{/snippet}

{#snippet strong(text: string)}<b class="font-medium wrap-anywhere text-foreground">
		{text}
	</b>{/snippet}

{#snippet first()}
	{#if step === 1}
		<p>
			{t(
				'A project keeps servers that go together, like the ones of a company or of your house. You can have as many as you want.'
			)}
		</p>
		{@render create?.()}
	{:else}
		{#snippet name()}{@render strong(project())}{/snippet}
		<p><Rich text={'{name} is ready. A project keeps servers that go together.'} {name} /></p>
	{/if}
{/snippet}

{#snippet second()}
	{#if step > 2}
		{#snippet name()}{@render strong(hosts)}{/snippet}
		<p><Rich text={'Connected: {name}'} {name} /></p>
	{:else if stage.is === 'reach'}
		{#snippet name()}{@render strong(stage.is === 'reach' ? stage.host : '')}{/snippet}
		<p><Rich text={'{name} was added, but capiops did not get in yet.'} {name} /></p>
		<div class="mt-4">
			<Button href={link(`/hosts/${encodeURIComponent(stage.host)}`)}>{t('See why')}</Button>
		</div>
	{:else}
		{#snippet host()}{@render strong('host')}{/snippet}
		<p>
			<Rich
				text={'Say its address and how you get into it. Here, each server is called a {host}. Nothing is installed there, and its password or key stays in the vault.'}
				{host}
			/>
		</p>
		{#if step === 2}
			<div class="mt-4 flex flex-wrap items-center gap-x-4 gap-y-2">
				<Button href={link('/hosts/new')}>{t('Add a host')}</Button>
				<span class="text-[13px]">
					{t('Have at hand its address, and the password or the SSH key.')}
				</span>
			</div>
		{/if}
	{/if}
{/snippet}

{#snippet third()}
	{#if stage.step > 3 && 'run' in stage}
		<p>
			{t('It worked. If you run it again, it changes nothing, because it is already right.')}
		</p>
	{:else if step < 3 || stage.is === 'write'}
		<p>
			{t(
				'A ready task that only creates a small text file on the server. You see first what would change, and then apply it.'
			)}
		</p>
		{#if step === 3}
			<div class="mt-4">
				<Button href={link(`/tasks/${FIRST}?from=${FIRST}`)}>{t('Open the ready task')}</Button>
			</div>
		{/if}
	{:else if stage.is === 'check'}
		{#snippet task()}{@render strong(
				stage.step === 3 && 'task' in stage ? stage.task : ''
			)}{/snippet}
		<p>
			<Rich
				text={'The task {task} is saved. See now what it would change. Nothing changes on the server yet.'}
				{task}
			/>
		</p>
		<div class="mt-4">
			<Button onclick={() => stage.is === 'check' && simulate(stage.task)}>
				{t('See what would change')}
			</Button>
		</div>
	{:else if stage.is === 'running'}
		<p>{t('It is running now.')}</p>
		<div class="mt-4">
			<Button href={link(`/executions/${stage.run.id}`)}>{t('Follow it')}</Button>
		</div>
	{:else if stage.is === 'apply'}
		<p>{t('You saw what would change, and nothing changed yet. Now do it for real.')}</p>
		<div class="mt-4">
			{#if checks.has(stage.run.id)}
				<Button href={link(`/executions/${stage.run.id}`)}>{t('Look at it and apply')}</Button>
			{:else}
				<!-- The page was opened again, and what was asked for is not in memory anymore. -->
				<Button onclick={() => stage.is === 'apply' && simulate(stage.task)}>
					{t('Run it for real')}
				</Button>
			{/if}
		</div>
	{:else if stage.is === 'failed'}
		<p>{t('It did not work this time. See why, and try again.')}</p>
		<div class="mt-4 flex flex-wrap gap-2.5">
			<Button href={link(`/executions/${stage.run.id}`)}>{t('See what happened')}</Button>
			<Button variant="outline" onclick={() => stage.is === 'failed' && simulate(stage.task)}>
				{t('Try again')}
			</Button>
		</div>
	{/if}
{/snippet}

{#snippet fourth()}
	{#if stage.step === 5}
		<p>{t('The task has a time, and runs alone.')}</p>
	{:else if step === 5}
		<p>{t('You can do it later, in Schedules.')}</p>
	{:else}
		<p>{t('Choose a time, and the task runs alone. This step is optional.')}</p>
		{#if step === 4}
			<div class="mt-4 flex flex-wrap gap-2.5">
				<Button onclick={() => (scheduling = true)}>{t('Choose a time')}</Button>
				<Button variant="outline" onclick={() => (enough = true)}>{t('Not now')}</Button>
			</div>
		{/if}
	{/if}
{/snippet}

{#if step === 5}
	<section
		class="mb-5 flex flex-wrap items-center gap-x-8 gap-y-5 rounded-xl bg-card p-5 sm:p-8"
		aria-labelledby="ready"
	>
		<Mascot pose="waving" class="w-24 sm:w-32" />
		<div class="min-w-0 flex-1 basis-72">
			<h2 id="ready" class="text-xl font-semibold tracking-tight text-balance">
				{t('All set. This is how capiops works')}
			</h2>
			<p class="mt-2 max-w-prose text-[15px] text-pretty text-muted-foreground">
				{t(
					'A project has hosts. A task says what to do on them, step by step. You see what would change, and then apply it.'
				)}
			</p>
			<div class="mt-5 flex flex-wrap gap-2.5">
				<Button onclick={end}>{t('Go to the overview')}</Button>
				<Button variant="outline" href={link('/hosts/new')}>{t('Add another host')}</Button>
				{#if isAdmin('all')}
					<Button variant="outline" href="/users">{t('Invite somebody')}</Button>
				{/if}
			</div>
		</div>
	</section>
{/if}

<ol class="divide-y overflow-hidden rounded-xl bg-card">
	{@render item(1, t('Create a project'), first)}
	{@render item(2, t('Connect a server'), second)}
	{@render item(3, t('Run the first task'), third)}
	{@render item(4, t('Let it run by itself'), fourth)}
</ol>

{#if other}
	{@render other()}
{:else if step < 5}
	<p class="mt-3.5 flex flex-wrap items-center gap-x-1.5 text-sm text-muted-foreground">
		{t('Do you know capiops already?')}
		<Button variant="link" class="h-10 px-0 text-foreground underline md:h-8" onclick={end}>
			{t('Skip the first steps')}
		</Button>
	</p>
{/if}

{#if stage.step >= 4}
	<ScheduleDialog
		bind:open={scheduling}
		task={'task' in stage ? stage.task : ''}
		onsaved={readSchedules}
	/>
{/if}
