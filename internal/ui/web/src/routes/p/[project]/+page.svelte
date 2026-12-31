<script lang="ts">
	import ChevronRight from '@lucide/svelte/icons/chevron-right';
	import CircleAlert from '@lucide/svelte/icons/circle-alert';
	import Play from '@lucide/svelte/icons/play';
	import Plus from '@lucide/svelte/icons/plus';
	import ShieldCheck from '@lucide/svelte/icons/shield-check';
	import SquareTerminal from '@lucide/svelte/icons/square-terminal';
	import { get } from '#lib/api.js';
	import { askedBy, whatOf } from '#lib/approval.js';
	import { counting } from '#lib/execution.js';
	import { condition, fleet, light, readProject, readRuns, runsOfTask } from '#lib/fleet.svelte.js';
	import { ago, runBy, runName } from '#lib/format.js';
	import { here, link, project } from '#lib/here.js';
	import { groupsOf } from '#lib/places.js';
	import { names, troubles, until } from '#lib/overview.js';
	import { placeOfProblem } from '#lib/problems.js';
	import { ask, commands, isAdmin, keepsVault, session } from '#lib/session.svelte.js';
	import type { Schedule, Secret } from '#lib/types.js';
	import { ending } from '#lib/vault.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Skeleton } from '#lib/components/ui/skeleton/index.js';
	import CommandLine from '#lib/components/CommandLine.svelte';
	import LoadFailed from '#lib/components/LoadFailed.svelte';
	import Mascot from '#lib/components/Mascot.svelte';
	import Page from '#lib/components/Page.svelte';
	import PlaceCard from '#lib/components/PlaceCard.svelte';
	import RunList from '#lib/components/RunList.svelte';
	import Section from '#lib/components/Section.svelte';
	import StateDot, { type Tone } from '#lib/components/StateDot.svelte';

	// In the order of what somebody needs first: what is wrong, what waits for
	// a person, what runs now, and then how things are.
	const FEW = 8;

	let clock = $state(Date.now());
	const running = $derived((fleet.runs ?? []).filter((r) => r.state === 'running'));
	$effect(() => {
		const timer = setInterval(() => (clock = Date.now()), running.length ? 1000 : 15_000);
		return () => clearInterval(timer);
	});

	const ready = $derived(!!fleet.hosts && !!fleet.runs && !!fleet.tasks);
	const runs = $derived(fleet.runs ?? []);
	const wrong = $derived([
		...fleet.problems
			.filter((p) => !p.warning)
			.map((p) => ({
				key: `${p.file}:${p.line} ${p.message}`,
				title: `There is a mistake in ${p.file}, line ${p.line}`,
				why: p.message,
				href: placeOfProblem(p),
				when: ''
			})),
		...troubles(fleet.hosts ?? [], runs, clock).map((t) => ({
			...t,
			href: t.run ? link(`/executions/${t.run.id}`) : link(`/hosts/${encodeURIComponent(t.host!)}`),
			when: t.run ? ago(t.run.started) : ''
		}))
	]);
	let all = $state(false);
	const never = $derived(!runs.some((r) => r.state !== 'missed'));

	// The ones with a problem first. The others stay where they are, also while something runs.
	const hosts = $derived(
		(fleet.hosts ?? [])
			.map((h) => ({ h, bad: condition(h.name).light === 'failed' ? 0 : 1 }))
			.sort((a, b) => a.bad - b.bad)
			.map((x) => x.h)
	);
	/** A place of the menu, for its card. */
	function of(path: string) {
		const p = groupsOf(project())
			.flatMap((g) => g.places)
			.find((x) => x.path === path)!;
		return { href: link(path), icon: p.icon, label: p.label, help: `${p.help}.` };
	}
	const tally = (list: { tone: Tone; n: number; label: string }[]) =>
		list.filter((x) => x.n).map((x) => ({ tone: x.tone, label: `${x.n} ${x.label}` }));
	const hostStates = $derived.by(() => {
		const now = hosts.map((h) => condition(h.name).light);
		const n = (light: string) => now.filter((x) => x === light).length;
		return tally([
			{ tone: 'ok', n: n('ok'), label: 'well' },
			{ tone: 'busy', n: n('running'), label: 'running' },
			{ tone: 'bad', n: n('failed'), label: 'with a problem' },
			{ tone: 'off', n: n('unknown'), label: 'not used yet' }
		]);
	});
	const taskStates = $derived.by(() => {
		const list = (fleet.tasks ?? []).map((t) => {
			const last = t.name ? runsOfTask(t.name)[0] : undefined;
			return t.error ? 'failed' : last ? light(last) : 'never';
		});
		const n = (...lights: string[]) => list.filter((x) => lights.includes(x)).length;
		return tally([
			{ tone: 'ok', n: n('ok', 'changed'), label: 'worked' },
			{ tone: 'busy', n: n('running'), label: 'running' },
			{ tone: 'bad', n: n('failed'), label: 'failed' },
			{ tone: 'off', n: n('never', 'stopped'), label: 'not run yet' }
		]);
	});
	const today = $derived(
		runs.filter((r) => r.state !== 'missed' && clock - Date.parse(r.started) < 24 * 3600e3)
	);
	const runStates = $derived.by(() => {
		const n = (...lights: string[]) => today.filter((r) => lights.includes(light(r))).length;
		return tally([
			{ tone: 'ok', n: n('ok', 'changed'), label: 'worked' },
			{ tone: 'busy', n: n('running'), label: 'running' },
			{ tone: 'bad', n: n('failed'), label: 'failed' },
			{ tone: 'off', n: n('stopped'), label: 'stopped' }
		]);
	});

	let modules = $state<number>();
	let secrets = $state<Secret[]>();
	/** The ones that ended, or are about to, ask for attention here too. */
	const endings = $derived.by(() => {
		const of = (state: string) =>
			(secrets ?? []).filter((s) => ending(s.expires)?.state === state).length;
		const [ended, soon] = [of('ended'), of('soon')];
		return [
			...(ended ? [{ tone: 'bad' as const, label: `${ended} ended` }] : []),
			...(soon ? [{ tone: 'busy' as const, label: `${soon} ending soon` }] : [])
		];
	});
	$effect(() => {
		get<unknown[]>(here('/modules')).then(
			(m) => (modules = m.length),
			() => {}
		);
		if (keepsVault())
			get<Secret[]>(here('/secrets')).then(
				(x) => (secrets = x),
				() => {}
			);
	});

	let schedules = $state<Schedule[]>();
	$effect(() => {
		void fleet.runs; // each execution can be of a schedule, and then its next time is another
		get<Schedule[]>(here('/schedules')).then(
			(s) => (schedules = s),
			() => {}
		);
	});
	const next = $derived(
		(schedules ?? [])
			.filter((s) => !s.paused && s.next)
			.sort((a, b) => Date.parse(a.next!) - Date.parse(b.next!))
			.slice(0, 4)
	);

	const again = () => (readProject(), readRuns());
	const box = 'divide-y overflow-hidden rounded-xl border bg-card';
	const row = 'flex min-h-14 items-center gap-3 px-4 py-2.5 hover:bg-muted/60';
