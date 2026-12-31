<script lang="ts">
	import './layout.css';
	import { afterNavigate, goto } from '$app/navigation';
	import { page } from '$app/state';
	import { untrack } from 'svelte';
	import Blocks from '@lucide/svelte/icons/blocks';
	import CalendarClock from '@lucide/svelte/icons/calendar-clock';
	import KeyRound from '@lucide/svelte/icons/key-round';
	import LayoutDashboard from '@lucide/svelte/icons/layout-dashboard';
	import LayoutGrid from '@lucide/svelte/icons/layout-grid';
	import ListChecks from '@lucide/svelte/icons/list-checks';
	import Play from '@lucide/svelte/icons/play';
	import ScrollText from '@lucide/svelte/icons/scroll-text';
	import Search from '@lucide/svelte/icons/search';
	import Server from '@lucide/svelte/icons/server';
	import ShieldCheck from '@lucide/svelte/icons/shield-check';
	import Settings from '@lucide/svelte/icons/settings';
	import Users from '@lucide/svelte/icons/users';
	import { ModeWatcher } from 'mode-watcher';
	import { get } from '#lib/api.js';
	import { enter, fleet, readProject, readRuns } from '#lib/fleet.svelte.js';
	import { runName } from '#lib/format.js';
	import { link, linkIn, project } from '#lib/here.js';
	import { isAdmin, seesAudit, session, start } from '#lib/session.svelte.js';
	import type { Project } from '#lib/types.js';
	import * as Select from '#lib/components/ui/select/index.js';
	import { Toaster } from '#lib/components/ui/sonner/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import Lamp from '#lib/components/Lamp.svelte';
	import Logo from '#lib/components/Logo.svelte';
	import Palette from '#lib/components/Palette.svelte';
	import Problem from '#lib/components/Problem.svelte';
	import RunDialog from '#lib/components/RunDialog.svelte';
	import SignIn from '#lib/components/SignIn.svelte';
	import UnlockDialog from '#lib/components/UnlockDialog.svelte';

	let { children } = $props();

	// Only now: until the first page is ready, SvelteKit writes the address again.
	function hideToken() {
		if (location.hash.includes('token='))
			goto(location.pathname + location.search, {
				state: page.state,
				shallow: true,
				replace: true
			});
	}
	afterNavigate(hideToken);

	type Place = {
		href: string;
		label: string;
		icon: typeof Play;
		count?: () => number | undefined;
		/** Not in the bar of the phone, where only five fit. */
		wide?: boolean;
		/** The others have nothing to do there. */
		admin?: boolean;
		/** Only in a server, where there are more people. */
		central?: boolean;
		/** Also of who is an admin of only some projects. */
		audit?: boolean;
	};
	const inProject: Place[][] = [
		[
			{ href: '/', label: 'Overview', icon: LayoutDashboard },
			{ href: '/executions', label: 'Executions', icon: Play },
			{
				href: '/approvals',
				label: 'Approvals',
				icon: ShieldCheck,
				wide: true,
				central: true,
				count: () => fleet.waiting.length
			}
		],
		[
			{ href: '/hosts', label: 'Hosts', icon: Server, count: () => fleet.hosts?.length },
			{ href: '/tasks', label: 'Tasks', icon: ListChecks, count: () => fleet.tasks?.length },
			{ href: '/schedules', label: 'Schedules', icon: CalendarClock, wide: true, central: true },
			{ href: '/modules', label: 'Modules', icon: Blocks, wide: true }
		],
		[
			{ href: '/vault', label: 'Vault', icon: KeyRound, admin: true },
			{ href: '/settings', label: 'Settings', icon: Settings, wide: true }
		]
	];
	const ofAll: Place[][] = [
		[
			{ href: '/', label: 'Projects', icon: LayoutGrid },
			{ href: '/users', label: 'Users', icon: Users, admin: true, central: true },
			{ href: '/audit', label: 'Audit', icon: ScrollText, audit: true },
			{ href: '/settings', label: 'Settings', icon: Settings }
		]
	];
	const now = $derived(project());
	const groups = $derived(
		(now ? inProject : ofAll).map((g) =>
			g
				.filter(
					(p) =>
						(!p.audit || seesAudit()) &&
						(!p.admin || isAdmin()) &&
						(!p.central || session.me?.central)
				)
				.map((p) => ({ ...p, href: now ? linkIn(now, p.href) : p.href }))
		)
	);
	const home = $derived(now ? linkIn(now) : '/');
	const running = $derived((fleet.runs ?? []).filter((r) => r.state === 'running'));
	const here = (href: string) =>
		href === home ? page.url.pathname === home : page.url.pathname.startsWith(href);

	let projects = $state<Project[]>([]);
	$effect(() => {
		if (!session.open || !now) return;
		get<Project[]>('/projects').then(
			(all) => (projects = all),
			() => {}
		);
	});

	// The terminal and the editor also change things, so it asks again while somebody looks.
	$effect(() => {
		if (!session.open) return;
		enter(now);
		untrack(() => (readProject(), readRuns()));
		const timer = setInterval(() => document.hidden || readRuns(), 2000);
		return () => clearInterval(timer);
	});
