<script lang="ts">
	import { t } from '#lib/i18n/text.js';
	import { inWords } from '#lib/light.js';
	import { session } from '#lib/session.svelte.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import * as Dialog from '#lib/components/ui/dialog/index.js';
	import Mascot from '#lib/components/Mascot.svelte';
	import { closeWelcome, welcome } from './welcome.svelte.js';

	// A short tour of what capiops does, before the first thing to fill in. Each
	// step has a picture, made with the pieces of the panel itself.
	const name = $derived(session.me?.full_name || session.me?.name || '');
	const steps = $derived([
		{
			id: 'hello',
			title: name ? t('Welcome to capiops, {name}', { name }) : t('Welcome to capiops'),
			body: t(
				'Capiops looks after many servers from one place. It gets into each one by SSH, as you would, and nothing is installed on them.'
			),
			note: t('This tour takes less than a minute.')
		},
		{
			id: 'hosts',
			title: t('Your servers, in projects'),
			body: t(
				'Each server is called a host. A project keeps the ones that go together, like the ones of a shop or of your home, and you see at once how each one is.'
			)
		},
		{
			id: 'tasks',
			title: t('A task says what to do'),
			body: t(
				'It is a list of steps, like installing a program or copying a file. You write it once, and it runs on one host or on all of them. What is already right is not touched.'
			)
		},
		{
			id: 'check',
			title: t('See it before it changes'),
			body: t(
				'Before running for real, you can see what would change on each host. If it is what you want, you apply it.'
			)
		},
		{
			id: 'alone',
			title: t('Then it works by itself'),
			body: t(
				'Choose a time, and the task runs alone. Passwords and keys stay locked in the vault, and nobody sees them again.'
			),
			note: t('To see this tour again, open the menu of your account and choose Tour of capiops.')
		}
	]);

	let at = $state(0);
	let nextButton = $state<HTMLElement | null>(null);
	const step = $derived(steps[at]);
	const last = $derived(at === steps.length - 1);

	$effect(() => {
		// Every opening starts from the beginning.
		if (welcome.open) at = 0;
	});

	const next = () => (last ? closeWelcome() : at++);
	const back = () => (at = Math.max(0, at - 1));

	function keys(e: KeyboardEvent) {
		if (e.key === 'ArrowRight' && !last) next();
		else if (e.key === 'ArrowLeft') back();
	}
</script>

