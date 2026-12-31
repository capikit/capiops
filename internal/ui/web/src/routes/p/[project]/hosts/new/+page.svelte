<script lang="ts">
	import Check from '@lucide/svelte/icons/check';
	import CircleCheck from '@lucide/svelte/icons/circle-check';
	import Plus from '@lucide/svelte/icons/plus';
	import { onDestroy } from 'svelte';
	import { api, follow, get, message, withVault } from '#lib/api.js';
	import { fleet, readProject, readRuns } from '#lib/fleet.svelte.js';
	import { here, link } from '#lib/here.js';
	import { isAdmin, session } from '#lib/session.svelte.js';
	import type { Identity, NewHost, Places, Vault } from '#lib/types.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import { Label } from '#lib/components/ui/label/index.js';
	import { Spinner } from '#lib/components/ui/spinner/index.js';
	import MasterPassword from '#lib/components/MasterPassword.svelte';
	import IdentityCheck from '#lib/components/IdentityCheck.svelte';
	import CommandLine from '#lib/components/CommandLine.svelte';
	import LeaveGuard from '#lib/components/LeaveGuard.svelte';
	import Nothing from '#lib/components/Nothing.svelte';
	import Page from '#lib/components/Page.svelte';
	import Problem from '#lib/components/Problem.svelte';

	type Step = 'form' | 'master' | 'identity' | 'test';
	let step = $state<Step>('form');
	let name = $state('');
	let address = $state('');
	let user = $state('root');
	let port = $state('22');
	let groups = $state('');
	/** A server has a key of its own, so that is the way there. */
	let way = $state<'password' | 'key'>(session.me?.central ? 'key' : 'password');
	let password = $state('');
	let sudo = $state('');
	/** The test uses sudo too, when there is a password for it. */
	let withSudo = $state(false);
	let more = $state(false);

	let identity = $state<Identity>();
	let error = $state('');
	let busy = $state(false);
	/** It did not answer now, but it can be added anyway. */
	let silent = $state(false);
	let test = $state<{ ok: boolean; text: string; run: number }>();
	/** The public one of a server: who runs it has no other. */
	let serverKey = $state('');
	if (session.me?.central && isAdmin('all'))
		get<Places>('/status').then(
			(s) => (serverKey = s.ssh_key ?? ''),
			() => {}
		);
	/** Safe to run again, and never at the end of a line that is already there. */
	const letIn = $derived(
		`mkdir -p -m 700 ~/.ssh && printf '\\n%s\\n' '${serverKey}' >> ~/.ssh/authorized_keys && chmod 600 ~/.ssh/authorized_keys`
	);
	const stop = new AbortController();
	onDestroy(() => stop.abort());

	/** It got to the host, that did not take the key or the password. */
	const refused = (text: string) => /permission denied|did not accept|password/i.test(text);

	/** What to do about it is on the page, so its error says nothing more. */
	const notIn = $derived(
		way === 'key' && !!session.me?.central && !!test && !test.ok && refused(test.text)
	);

	/** What comes in the error of an SSH that did not get in, said for a person. */
	function hint(text: string) {
		if (refused(text))
			return way === 'password'
				? 'The host answered, but did not take this user and password.'
				: session.me?.central
					? `The host answered, but the key of capiops is not there yet, for the user ${user}.`
					: 'The host answered, but did not take your SSH key.';
		if (/sudo/i.test(text)) return 'It got in, but could not run as root.';
		return 'It did not work.';
	}

	/** One thing at a time, with its mistake on the page. */
	async function busily(what: () => Promise<void>) {
		if (busy) return;
		busy = true;
		error = '';
		try {
			await what();
		} catch (e) {
			error = message(e);
		} finally {
			busy = false;
		}
	}

	const look = () =>
		busily(async () => {
			silent = false;
			if (fleet.hosts?.some((h) => h.name === name))
				throw new Error(`There is already a host called ${name}.`);
			if (way === 'password' && !(await get<Vault>('/vault')).exists) {
				step = 'master';
				return;
			}
			try {
				identity = await api<Identity>('POST', here('/hosts/identity'), {
					address,
					port: Number(port) || undefined
				});
			} catch (e) {
				silent = true;
				throw e;
			}
			if (identity.known) await add();
			else step = 'identity';
		});

	async function add() {
		const host: NewHost = {
			name,
			address,
			user: user || undefined,
			port: Number(port) || undefined,
			groups: groups.split(/[\s,]+/).filter(Boolean),
			trust: identity?.known ? undefined : identity?.fingerprint
		};
		if (way === 'password') host.password = password;
		if (user !== 'root' && sudo) host.sudo_password = sudo;
		if (!(await withVault(() => api('POST', here('/hosts'), host).then(() => true)))) return;
		withSudo = !!host.sudo_password;
		password = sudo = '';
		readProject();
		step = 'test';
		// Not awaited: the page is free while the server answers.
		if (identity) void tryIt();
	}

	/** It is protected, so not even the test runs before somebody approves it. */
	let waits = $state(false);

	async function tryIt() {
		test = undefined;
		error = '';
		try {
			const plan = { command: 'true', hosts: [name] };
			waits = !!(await api<{ waits?: string[] }>('POST', here('/plan'), plan)).waits;
			if (waits) return;
			const started = await withVault(() =>
				api<{ id: number }>('POST', here('/runs'), {
					command: 'uptime 2>/dev/null || uname -sr',
					hosts: [name],
					sudo: withSudo || undefined
				})
			);
			if (!started) return;
			let said = '';
			const run = await follow(
				started.id,
				(e) => (said = e.error || e.result?.output || e.result?.detail || said),
				stop.signal
			);
			const failed = !run.summary || run.summary.hosts.some((h) => h.failed);
			test = { ok: !failed, text: said || (run.summary?.hosts[0]?.error ?? ''), run: started.id };
			readRuns();
		} catch (e) {
			if (!stop.signal.aborted) error = message(e);
		}
	}

	/** Something was typed and the host was not added yet. */
	const typed = $derived(
		step !== 'test' && [name, address, password, sudo, groups].some((v) => v.trim())
	);
	const steps: [Step, string][] = [
		['form', 'How to reach it'],
		['identity', 'Is it yours?'],
		['test', 'Test']
	];
	const at = $derived(
		Math.max(
			steps.findIndex(([s]) => s === step),
			0
		)
	);

	function another() {
		name = address = groups = error = '';
		identity = test = undefined;
		step = 'form';
	}
