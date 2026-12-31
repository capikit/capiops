<script lang="ts">
	import { page } from '$app/state';
	import Cable from '@lucide/svelte/icons/cable';
	import KeyRound from '@lucide/svelte/icons/key-round';
	import HardDrive from '@lucide/svelte/icons/hard-drive';
	import ListChecks from '@lucide/svelte/icons/list-checks';
	import Server from '@lucide/svelte/icons/server';
	import Pencil from '@lucide/svelte/icons/pencil';
	import Play from '@lucide/svelte/icons/play';
	import ShieldCheck from '@lucide/svelte/icons/shield-check';
	import ShieldQuestion from '@lucide/svelte/icons/shield-question-mark';
	import SquareTerminal from '@lucide/svelte/icons/square-terminal';
	import Terminal from '@lucide/svelte/icons/terminal';
	import { toast } from 'svelte-sonner';
	import { canRun, condition, fleet, readProject, readRuns, runsOf } from '#lib/fleet.svelte.js';
	import { api, get, message } from '#lib/api.js';
	import { here, link } from '#lib/here.js';
	import { address, ago, gb, many, reach, runName, silent, diskUse } from '#lib/format.js';
	import { ask, isAdmin, keepsVault, session } from '#lib/session.svelte.js';
	import type { Identity } from '#lib/types.js';
	import { Badge } from '#lib/components/ui/badge/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Spinner } from '#lib/components/ui/spinner/index.js';
	import { Skeleton } from '#lib/components/ui/skeleton/index.js';
	import CommandLine from '#lib/components/CommandLine.svelte';
	import HowItIs, { type Fact } from '#lib/components/HowItIs.svelte';
	import * as Tabs from '#lib/components/ui/tabs/index.js';
	import IdentityCheck from '#lib/components/IdentityCheck.svelte';
	import LoadFailed from '#lib/components/LoadFailed.svelte';
	import Nothing from '#lib/components/Nothing.svelte';
	import Page from '#lib/components/Page.svelte';
	import Panel from '#lib/components/Panel.svelte';
	import Problem from '#lib/components/Problem.svelte';
	import RunList from '#lib/components/RunList.svelte';
	import Section from '#lib/components/Section.svelte';
	import StateDot from '#lib/components/StateDot.svelte';

	const name = $derived(page.params.name!);
	const host = $derived(fleet.hosts?.find((h) => h.name === name));
	const now = $derived(condition(name));
	const runs = $derived(runsOf(name));
	const FEW = 10;
	let all = $state(false);
	const tasks = $derived(
		host ? (fleet.tasks ?? []).filter((t) => !t.error && reach([host], t.hosts ?? []).length) : []
	);
	const about = $derived.by((): [string, string][] => {
		const f = host?.facts;
		if (!f) return [];
		const all: [string, string][] = [
			['System', [f.os, f.os_version].filter(Boolean).join(' ')],
			['Kernel', f.kernel],
			['Processor', [f.cpus && many(Number(f.cpus), 'CPU'), f.arch].filter(Boolean).join(', ')],
			['Memory', gb(f.memory_mb)]
		];
		return all.filter(([, v]) => v);
	});
	const facts = $derived.by((): Fact[] => {
		if (!host) return [];
		const out: Fact[] = [];
		const end = now.run?.summary?.hosts.find((h) => h.host === name);
		const cut = !!end && silent(end);
		out.push({
			icon: Cable,
			label: 'Connection',
			value: cut ? now.text : end ? 'It answers by SSH' : 'Nothing has got into it yet',
			state: cut
				? { tone: 'bad', label: 'No connection' }
				: end
					? { tone: 'ok', label: 'OK' }
					: { tone: 'off', label: 'Not used yet' }
		});
		if (host.access)
			out.push({
				icon: KeyRound,
				label: 'Credential',
				value: `Gets in with ${host.access}, of the vault`,
				href: keepsVault() ? link(`/vault/${encodeURIComponent(host.access)}`) : undefined
			});
		if (now.run && !cut)
			out.push({
				icon: ListChecks,
				label: 'Last run',
				value:
					now.light === 'failed'
						? `${runName(now.run)}, ${ago(now.run.started)}: ${now.text.replace(/^Failed: /, '')}`
						: `${runName(now.run)}, ${ago(now.run.started)}`,
				href: link(`/executions/${now.run.id}`),
				state: {
					ok: { tone: 'ok' as const, label: 'OK' },
					failed: { tone: 'bad' as const, label: 'Failed' },
					running: { tone: 'busy' as const, label: 'Running' },
					unknown: { tone: 'off' as const, label: 'Stopped' }
				}[now.light]
			});
		const use = diskUse(host);
		if (use !== undefined)
			out.push({
				icon: HardDrive,
				label: 'Disk',
				value: `${gb(host.facts?.disk_free_mb)} free of ${gb(host.facts?.disk_mb)}`,
				state:
					use >= 90
						? { tone: 'bad', label: `${use}% full` }
						: use >= 75
							? { tone: 'busy', label: `${use}% full` }
							: { tone: 'ok', label: 'OK' }
			});
		const f = host.facts;
		if (f?.os)
			out.push({
				icon: Server,
				label: 'Machine',
				value: [
					[f.os, f.os_version].filter(Boolean).join(' '),
					f.cpus && many(Number(f.cpus), 'CPU'),
					f.memory_mb && `${gb(f.memory_mb)} of memory`
				]
					.filter(Boolean)
					.join(', ')
			});
		return out;
	});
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
		if (now.known) toast.success(`It is known, and it is still the same`);
		else identity = now;
	}
	async function trust() {
		await api('PUT', route, { trust: identity?.fingerprint });
		identity = undefined;
		toast.success(`${name} is trusted now`);
	}

	const box = 'divide-y overflow-hidden rounded-xl border bg-card';
