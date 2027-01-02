<script lang="ts">
	import { t } from '#lib/i18n/text.js';
	import { isAdmin, session } from '#lib/session.svelte.js';
	import type { Access } from '#lib/types.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import Appearance from '#lib/components/Appearance.svelte';
	import Backup from '#lib/components/Backup.svelte';
	import ChangePassword from '#lib/components/ChangePassword.svelte';
	import Passkeys from '#lib/components/Passkeys.svelte';
	import SecondStep from '#lib/components/SecondStep.svelte';
	import CompanyLogin from '#lib/components/CompanyLogin.svelte';
	import Connected from '#lib/components/Connected.svelte';
	import EditProfile from '#lib/components/EditProfile.svelte';
	import Keys from '#lib/components/Keys.svelte';
	import Places from '#lib/components/Places.svelte';
	import Section from '#lib/components/Section.svelte';
	import ServerName from '#lib/components/ServerName.svelte';
	import SettingsList from '#lib/components/SettingsList.svelte';
	import SettingsPage from '#lib/components/SettingsPage.svelte';

	let changing = $state(false);
	let editing = $state(false);
	/** How many times the login of the company changed. */
	let company = $state(0);

	const roles = { admin: 'Admin', operator: 'Operator', viewer: 'Viewer' };
	function says(a: Access) {
		const role = t(roles[a.role]);
		if (a.project === 'all') return t('{role} of all projects', { role });
		const access = t('{role} of {project}', { role, project: a.project });
		if (a.role !== 'operator') return access;
		const tasks = a.tasks?.join(', ') ?? '';
		const hosts = a.on?.join(', ') ?? '';
		if (a.tasks?.includes('all'))
			return a.on?.includes('all')
				? t('{access}, all the tasks on all hosts', { access })
				: t('{access}, all the tasks on {hosts}', { access, hosts });
		return a.on?.includes('all')
			? t('{access}, only {tasks} on all hosts', { access, tasks })
			: t('{access}, only {tasks} on {hosts}', { access, tasks, hosts });
	}
</script>

<SettingsPage
	parts={[
		{ id: 'account', label: t('Your account') },
		...(isAdmin()
			? [
					{ id: 'access', label: t('Access to the server') },
					{ id: 'projects', label: t('All projects') },
					{ id: 'backup', label: t('Backup and directories') }
				]
			: [])
	]}
>
	{#snippet children(part)}
		{#if part === 'account' && session.me}
			<Section title={t('You')}>
				<div class="overflow-hidden rounded-xl bg-card">
					<div class="flex flex-wrap items-center justify-between gap-x-6 gap-y-3 p-4 text-sm">
						<div class="min-w-0">
							<p class="text-[15px] font-medium wrap-anywhere">
								{session.me.full_name || session.me.name}
							</p>
							{#if session.me.name}
								<p class="mt-1 wrap-anywhere text-muted-foreground">
									{t('Username: {name}', { name: session.me.name })}
								</p>
							{/if}
							{#if session.me.email}
								<p class="wrap-anywhere text-muted-foreground">
									{t('E-mail: {email}', { email: session.me.email })}
								</p>
							{/if}
							{#if session.me.owner}
								<p class="mt-1 text-muted-foreground">
									{t('Owner of this server. Can do everything.')}
								</p>
							{:else}
								<ul class="mt-1 flex flex-col gap-0.5 text-muted-foreground">
									{#each session.me.access as a (a.project)}
										<li class="wrap-anywhere">
											{says(a)}
										</li>
									{:else}
										<li>{t('An admin still has to say what you can do here.')}</li>
									{/each}
								</ul>
							{/if}
						</div>
						<div class="flex flex-wrap gap-2">
							{#if session.me.name}
								<Button variant="outline" onclick={() => (editing = true)}>
									{t('Edit your data')}
								</Button>
							{/if}
							{#if session.me.has_password}
								<Button variant="outline" onclick={() => (changing = true)}>
									{t('Change password')}
								</Button>
							{/if}
						</div>
					</div>
					{#if session.me.has_password}
						<Passkeys />
						<SecondStep />
						{#key company}<Connected />{/key}
					{:else}
						<p class="border-t p-4 text-sm text-pretty text-muted-foreground">
							{t(
								'You sign in with the login of your company. Your password is there, and not here.'
							)}
						</p>
					{/if}
				</div>
			</Section>
			<Appearance />
			<Keys />
		{:else if part === 'access'}
			<ServerName />
			<CompanyLogin changed={() => company++} />
		{:else if part === 'projects'}
			<SettingsList path="/settings" />
		{:else if part === 'backup'}
			<Backup />
			<Places />
		{/if}
	{/snippet}
</SettingsPage>

<EditProfile bind:open={editing} />
<ChangePassword bind:open={changing} />
