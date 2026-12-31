<script lang="ts">
	import { isAdmin, session } from '#lib/session.svelte.js';
	import type { Access } from '#lib/types.js';
	import Backup from '#lib/components/Backup.svelte';
	import Keys from '#lib/components/Keys.svelte';
	import Places from '#lib/components/Places.svelte';
	import Page from '#lib/components/Page.svelte';
	import Section from '#lib/components/Section.svelte';
	import SettingsList from '#lib/components/SettingsList.svelte';

	const limits = (a: Access) =>
		a.role === 'operator' && a.project !== 'all'
			? `, ${a.tasks?.includes('all') ? 'all the tasks' : `only ${a.tasks?.join(', ')}`} on ${a.on?.includes('all') ? 'all hosts' : a.on?.join(', ')}`
			: '';
	const capital = (s: string) => s[0].toUpperCase() + s.slice(1);
</script>

<Page
	title="Settings"
	about={isAdmin()
		? 'What is for all projects. Each project also has its own settings.'
		: 'What is yours here.'}
>
	<div class="flex flex-col gap-7">
		{#if session.me?.central}
			<Section title="You">
				<div class="rounded-xl border bg-card p-4 text-sm">
					<p class="text-[15px] font-medium wrap-anywhere">{session.me.name || 'The owner'}</p>
					{#if session.me.name}
						<ul class="mt-1 flex flex-col gap-0.5 text-muted-foreground">
							{#each session.me.access as a (a.project)}
								<li class="wrap-anywhere">
									{capital(a.role)} of {a.project === 'all' ? 'all projects' : a.project}{limits(a)}
								</li>
							{/each}
						</ul>
					{:else}
						<p class="mt-1 text-muted-foreground">Can do everything.</p>
					{/if}
					{#if session.me.read_only}
						<p class="mt-2">The key of this browser is read-only.</p>
					{/if}
				</div>
			</Section>
			<Keys />
		{/if}
		{#if isAdmin()}
			<Section title="All projects"><SettingsList path="/settings" /></Section>
			<Backup />
			<Places />
		{/if}
	</div>
</Page>
