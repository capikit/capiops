<script lang="ts">
	import ChevronRight from '@lucide/svelte/icons/chevron-right';
	import Play from '@lucide/svelte/icons/play';
	import Plus from '@lucide/svelte/icons/plus';
	import { t } from '#lib/i18n/text.js';
	import { said } from '#lib/i18n/said.js';
	import { get } from '#lib/api.js';
	import { askedBy, whatOf } from '#lib/approval.js';
	import { counting } from '#lib/execution.js';
	import { fleet, readProject, readRuns } from '#lib/fleet.svelte.js';
	import { ago, runBy, runName } from '#lib/format.js';
	import { begin, guides, isNew, readSchedules, stage } from '#lib/guide.svelte.js';
	import { here, link, project } from '#lib/here.js';
	import { lastTimes, names, troubles } from '#lib/overview.js';
	import { placeOfProblem } from '#lib/problems.js';
	import { ask, commands, isAdmin, isOperator, keepsVault } from '#lib/session.svelte.js';
	import type { Secret } from '#lib/types.js';
	import { ending } from '#lib/vault.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Skeleton } from '#lib/components/ui/skeleton/index.js';
	import CommandLine from '#lib/components/CommandLine.svelte';
	import FirstSteps from '#lib/components/FirstSteps.svelte';
	import LastTimes from '#lib/components/LastTimes.svelte';
	import ListPage from '#lib/components/ListPage.svelte';
	import LoadFailed from '#lib/components/LoadFailed.svelte';
	import Mascot from '#lib/components/Mascot.svelte';
	import Page from '#lib/components/Page.svelte';
	import RunBox from '#lib/components/RunBox.svelte';
	import RunList from '#lib/components/RunList.svelte';
	import Section from '#lib/components/Section.svelte';
	import StateDot from '#lib/components/StateDot.svelte';

	// In the order of what somebody does here: runs something, sees what is wrong or
	// waits for a person, and then how things are.
	const FEW = 5;
	/** More tasks than these are for their own page. */
	const TASKS = 10;

	// The first project without a server begins with the first steps.
	$effect(() => {
		if (fleet.hosts?.length === 0 && isAdmin() && isNew()) begin();
	});
	const guided = $derived(guides());
	const steps = $derived(guided ? stage() : undefined);

	let clock = $state(Date.now());
	const running = $derived((fleet.runs ?? []).filter((r) => r.state === 'running'));
	$effect(() => {
		const timer = setInterval(() => (clock = Date.now()), running.length ? 1000 : 15_000);
		return () => clearInterval(timer);
	});

	const ready = $derived(!!fleet.hosts && !!fleet.runs && !!fleet.tasks);
	const runs = $derived(fleet.runs ?? []);
	let all = $state(false);
	const never = $derived(!runs.some((r) => r.state !== 'missed'));

	const hosts = $derived(fleet.hosts ?? []);
	const times = $derived(lastTimes(fleet.tasks ?? [], hosts, runs, fleet.waiting));

	let secrets = $state<Secret[]>();
	$effect(() => {
		if (keepsVault())
			get<Secret[]>(here('/secrets')).then(
				(x) => (secrets = x),
				() => {}
			);
	});
	/** The ones of the vault that ended, or are about to, ask for attention too. */
	const endings = $derived(
		(secrets ?? []).flatMap((s) => {
			const e = ending(s.expires);
			if (e?.state !== 'ended' && e?.state !== 'soon') return [];
			return {
				key: `secret ${s.name}`,
				title:
					e.state === 'ended'
						? t('{name}, in the vault, is not good anymore', { name: s.name })
						: t('{name}, in the vault, is about to end', { name: s.name }),
				why: e.text,
				waits: e.state === 'soon',
				href: link(`/vault/${encodeURIComponent(s.name)}`),
				when: ''
			};
		})
	);

	const wrong = $derived([
		...fleet.problems
			.filter((p) => !p.warning)
			.map((p) => ({
				key: `${p.file}:${p.line} ${p.message}`,
				title: t('There is a mistake in {file}, line {line}', { file: p.file, line: p.line }),
				why: said(p.message),
				href: placeOfProblem(p),
				when: ''
			})),
		...troubles(fleet.hosts ?? [], runs, clock).map((x) => ({
			...x,
			href: x.run ? link(`/executions/${x.run.id}`) : link(`/hosts/${encodeURIComponent(x.host!)}`),
			when: x.run ? ago(x.run.started) : ''
		})),
		...endings
	]);

	const waiting = $derived(
		fleet.waiting.map((a) => ({
			key: `approval ${a.id}`,
			title: t('{name} waits for approval', { name: whatOf(a) }),
			why: t('{who} wants to run it on {hosts}', { who: askedBy(a), hosts: names(a.hosts) }),
			href: link(`/approvals/${a.id}`),
			when: ago(a.asked),
			waits: true
		}))
	);
	// What waits for a person is not hidden behind a long list of problems.
	const few = $derived([...wrong.slice(0, FEW), ...waiting.slice(0, FEW)]);
	const needs = $derived<((typeof wrong)[number] & { waits?: boolean })[]>(
		all ? [...wrong, ...waiting] : few
	);
	const more = $derived(wrong.length + waiting.length - few.length);

	$effect(() => {
		void fleet.runs; // the steps of the guide look at the schedules too
		if (guided) readSchedules();
	});

	/** It begins with the name of a step, that stays as it was written. */
	const named = /^\S+: /;
	const again = () => (readProject(), readRuns());
	const box = 'divide-y overflow-hidden rounded-xl bg-card text-[14.5px]';
	const row = 'flex min-h-12 items-center gap-3.5 px-4 py-2.5 hover:bg-muted';