</script>

{#snippet allow(next: string)}
	{#if serverKey}
		<ol class="list-decimal space-y-3 pl-5 text-sm marker:text-muted-foreground">
			<li>Open a terminal on the host as <b>{user || 'the user'}</b>, the way you always do.</li>
			<li>
				<p class="mb-2">Paste this there, and press Enter:</p>
				<CommandLine command={letIn} />
			</li>
			<li>Come back here and press <b>{next}</b>.</li>
		</ol>
	{:else}
		<p class="text-sm text-muted-foreground">
			Ask an admin of the server to let capiops in. They find its key in Settings, and put it in
			<code>~/.ssh/authorized_keys</code> of {user || 'the user'}, on the host.
		</p>
	{/if}
{/snippet}

<Page
	title={step === 'test' ? name : 'Add a host'}
	about={step === 'form'
		? `A machine that ${session.me?.central ? 'the server' : 'this computer'} reaches. Nothing is installed on it.`
		: ''}
	back={link('/hosts')}
>
	{#if !isAdmin()}
		<Nothing title="Only an admin of this project adds hosts">
			<Button variant="outline" href={link('/hosts')}>See the hosts</Button>
		</Nothing>
	{:else}
		<ol class="mb-6 flex flex-wrap gap-x-5 gap-y-2 text-sm" aria-label="Steps">
			{#each steps as [key, label], i (key)}
				<li
					class={['flex items-center gap-2', i === at ? 'font-medium' : 'text-muted-foreground']}
					aria-current={i === at ? 'step' : undefined}
				>
					<span class="grid size-5 place-items-center rounded-full border text-xs tabular-nums">
						{#if i < at}<Check class="size-3" aria-label="Done" />{:else}{i + 1}{/if}
					</span>
					{label}
				</li>
			{/each}
		</ol>
		<div class="max-w-xl space-y-5 rounded-xl border bg-card p-4 sm:p-6">
			{#if step === 'form'}
				<form
					class="space-y-5"
					onsubmit={(e) => {
						e.preventDefault();
						look();
					}}
				>
					<div class="grid gap-5 sm:grid-cols-2">
						<div class="space-y-2">
							<Label for="host-name">Name</Label>
							<Input
								id="host-name"
								bind:value={name}
								placeholder="web1"
								pattern="[A-Za-z0-9_\-]+"
								autocapitalize="off"
								autocomplete="off"
								required
							/>
						</div>
						<div class="space-y-2">
							<Label for="host-address">Address</Label>
							<Input
								id="host-address"
								bind:value={address}
								placeholder="192.0.2.10"
								autocapitalize="off"
								autocomplete="off"
								spellcheck={false}
								required
							/>
						</div>
					</div>
					<div class="grid gap-5 sm:grid-cols-2">
						<div class="space-y-2">
							<Label for="host-user">User on the host</Label>
							<Input
								id="host-user"
								bind:value={user}
								autocapitalize="off"
								autocomplete="off"
								spellcheck={false}
								required
							/>
						</div>
						<div class="space-y-2">
							<Label for="host-port">SSH port</Label>
							<Input id="host-port" bind:value={port} inputmode="numeric" pattern="[0-9]+" />
						</div>
					</div>
					<fieldset>
						<legend class="mb-2 text-sm font-medium">How does capiops get in?</legend>
						<div class="grid grid-cols-2 gap-2">
							<Button variant="outline" aria-pressed={way === 'key'} onclick={() => (way = 'key')}>
								{session.me?.central ? 'With its own key' : 'With my SSH key'}
							</Button>
							<Button
								variant="outline"
								aria-pressed={way === 'password'}
								onclick={() => (way = 'password')}
							>
								With a password
							</Button>
						</div>
					</fieldset>
					{#if way === 'password'}
						<div class="space-y-2">
							<Label for="host-password">Password of {user || 'the user'}</Label>
							<Input
								id="host-password"
								type="password"
								bind:value={password}
								autocomplete="off"
								required
							/>
							<p class="text-xs text-muted-foreground">
								It is saved encrypted, in the vault, and never shown again.
							</p>
						</div>
					{:else if session.me?.central}
						<div class="space-y-3">
							<p class="text-sm">You do not give any private key. You only let capiops in, once:</p>
							{@render allow('Continue')}
						</div>
					{:else}
						<p class="text-sm text-muted-foreground">
							The one that <code>ssh</code> already uses on this computer. There is nothing to paste,
							and capiops does not keep it.
						</p>
					{/if}
					{#if user !== 'root'}
						<div class="space-y-2">
							<Label for="host-sudo">Password of sudo, if it asks for one</Label>
							<Input id="host-sudo" type="password" bind:value={sudo} autocomplete="off" />
						</div>
					{/if}
					{#if more}
						<div class="space-y-2">
							<Label for="host-groups">Groups, separated by spaces</Label>
							<Input
								id="host-groups"
								bind:value={groups}
								placeholder="web production"
								autocapitalize="off"
								autocomplete="off"
							/>
						</div>
					{:else}
						<Button variant="ghost" size="sm" class="-ml-2" onclick={() => (more = true)}>
							<Plus data-icon="inline-start" /> Groups
						</Button>
					{/if}
					<div class="space-y-3">
						<Problem text={error} />
						<div class="flex flex-wrap gap-2">
							<Button type="submit" disabled={busy}>
								{#if busy}<Spinner /> Looking for it{:else}Continue{/if}
							</Button>
							{#if silent}
								<Button
									variant="outline"
									disabled={busy}
									onclick={() => ((identity = undefined), busily(add))}
								>
									Add it anyway
								</Button>
							{/if}
						</div>
					</div>
				</form>
			{:else if step === 'master'}
				<div class="space-y-1">
					<h2 class="text-[15px] font-semibold">First, a master password</h2>
					<MasterPassword done={() => ((step = 'form'), look())} />
				</div>
			{:else if step === 'identity' && identity}
				<IdentityCheck {identity} name={address} />
				<Problem text={error} />
				<div class="flex flex-wrap gap-2">
					{#if !identity.changed}
						<Button disabled={busy} onclick={() => busily(add)}>Yes, it is mine</Button>
					{/if}
					<Button variant="outline" onclick={() => ((step = 'form'), (error = ''))}>Back</Button>
				</div>
			{:else}
				{#if test?.ok}
					<div class="flex gap-3">
						<CircleCheck class="mt-0.5 size-5 shrink-0 text-done" aria-hidden="true" />
						<div class="space-y-1">
							<h2 class="text-[15px] font-semibold">It works</h2>
							<p class="text-sm text-muted-foreground">
								capiops got in, and the next commands are already fast. The host says:
							</p>
						</div>
					</div>
				{:else if test}
					<Problem text={hint(test.text)} />
					{#if notIn}
						{@render allow('Test again')}
					{/if}
				{:else if waits}
					<p>
						The host was added. It is protected, so the connection was not tried: run a command
						there, and another person approves it.
					</p>
				{:else if !identity}
					<p>The host was added. It did not answer yet: test it when it is on.</p>
				{:else if !error}
					<p class="flex items-center gap-2 text-muted-foreground"><Spinner /> Testing {name}</p>
				{/if}
				{#if test?.text && !notIn}
					<pre
						class="rounded-lg bg-muted px-3 py-2 text-sm wrap-anywhere whitespace-pre-wrap">{test.text}</pre>
				{/if}
				<Problem text={error} />
				<div class="flex flex-wrap gap-2">
					{#if test?.ok || waits}
						<Button href={link(`/hosts/${encodeURIComponent(name)}`)}>See the host</Button>
						<Button variant="outline" onclick={another}>Add another</Button>
					{:else if test || error || !identity}
						<Button onclick={tryIt}>Test again</Button>
						<Button variant="outline" href={link(`/hosts/edit?host=${encodeURIComponent(name)}`)}>
							Edit the host
						</Button>
						{#if way === 'password'}
							<Button variant="ghost" href={link('/vault')}>Change the password</Button>
						{/if}
					{/if}
				</div>
			{/if}
		</div>
	{/if}
</Page>

<LeaveGuard dirty={typed} about="The host was not added, and what you typed will be lost." />
