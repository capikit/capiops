<script lang="ts">
	import { toast } from 'svelte-sonner';
	import { api, get, message } from '#lib/api.js';
	import { t } from '#lib/i18n/text.js';
	import { leave } from '#lib/company.js';
	import { session } from '#lib/session.svelte.js';
	import { wrongIn, type SetupState } from '#lib/signin.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import { Spinner } from '#lib/components/ui/spinner/index.js';
	import Confirm from './Confirm.svelte';
	import FormField from './FormField.svelte';
	import Panel from './Panel.svelte';

	// For who has a password here, and also an account in the company.
	let company = $state('');
	let open = $state(false);
	let ending = $state(false);
	let password = $state('');
	let wrong = $state<Record<string, string>>({});
	let busy = $state(false);

	get<SetupState>('/setup').then(
		(s) => (company = s.company ?? ''),
		(e) => toast.error(message(e))
	);

	async function connect() {
		wrong = {};
		busy = true;
		try {
			await leave(password);
		} catch (e) {
			wrong = wrongIn(e, ['password']);
			busy = false;
		}
	}

	async function disconnect() {
		await api('DELETE', '/auth/company');
		if (session.me) session.me.connected = false;
		toast.success(t('Disconnected'));
	}
</script>

{#if company || session.me?.connected}
	<div class="flex flex-wrap items-center justify-between gap-x-6 gap-y-3 border-t p-4 text-sm">
		<div class="min-w-0 flex-1 basis-60">
			<p class="font-medium">{t('Login of your company')}</p>
			<p class="mt-1 text-pretty text-muted-foreground">
				{session.me?.connected
					? t('You can also sign in with {company}.', { company: company || t('the company') })
					: t('Connect your account of {company}, and sign in with one button.', { company })}
			</p>
		</div>
		{#if session.me?.connected}
			<Button variant="outline" onclick={() => (ending = true)}>{t('Disconnect')}</Button>
		{:else}
			<Button
				variant="outline"
				onclick={() => ((password = ''), (wrong = {}), (busy = false), (open = true))}
			>
				{t('Connect')}
			</Button>
		{/if}
	</div>
{/if}

<Panel
	bind:open
	title={t('Connect your account of {company}', { company })}
	about={t(
		'First your password here. Then the page of the company opens, for you to sign in there.'
	)}
	error={wrong.form ?? ''}
	typed
	onsubmit={connect}
>
	<FormField id="company-password" label={t('Your password here')} error={wrong.password}>
		{#snippet children(p)}
			<Input
				{...p}
				type="password"
				bind:value={password}
				oninput={() => (wrong = {})}
				autocomplete="current-password"
				required
			/>
		{/snippet}
	</FormField>
	{#snippet footer()}
		<Button variant="outline" onclick={() => (open = false)}>{t('Cancel')}</Button>
		<Button type="submit" disabled={busy}>
			{#if busy}<Spinner data-icon="inline-start" />{/if}
			{t('Continue')}
		</Button>
	{/snippet}
</Panel>

<Confirm
	bind:open={ending}
	title={t('Disconnect your company?')}
	action={t('Disconnect')}
	run={disconnect}
>
	{t('You go on signing in here with your password.')}
</Confirm>
