<script lang="ts">
	import Menu from '@lucide/svelte/icons/menu';
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { t } from '#lib/i18n/text.js';
	import { fleet } from '#lib/fleet.svelte.js';
	import { project } from '#lib/here.js';
	import { hrefOf, placeOf, type Group, type Place } from '#lib/places.js';
	import { buttonVariants } from '#lib/components/ui/button/index.js';
	import * as DropdownMenu from '#lib/components/ui/dropdown-menu/index.js';

	// The places, by name, in the bar at the top. When the names do not fit, as on
	// a phone or with a long name of a project, they go under one button.
	let { groups }: { groups: Group[] } = $props();

	const here = $derived(placeOf(project(), page.url.pathname)?.path);
	const all = $derived(groups.flatMap((g) => g.places));
	let need = $state(1);
	/** The bar, where the names may begin, and the room that they have in it. */
	let at = $state({ bar: 0, left: 0, room: 0 });
	const fits = $derived(need <= at.room);
	/** What puts them in the middle of the screen, as far as there is room. */
	const before = $derived(
		fits ? Math.max(0, Math.min((at.bar - need) / 2 - at.left, at.room - need)) : 0
	);
	let button = $state<HTMLElement | null>(null);

	function measure(box: HTMLElement) {
		const look = new ResizeObserver(() => {
			const bar = box.parentElement!;
			// The button only takes room while the names are away, so it does not
			// count: it would keep them from coming back.
			const taken = button ? button.offsetWidth + parseFloat(getComputedStyle(bar).columnGap) : 0;
			at = { bar: bar.clientWidth, left: box.offsetLeft, room: box.clientWidth + taken };
		});
		look.observe(box);
		return () => look.disconnect();
	}
	const running = $derived((fleet.runs ?? []).filter((r) => r.state === 'running').length);
	/** What is worth a look now, and nothing else. */
	const mark = (p: Place) =>
		p.path === '/approvals' && fleet.waiting.length
			? { n: fleet.waiting.length, says: t('waiting') }
			: p.path === '/executions' && running
				? { n: running, says: t('running') }
				: undefined;
</script>

{#snippet count(p: Place)}
	{const m = $derived(mark(p))}
	{#if m}<span class="font-semibold text-foreground tabular-nums">
			{m.n}<span class="sr-only">{' ' + m.says}</span>
		</span>{/if}
{/snippet}

<div class="relative min-w-0 flex-1 overflow-hidden" {@attach measure}>
	<nav
		aria-label={t('Main')}
		class={['flex w-max gap-0.5', !fits && 'invisible h-0 overflow-hidden']}
		style:margin-left={before + 'px'}
		bind:offsetWidth={need}
	>
		{#each all as p (p.path)}
			<a
				href={hrefOf(project(), p)}
				aria-current={p.path === here ? 'page' : undefined}
				class="flex h-9 items-center gap-1.5 rounded-lg px-2.5 text-[14.5px] whitespace-nowrap text-muted-foreground hover:text-foreground focus-visible:outline-offset-[-2px] aria-[current=page]:bg-accent aria-[current=page]:text-foreground min-[1400px]:px-3 pointer-coarse:h-10"
			>
				{t(p.label)}
				{@render count(p)}
			</a>
		{/each}
	</nav>
</div>
{#if !fits}
	<DropdownMenu.Root>
		<DropdownMenu.Trigger
			bind:ref={button}
			class={[buttonVariants({ variant: 'outline' }), 'order-last px-3']}
		>
			<Menu />
			{t('Menu')}
			{#if fleet.waiting.length || running}<span class="size-2 rounded-full bg-primary"></span>{/if}
		</DropdownMenu.Trigger>
		<DropdownMenu.Content
			align="end"
			sideOffset={10}
			class="max-h-[80dvh] w-[calc(100vw-1.5rem)] overflow-y-auto sm:w-72"
		>
			<DropdownMenu.Group>
				{#each all as p (p.path)}
					<DropdownMenu.Item
						class={['min-h-11 gap-3 px-3 text-[15px]', p.path === here && 'bg-accent']}
						aria-current={p.path === here ? 'page' : undefined}
						onclick={() => goto(hrefOf(project(), p))}
					>
						<p.icon />
						<span class="flex-1">{t(p.label)}</span>
						{@render count(p)}
					</DropdownMenu.Item>
				{/each}
			</DropdownMenu.Group>
		</DropdownMenu.Content>
	</DropdownMenu.Root>
{/if}
