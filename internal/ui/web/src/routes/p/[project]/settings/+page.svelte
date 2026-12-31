<script lang="ts">
	import ScrollText from '@lucide/svelte/icons/scroll-text';
	import { here, project } from '#lib/here.js';
	import { isAdmin, seesAudit } from '#lib/session.svelte.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import Backup from '#lib/components/Backup.svelte';
	import Page from '#lib/components/Page.svelte';
	import SettingsList from '#lib/components/SettingsList.svelte';
</script>

{#snippet tools()}
	<Button variant="outline" href="/audit?project={encodeURIComponent(project())}">
		<ScrollText data-icon="inline-start" /> Who changed what
	</Button>
{/snippet}

<Page
	title="Settings"
	about={isAdmin()
		? 'Only of this project. The ones of all projects are in the menu of your account.'
		: 'Only of this project. An admin changes them.'}
	tools={seesAudit(project()) ? tools : undefined}
>
	<div class="flex flex-col gap-7">
		<SettingsList path={here('/settings')} fixed={!isAdmin()} />
		{#if isAdmin('all')}<Backup project={project()} />{/if}
	</div>
</Page>
