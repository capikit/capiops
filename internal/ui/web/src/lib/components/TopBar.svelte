<script lang="ts">
	import { goto } from '$app/navigation';
	import { mode, setMode } from 'mode-watcher';
	import { toast } from 'svelte-sonner';
	import ChevronsUpDown from '@lucide/svelte/icons/chevrons-up-down';
	import FolderKanban from '@lucide/svelte/icons/folder-kanban';
	import LayoutGrid from '@lucide/svelte/icons/layout-grid';
	import LogOut from '@lucide/svelte/icons/log-out';
	import Moon from '@lucide/svelte/icons/moon';
	import Search from '@lucide/svelte/icons/search';
	import Settings from '@lucide/svelte/icons/settings';
	import Sun from '@lucide/svelte/icons/sun';
	import UserRound from '@lucide/svelte/icons/user-round';
	import { message, signOut } from '#lib/api.js';
	import { linkIn, project } from '#lib/here.js';
	import { session } from '#lib/session.svelte.js';
	import type { Project } from '#lib/types.js';
	import * as Avatar from '#lib/components/ui/avatar/index.js';
	import * as DropdownMenu from '#lib/components/ui/dropdown-menu/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Kbd } from '#lib/components/ui/kbd/index.js';
	import Logo from './Logo.svelte';

	// One bar across the top: the mark on the left; the search, the project and
	// the menu of the account on the right.
	let { projects }: { projects: Project[] } = $props();

	const now = $derived(project());
	const name = $derived(session.me?.name ?? '');
</script>

<header
	class="sticky top-0 z-30 flex h-14 shrink-0 items-center gap-2 border-b bg-background px-3 md:h-16 md:gap-3 md:px-5"
>
	<a href="/" class="touch-area relative flex items-center gap-2.5" aria-label="capiops, projects">
		<Logo class="size-7 md:size-8" />
		<span class="text-[16px] font-semibold tracking-tight max-[420px]:sr-only">capiops</span>
	</a>
	<div class="min-w-0 flex-1"></div>
	{#if now}
		<Button
			variant="ghost"
			class="px-2 font-normal text-muted-foreground max-md:size-10"
			aria-label="Search hosts, tasks and pages"
			aria-keyshortcuts="Control+K"
			onclick={() => (session.searching = true)}
		>
			<Search />
			<span class="max-md:hidden">Search</span>
			<Kbd class="max-md:hidden">Ctrl K</Kbd>
		</Button>
		<DropdownMenu.Root>
			<DropdownMenu.Trigger
				aria-label="Project: {now}"
				class="touch-area relative flex h-9 max-w-40 min-w-0 items-center gap-2 rounded-lg border px-3 text-sm transition-colors hover:bg-accent data-[state=open]:bg-accent md:max-w-56"
			>
				<FolderKanban class="size-3.5 shrink-0 text-muted-foreground" />
				<span class="min-w-0 flex-1 truncate text-left">{now}</span>
				<ChevronsUpDown class="size-3.5 shrink-0 text-muted-foreground" />
			</DropdownMenu.Trigger>
			<DropdownMenu.Content side="bottom" align="end" class="max-h-96 w-60">
				<DropdownMenu.RadioGroup value={now} onValueChange={(v) => goto(linkIn(v))}>
					{#each projects as p (p.name)}
						<DropdownMenu.RadioItem closeOnSelect value={p.name}>
							<span class="truncate">{p.name}</span>
						</DropdownMenu.RadioItem>
					{/each}
				</DropdownMenu.RadioGroup>
				<DropdownMenu.Separator />
				<DropdownMenu.Group>
					<DropdownMenu.Item onclick={() => goto('/')}>
						<LayoutGrid /> All projects
					</DropdownMenu.Item>
				</DropdownMenu.Group>
			</DropdownMenu.Content>
		</DropdownMenu.Root>
	{/if}
	<DropdownMenu.Root>
		<DropdownMenu.Trigger
			class="touch-area relative rounded-md data-[state=open]:ring-2 data-[state=open]:ring-ring/40"
			aria-label="Account menu"
		>
			<Avatar.Root class="size-8 shrink-0 rounded-md after:rounded-md">
				<Avatar.Fallback class="rounded-md bg-accent text-[11px] font-semibold text-foreground">
					{#if name}{name.slice(0, 2).toUpperCase()}{:else}<UserRound class="size-4" />{/if}
				</Avatar.Fallback>
			</Avatar.Root>
		</DropdownMenu.Trigger>
		<DropdownMenu.Content side="bottom" align="end" sideOffset={6} class="w-60">
			{#if session.me?.central}
				<DropdownMenu.Group>
					<DropdownMenu.Label class="font-normal">
						<span class="font-medium">{name || 'The owner'}</span>
						{#if name && session.me.owner}
							<span class="block text-xs text-muted-foreground">Owner of this server</span>
						{/if}
					</DropdownMenu.Label>
				</DropdownMenu.Group>
				<DropdownMenu.Separator />
			{/if}
			<DropdownMenu.Group>
				{#if now}
					<DropdownMenu.Item onclick={() => goto('/settings')}>
						<Settings /> Settings of all projects
					</DropdownMenu.Item>
				{/if}
				<DropdownMenu.Item
					closeOnSelect={false}
					onclick={() => setMode(mode.current === 'dark' ? 'light' : 'dark')}
				>
					{#if mode.current === 'dark'}<Sun /> Light mode{:else}<Moon /> Dark mode{/if}
				</DropdownMenu.Item>
			</DropdownMenu.Group>
			<DropdownMenu.Separator />
			<DropdownMenu.Group>
				<DropdownMenu.Item onclick={() => signOut().catch((e) => toast.error(message(e)))}>
					<LogOut /> Sign out
				</DropdownMenu.Item>
			</DropdownMenu.Group>
		</DropdownMenu.Content>
	</DropdownMenu.Root>
</header>
