<script lang="ts">
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { api, get, message, withVault } from '#lib/api.js';
	import { askedBy, canApprove, isMine, stateOf, whatOf } from '#lib/approval.js';
	import { cut } from '#lib/audit.js';
	import { fleet, readRuns } from '#lib/fleet.svelte.js';
	import { many, when } from '#lib/format.js';
	import { here, link } from '#lib/here.js';
	import { isAdmin, isOperator, session } from '#lib/session.svelte.js';
	import type { Approval } from '#lib/types.js';
	import * as AlertDialog from '#lib/components/ui/alert-dialog/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import { Label } from '#lib/components/ui/label/index.js';
	import Page from '#lib/components/Page.svelte';
	import Panel from '#lib/components/Panel.svelte';
	import Problem from '#lib/components/Problem.svelte';

	const id = $derived(Number(page.params.id));
	const route = $derived(here(`/approvals/${id}`));
	let a = $state<Approval>();
	let error = $state('');
	let refuseError = $state('');
	let busy = $state(false);
	let sure = $state(false);
	let refusing = $state(false);
	let reason = $state('');

	const load = () =>
		get<Approval>(route).then(
			(x) => (a = x),
			(e) => (error = message(e))
		);
	$effect(() => {
		void fleet.waiting; // somebody else can answer it
		load();
	});

	const waits = $derived(a?.state === 'waiting');
	const mine = $derived(!!a && isMine(a, session.me));
	const can = $derived(!!a && canApprove(a, session.me, isAdmin()));
	const said = $derived.by(() => {
		if (!a || a.state === 'waiting' || a.state === 'approved') return '';
		if (a.state === 'expired') return 'Nobody answered in a day. It has to be asked again.';
		const who = a.decided_by || 'the owner';
		if (a.state === 'outdated') return `Nothing ran, and it has to be asked again: ${a.note}.`;
		return `It was ${stateOf(a)} by ${who}${a.note ? `: ${a.note}` : '.'}`;
	});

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

	async function check() {
		error = await busily(async () => {
			const started = await withVault(() => api<{ id: number }>('POST', route + '/check'));
			if (started) await goto(link(`/executions/${started.id}?approval=${id}`));
		});
	}
	async function approve() {
		sure = false; // the window does not close by itself
		error = await busily(async () => {
			const started = await withVault(() => api<{ id: number }>('POST', route + '/approve'));
			if (started?.id) await goto(link(`/executions/${started.id}`));
		});
	}
	async function refuse() {
		refuseError = await busily(() => api('POST', route + '/refuse', { reason }));
		if (!refuseError) refusing = false;
	}
</script>

<Page
	title={a ? whatOf(a) : `Request ${id}`}
	about={a ? `Request #${a.id} · ${stateOf(a)}` : undefined}
	back={link('/approvals')}
	bar={a && waits && (isAdmin() || (mine && isOperator())) ? bar : undefined}