</script>

{#snippet state()}
	{#if now.light === 'running'}
		<StateDot tone="busy" label="Running" />
	{:else if now.light === 'ok'}
		<StateDot tone="ok" label="Worked {ago(now.run!.started)}" />
	{:else if now.light === 'unknown'}
		<StateDot tone="off" label={now.text} />
	{/if}
	{#if host?.protected}
		<Badge variant="secondary"><ShieldCheck /> Protected</Badge>
	{/if}
{/snippet}

{#snippet tools()}
	<Button
		variant="outline"
		href={link(
			`/hosts/edit?host=${encodeURIComponent(name)}&file=${encodeURIComponent(host?.file ?? 'hosts.yaml')}`
		)}
	>
		<Pencil data-icon="inline-start" /> Edit
	</Button>
	{#if !host?.protected}
		<Button variant="outline" onclick={() => (session.terminal = name)}>
			<Terminal data-icon="inline-start" /> Open terminal
		</Button>
	{/if}
	<Button onclick={() => ask({ hosts: [name] })}>
		<SquareTerminal data-icon="inline-start" /> Run a command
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
			title="There is no host called {name}"
			text="It can have another name now, or it left the project."
		>
			<Button variant="outline" href={link('/hosts')}>See all hosts</Button>
		</Nothing>
	{:else if host && fleet.runs}
		<div class="flex flex-col gap-8">
			<Section title="How it is"><HowItIs {facts} /></Section>
			<Tabs.Root bind:value={tab}>
				<Tabs.List variant="line" class="w-full justify-start border-b *:flex-none *:px-3">
					<Tabs.Trigger value="runs">What ran here</Tabs.Trigger>
					<Tabs.Trigger value="tasks">Tasks for it</Tabs.Trigger>
					<Tabs.Trigger value="details">Details</Tabs.Trigger>
				</Tabs.List>
				<Tabs.Content value="runs" class="mt-5">
					{#if runs.length}
						<RunList runs={runs.slice(0, all ? undefined : FEW)} host={name} />
						{#if runs.length > FEW}
							<Button variant="ghost" size="sm" class="mt-2" onclick={() => (all = !all)}>
								{all ? 'Show fewer' : `Show ${runs.length - FEW} more`}
							</Button>
						{/if}
					{:else}
						<p
							class="rounded-xl border border-dashed p-5 text-sm text-pretty text-muted-foreground"
						>
							Nothing has run here yet. The first task or command also reads the system, the memory
							and the disk.
						</p>
					{/if}
				</Tabs.Content>
				<Tabs.Content value="tasks" class="mt-5">
					{#if tasks.length}
						<ul class={box}>
							{#each tasks as t (t.file + t.line)}
								<li
									class="relative flex min-h-14 items-center gap-3 py-2 pr-2 pl-4 hover:bg-muted/60"
								>
									<div class="min-w-0 flex-1">
										<a
											href={link(`/tasks/${encodeURIComponent(t.name)}`)}
											class="block truncate text-sm font-medium after:absolute after:inset-0"
										>
											{t.name}
										</a>
										<p class="truncate text-xs text-muted-foreground">{t.description}</p>
									</div>
									{#if canRun(t, [name])}
										<Button
											variant="outline"
											class="relative z-10"
											aria-label="Run {t.name} on {name}"
											onclick={() => ask({ task: t, hosts: [name] })}
										>
											<Play data-icon="inline-start" /> Run
										</Button>
									{/if}
								</li>
							{/each}
						</ul>
					{:else}
						<p class="rounded-xl border border-dashed p-5 text-sm text-muted-foreground">
							No task says that it runs here.
						</p>
					{/if}
				</Tabs.Content>
				<Tabs.Content value="details" class="mt-5">
					<dl
						class="grid gap-x-6 gap-y-3 rounded-xl border bg-card p-4 text-sm sm:grid-cols-[minmax(10rem,auto)_1fr]"
					>
						{#each about as [k, v] (k)}
							<dt class="text-muted-foreground">{k}</dt>
							<dd class="min-w-0 wrap-anywhere">{v}</dd>
						{/each}
						{#if host.file}
							<dt class="text-muted-foreground">Written in</dt>
							<dd class="min-w-0 wrap-anywhere">{host.file}</dd>
						{/if}
						{#if host.groups.length}
							<dt class="text-muted-foreground">Groups</dt>
							<dd class="flex min-w-0 flex-wrap gap-1.5">
								{#each host.groups as g (g)}<Badge variant="secondary">{g}</Badge>{/each}
							</dd>
						{/if}
						{#if isAdmin()}
							<dt class="text-muted-foreground">Identity</dt>
							<dd class="min-w-0">
								<Button variant="outline" size="sm" disabled={busy} onclick={() => busily(look)}>
									{#if busy && !identity}
										<Spinner data-icon="inline-start" /> Asking the host
									{:else}
										<ShieldQuestion data-icon="inline-start" /> See its identity
									{/if}
								</Button>
								{#if !identity && trouble}<div class="mt-3"><Problem text={trouble} /></div>{/if}
							</dd>
						{/if}
					</dl>
					{#if host.read}
						<p class="mt-3 text-xs text-muted-foreground">
							Read {ago(host.read)}. Each execution reads it again.
						</p>
					{/if}
				</Tabs.Content>
			</Tabs.Root>
		</div>
	{:else if !fleet.error}
		<Skeleton class="h-80 rounded-xl" aria-hidden="true" />
		<p class="sr-only" role="status">Loading</p>
	{/if}
</Page>

<Panel
	bind:open={() => identity !== undefined, (o) => !o && ((identity = undefined), (trouble = ''))}
	title="The identity of {name}"
	onsubmit={() => busily(trust)}
>
	{#if identity}<IdentityCheck {identity} {name} />{/if}
	<Problem text={trouble} />
	{#snippet footer()}
		{#if identity && !identity.changed}
			<Button type="submit" disabled={busy}>Yes, it is mine</Button>
		{/if}
	{/snippet}
</Panel>
