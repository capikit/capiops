<script lang="ts">
	import ExternalLink from '@lucide/svelte/icons/external-link';
	import { onMount } from 'svelte';
	import { toast } from 'svelte-sonner';
	import { now as speaks, t } from '#lib/i18n/text.js';
	import { said } from '#lib/i18n/said.js';
	import { api, get, message } from '#lib/api.js';
	import { wrongIn } from '#lib/signin.js';
	import type { Https } from '#lib/types.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import * as Field from '#lib/components/ui/field/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import * as Select from '#lib/components/ui/select/index.js';
	import { Spinner } from '#lib/components/ui/spinner/index.js';
	import Confirm from './Confirm.svelte';
	import FormField from './FormField.svelte';
	import LoadFailed from './LoadFailed.svelte';
	import Panel from './Panel.svelte';
	import Problem from './Problem.svelte';
	import Section from './Section.svelte';
	import Rich from '#lib/i18n/Rich.svelte';

	let now = $state<Https>();
	let failed = $state('');
	let open = $state(false);
	let deleting = $state(false);
	let busy = $state(false);
	let wrong = $state<Record<string, string>>({});
	let domain = $state('');
	let token = $state('');
	/** Empty follows the server. */
	let ip = $state('');

	/** The name says which service it is of, and so whose token. */
	const of = (name: string) => (/^[^.]*$|\.duckdns\.org$/.test(name.trim()) ? 'duckdns' : 'desec');
	const keeps = $derived(now?.enabled && now.provider === of(domain));
	/** One address is nothing to choose. */
	const choose = $derived(now && (now.places.length > 1 || now.ip !== now.places[0]?.ip));
	const usual = $derived(now?.places.find((p) => p.usual)?.ip ?? '');
	const usually = $derived(t('The usual one of the server ({ip})', { ip: usual || t('none now') }));
	const typed = () => (wrong = {});
	const day = (at?: string) =>
		at ? new Date(at).toLocaleDateString(speaks.locale(), { dateStyle: 'long' }) : '';

	// The certificate comes by itself, so the page looks again while it does not.
	let wait: ReturnType<typeof setTimeout>;
	async function load() {
		clearTimeout(wait);
		try {
			const before = now?.state;
			now = await get<Https>('/domain');
			failed = '';
			if (before === 'pending' && now.state === 'issued') toast.success(t('The certificate came'));
		} catch (e) {
			failed = message(e);
		}
		if (now?.state === 'pending') wait = setTimeout(load, 3000);
	}
	onMount(() => {
		load();
		return () => clearTimeout(wait);
	});

	function start() {
		domain = now?.domain ?? '';
		ip = now?.enabled && !now.auto_ip ? (now.ip ?? '') : '';
		token = '';
		wrong = {};
		open = true;
	}

	async function save() {
		wrong = {};
		busy = true;
		try {
			now = await api<Https>('PUT', '/domain', { domain, token, ip });
			open = false;
			token = '';
			clearTimeout(wait);
			wait = setTimeout(load, 2000);
		} catch (e) {
			wrong = wrongIn(e, ['domain', 'token', 'ip']);
		} finally {
			busy = false;
		}
	}

	/** Saving the same again does not wait for the next try. */
	async function again() {
		busy = true;
		try {
			now = await api<Https>('PUT', '/domain', {
				domain: now?.domain,
				ip: now?.auto_ip ? '' : now?.ip
			});
			clearTimeout(wait);
			wait = setTimeout(load, 2000);
		} catch (e) {
			toast.error(message(e));
		} finally {
			busy = false;
		}
	}

	async function remove() {
		await api('DELETE', '/domain');
		await load();
	}
</script>

