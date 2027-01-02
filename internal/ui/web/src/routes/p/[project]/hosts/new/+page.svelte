<script lang="ts">
	import Check from '@lucide/svelte/icons/check';
	import CircleCheck from '@lucide/svelte/icons/circle-check';
	import Plus from '@lucide/svelte/icons/plus';
	import { guides } from '#lib/guide.svelte.js';
	import { onDestroy } from 'svelte';
	import { api, follow, get, message, withVault } from '#lib/api.js';
	import { fleet, readProject, readRuns } from '#lib/fleet.svelte.js';
	import { here, link } from '#lib/here.js';
	import { t } from '#lib/i18n/text.js';
	import { said as fromServer } from '#lib/i18n/said.js';
	import { isAdmin, keepsVault } from '#lib/session.svelte.js';
	import type { Identity, NewHost, Places, Secret } from '#lib/types.js';
	import { refused } from '#lib/vault.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import Rich from '#lib/i18n/Rich.svelte';
	import * as Field from '#lib/components/ui/field/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import { Skeleton } from '#lib/components/ui/skeleton/index.js';
	import { Spinner } from '#lib/components/ui/spinner/index.js';
	import AsDefault from '#lib/components/AsDefault.svelte';
	import CredentialPicker from '#lib/components/CredentialPicker.svelte';
	import FormField from '#lib/components/FormField.svelte';
	import IdentityCheck from '#lib/components/IdentityCheck.svelte';
	import LeaveGuard from '#lib/components/LeaveGuard.svelte';
	import LetIn from '#lib/components/LetIn.svelte';
	import LoadFailed from '#lib/components/LoadFailed.svelte';
	import Nothing from '#lib/components/Nothing.svelte';
	import Page from '#lib/components/Page.svelte';
	import Problem from '#lib/components/Problem.svelte';
	import SecretForm from '#lib/components/SecretForm.svelte';

	type Step = 'form' | 'identity' | 'test';
	let step = $state<Step>('form');
	let name = $state('');
	let address = $state('');
	let port = $state('22');
	let user = $state('root');
	/** They wrote it, so another credential does not change it. */
	let userTyped = $state(false);
	let groups = $state('');
	let sudo = $state('');
	let more = $state(false);

	/** The credentials that get into a host. */
	let credentials = $state<Secret[]>();
	let failed = $state('');
	/** Its name, or empty for the key of the server. */
	let access = $state<string>();
	const credential = $derived(credentials?.find((s) => s.name === access));
	const usual = $derived(
		credentials?.find((s) => s.uses.some((u) => u.kind === 'defaults' && u.as === 'access'))?.name
	);
	let creating = $state(false);
	/** The ones that capiops made in this page: they are on no host yet. */
	let fresh = $state<string[]>([]);

	async function load() {
		if (!isAdmin()) return;
		try {
			const all = await get<Secret[]>(here('/secrets'));
			credentials = all.filter((s) => s.kind === 'ssh_key' || s.kind === 'login');
			failed = '';
			if (access === undefined && usual) choose(usual);
		} catch (e) {
			failed = message(e);
		}
	}
	load();

	function choose(one: string | undefined) {
		access = one;
		if (!userTyped) user = credentials?.find((s) => s.name === one)?.fields.user || 'root';
	}
	/** It was made in this page, so it is the one that they want. */
	function created(s: Secret, generated: boolean) {
		credentials = [...(credentials ?? []).filter((c) => c.name !== s.name), s];
		if (generated) fresh.push(s.name);
		choose(s.name);
	}

	let identity = $state<Identity>();
	let error = $state('');
	let nameError = $state('');
	let busy = $state(false);
	/** It did not answer now, but it can be added anyway. */
	let silent = $state(false);
	let added = $state(false);
	/** Why the credential did not get in, before the host is added. */
	let out = $state<string>();
	/** The first command in the host that was added. */
	let test = $state<{ ok: boolean; text: string }>();
	/** The new password of the credential is being typed. */
	let replacing = $state(false);
	/** The public one of a server: who runs it has no other. */
	let serverKey = $state('');
	if (isAdmin('all'))
		get<Places>('/status').then(
			(s) => (serverKey = s.ssh_key ?? ''),
			() => {}
		);
	const stop = new AbortController();
	onDestroy(() => stop.abort());

	/** The public key that has to be on the host, when it gets in with one. */
	const publicKey = $derived(credential ? credential.fields.public_key : serverKey);
	const byPassword = $derived(credential?.kind === 'login');
	/** Nobody put it on the host yet, so there is no reason to try before. */
	const waitsKey = $derived(!!access && fresh.includes(access) && out === undefined && !added);
	const trouble = $derived(out ?? (test && !test.ok ? test.text : ''));
	const notIn = $derived(refused(trouble));

	/** What comes in the error of an SSH that did not get in, said for a person. */
	function hint(text: string) {
		if (refused(text))
			return byPassword
				? t(
						'The host answered, but did not take this password for the user {user}. The name or the password is wrong, or the host only takes keys.',
						{ user }
					)
				: t('The host answered, but does not have this key yet for the user {user}.', { user });
		if (/sudo/i.test(text)) return t('It got in, but could not run as root.');
		return t('It did not work.');
	}

	/** One thing at a time, with its mistake on the page. */
	async function busily(what: () => Promise<void>) {
		if (busy) return;
		busy = true;
		error = '';
		try {
			await what();
		} catch (e) {
			if (!stop.signal.aborted) error = message(e);
		} finally {
			busy = false;
		}
	}

	const look = () =>
		busily(async () => {
			silent = false;
			if (fleet.hosts?.some((h) => h.name === name)) {
				nameError = t('There is already a host with this name.');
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
			out = undefined;
			if (identity.known) await goTest();
			else step = 'identity';
		});

	async function goTest() {
		step = 'test';
		if (!waitsKey) await enter();
	}

	/** Gets in with the credential and, only when it works, adds the host. */
	async function enter() {
		out = undefined;
		if (access) {
			const tried = await withVault(() =>
				api<{ ok: boolean; message?: string }>('POST', here('/hosts/try'), {
					address,
					port: Number(port) || undefined,
					user,
					access,
					trust: identity?.known ? undefined : identity?.fingerprint
				})
			);
			if (!tried) return void (out = t('The vault is closed.'));
			if (!tried.ok) return void (out = tried.message || t('It did not work.'));
		}
		await add();
	}

	async function add() {
		const list = groups.split(/[\s,]+/).filter(Boolean);
		const host: NewHost = {
			name,
			address,
			// What the credential says already is not written again, so it changes only there.
			user: user === credential?.fields.user ? undefined : user,
			port: Number(port) || undefined,
			groups: list,
			// The one of all the hosts too, but a group could have another.
			access: access === usual && !list.length ? undefined : access || undefined,
			trust: identity?.known ? undefined : identity?.fingerprint
		};
		if (user !== 'root' && sudo) host.sudo_password = sudo;
		if (!(await withVault(() => api('POST', here('/hosts'), host).then(() => true)))) return;
		withSudo = !!host.sudo_password;
		sudo = '';
		added = true;
		step = 'test';
		readProject();
		// Not awaited: the page is free while the server answers.
		if (identity) void run();
	}

	/** The test uses sudo too, when there is a password for it. */
	let withSudo = $state(false);
	/** It is protected, so not even the test runs before somebody approves it. */
	let waits = $state(false);

	/** The first command in the host, that also reads what it is. */
	async function run() {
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
			const bad = !run.summary || run.summary.hosts.some((h) => h.failed);
			test = { ok: !bad, text: said || (run.summary?.hosts[0]?.error ?? '') };
			readRuns();
		} catch (e) {
			if (!stop.signal.aborted) error = message(e);
		}
	}
	const again = () => (added ? run() : busily(enter));

	/** Something was typed and the host was not added yet. */
	const typed = $derived(!added && [name, address, sudo, groups].some((v) => v.trim()));
	const steps = $derived<[Step, string][]>([
		['form', t('How to reach it')],
		['identity', t('Is it yours?')],
		['test', t('Test|the last step to add a host')]
	]);
	const at = $derived(steps.findIndex(([s]) => s === step));

	function back() {
		step = 'form';
		error = '';
		out = undefined;
	}
	function another() {
		name = address = groups = sudo = error = '';
		identity = test = out = undefined;
		added = waits = more = false;
		step = 'form';
		load(); // the project can have one for all now
	}
