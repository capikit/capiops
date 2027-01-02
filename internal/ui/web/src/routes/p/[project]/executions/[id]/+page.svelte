<script lang="ts">
	import { guides } from '#lib/guide.svelte.js';
	import { untrack } from 'svelte';
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import KeyRound from '@lucide/svelte/icons/key-round';
	import { api, ApiError, follow, get, message, waitsAs, withVault } from '#lib/api.js';
	import { endOf, hasMore, inOrder, tally, verdict, type End } from '#lib/execution.js';
	import { here, link } from '#lib/here.js';
	import { canRun, fleet } from '#lib/fleet.svelte.js';
	import { many, runName, when } from '#lib/format.js';
	import { unfinished } from '#lib/history.js';
	import { ask, checks, commands, isAdmin, isOperator, session } from '#lib/session.svelte.js';
	import type { Began, Event, Run, Task } from '#lib/types.js';
	import { t } from '#lib/i18n/text.js';
	import { said } from '#lib/i18n/said.js';
	import * as Alert from '#lib/components/ui/alert/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Skeleton } from '#lib/components/ui/skeleton/index.js';
	import { Spinner } from '#lib/components/ui/spinner/index.js';
	import ExecutionFacts from '#lib/components/ExecutionFacts.svelte';
	import ExecutionHost from '#lib/components/ExecutionHost.svelte';
	import { inWords } from '#lib/light.js';
	import LoadFailed from '#lib/components/LoadFailed.svelte';
	import Nothing from '#lib/components/Nothing.svelte';
	import Output from '#lib/components/Output.svelte';
	import Page from '#lib/components/Page.svelte';
	import Problem from '#lib/components/Problem.svelte';

	const id = $derived(Number(page.params.id));
	/** The one that this check is about, when it came from there. */
	const request = $derived(Number(page.url.searchParams.get('approval')) || 0);
	let run = $state<Run>();
	let events = $state<Record<string, Event[]>>({});
	let doing = $state<Record<string, Began & { at: number }>>({});
	/** Its hosts, in the order that they had when the page was opened. */
	let order = $state<string[]>([]);
	/** The events that already were there have come. */
	let ready = $state(false);
	let clock = $state(Date.now());
	let opened = $state<Record<string, boolean>>({});
	let only = $state<End>();
	let failed = $state(''); // to load
	let missing = $state(false);
	let error = $state(''); // of a button
	let busy = $state(false);
	let again = $state(0);
	let behind = $state(true);

	$effect(() => {
		const n = id;
		void again;
		const stop = new AbortController();
		// What the list knows of it comes at once, and the rest in a moment.
		const known = untrack(() => fleet.runs?.find((r) => r.id === n));
		run = known;
		order = known ? inOrder(known) : [];
		events = {};
		doing = {};
		opened = {};
		only = undefined;
		ready = busy = missing = false;
		failed = error = '';
		(async () => {
			try {
				const first = await get<Run>(here(`/runs/${n}`));
				if (stop.signal.aborted) return;
				run = first;
				order = inOrder(first);
				const live = first.state === 'running';
				ready = live;
				// What has ended is shown all at once, and not line by line.
				const past: Record<string, Event[]> = {};
				const last = await follow(
					n,
					(e) => {
						if (e.stopped) return;
						if (live) events[e.host] = [...(events[e.host] ?? []), e];
						else (past[e.host] ??= []).push(e);
					},
					stop.signal,
					(b) => {
						clock = Date.now();
						doing[b.host] = { ...b, at: clock - b.for_ns / 1e6 };
					}
				);
				if (!live) events = past;
				run = last;
				ready = true;
			} catch (e) {
				if (stop.signal.aborted) return;
				missing = e instanceof ApiError && e.code === 'not_found';
				if (!missing) failed = message(e);
			}
		})();
		return () => stop.abort();
	});

	// How long the step at work is taking.
	$effect(() => {
		if (run?.state !== 'running') return;
		const timer = setInterval(() => (clock = Date.now()), 1000);
		return () => clearInterval(timer);
	});
	// The step can begin here before the end of the one before it arrives.
	const now = (host: string) =>
		run?.state === 'running' && doing[host]?.before === (events[host] ?? []).length
			? doing[host]
			: undefined;

	const isCommand = $derived(run?.task === 'exec');
	const end = $derived(
		Object.fromEntries(
			(run?.hosts ?? []).map((h) => [h, endOf(run!, h, events[h] ?? [], now(h))])
		) as Record<string, End>
	);
	const n = $derived(tally(Object.values(end)));
	const result = $derived(run && verdict(run, n));
	const shown = $derived(order.filter((h) => !only || !n[only] || end[h] === only));

	// What matters opens by itself: what failed, up to some, and all when they are few.
	const FEW = 5;
	$effect(() => {
		if (!ready || !run) return;
		const few = run.hosts.length <= (isCommand ? FEW : 3);
		const bad = order.filter((h) => end[h] === 'failed');
		untrack(() => {
			if (few) for (const h of order) opened[h] ??= true;
			let left = FEW - bad.filter((h) => opened[h] !== undefined).length;
			for (const h of bad) if (left > 0 && opened[h] === undefined) ((opened[h] = true), left--);
		});
	});
	const folds = $derived(shown.filter((h) => run && hasMore(run, h, events[h] ?? [], now(h))));
	const anyOpen = $derived(folds.some((h) => opened[h]));

	const flat = $derived(Object.values(events).flat());
	const hidden = $derived(flat.some((e) => e.no_output));
	const kept = $derived(flat.some((e) => e.sealed));
	const traced = $derived(flat.some((e) => e.trace || e.way));

	async function unlock() {
		if (await new Promise<boolean>((done) => (session.unlock = done))) again++;
	}

	// The text of a command, unless a part of it is missing.
	const command = $derived.by(() => {
		const name = flat[0]?.result?.name ?? '';
		return commands.get(id) ?? (isCommand && !/\*\*\*|…$/.test(name) ? name : '');
	});
	const name = $derived(run ? (isCommand && command) || runName(run) : t('Execution {id}', { id }));
	const LONG = 80;
	const long = $derived(isCommand && (name.length > LONG || name.includes('\n')));

	const allowed = (hosts?: string[]) =>
		isAdmin() || (fleet.tasks ?? []).some((t) => t.name === run?.task && canRun(t, hosts));
	const canRepeat = $derived(!!run && allowed(run.hosts));
	// Of this execution, which can be older than the last one of the task.
	const left = $derived(unfinished(run));

	async function repeat(only?: string[]) {
		error = '';
		try {
			let task: Task | undefined;
			if (!isCommand) {
				task = (await get<Task[]>(here('/tasks'))).find((t) => t.name === run?.task && !t.error);
				if (!task) return (error = t('This task does not exist anymore, or has a mistake.'));
			}
			let about: string | undefined;
			if (only) {
				about = t('Only on the hosts that did not get to the end of execution #{id}.', { id });
				if (Object.keys(task?.vars ?? {}).length)
					about += ' ' + t('The variables of that time are not repeated.');
			}
			// A schedule that was missed has what it asks for, like groups, and not hosts.
			const old = run?.state !== 'missed';
			ask({ task, hosts: only ?? run?.hosts, command, old, about });
		} catch (e) {
			error = message(e);
		}
	}

	async function cancel() {
		busy = true;
		try {
			await api('POST', here(`/runs/${id}/cancel`));
		} catch (e) {
			error = message(e);
			busy = false;
		}
	}

	async function apply() {
		const request = checks.get(id);
		if (!request) return;
		busy = true;
		error = '';
		try {
			const started = await withVault(() =>
				api<{ id: number }>('POST', here('/runs'), { ...request, check: false })
			);
			if (started) await goto(link(`/executions/${started.id}`));
		} catch (e) {
			const waits = waitsAs(e);
			if (waits) return await goto(link(`/approvals/${waits}`));
			error = message(e);
		} finally {
			busy = false;
		}
	}