</script>

{#snippet arrow()}
	<ChevronRight class="size-4 shrink-0 text-muted-foreground" aria-hidden="true" />
{/snippet}

{#if guided}
	<Page
		title={t('First steps')}
		about={t('Connect a server of yours, and see the first task work.')}
		narrow
	>
		<LoadFailed text={fleet.error} retry={again} class="mb-6" />
		{#if steps}<FirstSteps stage={steps} />{:else if !fleet.error}{@render waitingFor()}{/if}
	</Page>
{:else}
	<ListPage
		title={t('Overview')}
		heading={hosts.length && (isAdmin() || isOperator()) ? t('What shall we run?') : t('Overview')}
	>
		<LoadFailed text={fleet.error} retry={again} class="mb-6" />
		{#if !ready}
			{#if !fleet.error}{@render waitingFor()}{/if}
		{:else if !hosts.length}
			{@render start()}
		{:else}
			<div class="flex flex-col gap-8">
				<RunBox />

				{#if needs.length}
					<Section title={isAdmin() ? t('Needs you') : t('Needs attention')}>
						<ul class={box}>
							{#each needs as w (w.key)}
								<li>
									<svelte:element
										this={w.href ? 'a' : 'div'}
										href={w.href}
										class="grid min-h-12 grid-cols-[8px_minmax(0,1fr)_auto] items-center gap-x-3.5 px-4 py-2.5 hover:bg-muted md:grid-cols-[8px_minmax(0,1fr)_minmax(0,1.2fr)_7rem_1rem]"
									>
										<span
											class={['size-2 rounded-full', w.waits ? 'bg-warning' : 'bg-destructive']}
											aria-hidden="true"
										></span>
										<span class="font-medium wrap-anywhere">{w.title}</span>
										<span
											class={[
												'wrap-anywhere max-md:col-start-2 max-md:text-muted-foreground',
												!named.test(w.why) &&
													!w.key.startsWith('approval') &&
													'first-letter:uppercase'
											]}
										>
											{w.why}
										</span>
										<span
											class="text-muted-foreground max-md:col-start-2 max-md:empty:hidden md:text-right"
										>
											{w.when}
										</span>
										<span class="max-md:col-start-3 max-md:row-span-3 max-md:row-start-1">
											{#if w.href}{@render arrow()}{/if}
										</span>
									</svelte:element>
								</li>
							{/each}
						</ul>
						{#if more > 0}
							<Button variant="ghost" class="mt-2" onclick={() => (all = !all)}>
								{all ? t('Show fewer') : t('Show {n} more', { n: more })}
							</Button>
						{/if}
					</Section>
				{:else if !never}
					<p class="-my-2 flex items-center gap-2.5 text-[14.5px]">
						<StateDot tone="ok" />{t('Everything is well, and nothing waits for you.')}
					</p>
				{/if}

				{#if running.length}
					<Section title={t('Running now')}>
						<ul class={box}>
							{#each running as r (r.id)}
								<li>
									<a href={link(`/executions/${r.id}`)} class={row}>
										<StateDot tone="busy" />
										<span class="min-w-0 flex-1 md:flex md:gap-3.5">
											<span class="block truncate font-medium">
												{commands.get(r.id) ?? runName(r)}
											</span>
											<span class="block truncate text-muted-foreground">
												{runBy(r)
													? t('On {hosts}, by {who}', { hosts: names(r.hosts), who: runBy(r) })
													: t('On {hosts}', { hosts: names(r.hosts) })}
											</span>
										</span>
										<span class="shrink-0 tabular-nums">
											{counting(clock - Date.parse(r.started))}
										</span>
										{@render arrow()}
									</a>
								</li>
							{/each}
						</ul>
					</Section>
				{/if}

				{#if times.rows.length}
					<Section
						title={t('The last time of each task')}
						href={link('/tasks')}
						more={times.rows.length > TASKS ? t('All {n}', { n: times.rows.length }) : ''}
					>
						<LastTimes
							times={{ ...times, rows: times.rows.slice(0, TASKS) }}
							partial={runs.length >= 200}
						/>
					</Section>
				{/if}

				{#if runs.length}
					<Section
						title={t('Last executions')}
						href={link('/executions')}
						more={t('All|the executions')}
					>
						<RunList runs={runs.slice(0, 5)} />
					</Section>
				{:else if isAdmin()}
					<Section title={t('Last executions')}>
						<div class="flex flex-wrap items-center gap-x-6 gap-y-4 rounded-xl bg-card p-5">
							<p class="min-w-56 flex-1 text-[14.5px] text-pretty text-muted-foreground">
								{t(
									'Nothing has run here yet. Start with a command that only looks: it also reads the system, the memory and the disk of each host.'
								)}
							</p>
							<Button variant="outline" onclick={() => ask({ command: 'uptime', hosts: ['all'] })}>
								<Play data-icon="inline-start" />
								{t('Try with uptime')}
							</Button>
						</div>
					</Section>
				{/if}
			</div>
		{/if}
	</ListPage>
{/if}

{#snippet waitingFor()}
	<div class="flex flex-col gap-8" aria-hidden="true">
		<Skeleton class="h-32 rounded-2xl bg-card" />
		<Skeleton class="h-40 rounded-xl bg-card" />
		<Skeleton class="h-64 rounded-xl bg-card" />
	</div>
	<p class="sr-only" role="status">{t('Loading')}</p>
{/snippet}

{#snippet start()}
	<section
		class="grid items-center gap-x-10 gap-y-6 rounded-xl bg-card p-5 sm:p-8 md:grid-cols-[minmax(0,42rem)_1fr]"
		aria-labelledby="begin"
	>
		<div class="min-w-0">
			<Mascot pose="waving" class="mb-5 w-24 md:hidden" />
			<h2 id="begin" class="text-xl font-semibold tracking-tight text-balance">
				{t('Start with your first server')}
			</h2>
			<p class="mt-2 max-w-prose text-[15px] text-pretty text-muted-foreground">
				{t(
					'Say its address and how you get into it. Nothing is installed there: capiops uses the SSH that it already has.'
				)}
			</p>
			{#if isAdmin()}
				<div class="mt-6 flex flex-wrap gap-2.5">
					<Button href={link('/hosts/new')}>
						<Plus data-icon="inline-start" />
						{t('Add a host')}
					</Button>
					<Button variant="outline" onclick={() => begin()}>{t('See the first steps')}</Button>
				</div>
				<p class="mt-7 mb-2 text-[13px] text-muted-foreground">{t('Or in the terminal:')}</p>
				<CommandLine command="cops host create web1 192.0.2.10 --user root" />
			{:else}
				<p class="mt-4 text-sm">{t('Who is an admin of this project can add it.')}</p>
			{/if}
		</div>
		<Mascot pose="waving" class="mx-auto w-36 max-md:hidden" />
	</section>
{/snippet}
