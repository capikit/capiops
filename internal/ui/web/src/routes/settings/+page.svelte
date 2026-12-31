<script lang="ts">
	import { isAdmin, session } from '#lib/session.svelte.js';
	import type { Access } from '#lib/types.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import Backup from '#lib/components/Backup.svelte';
	import ChangePassword from '#lib/components/ChangePassword.svelte';
	import Keys from '#lib/components/Keys.svelte';
	import Places from '#lib/components/Places.svelte';
	import Page from '#lib/components/Page.svelte';
	import Section from '#lib/components/Section.svelte';
	import SettingsList from '#lib/components/SettingsList.svelte';

	let changing = $state(false);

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
					<div class="flex flex-wrap items-center justify-between gap-x-6 gap-y-3">
						<div class="min-w-0">
							<p class="text-[15px] font-medium wrap-anywhere">{session.me.name}</p>
							{#if session.me.owner}
								<p class="mt-1 text-muted-foreground">Owner of this server. Can do everything.</p>
							{:else}
								<ul class="mt-1 flex flex-col gap-0.5 text-muted-foreground">
									{#each session.me.access as a (a.project)}
										<li class="wrap-anywhere">
											{capital(a.role)} of {a.project === 'all'
												? 'all projects'
												: a.project}{limits(a)}
										</li>
									{/each}
								</ul>
							{/if}
						</div>
						<Button variant="outline" onclick={() => (changing = true)}>Change password</Button>
					</div>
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

<ChangePassword bind:open={changing} />
