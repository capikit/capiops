<script lang="ts">
	import { goto } from '$app/navigation';
	import { mode, setMode } from 'mode-watcher';
	import { toast } from 'svelte-sonner';
	import ChevronsUpDown from '@lucide/svelte/icons/chevrons-up-down';
	import Languages from '@lucide/svelte/icons/languages';
	import Compass from '@lucide/svelte/icons/compass';
	import LayoutGrid from '@lucide/svelte/icons/layout-grid';
	import LogOut from '@lucide/svelte/icons/log-out';
	import Moon from '@lucide/svelte/icons/moon';
	import Search from '@lucide/svelte/icons/search';
	import Settings from '@lucide/svelte/icons/settings';
	import Sun from '@lucide/svelte/icons/sun';
	import UserRound from '@lucide/svelte/icons/user-round';
	import { message, signOut } from '#lib/api.js';
	import { setLocale } from '#lib/i18n/language.svelte.js';
	import { locales, now as speaks, t, type Locale } from '#lib/i18n/text.js';
	import { linkIn, project } from '#lib/here.js';
	import { initials } from '#lib/people.js';
	import { session } from '#lib/session.svelte.js';
	import { welcome } from '#lib/welcome/welcome.svelte.js';
	import type { Group } from '#lib/places.js';
	import type { Project } from '#lib/types.js';
	import * as Avatar from '#lib/components/ui/avatar/index.js';
	import * as DropdownMenu from '#lib/components/ui/dropdown-menu/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import Logo from './Logo.svelte';
	import MainMenu from './MainMenu.svelte';

	// One bar across the top: the mark, the project and the places; the search and
	// the menu of the account on the right.
	let { projects, groups }: { projects: Project[]; groups: Group[] } = $props();

	const now = $derived(project());
	const name = $derived(session.me?.full_name || session.me?.name || '');
</script>

<header
	class="sticky top-0 z-30 flex h-14 shrink-0 items-center gap-2 border-b bg-background px-3 md:h-16 md:gap-3 md:px-6"
>
	<a
		href="/"
		class="touch-area relative flex items-center gap-2.5"
		aria-label={t('capiops, projects')}
	>
		<Logo class="size-5" />
		<span class="text-[17px] font-semibold tracking-tight text-primary max-[420px]:sr-only">
			capiops
		</span>
	</a>
	{#if now}
		<DropdownMenu.Root>
			<DropdownMenu.Trigger
				aria-label={t('Project: {name}', { name: now })}
				class="touch-area relative flex h-9 max-w-40 min-w-0 items-center gap-1.5 rounded-lg px-2.5 text-[14.5px] font-medium transition-colors hover:bg-accent data-[state=open]:bg-accent"
			>
				<span class="min-w-0 flex-1 truncate text-left">{now}</span>
				<ChevronsUpDown class="size-3.5 shrink-0 text-muted-foreground" />
			</DropdownMenu.Trigger>
			<DropdownMenu.Content side="bottom" align="start" class="max-h-96 w-60">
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
						<LayoutGrid />
						{t('All projects')}
					</DropdownMenu.Item>
				</DropdownMenu.Group>
			</DropdownMenu.Content>
		</DropdownMenu.Root>
	{/if}
	<MainMenu {groups} />
	{#if now}
		<Button
			variant="ghost"
			size="icon"
			class="text-muted-foreground max-md:size-10"
			aria-label={t('Search hosts, tasks and pages')}
			aria-keyshortcuts="Control+K"
			onclick={() => (session.searching = true)}
		>
			<Search />
		</Button>
	{/if}
	<DropdownMenu.Root>
		<DropdownMenu.Trigger
			class="touch-area relative rounded-md data-[state=open]:ring-2 data-[state=open]:ring-ring/40"
			aria-label={t('Account menu')}
		>
			<Avatar.Root class="size-8 shrink-0 rounded-md after:rounded-md">
				<Avatar.Fallback class="rounded-md bg-accent text-[11px] font-semibold text-foreground">
					{#if name}{initials(name)}{:else}<UserRound class="size-4" />{/if}
				</Avatar.Fallback>
			</Avatar.Root>
		</DropdownMenu.Trigger>
		<DropdownMenu.Content side="bottom" align="end" sideOffset={6} class="w-60">
			{#if session.me}
				<DropdownMenu.Group>
					<DropdownMenu.Label class="font-normal">
						<span class="font-medium wrap-anywhere">{name || t('The owner')}</span>
						{#if name !== session.me.name}
							<span class="block text-xs wrap-anywhere text-muted-foreground">
								{session.me.name}
							</span>
						{/if}
						{#if name && session.me.owner}
							<span class="block text-xs text-muted-foreground">{t('Owner of this server')}</span>
						{/if}
					</DropdownMenu.Label>
				</DropdownMenu.Group>
				<DropdownMenu.Separator />
			{/if}
			<DropdownMenu.Group>
				{#if now}
					<DropdownMenu.Item onclick={() => goto('/settings')}>
						<Settings />
						{t('Settings of all projects')}
					</DropdownMenu.Item>
				{/if}
				<DropdownMenu.Item
					closeOnSelect={false}
					onclick={() => setMode(mode.current === 'dark' ? 'light' : 'dark')}
				>
					{#if mode.current === 'dark'}<Sun /> {t('Light mode')}{:else}<Moon />
						{t('Dark mode')}{/if}
				</DropdownMenu.Item>
				<DropdownMenu.Sub>
					<DropdownMenu.SubTrigger><Languages /> {t('Language')}</DropdownMenu.SubTrigger>
					<DropdownMenu.SubContent>
						<DropdownMenu.RadioGroup
							value={speaks.locale()}
							onValueChange={(v) => setLocale(v as Locale)}
						>
							{#each locales as l (l.id)}
								<DropdownMenu.RadioItem value={l.id}>{l.label}</DropdownMenu.RadioItem>
							{/each}
						</DropdownMenu.RadioGroup>
					</DropdownMenu.SubContent>
				</DropdownMenu.Sub>
				<DropdownMenu.Item onclick={() => (welcome.open = true)}>
					<Compass />
					{t('Tour of capiops')}
				</DropdownMenu.Item>
			</DropdownMenu.Group>
			<DropdownMenu.Separator />
			<DropdownMenu.Group>
				<DropdownMenu.Item onclick={() => signOut().catch((e) => toast.error(message(e)))}>
					<LogOut />
					{t('Sign out')}
				</DropdownMenu.Item>
			</DropdownMenu.Group>
		</DropdownMenu.Content>
	</DropdownMenu.Root>
</header>