</script>

{#snippet arrow()}
	<ChevronRight class="size-4 shrink-0 text-muted-foreground" aria-hidden="true" />
{/snippet}

{#snippet well()}
	{#if ready && hosts.length && !wrong.length && !never}
		<StateDot tone="ok" label="Everything is well" />
	{/if}
{/snippet}

{#snippet tools()}
	<Button onclick={() => ask({})}><SquareTerminal data-icon="inline-start" /> Run a command</Button>
{/snippet}

<Page
	title="Overview"
	about={hosts.length ? 'What needs you, and what this project has.' : undefined}
	actions={well}
	tools={fleet.hosts?.length && isAdmin() ? tools : undefined}
>
	<LoadFailed text={fleet.error} retry={again} class="mb-6" />
	{#if !ready}
		{#if !fleet.error}{@render waiting()}{/if}
	{:else if !hosts.length}
		{@render begin()}
	{:else}
		<div class="flex flex-col gap-7">
			{#if wrong.length}
				<section
					class="rounded-xl border border-destructive/40 bg-destructive/5 p-2"
					aria-labelledby="attention"
				>
					<h2
						id="attention"
						class="flex items-center gap-2 px-2 pt-2 pb-1.5 text-[15px] font-semibold"
					>
						<CircleAlert class="size-4 text-destructive" aria-hidden="true" />
						{wrong.length === 1 ? 'Something needs' : `${wrong.length} things need`} attention
					</h2>
					<ul>
						{#each all ? wrong : wrong.slice(0, 5) as w (w.key)}
							<li>
								<svelte:element
									this={w.href ? 'a' : 'div'}
									href={w.href}
									class={[
										'flex min-h-11 items-center gap-3 rounded-lg px-2 py-2 text-sm',
										w.href && 'hover:bg-destructive/10'
									]}
								>
									<span class="min-w-0 flex-1 pl-6">
										<span class="font-medium wrap-anywhere">{w.title}</span>
										<span class="block wrap-anywhere text-muted-foreground">{w.why}</span>
									</span>
									<span class="shrink-0 text-xs text-muted-foreground">{w.when}</span>
									{#if w.href}{@render arrow()}{/if}
								</svelte:element>
							</li>
						{/each}
					</ul>
					{#if wrong.length > 5}
						<Button variant="ghost" size="sm" class="ml-6" onclick={() => (all = !all)}>
							{all ? 'Show fewer' : `Show ${wrong.length - 5} more`}
						</Button>
					{/if}
				</section>
			{/if}

			{#if fleet.waiting.length}
				{const n = $derived(fleet.waiting.length)}
				<Section
					title="Waiting for approval"
					href={link('/approvals')}
					more={n > 3 ? `All ${n}` : ''}
				>
					<ul class={box}>
						{#each fleet.waiting.slice(0, 3) as a (a.id)}
							<li>
								<a href={link(`/approvals/${a.id}`)} class={row}>
									<ShieldCheck class="size-4 shrink-0 text-warning" aria-hidden="true" />
									<span class="min-w-0 flex-1">
										<span class="block truncate text-sm font-medium">{whatOf(a)}</span>
										<span class="block truncate text-xs text-muted-foreground">
											{askedBy(a)} wants to run it on {names(a.hosts)}
										</span>
									</span>
									<span class="shrink-0 text-xs text-muted-foreground">{ago(a.asked)}</span>
									{@render arrow()}
								</a>
							</li>
						{/each}
					</ul>
				</Section>
			{/if}

			{#if running.length}
				<Section title="Running now">
					<ul class={box}>
						{#each running as r (r.id)}
							<li>
								<a href={link(`/executions/${r.id}`)} class={row}>
									<span class="grid w-4 place-items-center"><StateDot tone="busy" /></span>
									<span class="min-w-0 flex-1">
										<span class="block truncate text-sm font-medium">
											{commands.get(r.id) ?? runName(r)}
										</span>
										<span class="block truncate text-xs text-muted-foreground">
											On {names(r.hosts)}{runBy(r) ? `, by ${runBy(r)}` : ''}
										</span>
									</span>
									<span class="shrink-0 text-sm tabular-nums">
										{counting(clock - Date.parse(r.started))}
									</span>
									{@render arrow()}
								</a>
							</li>
						{/each}
					</ul>
				</Section>
			{/if}

			<Section title="Every day">
				<div class="grid gap-3 sm:grid-cols-2 xl:grid-cols-3">
					<PlaceCard {...of('/hosts')} count={hosts.length} states={hostStates} />
					<PlaceCard {...of('/tasks')} count={fleet.tasks!.length} states={taskStates} />
					<PlaceCard
						{...of('/executions')}
						count={today.length}
						states={runStates}
						none="in the last 24 hours"
					/>
					<PlaceCard
						{...of('/approvals')}
						count={fleet.waiting.length}
						states={[{ tone: 'busy', label: 'waiting' }]}
						none="waiting"
					/>
					<PlaceCard
						{...of('/schedules')}
						count={schedules?.length}
						states={next[0] ? [{ tone: 'off', label: `next ${until(next[0].next!, clock)}` }] : []}
					/>
				</div>
			</Section>
			<Section title="What they use">
				<div class="grid gap-3 sm:grid-cols-2 xl:grid-cols-4">
					<PlaceCard {...of('/modules')} brief count={modules} />
					{#if keepsVault()}<PlaceCard
							{...of('/vault')}
							brief
							count={secrets?.length}
							states={endings}
						/>{/if}
				</div>
			</Section>
			{#if runs.length}
				<Section title="Last executions" href={link('/executions')} more="All">
					<RunList runs={runs.slice(0, 5)} />
				</Section>
			{:else if isAdmin()}
				<Section title="Last executions">
					<div
						class="flex flex-wrap items-center gap-x-6 gap-y-4 rounded-xl border border-dashed p-5"
					>
						<p class="min-w-56 flex-1 text-sm text-pretty text-muted-foreground">
							Nothing has run here yet. Start with a command that only looks: it also reads the
							system, the memory and the disk of each host.
						</p>
						<Button variant="outline" onclick={() => ask({ command: 'uptime', hosts: ['all'] })}>
							<Play data-icon="inline-start" /> Try with uptime
						</Button>
					</div>
				</Section>
			{/if}
		</div>
	{/if}
</Page>

{#snippet waiting()}
	<div class="grid gap-3 sm:grid-cols-2 xl:grid-cols-3" aria-hidden="true">
		{#each [1, 2, 3] as i (i)}<Skeleton class="h-32 rounded-lg" />{/each}
	</div>
	<p class="sr-only" role="status">Loading</p>
{/snippet}

{#snippet begin()}
	<section
		class="grid items-center gap-x-10 gap-y-6 rounded-xl border bg-card p-5 sm:p-8 md:grid-cols-[minmax(0,42rem)_1fr]"
		aria-labelledby="begin"
	>
		<div class="min-w-0">
			<Mascot pose="waving" class="mb-5 w-24 md:hidden" />
			<h2 id="begin" class="text-xl font-semibold tracking-tight text-balance">
				Start with your first server
			</h2>
			<p class="mt-2 max-w-prose text-[15px] text-pretty text-muted-foreground">
				Say its address and how you get into it. Nothing is installed there: capiops uses the SSH
				that it already has.
			</p>
			{#if isAdmin()}
				<div class="mt-6">
					<Button href={link('/hosts/new')}><Plus data-icon="inline-start" /> Add a host</Button>
				</div>
				<p class="mt-7 mb-2 text-[13px] text-muted-foreground">Or in the terminal:</p>
				<CommandLine command="cops host create web1 192.0.2.10 --user root" />
			{:else}
				<p class="mt-4 text-sm">Who is an admin of this project can add it.</p>
			{/if}
		</div>
		<Mascot pose="waving" class="mx-auto w-36 max-md:hidden" />
	</section>
{/snippet}
