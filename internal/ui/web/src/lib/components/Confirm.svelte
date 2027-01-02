<script lang="ts">
	import type { Snippet } from 'svelte';
	import { t } from '#lib/i18n/text.js';
	import { message } from '#lib/api.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import * as AlertDialog from '#lib/components/ui/alert-dialog/index.js';
	import { Spinner } from '#lib/components/ui/spinner/index.js';
	import Problem from './Problem.svelte';

	// Asks before something that cannot be undone, and says what is lost. It stays
	// open while it is done, and shows why when it was not.
	let {
		open = $bindable(),
		title,
		action,
		danger = false,
		run,
		other,
		children
	}: {
		open: boolean;
		title: string;
		/** What the button says, like Delete. */
		action: string;
		danger?: boolean;
		run: () => Promise<unknown>;
		/** Another way out, that is never the first one. */
		other?: { action: string; run: () => void };
		children: Snippet;
	} = $props();

	let error = $state('');
	let busy = $state(false);
	$effect(() => {
		if (open) error = '';
	});

	async function go() {
		busy = true;
		error = '';
		try {
			await run();
			open = false;
		} catch (e) {
			error = message(e);
		} finally {
			busy = false;
		}
	}
</script>

<AlertDialog.Root bind:open>
	<AlertDialog.Content class="gap-4">
		<AlertDialog.Header class="place-items-start text-left">
			<AlertDialog.Title class="wrap-anywhere">{title}</AlertDialog.Title>
			<AlertDialog.Description class="text-left wrap-anywhere">
				{@render children()}
			</AlertDialog.Description>
		</AlertDialog.Header>
		<Problem text={error} />
		<AlertDialog.Footer>
			<AlertDialog.Cancel>{t('Cancel')}</AlertDialog.Cancel>
			{#if other}
				<Button variant="outline" disabled={busy} onclick={() => ((open = false), other.run())}>
					{other.action}
				</Button>
			{/if}
			<AlertDialog.Action variant={danger ? 'destructive' : 'default'} disabled={busy} onclick={go}>
				{#if busy}<Spinner data-icon="inline-start" />{/if}
				{action}
			</AlertDialog.Action>
		</AlertDialog.Footer>
	</AlertDialog.Content>
</AlertDialog.Root>
