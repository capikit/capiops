<script lang="ts">
	import './layout.css';
	import { afterNavigate, goto, onNavigate } from '$app/navigation';
	import { page } from '$app/state';
	import { untrack } from 'svelte';
	import { ModeWatcher } from 'mode-watcher';
	import favicon from '#lib/assets/favicon.svg';
	import { get } from '#lib/api.js';
	import { enter, fleet, readProject, readRuns } from '#lib/fleet.svelte.js';
	import { project } from '#lib/here.js';
	import { pageFade } from '#lib/motion.js';
	import { groupsOf, hrefOf } from '#lib/places.js';
	import { isAdmin, seesAudit, session, start } from '#lib/session.svelte.js';
	import type { Project } from '#lib/types.js';
	import { Toaster } from '#lib/components/ui/sonner/index.js';
	import * as Tooltip from '#lib/components/ui/tooltip/index.js';
	import LoadFailed from '#lib/components/LoadFailed.svelte';
	import Mascot from '#lib/components/Mascot.svelte';
	import Palette from '#lib/components/Palette.svelte';
	import PhoneBar from '#lib/components/PhoneBar.svelte';
	import Rail from '#lib/components/Rail.svelte';
	import RunDialog from '#lib/components/RunDialog.svelte';
	import SignIn from '#lib/components/SignIn.svelte';
	import TopBar from '#lib/components/TopBar.svelte';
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
	onNavigate(pageFade);

	const now = $derived(project());
	const groups = $derived(
		groupsOf(now).map((g) => ({
			...g,
			places: g.places.filter(
				(p) =>
					(!p.audit || seesAudit()) &&
					(!p.admin || isAdmin()) &&
					(!p.central || session.me?.central)
			)
		}))
	);
	const places = $derived(
		groups.flatMap((g) => g.places).map((p) => ({ href: hrefOf(now, p), label: p.label }))
	);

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

<!-- Its address changes with the picture, because browsers keep an old icon for long. -->
<svelte:head><link rel="icon" href={favicon} /></svelte:head>

<svelte:window
	onhashchange={() => start().then(hideToken)}
	onfocus={() => session.open && readProject()}
/>
<ModeWatcher defaultMode="dark" />
<Toaster position="bottom-center" />

<!-- A window that opens or closes moves the focus by itself: only the
     keyboard's focus shows what a button is for. -->
<Tooltip.Provider delayDuration={300} ignoreNonKeyboardFocus>
	{#if session.open && session.me}
		<div
			class="flex min-h-dvh flex-col [--nav:calc(3.75rem+env(safe-area-inset-bottom))] md:[--nav:0px] [@media(max-height:480px)]:[--nav:0px]"
		>
			<TopBar {projects} />
			<div class="flex flex-1">
				<Rail {groups} />
				<main class="flex min-w-0 flex-1 flex-col pb-(--nav)">
					<!-- Another project is another page, even when the address looks the same. -->
					{#key now}{@render children()}{/key}
				</main>
			</div>
			<PhoneBar {groups} />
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
	{:else if session.open && fleet.error}
		<main class="mx-auto flex min-h-dvh max-w-md flex-col justify-center gap-6 p-6">
			<Mascot pose="oops" class="w-32" />
			<LoadFailed text={fleet.error} retry={() => (readProject(), readRuns())} />
		</main>
	{:else if session.open === false}
		<SignIn />
	{/if}
</Tooltip.Provider>
