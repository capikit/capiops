<script lang="ts">
	import type { Snippet } from 'svelte';
	import { message } from '#lib/api.js';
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
		children
	}: {
		open: boolean;
		title: string;
		/** What the button says, like Delete. */
		action: string;
		danger?: boolean;
		run: () => Promise<unknown>;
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
		<AlertDialog.Header class="text-left">
			<AlertDialog.Title class="wrap-anywhere">{title}</AlertDialog.Title>
			<AlertDialog.Description class="text-left wrap-anywhere">
				{@render children()}
			</AlertDialog.Description>
		</AlertDialog.Header>
		<Problem text={error} />
		<AlertDialog.Footer>
			<AlertDialog.Cancel>Cancel</AlertDialog.Cancel>
			<AlertDialog.Action variant={danger ? 'destructive' : 'default'} disabled={busy} onclick={go}>
				{#if busy}<Spinner data-icon="inline-start" />{/if}
				{action}
			</AlertDialog.Action>
		</AlertDialog.Footer>
	</AlertDialog.Content>
</AlertDialog.Root>
