<script lang="ts">
	import { page } from '$app/state';
	import { api } from '#lib/api.js';
	import { t } from '#lib/i18n/text.js';
	import { before } from '#lib/company.js';
	import { wrongIn } from '#lib/signin.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Spinner } from '#lib/components/ui/spinner/index.js';
	import AuthShell from '#lib/components/AuthShell.svelte';
	import Problem from '#lib/components/Problem.svelte';

	// The company sent the browser back here, with a code that is good only once.
	const back = before();
	const given = page.url.searchParams;
	let error = $state('');

	async function enter() {
		if (!given.get('code')) {
			error = t('Your company did not let you in, or you gave up there.');
			return;
		}
		try {
			await api('POST', '/auth/company', { state: given.get('state'), code: given.get('code') });
			// Another page, so that the code does not stay in the history.
			location.replace(back);
		} catch (e) {
			error = wrongIn(e, []).form;
		}
	}
	enter();
</script>

{#if error}
	<AuthShell title={t('It did not work')} about={t('Nothing changed here.')}>
		<div class="flex flex-col gap-5">
			<Problem text={error} />
			<Button size="lg" onclick={() => location.replace(back)}>{t('Back')}</Button>
		</div>
	</AuthShell>
{:else}
	<main class="flex min-h-dvh items-center justify-center gap-3 p-6 text-sm" role="status">
		<Spinner />
		{t('Coming back from your company…')}
	</main>
{/if}
