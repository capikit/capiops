<script lang="ts">
	import { page } from '$app/state';
	import { toast } from 'svelte-sonner';
	import { canRun, condition, fleet, readProject, readRuns, runsOf } from '#lib/fleet.svelte.js';
	import { api, get, message } from '#lib/api.js';
	import { here, link } from '#lib/here.js';
	import { inWords } from '#lib/light.js';
	import { address, ago, gb, many, reach, runName, silent, diskUse } from '#lib/format.js';
	import { t } from '#lib/i18n/text.js';
	import { ask, isAdmin, keepsVault, session } from '#lib/session.svelte.js';
	import type { Identity } from '#lib/types.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Spinner } from '#lib/components/ui/spinner/index.js';
	import { Skeleton } from '#lib/components/ui/skeleton/index.js';
	import HowItIs, { type Fact } from '#lib/components/HowItIs.svelte';
	import * as Tabs from '#lib/components/ui/tabs/index.js';
	import IdentityCheck from '#lib/components/IdentityCheck.svelte';
	import LoadFailed from '#lib/components/LoadFailed.svelte';
	import Nothing from '#lib/components/Nothing.svelte';
	import Page from '#lib/components/Page.svelte';
	import Panel from '#lib/components/Panel.svelte';
	import Problem from '#lib/components/Problem.svelte';
	import RunList from '#lib/components/RunList.svelte';

	const name = $derived(page.params.name!);
	const host = $derived(fleet.hosts?.find((h) => h.name === name));
	const now = $derived(condition(name));
	const runs = $derived(runsOf(name));
	const FEW = 10;
	let all = $state(false);
	const tasks = $derived(
		host ? (fleet.tasks ?? []).filter((t) => !t.error && reach([host], t.hosts ?? []).length) : []
	);
	const last = $derived(now.run?.summary?.hosts.find((h) => h.host === name));
	/** Capiops did not get into it. */
	const cut = $derived(!!last && silent(last));
	const facts = $derived.by((): Fact[] => {
		if (!host) return [];
		const out: Fact[] = [];
		if (cut) out.push({ label: t('Connection'), value: now.text });
		if (now.light === 'failed' && !cut && now.run)
			out.push({
				label: t('Last run'),
				value: `${runName(now.run)}: ${now.why}`,
				href: link(`/executions/${now.run.id}`)
			});
		if (host.access)
			out.push({
				label: t('Credential'),
				value: t('Gets in with {name}, of the vault', { name: host.access }),
				href: keepsVault() ? link(`/vault/${encodeURIComponent(host.access)}`) : undefined
			});
		const use = diskUse(host);
		if (use !== undefined) {
			const free = t('{free} free of {all}', {
				free: gb(host.facts?.disk_free_mb),
				all: gb(host.facts?.disk_mb)
			});
			out.push({
				label: t('Disk'),
				value: use >= 75 ? `${t('{use}% full', { use })}, ${free}` : free,
				tone: use >= 90 ? 'bad' : use >= 75 ? 'busy' : undefined
			});
		}
		const f = host.facts;
		const more: [string, string][] = [
			[t('System'), [f?.os, f?.os_version].filter(Boolean).join(' ')],
			[t('Kernel'), f?.kernel ?? ''],
			[
				t('Processor'),
				[f?.cpus && many(Number(f.cpus), 'CPU'), f?.arch].filter(Boolean).join(', ')
			],
			[t('Memory'), f?.memory_mb ? gb(f.memory_mb) : ''],
			[t('Groups'), host.groups.join(', ')],
			[t('Written in'), host.file ?? '']
		];
		for (const [label, value] of more) if (value) out.push({ label, value });
		return out;
	});
	const how = $derived(
		now.light === 'running'
			? { tone: 'busy' as const, text: t('Running') }
			: cut
				? { tone: 'bad' as const, text: t('No connection') }
				: now.light === 'failed'
					? { tone: 'bad' as const, text: t('Failed {ago}', { ago: ago(now.run!.started) }) }
					: now.light === 'ok'
						? { tone: 'ok' as const, text: t('Worked {ago}', { ago: ago(now.run!.started) }) }
						: { tone: 'off' as const, text: now.text }
	);
	let tab = $state('runs');
	let identity = $state<Identity>();
	let trouble = $state('');
	let busy = $state(false);
	const route = $derived(here(`/hosts/${encodeURIComponent(name)}/identity`));

	async function busily(what: () => Promise<void>) {
		busy = true;
		trouble = '';
		try {
			await what();
		} catch (e) {
			trouble = message(e);
		} finally {
			busy = false;
		}
	}
	async function look() {
		const now = await get<Identity>(route);
		if (now.known) toast.success(t('It is known, and it is still the same'));
		else identity = now;
	}
	async function trust() {
		await api('PUT', route, { trust: identity?.fingerprint });
		identity = undefined;
		toast.success(t('{name} is trusted now', { name }));
	}
</script>

