<script lang="ts">
	import { page } from '$app/state';
	import CircleAlert from '@lucide/svelte/icons/circle-alert';
	import ChevronRight from '@lucide/svelte/icons/chevron-right';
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
	import { address, ago, gb, many, reach, runName, diskUse } from '#lib/format.js';
	import { ask, isAdmin, session } from '#lib/session.svelte.js';
	import type { Identity } from '#lib/types.js';
	import { Badge } from '#lib/components/ui/badge/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Spinner } from '#lib/components/ui/spinner/index.js';
	import { Skeleton } from '#lib/components/ui/skeleton/index.js';
	import CommandLine from '#lib/components/CommandLine.svelte';
	import Disk from '#lib/components/Disk.svelte';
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
	<Button variant="outline" href={link(`/hosts/edit?host=${encodeURIComponent(name)}`)}>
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
			text="It can have another name now, or it left hosts.yaml."
		>
			<Button variant="outline" href={link('/hosts')}>See all hosts</Button>
		</Nothing>
	{:else if host && fleet.runs}
		{#if now.light === 'failed'}
			<a
				href={link(`/executions/${now.run!.id}`)}
				class="mb-7 flex items-center gap-3 rounded-xl border border-destructive/40 bg-destructive/5 px-4 py-3 text-sm hover:bg-destructive/10"
			>
				<CircleAlert class="size-4 shrink-0 text-destructive" aria-hidden="true" />
				<span class="min-w-0 flex-1 wrap-anywhere">
					<span class="font-medium">{runName(now.run!)} did not work here</span>
					<span class="block text-muted-foreground">{now.text.replace(/^Failed: /, '')}</span>
				</span>
				<span class="shrink-0 text-xs text-muted-foreground">{ago(now.run!.started)}</span>
				<ChevronRight class="size-4 shrink-0 text-muted-foreground" aria-hidden="true" />
			</a>
		{/if}
		<div class="grid gap-x-8 gap-y-7 lg:grid-cols-[minmax(0,1fr)_18rem]">
			<div class="min-w-0 max-lg:order-2">
				<Section title="What ran here">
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
				</Section>
			</div>
			<aside class="flex min-w-0 flex-col gap-7 max-lg:contents">
				<div class="max-lg:order-1">
					<Section title="The machine">
						<dl class={[box, 'text-sm']}>
							{#each about as [k, v] (k)}
								<div class="flex justify-between gap-4 px-4 py-2.5">
									<dt class="text-muted-foreground">{k}</dt>
									<dd class="min-w-0 text-right wrap-anywhere">{v}</dd>
								</div>
							{/each}
							{#if diskUse(host) !== undefined}
								<div class="flex justify-between gap-4 px-4 py-2.5">
									<dt class="text-muted-foreground">Disk</dt>
									<dd class="space-y-1 text-right">
										{gb(host.facts?.disk_free_mb)} free of {gb(host.facts?.disk_mb)}
										<div class="flex justify-end"><Disk use={diskUse(host)} of="used" /></div>
									</dd>
								</div>
							{/if}
							{#if host.groups.length}
								<div class="flex justify-between gap-4 px-4 py-2.5">
									<dt class="text-muted-foreground">Groups</dt>
									<dd class="flex min-w-0 flex-wrap justify-end gap-1.5">
										{#each host.groups as g (g)}<Badge variant="secondary">{g}</Badge>{/each}
									</dd>
								</div>
							{/if}
							{#if !about.length}
								<div class="px-4 py-2.5 text-pretty text-muted-foreground">
									The system, the memory and the disk were not read yet.
								</div>
							{/if}
						</dl>
						{#if host.read}
							<p class="mt-2 text-xs text-muted-foreground">
								Read {ago(host.read)}. Each execution reads it again.
							</p>
						{/if}
					</Section>
				</div>
				{#if tasks.length}
					<div class="max-lg:order-3">
						<Section title="Tasks for it">
							<ul class={box}>
								{#each tasks as t (t.file + t.line)}
									<li
										class="relative flex min-h-12 items-center gap-2 py-1.5 pr-2 pl-4 hover:bg-muted/60"
									>
										<a
											href={link(`/tasks/${encodeURIComponent(t.name)}`)}
											class="min-w-0 flex-1 truncate text-sm font-medium after:absolute after:inset-0"
										>
											{t.name}
										</a>
										{#if canRun(t, [name])}
											<Button
												variant="ghost"
												size="icon"
												class="relative z-10"
												aria-label="Run {t.name} on {name}"
												onclick={() => ask({ task: t, hosts: [name] })}
											>
												<Play />
											</Button>
										{/if}
									</li>
								{/each}
							</ul>
						</Section>
					</div>
				{/if}
				{#if isAdmin()}
					<div class="max-lg:order-4">
						<Section title="Its identity">
							<p class="mb-3 text-sm text-pretty text-muted-foreground">
								capiops only gets in a host that somebody confirmed.
							</p>
							<Button variant="outline" disabled={busy} onclick={() => busily(look)}>
								{#if busy && !identity}
									<Spinner data-icon="inline-start" /> Asking the host
								{:else}
									<ShieldQuestion data-icon="inline-start" /> See its identity
								{/if}
							</Button>
							{#if !identity && trouble}
								<div class="mt-3"><Problem text={trouble} /></div>
							{/if}
						</Section>
					</div>
				{/if}
				{#if !session.me?.central}
					<div class="max-lg:order-4">
						<Section title="In the terminal"><CommandLine command="cops ssh {name}" /></Section>
					</div>
				{/if}
			</aside>
		</div>
	{:else if !fleet.error}
		<div class="grid gap-x-8 gap-y-7 lg:grid-cols-[minmax(0,1fr)_18rem]" aria-hidden="true">
			<Skeleton class="h-80 rounded-xl" /><Skeleton class="h-64 rounded-xl" />
		</div>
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
