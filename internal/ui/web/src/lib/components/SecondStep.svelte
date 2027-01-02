<script lang="ts">
	import Check from '@lucide/svelte/icons/check';
	import Copy from '@lucide/svelte/icons/copy';
	import { toast } from 'svelte-sonner';
	import { api, get, message } from '#lib/api.js';
	import { t } from '#lib/i18n/text.js';
	import { copyText } from '#lib/copy.js';
	import { session } from '#lib/session.svelte.js';
	import { wrongIn } from '#lib/signin.js';
	import type { SecondStep } from '#lib/types.js';
	import { Badge } from '#lib/components/ui/badge/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import * as Dialog from '#lib/components/ui/dialog/index.js';
	import * as Field from '#lib/components/ui/field/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import { Spinner } from '#lib/components/ui/spinner/index.js';
	import FormField from './FormField.svelte';
	import LoadFailed from './LoadFailed.svelte';
	import Panel from './Panel.svelte';

	type What = 'on' | 'codes' | 'off';

	let now = $state<SecondStep>();
	let error = $state('');
	let what = $state<What>('on');
	let open = $state(false);
	let password = $state('');
	/** What goes in the phone, after the password. */
	let phone = $state<{ secret: string; qr: string }>();
	let code = $state('');
	let wrong = $state<Record<string, string>>({});
	let busy = $state(false);
	/** Shown only once. */
	let codes = $state<string[]>([]);
	let copied = $state(false);

	const texts: Record<What, { title: string; about: string; button: string }> = {
		on: {
			title: 'Turn on the second step',
			about: 'After your password, you also type a code that only your phone shows.',
			button: 'Continue'
		},
		codes: {
			title: 'New reserve codes',
			about: 'The ones that you have now stop working.',
			button: 'Give me new codes'
		},
		off: {
			title: 'Turn off the second step',
			about: 'Your password alone opens this server again.',
			button: 'Turn off'
		}
	};
	const typed = () => (wrong = {});

	const load = () =>
		get<SecondStep>('/auth/second-step').then(
			(x) => ((now = x), (error = '')),
			(e) => (error = message(e))
		);
	load();

	function start(x: What) {
		what = x;
		password = code = '';
		phone = undefined;
		wrong = {};
		open = true;
	}

	async function go() {
		busy = true;
		wrong = {};
		try {
			if (what === 'on' && !phone) {
				phone = await api('POST', '/auth/second-step/begin', { password });
				return;
			}
			if (what === 'off') {
				await api('POST', '/auth/second-step/off', { password });
				toast.success(t('The second step is off'));
			} else {
				const got = await api<{ codes: string[] }>(
					'POST',
					what === 'on' ? '/auth/second-step' : '/auth/second-step/codes',
					what === 'on' ? { code } : { password }
				);
				codes = got.codes;
			}
			open = false;
			password = '';
			phone = undefined;
			await load();
		} catch (e) {
			wrong = wrongIn(e, phone ? ['code'] : ['password']);
		} finally {
			busy = false;
		}
	}

	async function take() {
		await copyText(
			`${t('Reserve codes of capiops, {host}', { host: location.host })}\n\n${codes.join('\n')}\n`
		);
		copied = true;
	}
	const close = () => ((codes = []), (copied = false));
</script>