</script>

<Page
	title={added ? name : t('Add a host')}
	about={step === 'form' ? t('A machine that the server reaches. Nothing is installed on it.') : ''}
	back={link('/hosts')}
	narrow
>
	{#if !isAdmin()}
		<Nothing title={t('Only an admin of this project adds hosts')}>
			<Button variant="outline" href={link('/hosts')}>{t('See the hosts')}</Button>
		</Nothing>
	{:else}
		<ol class="mb-6 flex flex-wrap gap-x-5 gap-y-2 text-sm" aria-label={t('Steps')}>
			{#each steps as [key, label], i (key)}
				<li
					class={['flex items-center gap-2', i === at ? 'font-medium' : 'text-muted-foreground']}
					aria-current={i === at ? 'step' : undefined}
				>
					<span class="grid size-5 place-items-center rounded-full border text-xs tabular-nums">
						{#if i < at}<Check class="size-3" aria-label={t('Done')} />{:else}{i + 1}{/if}
					</span>
					{label}
				</li>
			{/each}
		</ol>
		<div class="space-y-5 rounded-xl bg-card p-4 sm:p-6">
			{#if step === 'form'}
				<form
					onsubmit={(e) => {
						e.preventDefault();
						look();
					}}
				>
					<Field.Group class="gap-6">
						<FormField
							id="host-name"
							label={t('Name')}
							help={t('How you call it here.')}
							error={nameError}
						>
							{#snippet children(p)}
								<Input
									{...p}
									bind:value={name}
									oninput={() => (nameError = '')}
									placeholder="web1"
									pattern="[A-Za-z0-9_\-]+"
									title={t('Letters, numbers, - and _')}
									autocapitalize="off"
									autocomplete="off"
									spellcheck={false}
									required
								/>
							{/snippet}
						</FormField>
						<div class="grid grid-cols-[minmax(0,1fr)_6rem] gap-4">
							<FormField id="host-address" label={t('Address')}>
								{#snippet children(p)}
									<Input
										{...p}
										bind:value={address}
										placeholder="192.0.2.10"
										autocapitalize="off"
										autocomplete="off"
										spellcheck={false}
										required
									/>
								{/snippet}
							</FormField>
							<FormField id="host-port" label={t('SSH port')}>
								{#snippet children(p)}
									<Input
										{...p}
										bind:value={port}
										inputmode="numeric"
										pattern="[0-9]+"
										title={t('A number')}
										autocomplete="off"
									/>
								{/snippet}
							</FormField>
						</div>
						{#if credentials}
							<CredentialPicker
								all={credentials}
								bind:value={() => access, choose}
								{usual}
								create={keepsVault() ? () => (creating = true) : undefined}
							/>
						{:else if failed}
							<LoadFailed text={failed} retry={load} />
						{:else}
							<Skeleton class="h-40 rounded-xl" aria-hidden="true" />
						{/if}
						{#if access !== undefined}
							<FormField
								id="host-user"
								label={t('User on the host')}
								help={credential?.fields.user
									? t('It comes from the credential. Change it if this host has another.')
									: t('Who capiops gets in as.')}
							>
								{#snippet children(p)}
									<Input
										{...p}
										bind:value={user}
										oninput={() => (userTyped = true)}
										autocapitalize="off"
										autocomplete="off"
										spellcheck={false}
										required
									/>
								{/snippet}
							</FormField>
						{/if}
						{#if more}
							<FormField
								id="host-groups"
								label={t('Groups (optional)')}
								help={t('Separated by spaces. A task can run on a whole group.')}
							>
								{#snippet children(p)}
									<Input
										{...p}
										bind:value={groups}
										placeholder="web production"
										autocapitalize="off"
										autocomplete="off"
										spellcheck={false}
									/>
								{/snippet}
							</FormField>
							{#if user !== 'root'}
								<FormField
									id="host-sudo"
									label={t('Password of sudo (optional)')}
									help={user
										? t('Only if sudo asks {user} for one. It goes to the vault.', { user })
										: t('Only if sudo asks the user for one. It goes to the vault.')}
								>
									{#snippet children(p)}
										<Input {...p} type="password" bind:value={sudo} autocomplete="new-password" />
									{/snippet}
								</FormField>
							{/if}
						{:else}
							<Button
								variant="ghost"
								size="sm"
								class="-ml-2 w-fit self-start"
								onclick={() => (more = true)}
							>
								<Plus data-icon="inline-start" />
								{user === 'root' ? t('Groups') : t('Groups and password of sudo')}
							</Button>
						{/if}
						<div>
							<div class={error && 'mb-3'}><Problem text={error} /></div>
							<div class="flex flex-wrap gap-2">
								<Button type="submit" disabled={busy}>
									{#if busy}<Spinner data-icon="inline-start" /> {t('Looking for it')}{:else}{t(
											'Continue'
										)}{/if}
								</Button>
								{#if silent}
									<Button
										variant="outline"
										disabled={busy}
										onclick={() => ((identity = undefined), busily(add))}
									>
										{t('Add it anyway')}
									</Button>
								{/if}
							</div>
						</div>
					</Field.Group>
				</form>
			{:else if step === 'identity' && identity}
				<IdentityCheck {identity} name={address} />
				<Problem text={error} />
				<div class="flex flex-wrap gap-2">
					{#if !identity.changed}
						<Button disabled={busy} onclick={() => busily(goTest)}>{t('Yes, it is mine')}</Button>
					{/if}
					<Button variant="outline" onclick={back}>{t('Back')}</Button>
				</div>
			{:else}
				{#if test?.ok}
					<div class="flex gap-3">
						<CircleCheck class="mt-0.5 size-5 shrink-0 text-success" aria-hidden="true" />
						<div class="min-w-0 space-y-1">
							<h2 class="text-[15px] font-semibold">
								{t('It works, and {name} was added', { name })}
							</h2>
							<p class="text-sm text-muted-foreground">
								{access
									? t('Capiops got in as {user}, with {access}. The host says:', { user, access })
									: t('Capiops got in as {user}. The host says:', { user })}
							</p>
						</div>
					</div>
				{:else if waits}
					<p class="text-sm">
						{t(
							'The host was added. It is protected, so nothing ran there yet: run a command, and another person approves it.'
						)}
					</p>
				{:else if added && !identity && !test}
					<p class="text-sm">
						{t('The host was added. It did not answer yet: test it when it is on.')}
					</p>
				{:else if waitsKey && !busy && !error}
					<div class="space-y-1">
						<h2 class="text-[15px] font-semibold">{t('Let the new key into the host')}</h2>
						<p class="text-sm text-muted-foreground">{t('You do this once in each host.')}</p>
					</div>
				{:else if trouble && !busy}
					<Problem text={hint(trouble)} />
				{:else if !error}
					<p class="flex items-center gap-2 text-sm text-muted-foreground" role="status">
						<Spinner />
						{added
							? t('Running a first command on {name}', { name })
							: t('Getting into {address}', { address })}
					</p>
				{/if}
				{#if !busy && !test?.ok && ((waitsKey && !error) || (notIn && !byPassword))}
					{#if publicKey}
						<LetIn {publicKey} {user} next={waitsKey ? t('Test') : t('Test again')} />
					{:else}
						<p class="text-sm text-muted-foreground">
							{#snippet file()}<code>~/.ssh/authorized_keys</code>{/snippet}
							<Rich
								text={'Ask an admin of the server to let capiops in. They find its key in Settings, and put it in {file} of {user}, on the host.'}
								vars={{ user }}
								{file}
							/>
						</p>
					{/if}
				{/if}
				{#if !busy && (test?.ok ? test.text : trouble && !notIn && trouble)}
					<pre
						class="rounded-lg bg-muted px-3 py-2 text-sm wrap-anywhere whitespace-pre-wrap">{test?.ok
							? test.text
							: fromServer(trouble)}</pre>
				{/if}
				<Problem text={error} />
				{#if !added && !busy && (trouble || error)}
					<p class="text-sm text-muted-foreground">{t('The host was not added yet.')}</p>
				{/if}
				<div class="flex flex-wrap gap-2">
					{#if test?.ok || waits}
						<Button
							variant={guides() ? 'outline' : 'default'}
							href={link(`/hosts/${encodeURIComponent(name)}`)}
						>
							{t('See the host')}
						</Button>
						<Button variant="outline" onclick={another}>{t('Add another')}</Button>
						{#if access}<AsDefault name={access} />{/if}
					{:else if added && (test || error || !identity)}
						<Button onclick={again}>{t('Test again')}</Button>
						<Button variant="outline" href={link(`/hosts/edit?host=${encodeURIComponent(name)}`)}>
							{t('Edit the host')}
						</Button>
					{:else if !added && !busy}
						{const retype = $derived(notIn && byPassword && keepsVault())}
						{#if retype}
							<Button onclick={() => (replacing = true)}>{t('Type the password again')}</Button>
						{/if}
						<Button variant={retype ? 'outline' : 'default'} onclick={again}>
							{waitsKey && !error ? t('Test') : t('Test again')}
						</Button>
						<Button variant="outline" onclick={back}>{t('Back')}</Button>
					{/if}
				</div>
			{/if}
		</div>
	{/if}
</Page>

<SecretForm
	bind:open={creating}
	forHost
	taken={(credentials ?? []).map((s) => s.name)}
	saved={created}
/>
{#if credential}
	<SecretForm
		bind:open={replacing}
		forHost
		old={credential}
		saved={(s) => (created(s, false), again())}
	/>
{/if}

<LeaveGuard dirty={typed} about={t('The host was not added, and what you typed will be lost.')} />
