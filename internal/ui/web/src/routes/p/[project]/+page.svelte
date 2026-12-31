<script lang="ts">
	import KeyRound from '@lucide/svelte/icons/key-round';
	import LayoutGrid from '@lucide/svelte/icons/layout-grid';
	import Play from '@lucide/svelte/icons/play';
	import Plus from '@lucide/svelte/icons/plus';
	import Search from '@lucide/svelte/icons/search';
	import Settings from '@lucide/svelte/icons/settings';
	import SquareTerminal from '@lucide/svelte/icons/square-terminal';
	import { get } from '#lib/api.js';
	import { link, project } from '#lib/here.js';
	import { canRun, condition, fleet, runsOfTask } from '#lib/fleet.svelte.js';
	import { many } from '#lib/format.js';
	import { ask, isAdmin, session } from '#lib/session.svelte.js';
	import type { Vault } from '#lib/types.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import Lights from '#lib/components/Lights.svelte';
	import Mascot from '#lib/components/Mascot.svelte';
	import Page from '#lib/components/Page.svelte';
	import Problem from '#lib/components/Problem.svelte';
	import Problems from '#lib/components/Problems.svelte';
	import Rack from '#lib/components/Rack.svelte';
	import RunList from '#lib/components/RunList.svelte';
	import Waiting from '#lib/components/Waiting.svelte';

	let vault = $state<Vault>();
	get<Vault>('/vault').then(
		(v) => (vault = v),
		() => {}
	);

	// What needs somebody comes first.
	const order = { failed: 0, running: 1, ok: 2, unknown: 2 };
	const hosts = $derived(
		(fleet.hosts ?? [])
			.map((h) => ({ h, now: condition(h.name).light }))
			.sort((a, b) => order[a.now] - order[b.now])
	);
	const bad = $derived(hosts.filter((x) => x.now === 'failed').length);
	const about = $derived(
		!fleet.hosts || !fleet.runs || !hosts.length
			? undefined
			: bad
				? `${many(bad, 'host')} of ${hosts.length} failed the last time.`
				: hosts.every((x) => x.now === 'unknown')
					? `${many(hosts.length, 'host')}, and nothing has run yet.`
					: 'No host failed the last time.'
	);
	// The ones used last, to run again.
	const tasks = $derived(
		(fleet.tasks ?? [])
			.filter((t) => t.name && !t.error && t.hosts?.length)
			.map((t) => ({ t, runs: runsOfTask(t.name) }))
			.sort((a, b) => (b.runs[0]?.id ?? 0) - (a.runs[0]?.id ?? 0))
			.slice(0, 6)
	);
	const FEW = 12;
</script>

<Page title={project()} {about}>
	{#snippet actions()}
		<div class="flex md:hidden">
			<Button variant="ghost" size="icon" aria-label="All projects" href="/">
				<LayoutGrid />
			</Button>
			<Button
				variant="ghost"
				size="icon"
				aria-label="Search"
				onclick={() => (session.searching = true)}
			>
				<Search />
			</Button>
			<Button variant="ghost" size="icon" aria-label="Settings" href={link('/settings')}>
				<Settings />
			</Button>
		</div>
	{/snippet}
	{#snippet bar()}
		{#if fleet.hosts?.length && isAdmin()}
			<Button onclick={() => ask({})}><SquareTerminal /> Run a command</Button>
		{/if}
	{/snippet}
	<Problem text={fleet.error} />
	<Problems />
	<Waiting />
	{#if fleet.hosts?.length === 0}
		<div class="mx-auto max-w-md space-y-4 py-12 text-center">
			<Mascot pose="waving" class="mx-auto w-36" />
			<p class="text-muted-foreground">
				Say the address of a server and how you get into it. Nothing is installed there.
			</p>
			{#if isAdmin()}<Button href={link('/hosts/new')}><Plus /> Add the first host</Button>{/if}
		</div>
	{:else if fleet.hosts}
		<div class="grid gap-8 lg:grid-cols-[minmax(0,1fr)_19rem]">
			<div class="min-w-0 space-y-8">
				<section>
					{@render heading('Hosts', '/hosts', hosts.length > FEW ? `All ${hosts.length}` : '')}
					<Rack hosts={hosts.slice(0, FEW).map((x) => x.h)} />
				</section>
				{#if tasks.length}
					<section>
						{@render heading('Tasks', '/tasks', 'All tasks')}
						<ul class="grid gap-2 sm:grid-cols-2">
							{#each tasks as { t, runs } (t.name)}
								<li
									class="relative flex items-center gap-2 rounded-lg border bg-card p-3 hover:bg-accent"
								>
									<div class="min-w-0 flex-1 space-y-1.5">
										<a
											href={link(`/tasks/${encodeURIComponent(t.name)}`)}
											class="block truncate font-medium after:absolute after:inset-0"
										>
											{t.name}
										</a>
										<Lights {runs} />
									</div>
									{#if canRun(t)}<Button
											variant="ghost"
											size="icon"
											class="relative z-10"
											aria-label="Run {t.name}"
											onclick={() => ask({ task: t })}
										>
											<Play />
										</Button>{/if}
								</li>
							{/each}
						</ul>
					</section>
				{/if}
			</div>
			<aside class="min-w-0 space-y-8">
				<section>
					{@render heading('Latest executions', '/executions', fleet.runs?.length ? 'All' : '')}
					{#if fleet.runs?.length}
						<RunList runs={fleet.runs.slice(0, 7)} compact />
					{:else if fleet.runs}
						<p class="text-sm text-muted-foreground">
							Nothing yet. Start with a command that only looks, like <code>uptime</code>.
						</p>
					{/if}
				</section>
				{#if vault}
					<a
						href={link('/vault')}
						class="flex items-center gap-3 rounded-lg border bg-card px-3 py-3 text-sm hover:bg-accent"
					>
						<KeyRound class="size-4 text-muted-foreground" aria-hidden="true" />
						{!vault.exists
							? 'There is no vault yet'
							: vault.open
								? 'The vault is open'
								: 'The vault is closed'}
					</a>
				{/if}
			</aside>
		</div>
	{/if}
</Page>

{#snippet heading(text: string, href: string, more: string)}
	<div class="mb-2 flex items-baseline justify-between">
		<h2 class="font-medium">{text}</h2>
		{#if more}
			<a
				href={link(href)}
				class="text-sm text-muted-foreground hover:text-foreground hover:underline"
			>
				{more}
			</a>
		{/if}
	</div>
{/snippet}
