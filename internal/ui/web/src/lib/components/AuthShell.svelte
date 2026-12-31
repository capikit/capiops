<script lang="ts">
	import type { Snippet } from 'svelte';
	import Logo from './Logo.svelte';
	import Mascot from './Mascot.svelte';

	// The page of who did not come in yet: the form on the left and, where there is
	// room, the mascot on the right. It looks like the one of capibox.
	let { title, about, children }: { title: string; about: string; children: Snippet } = $props();
</script>

<svelte:head><title>{title} · capiops</title></svelte:head>

<div class="grid min-h-dvh lg:grid-cols-[minmax(0,1fr)_minmax(0,1.1fr)]">
	<main class="flex flex-col px-5 py-6 sm:px-12 sm:py-8">
		<div class="flex items-center gap-2.5 text-[16px] font-semibold tracking-tight">
			<Logo class="size-7" /> capiops
		</div>
		<div class="mx-auto my-auto w-full max-w-sm py-8">
			<Mascot pose="waving" class="mb-4 w-24 lg:hidden" />
			<h1 class="text-[26px] leading-tight font-semibold tracking-tight text-balance">{title}</h1>
			<p class="mt-2 text-[15px] text-pretty text-muted-foreground">{about}</p>
			<div class="mt-7">{@render children()}</div>
		</div>
	</main>
	<!-- It stays in sight while a long form moves. -->
	<aside
		class="sticky top-0 hidden h-dvh place-items-center border-l bg-muted lg:grid"
		aria-hidden="true"
	>
		<Mascot pose="waving" class="w-[min(58%,26rem)]" />
	</aside>
</div>
