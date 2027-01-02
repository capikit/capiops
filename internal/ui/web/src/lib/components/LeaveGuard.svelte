<script lang="ts">
	import { beforeNavigate, goto } from '$app/navigation';
	import { t } from '#lib/i18n/text.js';
	import * as AlertDialog from '#lib/components/ui/alert-dialog/index.js';

	// Asks before a page closes with something typed in it that is not kept.
	let { dirty, about, onleave }: { dirty: boolean; about: string; onleave?: () => void } = $props();

	let leaving = $state<URL | null>(null);
	let sure = false;

	async function leave() {
		if (!leaving) return;
		sure = true;
		onleave?.();
		await goto(leaving);
		sure = false;
	}

	beforeNavigate((n) => {
		if (!dirty || sure) return;
		n.cancel(); // closing the tab: the browser asks by itself
		if (n.type !== 'leave' && n.to) leaving = n.to.url;
	});
</script>

<AlertDialog.Root bind:open={() => leaving !== null, (o) => !o && (leaving = null)}>
	<AlertDialog.Content>
		<AlertDialog.Header>
			<AlertDialog.Title>{t('Leave without saving?')}</AlertDialog.Title>
			<AlertDialog.Description>{about}</AlertDialog.Description>
		</AlertDialog.Header>
		<AlertDialog.Footer>
			<AlertDialog.Cancel>{t('Keep editing')}</AlertDialog.Cancel>
			<AlertDialog.Action variant="destructive" onclick={leave}>
				{t('Leave without saving')}
			</AlertDialog.Action>
		</AlertDialog.Footer>
	</AlertDialog.Content>
</AlertDialog.Root>
