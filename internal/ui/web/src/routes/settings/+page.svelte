<script lang="ts">
	import Users from '@lucide/svelte/icons/users';
	import { setMode, userPrefersMode } from 'mode-watcher';
	import { toast } from 'svelte-sonner';
	import { message, signOut } from '#lib/api.js';
	import { isAdmin, session } from '#lib/session.svelte.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import Backup from '#lib/components/Backup.svelte';
	import Keys from '#lib/components/Keys.svelte';
	import Places from '#lib/components/Places.svelte';
	import Page from '#lib/components/Page.svelte';
	import SettingsList from '#lib/components/SettingsList.svelte';

	const modes = [
		['system', 'System'],
		['light', 'Light'],
		['dark', 'Dark']
	] as const;
</script>

<Page title="Settings">
	<div class="max-w-xl space-y-8">
		<fieldset>
			<legend class="mb-2 text-sm font-medium">Theme</legend>
			<div class="grid grid-cols-3 gap-2">
				{#each modes as [mode, label] (mode)}
					<Button
						variant="outline"
						aria-pressed={userPrefersMode.current === mode}
						onclick={() => setMode(mode)}
					>
						{label}
					</Button>
				{/each}
			</div>
		</fieldset>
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
				<div class="flex flex-wrap gap-2">
					{#if isAdmin()}<Button variant="outline" href="/users"><Users /> Users</Button>{/if}
					<Button variant="outline" onclick={() => signOut().catch((e) => toast.error(message(e)))}>
						Sign out of this browser
					</Button>
				</div>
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
