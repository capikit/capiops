<script lang="ts">
	import { page } from '$app/state';
	import { fleet } from '#lib/fleet.svelte.js';
	import { FIRST, type Stage } from '#lib/guide.js';
	import { readSchedules, stage } from '#lib/guide.svelte.js';
	import { link } from '#lib/here.js';
	import { checks } from '#lib/session.svelte.js';
	import { t } from '#lib/i18n/text.js';
	import { Button } from '#lib/components/ui/button/index.js';

	// On the pages where the first steps lead to: what to do there and, when it is
	// done, the way back.
	$effect(() => {
		void [page.url.pathname, fleet.runs];
		readSchedules();
	});
	const now = $derived(stage());

	/** What to do in this page, if it is the one of the step. */
	function todo(s: Stage) {
		const at = (path: string) => page.url.pathname === link(path);
		switch (s.is) {
			case 'host':
				return at('/hosts/new') && t('Fill in the address, and follow this page until the test.');
			case 'reach':
				return at('/hosts/new') && t('The host was added. Now capiops has to get in.');
			case 'write':
				return (
					at(`/tasks/${FIRST}`) &&
					t('This is a task: a list of steps, in text. Look at it, and press Save.')
				);
			case 'check':
				return (
					at(`/tasks/${encodeURIComponent(s.task)}`) &&
					t('Press Run, and then See what would change.')
				);
			case 'running':
				return at(`/executions/${s.run.id}`) && t('It is running now.');
			case 'apply':
				return (
					at(`/executions/${s.run.id}`) &&
					checks.has(s.run.id) &&
					t('Nothing changed on the server yet: this is what would change. Press Apply to do it.')
				);
		}
	}
	/** What is done, in any other page. */
	function done(s: Stage) {
		switch (s.is) {
			case 'host':
				return t('The next one is to connect a server.');
			case 'reach':
				return t('The host was added. Now capiops has to get in.');
			case 'write':
				return t('The server is connected. The next one is the first task.');
			case 'schedule':
				return t('It worked. Only the last step is left, and it is optional.');
			case 'end':
				return t('All set.');
		}
		return t('You are at the first task.');
	}
	const what = $derived(now && todo(now));
</script>

{#if now}
	<div class="border-b bg-card" role="status">
		<div class="page-width flex flex-wrap items-center gap-x-4 gap-y-2 py-2.5 text-sm">
			<p class="min-w-0 flex-1 basis-60 text-pretty">
				<span class="mr-1.5 font-medium">
					{t('Step {n} of {all}', { n: Math.min(now.step, 4), all: 4 })}
				</span>
				<span class="text-muted-foreground">{what || done(now)}</span>
			</p>
			<Button variant={what ? 'ghost' : 'default'} size="sm" href={link('/')}>
				{what ? t('First steps') : t('Continue')}
			</Button>
		</div>
	</div>
{/if}
