<script lang="ts">
	// Chooses the master password. A strong one comes ready, and it is typed again
	// to be sure that it was kept somewhere.
	import { api, get, message } from '#lib/api.js';
	import { t } from '#lib/i18n/text.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import * as Field from '#lib/components/ui/field/index.js';
	import { Spinner } from '#lib/components/ui/spinner/index.js';
	import CopyButton from './CopyButton.svelte';
	import FormField from './FormField.svelte';
	import Problem from './Problem.svelte';

	let { done }: { done: () => unknown } = $props();

	let good = $state('');
	let own = $state(false);
	let mine = $state('');
	let again = $state('');
	let error = $state('');
	let different = $state('');
	let busy = $state(false);
	const chosen = $derived(own ? mine : good);

	get<{ password: string }>('/vault/suggestion').then(
		(s) => (good = s.password),
		() => (own = true)
	);

	async function create(e: SubmitEvent) {
		e.preventDefault();
		error = different = '';
		if (again !== chosen) {
			different = own
				? t('The two passwords are different.')
				: t('This is not the password above. Copy it, save it, and paste it here.');
			return;
		}
		busy = true;
		try {
			await api('POST', '/vault', { password: chosen });
			good = mine = again = '';
			done();
		} catch (e) {
			error = message(e);
		} finally {
			busy = false;
		}
	}
</script>

<form class="flex flex-col gap-6" onsubmit={create}>
	<p class="mt-2 text-[15px] text-pretty text-muted-foreground">
		{t(
			'It closes the passwords of your servers, in all projects. Nobody can recover it, not even capiops, so save it in a password manager or on paper, in a safe place.'
		)}
	</p>
	<Field.Group class="gap-6">
		{#if own}
			<FormField
				id="master-own"
				label={t('Your master password')}
				help={t('With at least 10 characters')}
			>
				{#snippet children(p)}
					<Input
						{...p}
						type="password"
						bind:value={mine}
						autocomplete="new-password"
						minlength={10}
						required
					/>
				{/snippet}
			</FormField>
		{:else}
			<div class="flex flex-col gap-2">
				<p class="text-sm font-medium">{t('A strong one, made now for you')}</p>
				<div class="flex items-center gap-2 rounded-lg border bg-background py-1 pr-1 pl-3">
					<code class="min-w-0 flex-1 py-1.5 text-[15px] wrap-anywhere select-all">
						{good || '…'}
					</code>
					<CopyButton value={good} label={t('Copy the password')} />
				</div>
			</div>
		{/if}
		<FormField
			id="master-again"
			label={own ? t('Again') : t('Type or paste it here, after you saved it')}
			error={different}
		>
			{#snippet children(p)}
				<Input
					{...p}
					type="password"
					bind:value={again}
					oninput={() => (different = '')}
					autocomplete="new-password"
					required
				/>
			{/snippet}
		</FormField>
	</Field.Group>
	{#if error}<Problem text={error} />{/if}
	<div class="flex flex-wrap gap-2.5">
		<Button type="submit" disabled={busy || !chosen}>
			{#if busy}<Spinner data-icon="inline-start" />{/if}
			{t('I saved it, continue')}
		</Button>
		<Button
			variant="ghost"
			onclick={() => ((own = !own), (again = error = different = ''))}
			disabled={!good}
		>
			{own ? t('Use the one made for me') : t('Choose my own')}
		</Button>
	</div>
</form>
