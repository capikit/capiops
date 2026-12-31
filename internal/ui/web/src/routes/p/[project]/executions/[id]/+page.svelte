<script lang="ts">
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import ChevronDown from '@lucide/svelte/icons/chevron-down';
	import { api, follow, get, message, waitsAs, withVault } from '#lib/api.js';
	import { cut } from '#lib/audit.js';
	import { here, link } from '#lib/here.js';
	import { canRun, fleet } from '#lib/fleet.svelte.js';
	import { colors, many, outcome, runBy, runName, took, when, words } from '#lib/format.js';
	import { unfinished } from '#lib/history.js';
	import { ask, checks, commands, isAdmin, isOperator, session } from '#lib/session.svelte.js';
	import type { Began, Event, Run, Task } from '#lib/types.js';
	import { Badge } from '#lib/components/ui/badge/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import Page from '#lib/components/Page.svelte';
	import Problem from '#lib/components/Problem.svelte';

	const id = $derived(Number(page.params.id));
	/** The one that this check is about, when it came from there. */
	const request = $derived(Number(page.url.searchParams.get('approval')) || 0);
	let run = $state<Run>();
	let events = $state<Record<string, Event[]>>({});
	let doing = $state<Record<string, Began & { at: number }>>({});
	let clock = $state(Date.now());
	let folded = $state<Record<string, boolean>>({});
	let onlyFailed = $state(false);
	let error = $state('');
	let busy = $state(false);
	let again = $state(0);
	let behind = $state(true);

	$effect(() => {
		const n = id;
		void again;
		const stop = new AbortController();
		run = undefined;
		events = {};
		doing = {};
		folded = {};
		onlyFailed = busy = false;
		error = '';
		(async () => {
			try {
				const first = await get<Run>(here(`/runs/${n}`));
				if (stop.signal.aborted) return;
				run = first;
				const last = await follow(
					n,
					(e) => (events[e.host] = [...(events[e.host] ?? []), e]),
					stop.signal,
					(b) => {
						clock = Date.now();
						doing[b.host] = { ...b, at: clock - b.for_ns / 1e6 };
					}
				);
				run = last;
			} catch (e) {
				if (!stop.signal.aborted) error = message(e);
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
	const word = $derived(words(run?.check ?? false));
	const failed = (host: string) =>
		(events[host] ?? []).some((e) => e.error || e.result?.status === 'failed');
	const failures = $derived((run?.hosts ?? []).filter(failed).length);
	const shown = $derived((run?.hosts ?? []).filter((h) => !onlyFailed || failed(h)));
	const nothing = $derived(
		!!run?.check &&
			!failures &&
			Object.values(events)
				.flat()
				.every((e) => e.result?.status === 'ok' || e.result?.status === 'skipped')
	);
	// What matters is open by itself: a failure, a command, few hosts.
	const isOpen = (host: string) =>
		!(folded[host] ?? !(failed(host) || isCommand || (run?.hosts.length ?? 0) <= 3));

	function progress(host: string) {
		const mine = events[host] ?? [];
		if (mine.some((e) => e.error)) return 'failed';
		if (failed(host))
			return `failed at step ${mine.findIndex((e) => e.result?.status === 'failed') + 1}`;
		const end = run?.summary?.hosts.find((h) => h.host === host);
		if (end?.failed) return 'failed';
		if (end?.not_run) return 'not run';
		if (end && isCommand) return took(end.took_ns);
		if (end) {
			const n = mine.filter((e) => e.result?.status === 'changed').length;
			if (!n && mine.some((e) => e.result?.status === 'ran')) return 'ok';
			if (!n && mine.some((e) => e.result?.status === 'unknown')) return 'would run';
			if (!n) return run?.check ? 'nothing would change' : 'nothing changed';
			return run?.check ? `${n} would change` : `${n} changed`;
		}
		if (run?.state === 'lost') return 'stopped';
		return mine.length
			? `step ${Math.min(mine.length + 1, run!.steps)} of ${run!.steps}`
			: run!.steps > 1
				? `step 1 of ${run!.steps}`
				: 'running';
	}

	const hidden = $derived(
		Object.values(events)
			.flat()
			.some((e) => e.no_output)
	);
	const kept = $derived(
		Object.values(events)
			.flat()
			.some((e) => e.sealed)
	);

	async function unlock() {
		if (await new Promise<boolean>((done) => (session.unlock = done))) again++;
	}

	const traced = $derived(
		Object.values(events)
			.flat()
			.some((e) => e.trace || e.way)
	);
	// The text of a command, unless a part of it is missing.
	const command = $derived.by(() => {
		const name = Object.values(events).flat()[0]?.result?.name ?? '';
		return commands.get(id) ?? (isCommand && !/\*\*\*|…$/.test(name) ? name : '');
	});

	const allowed = (hosts?: string[]) =>
		isAdmin() || (fleet.tasks ?? []).some((t) => t.name === run?.task && canRun(t, hosts));
	const canRepeat = $derived(allowed(run?.hosts));
	// Of this execution, which can be older than the last one of the task.
	const left = $derived(unfinished(run));

	async function repeat(only?: string[]) {
		error = '';
		try {
			let task: Task | undefined;
			if (!isCommand) {
				task = (await get<Task[]>(here('/tasks'))).find((t) => t.name === run?.task && !t.error);
				if (!task) return (error = 'This task does not exist anymore, or has a mistake.');
			}
			let about: string | undefined;
			if (only) {
				about = `Only on the hosts that failed or did not run in execution #${id}.`;
				if (Object.keys(task?.vars ?? {}).length)
					about += ' The variables of that time are not repeated.';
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
	title={run ? runName(run) : `Execution ${id}`}
	about={run
		? `#${run.id} · ${when(run.started)} · ${outcome(run).text}${run.summary ? ' in ' + took(run.summary.took_ns) : ''}${runBy(run) ? ' · by ' + runBy(run) : ''}`
		: undefined}
	back={link(request ? `/approvals/${request}` : '/executions')}
	bar={run ? bar : undefined}
>
	{#snippet actions()}
		{#if run?.check}<Badge variant="secondary" class="mt-2">check only</Badge>{/if}
	{/snippet}
	<Problem text={error} />
	{#if hidden}
		<div class="mb-3 flex flex-wrap items-center gap-3 rounded-md border px-3 py-2 text-sm">
			{#if kept}
				<p class="flex-1">The output of the commands is in the vault.</p>
				{#if isAdmin('all')}
					<Button variant="outline" size="sm" onclick={unlock}>Open the vault</Button>
				{:else}
					<p>An admin of all projects has to open it.</p>
				{/if}
			{:else}
				<p>
					The output was not saved, because the vault was not open at the time. It only showed up
					where the execution started.
				</p>
			{/if}
		</div>
	{/if}
	{#if nothing && run?.state === 'ended'}
		<p class="mb-3 rounded-md border px-3 py-2 text-sm">
			Nothing to change: everything is already as you asked.
		</p>
	{/if}
	{#if traced || (failures && run && run.hosts.length > 1)}
		<div class="mb-3 flex flex-wrap gap-2">
			{#if failures && run && run.hosts.length > 1}
				<Button
					variant="outline"
					size="sm"
					aria-pressed={onlyFailed}
					onclick={() => (onlyFailed = !onlyFailed)}
				>
					{onlyFailed ? 'Show all' : `Show only failed (${failures})`}
				</Button>
			{/if}
			{#if traced}
				<Button variant="outline" size="sm" onclick={() => (behind = !behind)}>
					{behind ? 'Hide the commands' : 'Show the commands'}
				</Button>
			{/if}
		</div>
	{/if}
	{#if run?.state === 'missed'}
		<p class="rounded-md border px-3 py-2 text-sm wrap-anywhere">
			Nothing ran at {when(run.started)}: {run.note}
		</p>
	{/if}
	<ul class="divide-y rounded-lg border bg-card {run?.state === 'missed' ? 'hidden' : ''}">
		{#each shown as host (host)}
			{const mine = $derived(events[host] ?? [])}
			{const bad = $derived(failed(host))}
			{const at = $derived(now(host))}
			<li>
				<button
					type="button"
					aria-expanded={isOpen(host)}
					onclick={() => (folded[host] = isOpen(host))}
					class="grid min-h-14 w-full grid-cols-[1fr_auto] items-center gap-x-3 gap-y-2 px-3 py-3 text-left hover:bg-accent md:grid-cols-[10rem_1fr_9rem_auto]"
				>
					<span class="truncate font-medium">{host}</span>
					<span
						class="text-right text-sm md:order-3 {bad
							? 'font-medium text-destructive'
							: 'text-muted-foreground'}"
					>
						{progress(host)}
					</span>
					<span class="col-span-2 flex gap-1 md:order-2 md:col-span-1" aria-hidden="true">
						{#each mine as e (e.id)}
							<span
								class="h-2 flex-1 rounded-sm {e.result
									? colors[e.result.status]
									: 'bg-destructive'}"
							></span>
						{/each}
						{#if run?.state === 'running' || bad}
							{#each { length: Math.max(0, (run?.steps ?? 0) - mine.length) } as _, i (i)}
								<span class="h-2 flex-1 rounded-sm bg-todo"></span>
							{/each}
						{/if}
					</span>
					<ChevronDown
						class="hidden size-4 text-muted-foreground transition-transform md:order-4 md:block {isOpen(
							host
						)
							? 'rotate-180'
							: ''}"
					/>
				</button>
				{#if isOpen(host)}
					<ol class="space-y-3 px-3 pt-1 pb-4">
						{#each mine as e (e.id)}
							<li class="text-sm">
								{@render told(e.way)}
								{#if e.result}
									{const r = $derived(e.result)}
									{#if isCommand}
										<p class="font-mono text-xs break-words text-muted-foreground">$ {r.name}</p>
									{:else}
										<div
											class="grid grid-cols-[auto_minmax(0,1fr)_auto] gap-x-2 md:grid-cols-[auto_5.5rem_minmax(0,1fr)_minmax(0,1.2fr)_6.5rem]"
										>
											<span
												class="mt-1.5 size-2 shrink-0 rounded-sm {colors[r.status]}"
												aria-hidden="true"
											></span>
											<span class="contents max-md:block max-md:min-w-0">
												<span class="text-muted-foreground">{r.module}</span>
												<span class="wrap-anywhere">{r.name === r.module ? '' : r.name}</span>
											</span>
											<span
												class="wrap-anywhere max-md:order-last max-md:col-span-2 max-md:col-start-2 {r.status ===
												'failed'
													? 'text-destructive'
													: 'text-muted-foreground'}"
											>
												{r.detail}
											</span>
											<span
												class="text-right {r.status === 'failed'
													? 'font-medium text-destructive'
													: r.status === 'changed'
														? 'text-changed'
														: 'text-muted-foreground'}"
											>
												{word[r.status]}
											</span>
										</div>
									{/if}
									{@render told(e.trace)}
									{#if r.output}
										<pre
											class="mt-1 max-h-96 overflow-auto rounded-md bg-muted px-3 py-2 font-mono text-xs leading-relaxed break-words whitespace-pre-wrap">{r.output}</pre>
									{:else if isCommand && !e.no_output}
										<p class="text-muted-foreground">Ended without writing anything.</p>
									{/if}
								{:else}
									<p class="break-words text-destructive">{e.error}</p>
								{/if}
							</li>
						{/each}
						{#if at}
							<li class="flex gap-2 text-sm text-muted-foreground">
								<span class="min-w-0 flex-1 wrap-anywhere">
									{isCommand ? 'Running' : `Now: ${at.name}`}
								</span>
								{#if clock - at.at >= 1000}
									<span class="tabular-nums">{Math.floor((clock - at.at) / 1000)}s</span>
								{/if}
							</li>
						{:else if !mine.length}
							<li class="text-sm text-muted-foreground">
								{run?.state === 'running'
									? 'Waiting for the first answer.'
									: run?.summary?.hosts.some((h) => h.host === host && h.not_run)
										? 'Nothing was done here: a host of an earlier batch failed.'
										: 'No answer.'}
							</li>
						{/if}
					</ol>
				{/if}
			</li>
		{/each}
	</ul>
	{#if run?.approval}
		<p class="mt-3 text-sm">
			Approved by {run.approved_by || 'the owner'}, in the
			<a
				href={link(`/approvals/${run.approval}`)}
				class="underline underline-offset-4 hover:text-muted-foreground"
			>
				request #{run.approval}
			</a>
		</p>
	{/if}
	{#if run?.files?.length}
		<p class="mt-3 text-xs wrap-anywhere text-muted-foreground">
			Made of
			{#each run.files as f, i (f.file + f.mark)}{i ? ', ' : ''}{f.file}
				<span class="font-mono" title={f.mark}>{cut(f.mark)}</span>{/each}
		</p>
	{/if}
</Page>

{#snippet told(texts?: string[])}
	{#if texts && behind}
		<pre
			class="my-1 border-l-2 pl-3 font-mono text-xs leading-relaxed wrap-anywhere whitespace-pre-wrap text-muted-foreground">{texts.join(
				'\n'
			)}</pre>
	{/if}
{/snippet}

{#snippet bar()}
	{#if run?.state === 'running'}
		{#if isAdmin() || (isOperator() && run.by === session.me?.name)}
			<Button variant="outline" onclick={cancel} disabled={busy}>
				{busy ? 'Stopping' : 'Stop'}
			</Button>
		{/if}
	{:else if run && request}
		<Button href={link(`/approvals/${request}`)}>Back to the request</Button>
	{:else if run}
		{#if !isCommand}
			<Button variant="outline" href={link(`/tasks/${encodeURIComponent(run.task)}`)}>
				See the task
			</Button>
		{/if}
		{#if canRepeat}<Button variant="outline" onclick={() => repeat()}>
				{run.state === 'missed' ? 'Run now' : 'Run again'}
			</Button>{/if}
		{#if left.length && allowed(left)}
			<Button variant="outline" onclick={() => repeat(left)}>Run again where it failed</Button>
		{/if}
		{#if run.check && checks.has(id) && !nothing && !failures}
			<Button onclick={apply} disabled={busy}>
				Apply on {many(run.hosts.length, 'host')}
			</Button>
		{/if}
	{/if}
{/snippet}
