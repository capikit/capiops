<script lang="ts">
	import Users from '@lucide/svelte/icons/users';
	import { isAdmin, session } from '#lib/session.svelte.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import Backup from '#lib/components/Backup.svelte';
	import Keys from '#lib/components/Keys.svelte';
	import Places from '#lib/components/Places.svelte';
	import Page from '#lib/components/Page.svelte';
	import SettingsList from '#lib/components/SettingsList.svelte';
</script>

<Page title="Settings">
	<div class="max-w-xl space-y-8">
		{#if session.me?.central}
			<section class="space-y-3">
				<div>
					<h2 class="text-sm font-medium">Access</h2>
					<p class="text-sm text-muted-foreground">
						{#if session.me?.name}
							Signed in as {session.me.name}: {session.me.access
								.map(
									(a) =>
										`${a.role} of ${a.project === 'all' ? 'all projects' : a.project}` +
										(a.role === 'operator' && a.project !== 'all'
											? `, ${a.tasks?.includes('all') ? 'all the tasks' : `only ${a.tasks?.join(', ')}`} on ${a.on?.join(', ')}`
											: '')
								)
								.join('; ')}.
						{:else}
							Signed in as the owner, who can do everything.
						{/if}
						{#if session.me?.read_only}The key of this browser is read-only.{/if}
					</p>
				</div>
				{#if isAdmin()}<Button variant="outline" href="/users"><Users /> Users</Button>{/if}
			</section>
			<Keys />
		{/if}
		{#if isAdmin()}<Backup />{/if}
		{#if isAdmin()}
			<section class="space-y-5">
				<div>
					<h2 class="text-sm font-medium">All projects</h2>
					<p class="text-sm text-muted-foreground">
						Each project also has its own settings, in its page.
					</p>
				</div>
				<SettingsList path="/settings" />
			</section>
			<Places />
		{/if}
	</div>
</Page>