<div class="border-t">
	<div class="flex flex-wrap items-center justify-between gap-x-6 gap-y-3 p-4">
		<div class="min-w-0 flex-1 basis-60">
			<p class="flex items-center gap-2 text-sm font-medium">
				{t('Second step')}
				{#if now?.on}<Badge variant="secondary">{t('on|the second step')}</Badge>{/if}
			</p>
			<p class="mt-0.5 text-sm text-pretty text-muted-foreground">
				{#if now?.on}
					{t('After your password, a code of your phone.')}
					{now.codes === 1
						? t('You have 1 reserve code.')
						: t('You have {n} reserve codes.', { n: now.codes })}
				{:else}
					{t(
						'After your password, also ask for a code of an app in your phone, like Google Authenticator, Aegis or Bitwarden.'
					)}
				{/if}
			</p>
		</div>
		{#if now?.on}
			<div class="flex flex-wrap gap-2">
				<Button variant="outline" onclick={() => start('codes')}>{t('New reserve codes')}</Button>
				<Button variant="ghost" onclick={() => start('off')}>{t('Turn off')}</Button>
			</div>
		{:else if now}
			<Button variant="outline" onclick={() => start('on')}>{t('Turn on')}</Button>
		{/if}
	</div>
	{#if error}<div class="px-4 pb-4"><LoadFailed text={error} retry={load} /></div>{/if}
</div>

<Panel
	bind:open
	title={t(texts[what].title)}
	about={phone ? t('Scan it with the app, and type the code that it shows.') : t(texts[what].about)}
	error={wrong.form ?? ''}
	typed
	onsubmit={go}
>
	<Field.Group class="gap-6">
		{#if phone}
			<div class="flex flex-col items-center gap-3">
				<!-- The cameras want it dark on white. -->
				<img
					src={phone.qr}
					alt={t('QR code for the app in your phone')}
					width="200"
					height="200"
					class="rounded-lg bg-white p-2"
				/>
				<p class="text-center text-sm text-muted-foreground">
					{t('Without a camera, type this in the app:')}
					<code class="mt-1 block wrap-anywhere text-foreground select-all">{phone.secret}</code>
				</p>
			</div>
			<FormField
				id="second-code"
				label={t('Code')}
				help={t('The 6 numbers of now')}
				error={wrong.code}
			>
				{#snippet children(p)}
					<Input
						{...p}
						bind:value={code}
						oninput={typed}
						inputmode="numeric"
						autocomplete="one-time-code"
						maxlength={7}
						class="font-mono"
						required
					/>
				{/snippet}
			</FormField>
		{:else}
			<input class="hidden" autocomplete="username" value={session.me?.name} readonly />
			<FormField id="second-password" label={t('Your password')} error={wrong.password}>
				{#snippet children(p)}
					<Input
						{...p}
						type="password"
						bind:value={password}
						oninput={typed}
						autocomplete="current-password"
						required
					/>
				{/snippet}
			</FormField>
		{/if}
	</Field.Group>
	{#snippet footer()}
		<Button variant="outline" onclick={() => (open = false)}>{t('Cancel')}</Button>
		<Button type="submit" disabled={busy}>
			{#if busy}<Spinner data-icon="inline-start" />{/if}
			{phone ? t('Turn on') : t(texts[what].button)}
		</Button>
	{/snippet}
</Panel>

<Dialog.Root bind:open={() => codes.length > 0, (o) => !o && close()}>
	<Dialog.Content interactOutsideBehavior="ignore" class="gap-4 sm:max-w-lg">
		<Dialog.Header class="pr-8 text-left">
			<Dialog.Title>{t('Keep your reserve codes')}</Dialog.Title>
			<Dialog.Description class="text-pretty">
				{t(
					'For the day without your phone: each one works once, in the place of the code of the app. Keep them out of the phone. They are shown only now.'
				)}
			</Dialog.Description>
		</Dialog.Header>
		<ul
			class="grid grid-cols-1 gap-x-6 gap-y-1.5 rounded-lg border bg-background p-4 font-mono text-sm select-all sm:grid-cols-2"
		>
			{#each codes as c (c)}<li>{c}</li>{/each}
		</ul>
		<Dialog.Footer>
			<Button variant="outline" onclick={take}>
				{#if copied}<Check data-icon="inline-start" />{:else}<Copy data-icon="inline-start" />{/if}
				{t('Copy the codes')}
			</Button>
			<Button onclick={close}>{t('I kept them')}</Button>
		</Dialog.Footer>
	</Dialog.Content>
</Dialog.Root>
