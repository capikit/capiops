<script lang="ts">
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { toast } from 'svelte-sonner';
	import { api, ApiError, get, message, withVault } from '#lib/api.js';
	import { fleet, readProject } from '#lib/fleet.svelte.js';
	import { ago, many, when } from '#lib/format.js';
	import { here, link, project } from '#lib/here.js';
	import { t } from '#lib/i18n/text.js';
	import { isAdmin, keepsVault } from '#lib/session.svelte.js';
	import type { Secret } from '#lib/types.js';
	import { asAccess, hostsOf, kindOf, placesOf, usage, written, type UsedIn } from '#lib/vault.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Skeleton } from '#lib/components/ui/skeleton/index.js';
	import AsDefault from '#lib/components/AsDefault.svelte';
	import CommandLine from '#lib/components/CommandLine.svelte';
	import Confirm from '#lib/components/Confirm.svelte';
	import CopyButton from '#lib/components/CopyButton.svelte';
	import Ending from '#lib/components/Ending.svelte';
	import LetIn from '#lib/components/LetIn.svelte';
	import LoadFailed from '#lib/components/LoadFailed.svelte';
	import Nothing from '#lib/components/Nothing.svelte';
	import Page from '#lib/components/Page.svelte';
	import SecretEdit from '#lib/components/SecretEdit.svelte';
	import SecretForm from '#lib/components/SecretForm.svelte';
	import Section from '#lib/components/Section.svelte';

	const name = $derived(page.params.name!);
	const route = $derived(here('/secrets/' + encodeURIComponent(name)));
	let secret = $state<Secret>();
	let missing = $state(false);
	let failed = $state('');
	let replacing = $state(false);
	/** Hosts get in with this key, so another in its place is asked about first. */
	let keeping = $state(false);
	let another = $state(false);
	/** The one that was made to take its place, little by little. */
	let next = $state('');
	let anyway = $state(false);
	let editing = $state(false);
	let deleting = $state(false);
	/** The second question, for one that is used. */
	let sure = $state(false);
	let allowing = $state(false);
	let every = $state(false);

	async function load() {
		if (!keepsVault()) return;
		const at = route;
		try {
			const s = await get<Secret>(at);
			if (at !== route) return;
			[secret, missing, failed] = [s, false, ''];
		} catch (e) {
			if (at !== route) return;
			if (e instanceof ApiError && e.code === 'not_found') missing = true;
			else failed = message(e);
		}
	}
	$effect(() => {
		void route;
		secret = undefined;
		every = false;
		load();
	});

	const hosts = $derived(secret ? hostsOf(secret, fleet.hosts ?? []) : []);
	/** The hosts that stop when the key changes, and not the ones that only have its value. */
	const inside = $derived((fleet.hosts ?? []).filter((h) => h.access === name).length);
	const places = $derived(secret ? placesOf(secret, project()) : []);
	const used = $derived(!!hosts.length || !!places.length);
	const inFiles = $derived(secret && written(secret));
	const usual = $derived(!!secret?.uses.some((u) => u.kind === 'defaults' && u.as === 'access'));
	const FEW = 12;
	/** What needs it, by name, for who is about to delete it. */
	const stops = $derived(list(hosts, places));
	/** Only what gets in with it. */
	const opens = $derived.by(() => {
		if (!secret) return [];
		const s = asAccess(secret);
		return list(hostsOf(s, fleet.hosts ?? []), placesOf(s, project()));
	});
	/** One line for each, and never a wall of them. */
	function list(names: string[], more: UsedIn[]) {
		const all = [
			...names,
			...more.map((p) =>
				p.kind === 'defaults' ? p.label : `${p.label} (${p.about.toLowerCase()})`
			)
		];
		const rest = all.length - 8;
		return rest > 1 ? [...all.slice(0, 8), t('and {n} more', { n: rest })] : all;
	}

	function replace() {
		anyway = false;
		if (secret?.kind === 'ssh_key' && opens.length) keeping = true;
		else replacing = true;
	}
	/** The work goes on in the page of the new one, once its window closes. */
	$effect(() => {
		if (another || !next) return;
		const to = link(`/vault/${encodeURIComponent(next)}`);
		next = '';
		goto(to);
	});

	async function remove(force: boolean) {
		try {
			await api('DELETE', route + (force ? '?force=true' : ''));
		} catch (e) {
			// Somebody began to use it while this page was open.
			if (e instanceof ApiError && e.code === 'used') await load();
			throw e;
		}
		toast.success(t('Deleted {name}', { name }));
		readProject();
		await goto(link('/vault'));
	}
	async function allow() {
		const s = await withVault(() => api<Secret>('PUT', route, { tasks: !secret?.tasks }));
		if (s) secret = s;
	}
	const by = (at: string, who?: string) =>
		who ? t('{when} by {who}', { when: when(at), who }) : when(at);
	const box = 'rounded-xl bg-card';