</script>

<svelte:window
	onhashchange={() => start().then(hideToken)}
	onfocus={() => session.open && readProject()}
/>
<ModeWatcher />
<Toaster position="top-center" />

{#if session.open && session.me}
	<div
		class="flex min-h-dvh flex-col [--nav:calc(3.75rem+env(safe-area-inset-bottom))] md:flex-row [@media(max-height:480px)]:[--nav:0px]"
	>
		<main class="flex min-w-0 flex-1 flex-col pb-(--nav) md:order-2 md:pb-0">
			<!-- Another project is another page, even when the address looks the same. -->
			{#key now}{@render children()}{/key}
		</main>
		<nav
			aria-label="Main"
			class="fixed inset-x-0 bottom-0 z-20 flex h-(--nav) overflow-hidden border-t bg-card pb-[env(safe-area-inset-bottom)] md:sticky md:top-0 md:order-1 md:h-dvh md:w-56 md:flex-col md:gap-1 md:border-t-0 md:border-r md:p-3 [@media(max-height:480px)]:max-md:hidden"
		>
			<a href="/" class="hidden min-w-0 items-center gap-2.5 px-2 pt-1 pb-4 font-semibold md:flex">
				<Logo class="size-8" /> capiops
			</a>
			{#if now}
				<div class="mb-2 hidden md:block">
					<Select.Root type="single" value={now} onValueChange={(v) => goto(v ? linkIn(v) : '/')}>
						<Select.Trigger class="w-full" aria-label="Project">
							<span class="truncate">{now}</span>
						</Select.Trigger>
						<Select.Content>
							{#each projects as p (p.name)}
								<Select.Item value={p.name} class="min-h-10">{p.name}</Select.Item>
							{/each}
							<Select.Separator />
							<Select.Item value="" class="min-h-10">All projects</Select.Item>
						</Select.Content>
					</Select.Root>
				</div>
			{/if}
			{#if now}
				<Button
					variant="outline"
					class="mb-3 hidden justify-start font-normal text-muted-foreground md:flex"
					onclick={() => (session.searching = true)}
				>
					<Search /> Search
					<kbd class="ml-auto font-sans text-xs">Ctrl K</kbd>
				</Button>
			{/if}
			{#each groups as group, i (i)}
				{#if i}<hr class="my-2 hidden md:block" />{/if}
				{#each group as p (p.href)}
					<a
						href={p.href}
						aria-current={here(p.href) ? 'page' : undefined}
						class="{p.wide
							? 'hidden md:flex'
							: 'flex'} flex-1 flex-col items-center justify-center gap-1 text-xs text-muted-foreground transition-colors hover:text-foreground aria-[current]:font-medium aria-[current]:text-foreground md:flex-none md:flex-row md:justify-start md:gap-3 md:rounded-md md:px-3 md:py-2 md:text-sm md:hover:bg-accent md:aria-[current]:bg-accent [&[aria-current]_svg]:text-changed"
					>
						<p.icon class="size-5 md:size-4" aria-hidden="true" />
						{p.label}
						{#if p.count?.()}
							<span class="ml-auto hidden font-normal text-muted-foreground tabular-nums md:inline">
								{p.count()}
							</span>
						{/if}
					</a>
				{/each}
			{/each}
			{#if running.length}
				<div class="mt-auto hidden md:block">
					<p class="px-3 pb-1 text-sm text-muted-foreground">Running now</p>
					{#each running.slice(0, 4) as r (r.id)}
						<a
							href={link(`/executions/${r.id}`)}
							class="flex items-center gap-2.5 rounded-md px-3 py-2 text-sm hover:bg-accent"
						>
							<Lamp light="running" /> <span class="truncate">{runName(r)}</span>
						</a>
					{/each}
				</div>
			{/if}
		</nav>
	</div>
	<RunDialog bind:open={session.isAsking} {...session.asking} />
	<Palette places={groups.flat()} {projects} />
	<UnlockDialog />
{:else if session.open}
	<main class="mx-auto max-w-sm p-6"><Problem text={fleet.error} /></main>
{:else if session.open === false}
	<SignIn />
{/if}
