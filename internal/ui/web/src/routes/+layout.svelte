<script lang="ts">
	import './layout.css';
	import '#lib/i18n/language.svelte.js';
	import { onNavigate } from '$app/navigation';
	import { page } from '$app/state';
	import { untrack } from 'svelte';
	import { ModeWatcher } from 'mode-watcher';
	import { t } from '#lib/i18n/text.js';
	import favicon from '#lib/assets/favicon.svg';
	import { get } from '#lib/api.js';
	import { enter, fleet, readProject, readRuns } from '#lib/fleet.svelte.js';
	import { linkIn, project } from '#lib/here.js';
	import { guides } from '#lib/guide.svelte.js';
	import { pageFade } from '#lib/motion.js';
	import { groupsOf, hrefOf } from '#lib/places.js';
	import { isAdmin, keepsVault, seesAudit, session } from '#lib/session.svelte.js';
	import Welcome from '#lib/welcome/Welcome.svelte';
	import { welcomeIfNew } from '#lib/welcome/welcome.svelte.js';
	import type { Project } from '#lib/types.js';
	import { Toaster } from '#lib/components/ui/sonner/index.js';
	import * as Tooltip from '#lib/components/ui/tooltip/index.js';
	import FirstStepsBar from '#lib/components/FirstStepsBar.svelte';
	import LoadFailed from '#lib/components/LoadFailed.svelte';
	import Mascot from '#lib/components/Mascot.svelte';
	import Palette from '#lib/components/Palette.svelte';
	import RunDialog from '#lib/components/RunDialog.svelte';
	import SignIn from '#lib/components/SignIn.svelte';
	import TopBar from '#lib/components/TopBar.svelte';
	import UnlockDialog from '#lib/components/UnlockDialog.svelte';

	let { children } = $props();

	onNavigate(pageFade);

	const now = $derived(project());
	/** Who comes back from their company is not in yet, and nothing is asked before. */
	const coming = $derived(page.url.pathname === '/auth/callback');
	const groups = $derived(
		groupsOf(now).map((g) => ({
			...g,
			places: g.places.filter(
				(p) => (!p.audit || seesAudit()) && (!p.admin || isAdmin()) && (!p.vault || keepsVault())
			)
		}))
	);
	const places = $derived(
		groups.flatMap((g) => g.places).map((p) => ({ href: hrefOf(now, p), label: t(p.label) }))
	);

	$effect(() => {
		if (session.open && session.me && !coming) untrack(welcomeIfNew);
	});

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
		if (!session.open || coming) return;
		enter(now);
		untrack(() => (readProject(), readRuns()));
		const timer = setInterval(() => document.hidden || readRuns(), 2000);
		return () => clearInterval(timer);
	});
</script>

<!-- Its address changes with the picture, because browsers keep an old icon for long. -->
<svelte:head><link rel="icon" href={favicon} /></svelte:head>

<svelte:window onfocus={() => session.open && !coming && readProject()} />
<ModeWatcher defaultMode="dark" />
<Toaster position="bottom-center" />

<!-- A window that opens or closes moves the focus by itself: only the
     keyboard's focus shows what a button is for. -->
<Tooltip.Provider delayDuration={300} ignoreNonKeyboardFocus>
	{#if coming}
		{@render children()}
	{:else if session.open && session.me}
		<div class="flex min-h-dvh flex-col">
			<TopBar {projects} {groups} />
			<main class="flex min-w-0 flex-1 flex-col">
				<!-- Another project is another page, even when the address looks the same. -->
				{#if guides() && page.url.pathname !== linkIn(now)}<FirstStepsBar />{/if}
				{#key now}{@render children()}{/key}
			</main>
		</div>
		<RunDialog bind:open={session.isAsking} {...session.asking} />
		<Palette {places} {projects} />
		{#if session.terminal}
			<!-- Only who opens one downloads it. -->
			{#await import('#lib/components/HostTerminal.svelte') then { default: HostTerminal }}
				<HostTerminal host={session.terminal} />
			{/await}
		{/if}
		<UnlockDialog />
		<Welcome />
	{:else if session.open && fleet.error}
		<main class="mx-auto flex min-h-dvh max-w-md flex-col justify-center gap-6 p-6">
			<Mascot pose="oops" class="w-32" />
			<LoadFailed text={fleet.error} retry={() => (readProject(), readRuns())} />
		</main>
	{:else if session.open === false}
		<SignIn />
	{/if}
</Tooltip.Provider>
