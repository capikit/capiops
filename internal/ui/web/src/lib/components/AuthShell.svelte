<script lang="ts">
	import type { Snippet } from 'svelte';
	import Languages from '@lucide/svelte/icons/languages';
	import { setLocale } from '#lib/i18n/language.svelte.js';
	import { locales, now, t, type Locale } from '#lib/i18n/text.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import * as DropdownMenu from '#lib/components/ui/dropdown-menu/index.js';
	import Logo from './Logo.svelte';
	import Mascot from './Mascot.svelte';

	// The page of who did not come in yet: the form on the left and, where there is
	// room, the mascot on the right. It looks like the one of capibox.
	let { title, about, children }: { title: string; about: string; children: Snippet } = $props();

	const language = $derived(locales.find((l) => l.id === now.locale())?.label);
</script>

<svelte:head><title>{title} · capiops</title></svelte:head>

<div class="grid min-h-dvh lg:grid-cols-[minmax(0,1fr)_minmax(0,1.1fr)]">
	<main class="flex flex-col px-5 py-6 sm:px-12 sm:py-8">
		<div class="flex items-center gap-2.5 text-[16px] font-semibold tracking-tight">
			<Logo class="size-6" /> capiops
		</div>
		<div class="mx-auto my-auto w-full max-w-sm py-8">
			<Mascot pose="waving" class="mb-4 w-24 lg:hidden" />
			<h1 class="page-title text-balance">{title}</h1>
			<p class="mt-2 text-[15px] text-pretty text-muted-foreground">{about}</p>
			<div class="mt-7">{@render children()}</div>
		</div>
		<!-- The menu of the account, where it is later, is not here yet. -->
		<DropdownMenu.Root>
			<DropdownMenu.Trigger>
				{#snippet child({ props })}
					<Button
						{...props}
						variant="ghost"
						size="lg"
						class="-ml-2.5 self-start font-normal text-muted-foreground"
						aria-label="{t('Language')}: {language}"
					>
						<Languages data-icon="inline-start" />
						{language}
					</Button>
				{/snippet}
			</DropdownMenu.Trigger>
			<DropdownMenu.Content side="top" align="start" class="w-52">
				<DropdownMenu.RadioGroup value={now.locale()} onValueChange={(v) => setLocale(v as Locale)}>
					{#each locales as l (l.id)}
						<DropdownMenu.RadioItem closeOnSelect value={l.id} class="min-h-10">
							{l.label}
						</DropdownMenu.RadioItem>
					{/each}
				</DropdownMenu.RadioGroup>
			</DropdownMenu.Content>
		</DropdownMenu.Root>
	</main>
	<!-- It stays in sight while a long form moves. -->
	<aside class="sticky top-0 hidden h-dvh place-items-center bg-card lg:grid" aria-hidden="true">
		<Mascot pose="waving" class="w-[min(46%,20rem)]" />
	</aside>
</div>
