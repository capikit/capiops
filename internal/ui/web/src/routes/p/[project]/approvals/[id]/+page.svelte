<script lang="ts">
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import CircleAlert from '@lucide/svelte/icons/circle-alert';
	import { api, ApiError, get, message, withVault } from '#lib/api.js';
	import {
		askedBy,
		canApprove,
		checkOf,
		filesSince,
		isMine,
		keepCheck,
		lastTime,
		stateOf,
		taskFiles,
		whatOf,
		wouldDo,
		wouldDoAll
	} from '#lib/approval.js';
	import { cut } from '#lib/audit.js';
	import { fleet, readRuns } from '#lib/fleet.svelte.js';
	import { ago, many, when } from '#lib/format.js';
	import { called } from '#lib/people.js';
	import { here, link, project } from '#lib/here.js';
	import { names, until } from '#lib/overview.js';
	import { isAdmin, isOperator, session } from '#lib/session.svelte.js';
	import { timesText } from '#lib/times.js';
	import type { Approval, File, HostSummary, Run, Schedule } from '#lib/types.js';
	import Rich from '#lib/i18n/Rich.svelte';
	import { t } from '#lib/i18n/text.js';
	import { said as fromServer } from '#lib/i18n/said.js';
	import * as Alert from '#lib/components/ui/alert/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import { Skeleton } from '#lib/components/ui/skeleton/index.js';
	import { Spinner } from '#lib/components/ui/spinner/index.js';
	import Confirm from '#lib/components/Confirm.svelte';
	import FormField from '#lib/components/FormField.svelte';
	import { inWords } from '#lib/light.js';
	import LoadFailed from '#lib/components/LoadFailed.svelte';
	import Nothing from '#lib/components/Nothing.svelte';
	import Page from '#lib/components/Page.svelte';
	import Panel from '#lib/components/Panel.svelte';
	import Problem from '#lib/components/Problem.svelte';
	import Section from '#lib/components/Section.svelte';

	// In the order that somebody decides: who asks and why, what would run, where
	// and with which changes, what is not as before, and only then the answer.
	const id = $derived(Number(page.params.id));
	const route = $derived(here(`/approvals/${id}`));
	let a = $state<Approval>();
	let failed = $state(''); // to load
	let missing = $state(false);
	let error = $state(''); // of an answer
	let refuseError = $state('');
	let busy = $state(false);
	let sure = $state(false);
	let refusing = $state(false);
	let reason = $state('');

	const load = () =>
		get<Approval>(route).then(
			(x) => ((a = x), (failed = '')),
			(e) => {
				missing = e instanceof ApiError && e.code === 'not_found';
				if (!missing) failed = message(e);
			}
		);
	$effect(() => {
		void fleet.waiting; // somebody else can answer it
		load();
	});

	const waits = $derived(a?.state === 'waiting');
	const mine = $derived(!!a && isMine(a, session.me));
	const can = $derived(!!a && canApprove(a, session.me, isAdmin()));
	const answers = $derived(waits && (isAdmin() || (mine && isOperator())));
	const said = $derived.by(() => {
		if (!a || a.state === 'waiting' || a.state === 'approved') return '';
		if (a.state === 'expired') return t('Nobody answered in a day. It has to be asked again.');
		if (a.state === 'outdated')
			return t('Nothing ran, and it has to be asked again: {reason}.', {
				reason: fromServer(a.note ?? '')
			});
		return a.note || t('No reason was given.');
	});

	const answered = (a: Approval) => {
		const name = called(a.decided_by ?? '');
		if (a.state === 'refused')
			return name ? t('Refused by {name}', { name }) : t('Refused by the owner');
		return name ? t('Taken back by {name}', { name }) : t('Taken back by the owner');
	};

	// What would run is only known while it waits: later, the files are others.
	const task = $derived(
		waits && !a?.command ? fleet.tasks?.find((t) => t.name === a?.task) : undefined
	);
	let schedule = $state<Schedule>();
	/** The last time of this task. Null when it never ran. */
	let before = $state<Run | null>();
	/** Its files that were changed after it was asked. */
	let stale = $state<string[]>([]);
	$effect(() => {
		if (!a || !waits) return;
		const x = a;
		if (x.schedule)
			get<Schedule[]>(here('/schedules')).then(
				(all) => (schedule = all.find((s) => s.name === x.schedule)),
				() => {}
			);
		if (x.command) return;
		get<Run[]>(here(`/runs?limit=50&task=${encodeURIComponent(x.task)}`)).then(
			(runs) => (before = lastTime(x, runs) ?? null),
			() => {}
		);
		Promise.all(
			taskFiles(x).map((f) =>
				get<File>(here('/files/' + f.file.split('/').map(encodeURIComponent).join('/'))).then(
					(now) => (now.mark === f.mark ? '' : f.file),
					(e) => (e instanceof ApiError && e.code === 'not_found' ? f.file : '')
				)
			)
		).then((all) => (stale = all.filter(Boolean)));
	});
	const since = $derived(a && before ? filesSince(a, before) : []);

	// The check stays here, and its page has each step.
	let check = $state<Run>();
	$effect(() => {
		const n = checkOf(project(), id);
		if (n && waits) watch(n);
	});
	async function watch(n: number) {
		const of = route;
		try {
			for (;;) {
				const r = await get<Run>(here(`/runs/${n}`));
				if (of !== route) return;
				if (r.check) check = r;
				if (r.state !== 'running') return;
				await new Promise((done) => setTimeout(done, 700));
			}
		} catch {
			check = undefined; // it left the history
		}
	}
	const checking = $derived(check?.state === 'running');
	const ends = $derived(
		Object.fromEntries((check?.summary?.hosts ?? []).map((h) => [h.host, h])) as Record<
			string,
			HostSummary
		>
	);
	const changes = (h?: HostSummary) =>
		!check ? '' : checking ? t('checking') : h ? wouldDo(h) : t('the check failed');
	const colorOf = (h?: HostSummary) => {
		if (!check || checking) return 'text-muted-foreground';
		if (!h || h.failed) return 'text-destructive';
		return !h.not_run && (h.changed || h.ran)
			? 'font-medium text-changed'
			: 'text-muted-foreground';
	};
	const FEW = 10;
	let every = $state(false);
	let everyFile = $state(false);

	/** Gives what went wrong. After it, the request can be another one. */
	async function busily(what: () => Promise<unknown>) {
		busy = true;
		error = '';
		try {
			await what();
			return '';
		} catch (e) {
			return message(e);
		} finally {
			busy = false;
			readRuns();
			load();
		}
	}

	async function look() {
		error = await busily(async () => {
			const started = await withVault(() => api<{ id: number }>('POST', route + '/check'));
			if (!started) return;
			keepCheck(project(), id, started.id);
			await watch(started.id);
		});
	}
	async function approve() {
		sure = false; // the vault can ask for its password
		error = await busily(async () => {
			const started = await withVault(() => api<{ id: number }>('POST', route + '/approve'));
			if (started?.id) await goto(link(`/executions/${started.id}`));
		});
	}
	async function refuse() {
		refuseError = await busily(() => api('POST', route + '/refuse', { reason }));
		if (!refuseError) refusing = false;
	}
	const under = 'touch-area relative underline underline-offset-4';