</script>

{#snippet tools()}
	<Button variant="outline" onclick={() => (editing = true)}>
		{t('Edit')}
	</Button>
	<Button variant="outline" onclick={replace}>
		{t('Replace')}
	</Button>
	<Button
		variant="ghost"
		class="text-destructive hover:text-destructive"
		onclick={() => (used ? (sure = true) : (deleting = true))}
	>
		{t('Delete')}
	</Button>
{/snippet}

{#snippet lines(all: string[])}
	<ul class="my-2 space-y-1 font-medium text-foreground">
		{#each all as one (one)}<li class="wrap-anywhere">{one}</li>{/each}
	</ul>
{/snippet}

{#snippet fact(label: string, text: string, copy = false)}
	<div class="py-2.5">
		<dt class="text-[13px] text-muted-foreground">{label}</dt>
		<dd class="mt-0.5 flex min-w-0 items-start gap-2">
			<span class={['min-w-0 flex-1 wrap-anywhere', copy && 'font-mono text-xs leading-5']}>
				{text}
			</span>
			{#if copy}<CopyButton
					value={text}
					label={t('Copy: {name}', { name: label })}
					class="-my-1.5"
				/>{/if}
		</dd>
	</div>
{/snippet}

<Page
	title={name}
	about={secret?.description}
	back={link('/vault')}
	tools={secret ? tools : undefined}
>
	<LoadFailed text={failed} retry={load} class="mb-6" />
	{#if !keepsVault()}
		<Nothing title={t('Only an admin, or who looks after the vault, comes in here')} />
	{:else if missing}
		<Nothing
			pose="oops"
			title={t('The vault has nothing called {name}', { name })}
			text={t('It can have been deleted.')}
		>
			<Button variant="outline" href={link('/vault')}>{t('See the vault')}</Button>
		</Nothing>
	{:else if secret && fleet.hosts}
		<div class="grid items-start gap-x-8 gap-y-7 lg:grid-cols-[minmax(0,1fr)_21rem]">
			<div class="flex min-w-0 flex-col gap-7">
				<Section title={t('Where it is used')}>
					{#if used}
						<div class="{box} divide-y">
							{#if hosts.length}
								<div class="p-4 text-sm">
									<h3 class="mb-2 text-xs text-muted-foreground">
										{usual
											? t('{hosts}, as the one of all hosts', { hosts: many(hosts.length, 'host') })
											: many(hosts.length, 'host')}
									</h3>
									<ul class="flex flex-wrap gap-x-4 gap-y-2">
										{#each every ? hosts : hosts.slice(0, FEW) as h (h)}
											<li>
												<a
													href={link(`/hosts/${encodeURIComponent(h)}`)}
													class="touch-area relative font-medium wrap-anywhere underline-offset-4 hover:underline"
												>
													{h}
												</a>
											</li>
										{/each}
									</ul>
									{#if hosts.length > FEW}
										<Button
											variant="ghost"
											size="sm"
											class="mt-2 -ml-2"
											onclick={() => (every = !every)}
										>
											{every ? t('Show fewer') : t('Show {n} more', { n: hosts.length - FEW })}
										</Button>
									{/if}
								</div>
							{/if}
							{#if places.length}
								<ul class="divide-y">
									{#each places as p (p.about + p.label)}
										<li class="relative flex min-h-12 items-center gap-3 px-4 py-2 text-sm">
											<span class="min-w-0 flex-1 wrap-anywhere">
												{#if p.href}
													<a
														href={p.href}
														class="font-medium underline-offset-4 after:absolute after:inset-0 hover:underline"
													>
														{p.label}
													</a>
												{:else}<span class="font-medium">{p.label}</span>{/if}
											</span>
											<span class="shrink-0 text-xs text-muted-foreground">{p.about}</span>
										</li>
									{/each}
								</ul>
							{/if}
						</div>
					{:else}
						<p class="rounded-xl bg-card p-5 text-sm text-muted-foreground">
							{t('Nothing uses it yet.')}
						</p>
					{/if}
					{#if inFiles?.access && !usual}
						<div class="mt-3"><AsDefault {name} done={load} /></div>
					{/if}
				</Section>

				{#if secret.fields.public_key}
					<Section title={t('Let it into a host')}>
						<div class="{box} p-4">
							<LetIn publicKey={secret.fields.public_key} user={secret.fields.user} />
						</div>
					</Section>
				{/if}

				<Section title={t('How to use it')}>
					<div class="{box} space-y-5 p-4 text-sm">
						{#if inFiles?.access}
							<div>
								<p class="mb-2">
									{t('To get into a host, choose it in “Add a host”, or write in hosts.yaml:')}
								</p>
								<CommandLine command={inFiles.access} />
							</div>
						{/if}
						{#if inFiles?.task.length}
							<div>
								<p class="mb-2">{t('In a task, write this where the value goes:')}</p>
								<div class="space-y-2">
									{#each inFiles.task as command (command)}<CommandLine {command} />{/each}
								</div>
							</div>
						{/if}
					</div>
				</Section>

				{#if secret.kind === 'ssh_key' && (isAdmin() || secret.tasks)}
					<Section title={t('The tasks and this key')}>
						<div class="{box} flex flex-wrap items-center justify-between gap-4 p-4 text-sm">
							<p class="max-w-prose text-pretty">
								{#if secret.tasks}
									<b>{t('The tasks can read the private key.')}</b>
									{t('Who writes a task can copy it.')}
								{:else}
									<b>{t('No task can read the private key.')}</b>
									{t('It only gets into the hosts, and most keys should stay like this.')}
								{/if}
							</p>
							<Button variant="outline" onclick={() => (allowing = true)}>
								{secret.tasks ? t('Close it to the tasks') : t('Let tasks read it')}
							</Button>
						</div>
					</Section>
				{/if}
			</div>
			<Section title={t('What is known')}>
				<dl class="{box} divide-y px-4 py-1.5 text-sm">
					{@render fact(t('Kind'), kindOf(secret.kind).label)}
					{#if secret.fields.user}{@render fact(t('User'), secret.fields.user)}{/if}
					{#if secret.fields.public_key}
						{@render fact(t('Public key'), secret.fields.public_key, true)}
					{/if}
					{#if secret.fields.fingerprint}
						{@render fact(t('Fingerprint'), secret.fields.fingerprint)}
					{/if}
					{#if secret.kind === 'fields'}
						{@render fact(t('Fields'), secret.hidden.join(', '))}
					{/if}
					<div class="py-2.5">
						<dt class="text-[13px] text-muted-foreground">{t('Good until')}</dt>
						<dd class="mt-0.5"><Ending {secret} none={t('It has no end')} /></dd>
					</div>
					{#if secret.created}
						{@render fact(t('Created'), by(secret.created, secret.created_by))}
					{/if}
					{#if secret.updated !== secret.created}
						{@render fact(t('Last change'), by(secret.updated, secret.updated_by))}
					{/if}
					{@render fact(t('Last used'), secret.used ? ago(secret.used) : t('Not yet'))}
				</dl>
			</Section>
		</div>
	{:else if !failed && !fleet.error}
		<Skeleton class="h-80 rounded-xl" aria-hidden="true" />
		<p class="sr-only" role="status">{t('Loading')}</p>
	{/if}
</Page>

{#if secret}
	<SecretForm
		bind:open={replacing}
		old={secret}
		{inside}
		{anyway}
		needed={() => load().then(() => (keeping = true))}
		saved={(s) => {
			secret = s;
			// Of a key, the window itself says what comes next.
			if (s.kind !== 'ssh_key') toast.success(t('Replaced {name}', { name: s.name }));
		}}
	/>
	<SecretForm bind:open={another} first="ssh_key" saved={(s) => (next = s.name)} />
	<Confirm
		bind:open={keeping}
		title={t('{name} gets into hosts', { name })}
		action={t('Make another key')}
		run={async () => void (another = true)}
		other={{ action: t('Replace anyway'), run: () => ((anyway = true), (replacing = true)) }}
	>
		<p>{t('Capiops will be locked out of these until they have the new key:')}</p>
		{@render lines(opens)}
		<p>
			{t(
				'The safe way: make another key with another name, put it on the hosts, and then change them to it.'
			)}
		</p>
	</Confirm>
	<SecretEdit bind:open={editing} {secret} saved={(s) => (secret = s)} />

	<Confirm
		bind:open={sure}
		title={t('{name} is in use', { name })}
		action={t('Continue')}
		danger
		run={async () => void (deleting = true)}
	>
		<p>{t('Without it, these stop working:')}</p>
		{@render lines(stops)}
	</Confirm>
	<Confirm
		bind:open={deleting}
		title={t('Delete {name} for good?', { name })}
		action={t('Delete')}
		danger
		run={() => remove(used)}
	>
		{used
			? t('Still in use: {where}.', { where: usage(secret, fleet.hosts ?? []).toLowerCase() })
			: t('Nothing in this project uses it.')}
		{t('It cannot come back, and nobody can read what it has.')}
	</Confirm>
	<Confirm
		bind:open={allowing}
		title={secret.tasks ? t('Close this key to the tasks?') : t('Let the tasks read this key?')}
		action={secret.tasks ? t('Close it') : t('Let them read it')}
		danger={!secret.tasks}
		run={allow}
	>
		{#if secret.tasks}
			{t('The tasks that read the private key stop working. The hosts go on as they are.')}
		{:else}
			{t(
				'Who can change a task of this project will be able to copy the private key, and get into the hosts without capiops. Only do it if a task really needs the key.'
			)}
		{/if}
	</Confirm>
{/if}