{#snippet state()}
	<p class="text-[15px]">
		<span class={inWords[how.tone]}>{how.text}</span>{#if host?.protected}<span
				class="text-muted-foreground"
			>
				, {t('protected')}
			</span>{/if}
	</p>
{/snippet}

{#snippet identify()}
	<Button variant="outline" size="sm" disabled={busy} onclick={() => busily(look)}>
		{#if busy && !identity}
			<Spinner data-icon="inline-start" /> {t('Asking the host')}
		{:else}{t('See its identity')}{/if}
	</Button>
	{#if !identity && trouble}<div class="mt-3"><Problem text={trouble} /></div>{/if}
{/snippet}

{#snippet tools()}
	<Button
		variant="outline"
		href={link(
			`/hosts/edit?host=${encodeURIComponent(name)}&file=${encodeURIComponent(host?.file ?? 'hosts.yaml')}`
		)}
	>
		{t('Edit')}
	</Button>
	{#if !host?.protected}
		<Button variant="outline" onclick={() => (session.terminal = name)}>
			{t('Open terminal')}
		</Button>
	{/if}
	<Button onclick={() => ask({ hosts: [name] })}>
		{t('Run a command')}
	</Button>
{/snippet}

<Page
	title={name}
	about={host && address(host)}
	back={link('/hosts')}
	actions={host && fleet.runs ? state : undefined}
	tools={host && isAdmin() ? tools : undefined}
>
	<LoadFailed text={fleet.error} retry={() => (readProject(), readRuns())} class="mb-6" />
	{#if fleet.hosts && !host}
		<Nothing
			pose="oops"
			title={t('There is no host called {name}', { name })}
			text={t('It can have another name now, or it left the project.')}
		>
			<Button variant="outline" href={link('/hosts')}>{t('See all hosts')}</Button>
		</Nothing>
	{:else if host && fleet.runs}
		<div class="grid gap-x-8 gap-y-7 lg:grid-cols-[minmax(0,1fr)_19rem]">
			<Tabs.Root bind:value={tab} class="min-w-0">
				<Tabs.List variant="line" class="w-full justify-start border-b *:flex-none *:px-3">
					<Tabs.Trigger value="runs">{t('What ran here')}</Tabs.Trigger>
					<Tabs.Trigger value="tasks">{t('Tasks for it')}</Tabs.Trigger>
				</Tabs.List>
				<Tabs.Content value="runs" class="mt-5">
					{#if runs.length}
						<RunList runs={runs.slice(0, all ? undefined : FEW)} host={name} />
						{#if runs.length > FEW}
							<Button variant="ghost" size="sm" class="mt-2" onclick={() => (all = !all)}>
								{all ? t('Show fewer') : t('Show {n} more', { n: runs.length - FEW })}
							</Button>
						{/if}
					{:else}
						<p class="rounded-xl bg-card p-5 text-sm text-pretty text-muted-foreground">
							{t(
								'Nothing has run here yet. The first task or command also reads the system, the memory and the disk.'
							)}
						</p>
					{/if}
				</Tabs.Content>
				<Tabs.Content value="tasks" class="mt-5">
					{#if tasks.length}
						<ul class="divide-y overflow-hidden rounded-xl bg-card">
							{#each tasks as task (task.file + task.line)}
								<li
									class="relative flex min-h-14 items-center gap-3 py-2 pr-2 pl-4 hover:bg-muted/60"
								>
									<div class="min-w-0 flex-1">
										<a
											href={link(`/tasks/${encodeURIComponent(task.name)}`)}
											class="block truncate text-sm font-medium after:absolute after:inset-0"
										>
											{task.name}
										</a>
										<p class="truncate text-xs text-muted-foreground">{task.description}</p>
									</div>
									{#if canRun(task, [name])}
										<Button
											variant="ghost"
											class="relative z-10"
											aria-label={t('Run {task} on {host}', { task: task.name, host: name })}
											onclick={() => ask({ task, hosts: [name] })}
										>
											{t('Run')}
										</Button>
									{/if}
								</li>
							{/each}
						</ul>
					{:else}
						<p class="rounded-xl bg-card p-5 text-sm text-muted-foreground">
							{t('No task says that it runs here.')}
						</p>
					{/if}
				</Tabs.Content>
			</Tabs.Root>
			<!-- On a phone, what is wrong comes before what ran. -->
			<aside
				class={['min-w-0', how.tone === 'bad' && 'max-lg:order-first']}
				aria-label={t('How it is')}
			>
				<HowItIs {facts} children={isAdmin() ? identify : undefined} />
				{#if host.read}
					<p class="mt-3 px-4 text-[13px] text-muted-foreground">
						{t('Read {ago}. Each execution reads it again.', { ago: ago(host.read) })}
					</p>
				{/if}
			</aside>
		</div>
	{:else if !fleet.error}
		<Skeleton class="h-80 rounded-xl" aria-hidden="true" />
		<p class="sr-only" role="status">{t('Loading')}</p>
	{/if}
</Page>

<Panel
	bind:open={() => identity !== undefined, (o) => !o && ((identity = undefined), (trouble = ''))}
	title={t('The identity of {name}', { name })}
	onsubmit={() => busily(trust)}
>
	{#if identity}<IdentityCheck {identity} {name} />{/if}
	<Problem text={trouble} />
	{#snippet footer()}
		{#if identity && !identity.changed}
			<Button type="submit" disabled={busy}>{t('Yes, it is mine')}</Button>
		{/if}
	{/snippet}
</Panel>