</script>

{#snippet state()}
	{#if a}
		<p class={['text-[15px]', waits ? inWords.busy : inWords.off]} aria-live="polite">
			{waits ? t('Waits for approval') : stateOf(a)[0].toUpperCase() + stateOf(a).slice(1)}
		</p>
	{/if}
{/snippet}

<Page
	title={a ? whatOf(a) : t('Request {id}', { id })}
	back={link('/approvals')}
	actions={a ? state : undefined}
>
	{#if missing}
		<Nothing
			pose="oops"
			title={t('There is no request with this number')}
			text={t('The oldest ones go away.')}
		>
			<Button variant="outline" href={link('/approvals')}>{t('See the requests')}</Button>
		</Nothing>
	{:else}
		<div class="flex flex-col gap-7">
			<LoadFailed text={failed} retry={load} />
			{#if a}
				{#if said}
					<Alert.Root>
						<Alert.Title>
							{a.state === 'refused' || a.state === 'withdrawn' ? answered(a) : t('It did not run')}
						</Alert.Title>
						<Alert.Description class="wrap-anywhere">{said}</Alert.Description>
					</Alert.Root>
				{/if}
				{@render facts(a)}
				<!-- Side by side, so that the answer is seen with all that it is about. -->
				<div class={['grid items-start gap-7', (a.command || task) && 'lg:grid-cols-2']}>
					{#if a.command || task}
						<Section title={waits ? t('What would run') : t('What was asked')}>
							{#if a.command}
								<!-- Whole: who approves reads all of it. -->
								<pre
									class="rounded-xl bg-card px-4 py-3 font-mono text-xs leading-relaxed wrap-anywhere whitespace-pre-wrap">{a.command}</pre>
								{#if a.sudo}<p class="mt-2 text-sm text-muted-foreground">
										{t('As root, with sudo.')}
									</p>{/if}
							{:else if task}
								{@render steps(task.steps ?? [])}
							{/if}
						</Section>
					{/if}
					<div class="flex min-w-0 flex-col gap-7">
						{@render where(a)}
						{#if waits && !a.command}{@render changed()}{/if}
					</div>
				</div>
				{#if error}<Problem text={error} />{/if}
				{#if waits}{@render answer(a)}{/if}
			{:else if !failed}
				<Skeleton class="h-32 rounded-xl" />
				<div><Skeleton class="mb-2.5 h-5 w-28" /><Skeleton class="h-40 rounded-xl" /></div>
				<div><Skeleton class="mb-2.5 h-5 w-20" /><Skeleton class="h-28 rounded-xl" /></div>
				<p class="sr-only" role="status">{t('Loading')}</p>
			{/if}
		</div>
	{/if}
</Page>

{#snippet facts(a: Approval)}
	<div class="rounded-xl bg-card">
		<div class="border-b p-4">
			<p class="text-xs text-muted-foreground">{t('Why')}</p>
			<p class={['wrap-anywhere', a.reason ? 'text-[15px]' : 'text-sm text-muted-foreground']}>
				{a.reason || t('No reason was given.')}
			</p>
		</div>
		<dl
			class="flex flex-wrap gap-x-8 gap-y-3 p-4 text-sm *:min-w-0 [&_dd]:wrap-anywhere [&_dt]:text-xs [&_dt]:text-muted-foreground"
		>
			<div>
				<dt>{t('Asked by')}</dt>
				<dd>{askedBy(a)}</dd>
			</div>
			<div>
				<dt>{t('Asked')}</dt>
				<dd>{when(a.asked)} <span class="text-muted-foreground">{ago(a.asked)}</span></dd>
			</div>
			{#if waits}
				<div>
					<dt>{t('Until')}</dt>
					<dd>{when(a.until)} <span class="text-muted-foreground">{until(a.until)}</span></dd>
				</div>
			{:else if a.decided && a.state !== 'expired'}
				<div>
					<dt>{t('Answered by')}</dt>
					<dd>
						{called(a.decided_by ?? '') || t('the owner')}
						<span class="text-muted-foreground">{when(a.decided)}</span>
					</dd>
				</div>
			{/if}
			{#if a.schedule}
				<div>
					<dt>{t('Runs by itself')}</dt>
					<dd>
						{#if schedule}{timesText(schedule.when)},{/if}
						<a href={link('/schedules')} class={under}>
							{t('schedule {name}', { name: a.schedule })}
						</a>
					</dd>
				</div>
			{/if}
			{#if !a.command}
				<div>
					<dt>{t('Task')}</dt>
					<dd>
						<a href={link(`/tasks/${encodeURIComponent(a.task)}`)} class={under}>{a.task}</a>{a.sudo
							? t(', as root')
							: ''}
					</dd>
				</div>
			{/if}
			{#if a.vars?.length}
				<div>
					<dt>{t('Variables given, only the names')}</dt>
					<dd>{a.vars.join(', ')}</dd>
				</div>
			{/if}
			{#if a.run}
				<div>
					<dt>{t('Execution')}</dt>
					<dd><a href={link(`/executions/${a.run}`)} class={under}>#{a.run}</a></dd>
				</div>
			{/if}
			{#if a.files?.length}
				<div>
					<dt>{waits ? t('Runs only with these versions') : t('Version of the files')}</dt>
					<dd>
						{#each everyFile ? a.files : a.files.slice(0, 4) as f (f.file + f.mark)}
							<span class="mr-3 inline-block">
								{f.file}
								<code class="text-xs text-muted-foreground" title={f.mark}>{cut(f.mark)}</code>
							</span>
						{/each}
						{#if a.files.length > 4}
							<button
								type="button"
								class="{under} text-muted-foreground hover:text-foreground"
								onclick={() => (everyFile = !everyFile)}
							>
								{everyFile ? t('Show fewer') : t('and {n} more', { n: a.files.length - 4 })}
							</button>
						{/if}
					</dd>
				</div>
			{/if}
		</dl>
	</div>
{/snippet}

{#snippet steps(all: NonNullable<NonNullable<typeof task>['steps']>)}
	<ol class="divide-y overflow-hidden rounded-xl bg-card">
		{#each all as s, i (s.line)}
			<li class="flex min-h-11 items-start gap-3 px-4 py-2.5 text-sm">
				<span class="w-4 shrink-0 text-right text-muted-foreground tabular-nums">{i + 1}</span>
				<span class="min-w-0 flex-1">
					<span class="font-medium wrap-anywhere">{s.name || s.about || s.module}</span>
					<span class="ml-1 text-xs text-muted-foreground">{s.module}</span>
					{#if s.name && s.about}
						<code class="mt-0.5 block text-xs wrap-anywhere text-muted-foreground">{s.about}</code>
					{/if}
					{#if s.if}
						<span class="block text-xs wrap-anywhere text-muted-foreground">
							<Rich text={'only if {test}'}>{#snippet test()}<code>{s.if}</code>{/snippet}</Rich>
						</span>
					{/if}
					{#if s.here}
						<span class="block text-xs text-warning">
							{t('On this server, and not on the host')}
						</span>
					{/if}
				</span>
			</li>
		{/each}
	</ol>
{/snippet}

{#snippet where(a: Approval)}
	<Section title={many(a.hosts.length, 'host')}>
		<div class="overflow-hidden rounded-xl bg-card">
			<ul class="divide-y">
				{#each every ? a.hosts : a.hosts.slice(0, FEW) as h (h)}
					<li class="flex min-h-11 flex-wrap items-center gap-x-4 gap-y-0.5 px-4 py-2 text-sm">
						<span class="min-w-0 font-medium wrap-anywhere">{h}</span>
						{#if a.protected.includes(h)}
							<span class="text-[13px] text-muted-foreground">{t('protected')}</span>
						{/if}
						<span class={['ml-auto text-[13px]', colorOf(ends[h])]}>{changes(ends[h])}</span>
					</li>
				{/each}
			</ul>
			{#if a.hosts.length > FEW}
				<div class="border-t px-2 py-1.5">
					<Button variant="ghost" size="sm" onclick={() => (every = !every)}>
						{every ? t('Show fewer') : t('Show {n} more', { n: a.hosts.length - FEW })}
					</Button>
				</div>
			{/if}
			{#if waits}
				<div class="flex flex-wrap items-center gap-x-4 gap-y-3 border-t bg-muted/50 px-4 py-3">
					<p class="min-w-52 flex-1 text-sm" aria-live="polite">
						{#if a.command}
							{t('A command cannot be tried before: read it above.')}
						{:else if checking}
							{t('Looking at the hosts, without changing them.')}
						{:else if check}
							{check.summary ? wouldDoAll(check.summary.hosts) : t('The check did not end well.')}
							<span class="text-muted-foreground">
								{t('You looked {ago}.', { ago: ago(check.started) })}
							</span>
						{:else if isAdmin()}
							{t('You have not looked yet at what it would change.')}
						{:else}
							{t('An admin can look at what it would change.')}
						{/if}
					</p>
					{#if isAdmin() && !a.command}
						<div class="flex flex-wrap gap-2.5">
							{#if check && !checking}
								<Button variant="outline" href={link(`/executions/${check.id}?approval=${id}`)}>
									{t('See each step')}
								</Button>
							{/if}
							<Button variant="outline" disabled={busy} onclick={look}>
								{#if checking}<Spinner data-icon="inline-start" />{/if}
								{check && !checking ? t('Look again') : t('See what would change')}
							</Button>
						</div>
					{/if}
				</div>
			{/if}
		</div>
	</Section>
{/snippet}

{#snippet changed()}
	{#if stale.length}
		<Alert.Root>
			<CircleAlert class="text-warning" />
			<Alert.Title>{t('It is not the same anymore')}</Alert.Title>
			<Alert.Description class="wrap-anywhere">
				{t(
					'{files} changed after it was asked, so approving it runs nothing: it has to be asked again.',
					{ files: names(stale) }
				)}
			</Alert.Description>
		</Alert.Root>
	{:else if before !== undefined}
		<Section title={t('Since the last time')}>
			<div class="rounded-xl bg-card px-4 py-3 text-sm">
				{#if !before}
					{t('This task has not run here yet.')}
				{:else}
					<p class="wrap-anywhere">
						{#snippet execution()}
							<a href={link(`/executions/${before!.id}`)} class={under}>
								{t('execution #{id}', { id: before!.id })}
							</a>
						{/snippet}
						{#if since.length}
							<Rich
								text={'{files} changed since {execution}, {ago}.'}
								vars={{ files: names(since), ago: ago(before.started) }}
								{execution}
							/>
						{:else}
							<Rich
								text={'The task and its modules are the same as in {execution}, {ago}.'}
								vars={{ ago: ago(before.started) }}
								{execution}
							/>
						{/if}
					</p>
				{/if}
			</div>
		</Section>
	{/if}
{/snippet}

{#snippet answer(a: Approval)}
	<section
		class="flex flex-wrap items-center gap-x-6 gap-y-4 rounded-xl bg-card p-4"
		aria-label={t('Your answer')}
	>
		<p class="min-w-60 flex-1 text-sm text-pretty">
			{#if can}
				{a.schedule
					? t('Approved, it runs at its times without asking, until something in it changes.')
					: t('Approved, it runs now, only once, on {hosts}.', {
							hosts: many(a.hosts.length, 'host')
						})}
			{:else if mine && isAdmin()}
				{t('You asked for it, so another admin of the project has to approve it.')}
			{:else if mine}
				{t('An admin of the project has to approve it.')}
			{:else}
				{t('Only an admin of the project answers it.')}
			{/if}
		</p>
		{#if answers}
			<div class="flex gap-2.5 max-sm:w-full max-sm:*:flex-1">
				<Button
					variant="outline"
					disabled={busy}
					onclick={() => ((reason = refuseError = ''), (refusing = true))}
				>
					{mine ? t('Take back') : t('Refuse')}
				</Button>
				{#if can}<Button disabled={busy} onclick={() => (sure = true)}>{t('Approve')}</Button>{/if}
			</div>
		{/if}
	</section>
{/snippet}

<Confirm
	bind:open={sure}
	title={t('Approve {what}?', { what: a ? whatOf(a) : '' })}
	action={a?.schedule ? t('Approve') : t('Approve and run')}
	run={approve}
>
	{a?.schedule
		? t('It runs at its times on {hosts}.', { hosts: names(a.hosts, 6) })
		: t('It runs now, once, on {hosts}.', { hosts: names(a?.hosts ?? [], 6) })}
	{#if !a?.command && !check}{t('You have not looked at what it would change.')}{/if}
</Confirm>

<Panel
	bind:open={refusing}
	typed={!!reason}
	title={mine ? t('Take back this request?') : t('Refuse this request?')}
	about={mine ? t('Nothing runs. You can ask again.') : t('Nothing runs. Who asked can ask again.')}
	error={refuseError}
	onsubmit={refuse}
>
	<FormField id="refuse-reason" label={t('Why, if you want to say it')}>
		{#snippet children(p)}
			<Input {...p} bind:value={reason} maxlength={500} autocomplete="off" />
		{/snippet}
	</FormField>
	{#snippet footer()}
		<Button variant="outline" onclick={() => (refusing = false)}>{t('Cancel')}</Button>
		<Button type="submit" disabled={busy}>{mine ? t('Take back') : t('Refuse')}</Button>
	{/snippet}
</Panel>
