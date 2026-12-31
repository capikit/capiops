<script lang="ts">
	import PanelLeftClose from '@lucide/svelte/icons/panel-left-close';
	import PanelLeftOpen from '@lucide/svelte/icons/panel-left-open';
	import { page } from '$app/state';
	import { fleet } from '#lib/fleet.svelte.js';
	import { project } from '#lib/here.js';
	import { hrefOf, placeOf, type Group, type Place } from '#lib/places.js';
	import Tip from './Tip.svelte';

	// Tablets and up: narrow (icons) or wide (icons and names). The choice is
	// kept per browser; without one, wide screens start wide. The icons never
	// move: only the width changes, and the names fade.
	let { groups }: { groups: Group[] } = $props();

	const KEY = 'capiops.rail';
	let wide = $state(
		localStorage.getItem(KEY) ? localStorage.getItem(KEY) === 'wide' : innerWidth >= 1024
	);
	function toggle() {
		wide = !wide;
		localStorage.setItem(KEY, wide ? 'wide' : 'narrow');
	}
	const here = $derived(placeOf(project(), page.url.pathname)?.path);
	const running = $derived((fleet.runs ?? []).filter((r) => r.state === 'running').length);
	const fade = $derived([
		'transition-opacity duration-[380ms]',
		wide ? 'opacity-100' : 'opacity-0'
	]);
	const row =
		'flex h-[34px] w-full items-center gap-3 rounded-lg px-[13px] text-[14px] whitespace-nowrap text-muted-foreground hover:bg-accent/60 hover:text-foreground pointer-coarse:h-10';
	/** What is worth a look now, and nothing else. */
	const mark = (p: Place) =>
		p.path === '/approvals' && fleet.waiting.length
			? { n: fleet.waiting.length, says: 'waiting' }
			: p.path === '/executions' && running
				? { n: running, says: 'running' }
				: undefined;
</script>

<aside
	class="sticky top-16 hidden h-[calc(100dvh-4rem)] shrink-0 flex-col overflow-hidden border-r bg-background transition-[width] duration-[380ms] md:flex {wide
		? 'w-60'
		: 'w-[72px]'}"
>
	<nav aria-label="Main" class="min-h-0 flex-1 overflow-x-hidden overflow-y-auto px-3 pt-3 pb-2">
		{#each groups as g (g.label)}
			{#if g.label}
				<div class="relative flex h-7 items-end px-[13px] pb-1">
					<h2 class={['truncate text-xs text-muted-foreground', fade]}>{g.label}</h2>
					<div
						class={[
							'absolute inset-x-2 top-1/2 border-t transition-opacity duration-[380ms]',
							wide ? 'opacity-0' : 'opacity-100'
						]}
					></div>
				</div>
			{/if}
			<div class="grid grid-cols-[minmax(0,1fr)] gap-0.5">
				{#each g.places as p (p.path)}
					{const active = $derived(p.path === here)}
					{const m = $derived(mark(p))}
					<Tip text={wide ? p.help : `${p.label}\n${p.help}`} side="right">
						{#snippet trigger(tip)}<a
								href={hrefOf(project(), p)}
								aria-current={active ? 'page' : undefined}
								{...tip}
								class={[
									row,
									'relative aria-[current=page]:bg-accent aria-[current=page]:font-medium aria-[current=page]:text-foreground'
								]}
							>
								<p.icon class={'size-[18px] shrink-0' + (active ? ' text-primary' : '')} />
								<span class={['truncate', fade]}>{p.label}</span>
								{#if m}
									<span class={['ml-auto text-xs font-medium text-foreground tabular-nums', fade]}>
										{m.n}<span class="sr-only"> {m.says}</span>
									</span>
									{#if !wide}<span class="absolute top-1.5 left-7 size-2 rounded-full bg-foreground"
										></span>{/if}
								{/if}
							</a>{/snippet}
					</Tip>
				{/each}
			</div>
		{/each}
	</nav>
	<div class="shrink-0 border-t px-3 py-2">
		<button
			type="button"
			onclick={toggle}
			aria-label={wide ? 'Collapse the menu' : 'Expand the menu'}
			aria-expanded={wide}
			class={row}
		>
			{#if wide}<PanelLeftClose class="size-[18px] shrink-0" />{:else}<PanelLeftOpen
					class="size-[18px] shrink-0"
				/>{/if}
			<span class={['truncate', fade]}>Collapse</span>
		</button>
	</div>
</aside>
