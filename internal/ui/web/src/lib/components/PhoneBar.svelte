<script lang="ts">
	import Ellipsis from '@lucide/svelte/icons/ellipsis';
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { fleet } from '#lib/fleet.svelte.js';
	import { project } from '#lib/here.js';
	import { hrefOf, placeOf, type Group } from '#lib/places.js';
	import * as DropdownMenu from '#lib/components/ui/dropdown-menu/index.js';

	// Phones: the places used most in a bar at the bottom, within reach of the
	// thumb, and the others under "More".
	let { groups }: { groups: Group[] } = $props();

	const here = $derived(placeOf(project(), page.url.pathname)?.path);
	const all = $derived(groups.flatMap((g) => g.places));
	const bar = $derived(all.filter((p) => p.bar));
	const more = $derived(all.filter((p) => !p.bar));
	const inMore = $derived(more.some((p) => p.path === here));
	const tab =
		'relative flex min-w-0 flex-1 flex-col items-center justify-center gap-1 px-1 text-[11px] leading-none text-muted-foreground';
</script>

{#snippet mark()}<span class="absolute inset-x-4 top-0 h-[3px] rounded-b-sm bg-primary"
	></span>{/snippet}

<nav
	aria-label="Main"
	class="fixed inset-x-0 bottom-0 z-20 flex h-(--nav) overflow-hidden border-t bg-background pb-[env(safe-area-inset-bottom)] md:hidden [@media(max-height:480px)]:hidden"
>
	{#each bar as p (p.path)}
		{const active = $derived(p.path === here)}
		<a
			href={hrefOf(project(), p)}
			aria-current={active ? 'page' : undefined}
			class={[tab, 'aria-[current=page]:font-medium aria-[current=page]:text-foreground']}
		>
			{#if active}{@render mark()}{/if}
			<p.icon class="size-5" />
			<span class="w-full truncate text-center">{p.label}</span>
		</a>
	{/each}
	{#if more.length}
		<DropdownMenu.Root>
			<DropdownMenu.Trigger class={[tab, inMore && 'font-medium text-foreground']}>
				{#if inMore}{@render mark()}{/if}
				<span class="relative">
					<Ellipsis class="size-5" />
					{#if fleet.waiting.length}<span
							class="absolute -top-0.5 -right-1 size-2 rounded-full bg-foreground"
						></span>{/if}
				</span>
				<span>More</span>
			</DropdownMenu.Trigger>
			<DropdownMenu.Content align="end" side="top" class="max-h-[70dvh] w-60 overflow-y-auto">
				<DropdownMenu.Group>
					{#each more as p (p.path)}
						<DropdownMenu.Item class="min-h-10" onclick={() => goto(hrefOf(project(), p))}>
							<p.icon class={p.path === here ? 'text-primary' : ''} />
							{p.label}
							{#if p.path === '/approvals' && fleet.waiting.length}
								<span class="ml-auto font-medium tabular-nums">
									{fleet.waiting.length}<span class="sr-only"> waiting</span>
								</span>
							{/if}
						</DropdownMenu.Item>
					{/each}
				</DropdownMenu.Group>
			</DropdownMenu.Content>
		</DropdownMenu.Root>
	{/if}
</nav>
