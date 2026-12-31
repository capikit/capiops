<script lang="ts">
	import { page } from '$app/state';
	import Copy from '@lucide/svelte/icons/copy';
	import Pencil from '@lucide/svelte/icons/pencil';
	import Play from '@lucide/svelte/icons/play';
	import ShieldQuestion from '@lucide/svelte/icons/shield-question-mark';
	import SquareTerminal from '@lucide/svelte/icons/square-terminal';
	import { toast } from 'svelte-sonner';
	import { canRun, condition, diskUse, fleet, runsOf } from '#lib/fleet.svelte.js';
	import { api, get, message } from '#lib/api.js';
	import { here, link } from '#lib/here.js';
	import { address, ago, gb, many, reach } from '#lib/format.js';
	import { ask, isAdmin, session } from '#lib/session.svelte.js';
	import type { Identity } from '#lib/types.js';
	import { Badge } from '#lib/components/ui/badge/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import Disk from '#lib/components/Disk.svelte';
	import IdentityCheck from '#lib/components/IdentityCheck.svelte';
	import Lamp from '#lib/components/Lamp.svelte';
	import Page from '#lib/components/Page.svelte';
	import Panel from '#lib/components/Panel.svelte';
	import Problem from '#lib/components/Problem.svelte';
	import RunList from '#lib/components/RunList.svelte';

	const name = $derived(page.params.name!);
	const host = $derived(fleet.hosts?.find((h) => h.name === name));
	const now = $derived(condition(name));
	const runs = $derived(runsOf(name));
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
	const ssh = $derived(`cops ssh ${name}`);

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

	async function copy() {
		try {
			await navigator.clipboard.writeText(ssh);
			toast.success('Copied');
		} catch {
			toast.error('The browser did not let it copy. Select the text instead.');
		}
	}
</script>

<Page
	title={name}
	about={host && address(host)}
	back={link('/hosts')}
	bar={host && isAdmin() ? bar : undefined}
>
	<Problem text={fleet.error} />
	{#if fleet.hosts && !host}
		<p class="py-10 text-center text-muted-foreground">There is no host with this name.</p>
	{:else if host}
		<div class="mb-6 flex flex-wrap items-center gap-x-3 gap-y-2 text-sm">
			<Lamp light={now.light} />
			{#if now.run}
				<a
					href={link(`/executions/${now.run.id}`)}
					class="min-w-0 wrap-anywhere hover:underline {now.light === 'failed'
						? 'text-destructive'
						: ''}"
				>
					{now.text}
				</a>
				<span class="text-muted-foreground">{ago(now.run.started)}</span>
			{:else}
				<span class="text-muted-foreground">{now.text}</span>
			{/if}
			{#if host.protected}<Badge>protected</Badge>{/if}
			{#each host.groups as g (g)}<Badge variant="secondary">{g}</Badge>{/each}
		</div>
		<div class="grid gap-8 lg:grid-cols-[minmax(0,1fr)_19rem]">
			<section class="min-w-0 max-lg:order-2">
				<h2 class="mb-2 font-medium">What ran here</h2>
				{#if runs.length}
					<RunList runs={runs.slice(0, 30)} host={name} />
				{:else if fleet.runs}
					<p class="text-sm text-muted-foreground">Nothing yet.</p>
				{/if}
			</section>
			<aside class="min-w-0 max-lg:contents lg:space-y-8">
				<section class="max-lg:order-1">
					<h2 class="mb-2 font-medium">The machine</h2>
					{#if about.length}
						<dl class="divide-y rounded-lg border bg-card px-3 text-sm">
							{#each about as [k, v] (k)}
								<div class="flex justify-between gap-4 py-2.5">
									<dt class="text-muted-foreground">{k}</dt>
									<dd class="min-w-0 text-right wrap-anywhere">{v}</dd>
								</div>
							{/each}
							{#if diskUse(host) !== undefined}
								<div class="flex justify-between gap-4 py-2.5">
									<dt class="text-muted-foreground">Disk</dt>
									<dd class="space-y-1 text-right">
										{gb(host.facts?.disk_free_mb)} free of {gb(host.facts?.disk_mb)}
										<div class="flex justify-end"><Disk use={diskUse(host)} of="used" /></div>
									</dd>
								</div>
							{/if}
						</dl>
						{#if host.read}
							<p class="mt-2 text-sm text-muted-foreground">
								Read {ago(host.read)}. Each execution reads it again.
							</p>
						{/if}
					{:else}
						<p class="text-sm text-muted-foreground">
							The first task or command that runs here also reads the system, the memory and the
							disk.
						</p>
					{/if}
				</section>
				{#if tasks.length}
					<section class="max-lg:order-3">
						<h2 class="mb-2 font-medium">Tasks for it</h2>
						<ul class="divide-y overflow-hidden rounded-lg border bg-card">
							{#each tasks as t (t.file + t.line)}
								<li class="relative flex min-h-12 items-center gap-2 px-3 py-1.5 hover:bg-accent">
									<a
										href={link(`/tasks/${encodeURIComponent(t.name)}`)}
										class="min-w-0 flex-1 truncate text-sm font-medium after:absolute after:inset-0"
									>
										{t.name}
									</a>
									{#if canRun(t, [name])}<Button
											variant="ghost"
											size="icon"
											class="relative z-10"
											aria-label="Run {t.name} on {name}"
											onclick={() => ask({ task: t, hosts: [name] })}
										>
											<Play />
										</Button>{/if}
								</li>
							{/each}
						</ul>
					</section>
				{/if}
				{#if isAdmin()}
					<section class="max-lg:order-4">
						<h2 class="mb-2 font-medium">Its identity</h2>
						<p class="mb-3 text-sm text-muted-foreground">
							capiops only gets in a host that somebody confirmed.
						</p>
						<Button variant="outline" disabled={busy} onclick={() => busily(look)}>
							<ShieldQuestion /> See its identity
						</Button>
						{#if !identity}<Problem text={trouble} />{/if}
					</section>
				{/if}
				{#if !session.me?.central}
					<section class="max-lg:order-4">
						<h2 class="mb-2 font-medium">In the terminal</h2>
						<div class="flex items-center gap-2 rounded-lg border bg-card py-1.5 pr-1.5 pl-3">
							<code class="min-w-0 flex-1 truncate text-sm">{ssh}</code>
							<Button variant="ghost" size="icon" aria-label="Copy the command" onclick={copy}>
								<Copy />
							</Button>
						</div>
					</section>
				{/if}
			</aside>
		</div>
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

{#snippet bar()}
	<Button variant="outline" href={link(`/hosts/edit?host=${encodeURIComponent(name)}`)}>
		<Pencil /> Edit
	</Button>
	<Button onclick={() => ask({ hosts: [name] })}><SquareTerminal /> Run a command</Button>
{/snippet}