{#snippet card(text: string, end?: string, bad = false)}
	<li class="flex items-center gap-2.5 px-3.5 py-2.5 text-[13px]">
		<span class="min-w-0 flex-1 truncate font-medium">{text}</span>
		{#if end}<span class={bad ? inWords.bad : 'text-muted-foreground'}>{end}</span>{/if}
	</li>
{/snippet}

{#snippet doing(text: string, end?: string, strong = false)}
	<li class="flex items-center gap-2.5 px-3.5 py-2.5 text-[13px]">
		<span class="min-w-0 flex-1 truncate">{text}</span>
		{#if end}<span class={strong ? 'font-medium' : 'text-muted-foreground'}>{end}</span>{/if}
	</li>
{/snippet}

{#snippet picture()}
	{#if step.id === 'hello'}
		<Mascot pose="waving" class="mx-auto w-24 md:w-44" />
	{:else if step.id === 'hosts'}
		<p class="mb-2.5 text-[13px] font-medium">{t('shop')}</p>
		<ul class="divide-y rounded-xl bg-background">
			{@render card('web1', t('OK'))}
			{@render card('web2', t('OK'))}
			{@render card('database', t('Failed'), true)}
		</ul>
	{:else if step.id === 'tasks'}
		<div class="overflow-hidden rounded-xl bg-background">
			<p class="border-b px-3.5 py-2.5 text-[13px] font-medium">{t('Put the site up')}</p>
			<ol class="divide-y">
				{@render doing(t('install nginx'))}
				{@render doing(t('copy the site'))}
				{@render doing(t('start the service'))}
			</ol>
		</div>
	{:else if step.id === 'check'}
		<div class="overflow-hidden rounded-xl bg-background">
			<p class="border-b px-3.5 py-2.5 text-[13px] font-medium">web1</p>
			<ol class="divide-y">
				{@render doing(t('install nginx'), t('already right'))}
				{@render doing(t('copy the site'), t('would change'), true)}
			</ol>
		</div>
		<div
			class="mt-3 ml-auto w-fit rounded-lg bg-primary px-3 py-2 text-[13px] font-medium text-primary-foreground"
		>
			{t('Apply')}
		</div>
	{:else}
		<ul class="divide-y rounded-xl bg-background">
			{@render card(t('Every day at 03:00'))}
			{@render card(t('Password in the vault'))}
		</ul>
	{/if}
{/snippet}

<svelte:window onkeydown={welcome.open ? keys : undefined} />

<Dialog.Root bind:open={() => welcome.open, (v) => (v ? (welcome.open = true) : closeWelcome())}>
	<Dialog.Content
		class="flex flex-col gap-0 overflow-hidden p-0 sm:max-w-3xl"
		onOpenAutoFocus={(e) => {
			// Start on "Next", not on "Skip".
			e.preventDefault();
			nextButton?.focus();
		}}
		onCloseAutoFocus={(e) => {
			const field = document.getElementById('project-name');
			if (field) (e.preventDefault(), field.focus());
		}}
	>
		<div
			class="grid min-h-0 flex-1 grid-cols-[minmax(0,1fr)] overflow-x-hidden overflow-y-auto md:grid-cols-[18rem_minmax(0,1fr)]"
		>
			<div
				class="flex min-w-0 items-center border-b bg-muted/40 p-5 pr-12 max-md:min-h-52 md:border-r md:border-b-0 md:p-6"
				aria-hidden="true"
			>
				{#key step.id}
					<div
						class="w-full min-w-0 motion-safe:animate-in motion-safe:duration-300 motion-safe:fade-in-0"
					>
						{@render picture()}
					</div>
				{/key}
			</div>
			<div class="flex min-w-0 flex-col p-5 max-md:min-h-60 md:min-h-80 md:p-8">
				<p class="mb-3 text-xs text-muted-foreground">
					{t('Step {n} of {all}', { n: at + 1, all: steps.length })}
				</p>
				<Dialog.Title class="text-2xl leading-tight font-semibold tracking-tight text-balance">
					{step.title}
				</Dialog.Title>
				<Dialog.Description
					class="mt-3 max-w-prose text-[15px] leading-relaxed text-pretty text-foreground/80"
				>
					{step.body}
				</Dialog.Description>
				{#if step.note}
					<p class="mt-4 text-sm text-pretty text-muted-foreground">{step.note}</p>
				{/if}
			</div>
		</div>
		<!-- Three columns, so that the dots stay where they are from step to step; a
		     phone has room for the two buttons, and the count above. -->
		<div
			class="grid shrink-0 grid-cols-[1fr_auto] items-center gap-3 border-t px-3 py-3 sm:grid-cols-[1fr_auto_1fr] md:px-6"
		>
			<div>
				{#if !last}
					<Button
						variant="ghost"
						class="px-2 text-muted-foreground max-md:h-10"
						onclick={closeWelcome}
					>
						{t('Skip the tour')}
					</Button>
				{/if}
			</div>
			<ol class="flex items-center max-sm:hidden" aria-label={t('Steps of the tour')}>
				{#each steps as s, i (s.id)}
					<li>
						<button
							type="button"
							class="grid size-6 place-items-center rounded-full outline-none focus-visible:ring-2 focus-visible:ring-ring pointer-coarse:h-10"
							aria-label={s.title}
							aria-current={i === at ? 'step' : undefined}
							onclick={() => (at = i)}
						>
							<span
								class={[
									'rounded-full transition-all duration-300 motion-reduce:transition-none',
									i === at ? 'size-3' : 'size-2',
									i <= at ? 'bg-primary' : 'bg-border'
								]}
							></span>
						</button>
					</li>
				{/each}
			</ol>
			<div class="flex justify-end gap-2">
				{#if at > 0}
					<Button variant="outline" class="max-md:h-10" onclick={back}>
						{t('Back')}
					</Button>
				{/if}
				<Button class="max-md:h-10" bind:ref={nextButton} onclick={next}>
					{#if !last}{t('Next')}{:else if welcome.first}{t('Create my first project')}{:else}{t(
							'Start'
						)}{/if}
				</Button>
			</div>
		</div>
	</Dialog.Content>
</Dialog.Root>
