<script lang="ts">
	import ScrollText from '@lucide/svelte/icons/scroll-text';
	import SlidersHorizontal from '@lucide/svelte/icons/sliders-horizontal';
	import { here, project } from '#lib/here.js';
	import { isAdmin, seesAudit } from '#lib/session.svelte.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import Backup from '#lib/components/Backup.svelte';
	import Page from '#lib/components/Page.svelte';
	import SettingsList from '#lib/components/SettingsList.svelte';
</script>

<Page title="Settings" about="Of the project {project()}">
	{#snippet actions()}
		{#if seesAudit(project())}
			<Button variant="outline" href="/audit?project={encodeURIComponent(project())}">
				<ScrollText /> Audit
			</Button>
		{/if}
		<Button variant="outline" href="/settings"><SlidersHorizontal /> General</Button>
	{/snippet}
	<div class="max-w-xl space-y-8">
		{#if isAdmin()}
			<section class="space-y-5">
				<SettingsList path={here('/settings')} />
			</section>
		{:else}
			<p class="text-muted-foreground">Only an admin changes the settings of the project.</p>
		{/if}
		{#if isAdmin('all')}<Backup project={project()} />{/if}
	</div>
</Page>