<Section title={t('Name of this server')}>
	<LoadFailed text={failed} retry={load} />
	{#if now && !now.enabled}
		<div class="flex flex-wrap items-center justify-between gap-x-6 gap-y-3 rounded-xl bg-card p-4">
			<p class="min-w-0 flex-1 basis-60 text-sm text-pretty text-muted-foreground">
				<Rich
					text={'It opens by its address, and browsers warn about its certificate. With a name, like {example}, they do not warn anymore. It is free, and the server stays closed to the internet.'}
				>
					{#snippet example()}<span class="whitespace-nowrap text-foreground">
							my-home.duckdns.org
						</span>{/snippet}
				</Rich>
			</p>
			<Button variant="outline" onclick={start}>{t('Give it a name')}</Button>
		</div>
	{:else if now}
		<div class="rounded-xl bg-card p-4">
			<div class="flex flex-wrap items-start justify-between gap-x-6 gap-y-3">
				<div class="min-w-0 flex-1 basis-60 text-sm">
					<p class="text-[15px] font-medium wrap-anywhere">{now.domain}</p>
					<p class="mt-1 text-pretty text-muted-foreground" role="status">
						{#if now.state === 'issued'}
							{t(
								'Browsers trust it. The certificate is good until {day}, and the server renews it by itself.',
								{ day: day(now.not_after) }
							)}
						{:else if now.state === 'pending'}
							<Spinner class="mr-1 inline size-3.5 align-[-2px]" />
							{t('Getting the certificate, which takes a minute or two. You can leave this page.')}
						{:else}
							{t('It has no certificate yet.')}
						{/if}
					</p>
					<p class="mt-1 wrap-anywhere text-muted-foreground">
						{now.auto_ip
							? t('Leads to {ip}, and follows the server if this changes', { ip: now.ip ?? '' })
							: t('Leads to {ip}', { ip: now.ip ?? '' })}
					</p>
				</div>
				<div class="flex flex-wrap gap-2">
					{#if now.state === 'issued' && !now.url?.includes(location.host)}
						<Button href={now.url}>
							{t('Open by this name')}
							<ExternalLink data-icon="inline-end" />
						</Button>
					{/if}
					{#if now.error}
						<Button variant="outline" disabled={busy} onclick={again}>{t('Try again now')}</Button>
					{/if}
					<Button variant="outline" onclick={start}>{t('Change')}</Button>
					<Button
						variant="ghost"
						class="text-muted-foreground"
						aria-label={t('Take the name out')}
						onclick={() => (deleting = true)}
					>
						{t('Take out')}
					</Button>
				</div>
			</div>
			{#if now.error}
				<div class="mt-3">
					<Problem text={t('The last try failed: {why}', { why: said(now.error) })} />
				</div>
			{/if}
			{#if now.resolves === false}
				<div class="mt-3">
					<Problem
						warning
						text={t(
							'The network of the server does not find this name yet. If it stays so for more than some minutes, the router hides names of private addresses: allow {name} there, in the protection against DNS rebinding.',
							{ name: now.domain ?? '' }
						)}
					/>
				</div>
			{/if}
		</div>
	{/if}
</Section>

<Panel
	bind:open
	title={now?.enabled ? t('Change the name') : t('Give this server a name')}
	about={t('The name leads only to your private network. Who is outside of it does not get in.')}
	error={wrong.form ?? ''}
	typed
	onsubmit={save}
>
	<Field.Group class="gap-6">
		<p class="text-sm text-pretty text-muted-foreground">
			<Rich
				text={'Open {site}, sign in, and choose a name there: it is free. The token is in the same page. A name of desec.io is good too.'}
			>
				{#snippet site()}<a
						href="https://www.duckdns.org"
						target="_blank"
						rel="noreferrer"
						class="text-foreground underline underline-offset-4"
					>
						duckdns.org
					</a>{/snippet}
			</Rich>
		</p>
		<FormField id="name-domain" label={t('Name')} error={wrong.domain}>
			{#snippet children(p)}
				<Input
					{...p}
					bind:value={domain}
					oninput={typed}
					placeholder="my-home.duckdns.org"
					autocapitalize="off"
					autocomplete="off"
					spellcheck={false}
					required
				/>
			{/snippet}
		</FormField>
		<FormField
			id="name-token"
			label={t('Token')}
			help={keeps
				? t('Empty keeps the one that is there.')
				: t('It stays in the vault of this server, and nobody sees it again.')}
			error={wrong.token}
		>
			{#snippet children(p)}
				<Input
					{...p}
					type="password"
					bind:value={token}
					oninput={typed}
					autocomplete="off"
					required={!keeps}
				/>
			{/snippet}
		</FormField>
		{#if choose}
			<FormField
				id="name-ip"
				label={t('Network where you use it')}
				help={t(
					'The name only works in this one. With a VPN that reaches the server from everywhere, choose the VPN.'
				)}
				error={wrong.ip}
			>
				{#snippet children(p)}
					<Select.Root type="single" bind:value={ip}>
						<Select.Trigger {...p} class="w-full">
							{ip || usually}
						</Select.Trigger>
						<Select.Content>
							<Select.Group>
								<Select.Item value="" class="min-h-10">
									{usually}
								</Select.Item>
								{#each now?.places.filter((x) => !x.usual) ?? [] as x (x.ip)}
									<Select.Item value={x.ip} class="min-h-10">{x.ip} ({x.network})</Select.Item>
								{/each}
							</Select.Group>
						</Select.Content>
					</Select.Root>
				{/snippet}
			</FormField>
		{/if}
		<p class="text-xs text-pretty text-muted-foreground">
			<Rich
				text={"The certificate is of Let's Encrypt, a public authority. By going on, you accept its {terms}, and the name goes in the public list of certificates."}
			>
				{#snippet terms()}<a
						href="https://letsencrypt.org/repository/"
						target="_blank"
						rel="noreferrer"
						class="underline underline-offset-4"
					>
						{t('terms')}
					</a>{/snippet}
			</Rich>
		</p>
	</Field.Group>
	{#snippet footer()}
		<Button variant="outline" onclick={() => (open = false)}>{t('Cancel')}</Button>
		<Button type="submit" disabled={busy}>
			{#if busy}<Spinner data-icon="inline-start" />{/if}
			{t('Save')}
		</Button>
	{/snippet}
</Panel>

<Confirm
	bind:open={deleting}
	title={t('Take out {name}?', { name: now?.domain ?? '' })}
	action={t('Take it out')}
	danger
	run={remove}
>
	{t(
		'Who uses this name has to open the server by its address again, where the browser warns. What is in the DNS service stays there.'
	)}
</Confirm>