>
	<div class="max-w-3xl space-y-4">
		<Problem text={error} />
		{#if said && !error}<Problem text={said} warning />{/if}
		{#if a}
			{#if waits && isAdmin() && !can}
				<p class="rounded-md border px-3 py-2 text-sm">
					You asked for it, so another admin of the project has to approve it.
				</p>
			{/if}
			<dl
				class="divide-y rounded-lg border bg-card text-sm *:grid *:gap-x-4 *:px-3 *:py-2.5 md:*:grid-cols-[9rem_minmax(0,1fr)] [&_dd]:wrap-anywhere [&_dt]:text-muted-foreground"
			>
				<div>
					<dt>Asked</dt>
					<dd>by {askedBy(a)}, {when(a.asked)}</dd>
				</div>
				{#if a.reason}
					<div>
						<dt>Reason</dt>
						<dd>{a.reason}</dd>
					</div>
				{/if}
				<div>
					<dt>{a.command ? 'Command' : 'Task'}</dt>
					<dd>
						{#if a.command}
							<code class="font-mono whitespace-pre-wrap">{a.command}</code>
						{:else}
							<a
								href={link(`/tasks/${encodeURIComponent(a.task)}`)}
								class="underline underline-offset-4 hover:text-muted-foreground"
							>
								{a.task}
							</a>
						{/if}
						{a.sudo ? ', as root' : ''}
					</dd>
				</div>
				{#if a.schedule}
					<div>
						<dt>Schedule</dt>
						<dd>
							<a
								href={link('/schedules')}
								class="underline underline-offset-4 hover:text-muted-foreground"
							>
								{a.schedule}
							</a>, that runs it by itself, each time
						</dd>
					</div>
				{/if}
				<div>
					<dt>Hosts</dt>
					<dd>{a.hosts.join(', ')}</dd>
				</div>
				{#if a.protected.length < a.hosts.length}
					<div>
						<dt>Protected</dt>
						<dd>{a.protected.join(', ')}</dd>
					</div>
				{/if}
				{#if a.vars?.length}
					<div>
						<dt>Variables given</dt>
						<dd>{a.vars.join(', ')}</dd>
					</div>
				{/if}
				{#if waits}
					<div>
						<dt>Until</dt>
						<dd>{when(a.until)}</dd>
					</div>
				{:else if a.state === 'approved' && a.decided}
					<div>
						<dt>Approved</dt>
						<dd>by {a.decided_by || 'the owner'}, {when(a.decided)}</dd>
					</div>
				{/if}
				{#if a.run}
					<div>
						<dt>Execution</dt>
						<dd>
							<a
								href={link(`/executions/${a.run}`)}
								class="underline underline-offset-4 hover:text-muted-foreground"
							>
								#{a.run}
							</a>
						</dd>
					</div>
				{/if}
			</dl>
			{#if a.files?.length}
				<p class="text-xs wrap-anywhere text-muted-foreground">
					{waits ? 'It runs only with these versions:' : 'Made of'}
					{#each a.files as f, i (f.file + f.mark)}{i ? ', ' : ''}{f.file}
						<span class="font-mono" title={f.mark}>{cut(f.mark)}</span>{/each}
				</p>
			{/if}
		{/if}
	</div>
</Page>

{#snippet bar()}
	{#if isAdmin() && !a?.command}
		<Button variant="outline" disabled={busy} onclick={check}>See what would change</Button>
	{/if}
	<Button
		variant="outline"
		disabled={busy}
		onclick={() => ((reason = refuseError = ''), (refusing = true))}
	>
		{mine ? 'Take back' : 'Refuse'}
	</Button>
	{#if can}<Button disabled={busy} onclick={() => (sure = true)}>Approve</Button>{/if}
{/snippet}

<AlertDialog.Root bind:open={sure}>
	<AlertDialog.Content>
		<AlertDialog.Header>
			<AlertDialog.Title class="wrap-anywhere">Approve {a ? whatOf(a) : ''}?</AlertDialog.Title>
			<AlertDialog.Description>
				{a?.schedule
					? 'It runs at its times, until something in it changes.'
					: `It runs now, once, on ${many(a?.hosts.length ?? 0, 'host')}.`}
			</AlertDialog.Description>
		</AlertDialog.Header>
		<AlertDialog.Footer>
			<AlertDialog.Cancel>Cancel</AlertDialog.Cancel>
			<AlertDialog.Action onclick={approve}>
				{a?.schedule ? 'Approve' : 'Approve and run'}
			</AlertDialog.Action>
		</AlertDialog.Footer>
	</AlertDialog.Content>
</AlertDialog.Root>

<Panel
	bind:open={refusing}
	title={mine ? 'Take back this request?' : 'Refuse this request?'}
	about="Nothing runs."
	error={refuseError}
	onsubmit={refuse}
>
	<div class="space-y-2">
		<Label for="refuse-reason">Why, if you want to say it</Label>
		<Input id="refuse-reason" bind:value={reason} maxlength={500} autocomplete="off" />
	</div>
	{#snippet footer()}
		<Button type="submit" disabled={busy}>{mine ? 'Take back' : 'Refuse'}</Button>
	{/snippet}
</Panel>