</script>

<Page
	title={long ? name.split('\n')[0].slice(0, LONG) + '…' : name}
	back={link(request ? `/approvals/${request}` : '/executions')}
	section={request ? t('Request {id}', { id: request }) : undefined}
	actions={run ? state : undefined}
	tools={run ? tools : undefined}
>
	{#if missing}
		<Nothing
			pose="oops"
			title={t('There is no execution with this number')}
			text={t('The oldest ones leave the history.')}
		>
			<Button variant="outline" href={link('/executions')}>{t('See the executions')}</Button>
		</Nothing>
	{:else}
		<div class="flex flex-col gap-6">
			<LoadFailed text={failed} retry={() => again++} />
			{#if error}<Problem text={error} />{/if}
			{#if run}
				<ExecutionFacts {run} {n} {clock} bind:only />
				{#if long}<Output text={name} />{/if}
				{#if run.state === 'missed'}
					<Alert.Root>
						<Alert.Title>{t('Nothing ran at {when}', { when: when(run.started) })}</Alert.Title>
						<Alert.Description class="wrap-anywhere">{said(run.note ?? '')}</Alert.Description>
					</Alert.Root>
				{:else}
					{#if run.summary?.unsaved}
						<Alert.Root>
							<Alert.Title>{t('Not all that ran is here')}</Alert.Title>
							<Alert.Description>
								{t(
									'{results} could not be saved, as with a full disk. How each host ended is right.',
									{ results: many(run.summary.unsaved, 'result') }
								)}
							</Alert.Description>
						</Alert.Root>
					{/if}
					{#if hidden}
						<Alert.Root>
							<KeyRound />
							<Alert.Title>
								{kept
									? t('The output of the commands is in the vault')
									: t('The output was not saved')}
							</Alert.Title>
							<Alert.Description>
								{#if !kept}
									{t(
										'The vault was not open at the time. It only showed up where the execution started.'
									)}
								{:else if isAdmin('all')}
									<Button variant="outline" size="sm" class="mt-2" onclick={unlock}>
										{t('Open the vault')}
									</Button>
								{:else}
									{t('An admin of all projects has to open it.')}
								{/if}
							</Alert.Description>
						</Alert.Root>
					{/if}
					<section aria-labelledby="hosts">
						<div class="mb-2.5 flex min-h-8 flex-wrap items-center gap-2">
							<h2 id="hosts" class="mr-auto text-base font-semibold">
								{shown.length < order.length
									? t('{n} of {hosts}', { n: shown.length, hosts: many(order.length, 'host') })
									: many(order.length, 'host')}
							</h2>
							{#if traced}
								<Button variant="ghost" size="sm" onclick={() => (behind = !behind)}>
									{behind ? t('Hide the commands') : t('Show the commands')}
								</Button>
							{/if}
							{#if ready && folds.length > 1}
								<Button
									variant="ghost"
									size="sm"
									onclick={() => {
										const to = !anyOpen;
										for (const h of shown) opened[h] = to;
									}}
								>
									{anyOpen ? t('Close all') : t('Open all')}
								</Button>
							{/if}
						</div>
						{#if ready}
							<ul class="divide-y overflow-hidden rounded-xl bg-card">
								{#each shown as host (host)}
									<ExecutionHost
										{run}
										{host}
										events={events[host] ?? []}
										end={end[host]}
										at={now(host)}
										{clock}
										open={!!opened[host]}
										onopen={(o) => (opened[host] = o)}
										alone={order.length === 1}
										{behind}
									/>
								{/each}
							</ul>
						{:else if !failed}
							<div class="divide-y rounded-xl bg-card" aria-hidden="true">
								{#each order.slice(0, 12) as h (h)}
									<div class="flex h-12 items-center gap-6 px-4">
										<Skeleton class="h-4 w-24 bg-accent" /><Skeleton
											class="h-1.5 max-w-md flex-1 bg-accent"
										/>
									</div>
								{/each}
							</div>
						{/if}
					</section>
				{/if}
			{:else if !failed}
				<Skeleton class="h-36 rounded-xl" />
				<Skeleton class="h-48 rounded-xl" />
				<p class="sr-only" role="status">{t('Loading')}</p>
			{/if}
		</div>
	{/if}
</Page>

{#snippet state()}
	{#if result}
		<p class="text-[15px]" aria-live="polite">
			<span class={inWords[result.tone]}>{result.text}</span>{#if run?.check}<span
					class="text-muted-foreground"
				>
					, {t('check only, nothing was changed')}
				</span>{/if}
		</p>
	{/if}
{/snippet}

{#snippet repeatAll(main: boolean)}
	<Button variant={main && !guides() ? 'default' : 'outline'} onclick={() => repeat()}>
		{run?.state === 'missed' ? t('Run now') : main ? t('Run again') : t('Run again on all')}
	</Button>
{/snippet}

{#snippet tools()}
	{#if run?.state === 'running'}
		{#if isAdmin() || (isOperator() && run.by === session.me?.name)}
			<Button variant="outline" onclick={cancel} disabled={busy}>
				{#if busy}<Spinner data-icon="inline-start" /> {t('Stopping')}{:else}{t('Stop')}{/if}
			</Button>
		{/if}
	{:else if run && request}
		<Button href={link(`/approvals/${request}`)}>{t('Back to the request')}</Button>
	{:else if run?.check && checks.has(id) && n.changed && !n.failed}
		<Button onclick={apply} disabled={busy}>
			{t('Apply on {hosts}', { hosts: many(run.hosts.length, 'host') })}
		</Button>
		{#if canRepeat}{@render repeatAll(false)}{/if}
	{:else if left.length && allowed(left)}
		<Button onclick={() => repeat(left)}>
			{n.failed ? t('Run again where it failed') : t('Run again where it stopped')}
		</Button>
		{#if canRepeat}{@render repeatAll(false)}{/if}
	{:else if canRepeat}
		{@render repeatAll(true)}
	{/if}
{/snippet}
