<script lang="ts">
	import { t } from '#lib/i18n/text.js';
	import { here, project } from '#lib/here.js';
	import { isAdmin, seesAudit } from '#lib/session.svelte.js';
	import type { PartOfSettings } from '#lib/settings.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import Backup from '#lib/components/Backup.svelte';
	import SettingsList from '#lib/components/SettingsList.svelte';
	import SettingsPage from '#lib/components/SettingsPage.svelte';
</script>

{#snippet tools()}
	<Button variant="outline" href="/audit?project={encodeURIComponent(project())}">
		{t('Who changed what')}
	</Button>
{/snippet}

<SettingsPage
	parts={[
		{ id: 'runs', label: t('Executions') },
		{ id: 'protection', label: t('Protection') },
		{ id: 'files', label: t('Files') },
		...(isAdmin('all') ? [{ id: 'backup', label: t('Backup') }] : [])
	]}
	tools={seesAudit(project()) ? tools : undefined}
>
	{#snippet children(part)}
		{#if part === 'backup'}
			<Backup project={project()} />
		{:else}
			{#if !isAdmin()}
				<p class="text-[15px] text-muted-foreground">{t('An admin changes them.')}</p>
			{/if}
			<SettingsList path={here('/settings')} part={part as PartOfSettings} fixed={!isAdmin()} />
		{/if}
	{/snippet}
</SettingsPage>
