<script lang="ts">
	import Fingerprint from '@lucide/svelte/icons/fingerprint-pattern';
	import Plus from '@lucide/svelte/icons/plus';
	import Trash2 from '@lucide/svelte/icons/trash-2';
	import { toast } from 'svelte-sonner';
	import { api, get, message } from '#lib/api.js';
	import { t } from '#lib/i18n/text.js';
	import { ago } from '#lib/format.js';
	import { deviceName, deviceSaid, hasPasskeys, makePasskey } from '#lib/passkey.js';
	import { session } from '#lib/session.svelte.js';
	import { wrongIn } from '#lib/signin.js';
	import type { Passkey } from '#lib/types.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import * as Field from '#lib/components/ui/field/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import { Spinner } from '#lib/components/ui/spinner/index.js';
	import Confirm from './Confirm.svelte';
	import FormField from './FormField.svelte';
	import LoadFailed from './LoadFailed.svelte';
	import Panel from './Panel.svelte';

	let all = $state<Passkey[]>();
	let error = $state('');
	let adding = $state(false);
	let name = $state('');
	let password = $state('');
	let wrong = $state<Record<string, string>>({});
	let busy = $state(false);
	let deleting = $state(false);
	let gone = $state<Passkey>();

	const can = hasPasskeys();
	const typed = () => (wrong = {});

	const load = () =>
		get<Passkey[]>('/auth/passkeys').then(
			(p) => ((all = p), (error = '')),
			(e) => (error = message(e))
		);
	load();

	function start() {
		name = deviceName();
		password = '';
		wrong = {};
		adding = true;
	}

	async function add() {
		busy = true;
		wrong = {};
		try {
			const answer = await makePasskey(password);
			await api('POST', '/auth/passkeys', { name, answer });
			adding = false;
			password = '';
			toast.success(t('You can sign in with this device now'));
			await load();
		} catch (e) {
			const said = deviceSaid(e);
			wrong = said ? { form: said } : wrongIn(e, ['name', 'password']);
		} finally {
			busy = false;
		}
	}

	async function remove() {
		if (!gone) return;
		await api('DELETE', '/auth/passkeys/' + gone.id);
		toast.success(t('Deleted {name}', { name: gone.name }));
		await load();
	}
</script>

<div class="border-t">
	<div class="flex flex-wrap items-center justify-between gap-x-6 gap-y-3 p-4">
		<div class="min-w-0 flex-1 basis-60">
			<p class="text-sm font-medium">{t('Passkeys')}</p>
			<p class="mt-0.5 text-sm text-pretty text-muted-foreground">
				{#if can}
					{t(
						'Sign in with your finger, your face or the PIN of your device. Your password goes on working.'
					)}
				{:else if location.protocol === 'https:' && 'PublicKeyCredential' in window}
					{t(
						'To sign in with your finger or your face, open capiops by a name, like my-home.duckdns.org. It does not work in an address of numbers.'
					)}
				{:else}
					{t('This browser has no passkeys.')}
				{/if}
			</p>
		</div>
		{#if can}
			<Button variant="outline" onclick={start}>
				<Plus data-icon="inline-start" />
				{t('Add a passkey')}
			</Button>
		{/if}
	</div>
	{#if error}<div class="px-4 pb-4"><LoadFailed text={error} retry={load} /></div>{/if}
	{#if all?.length}
		<ul class="divide-y border-t">
			{#each all as p (p.id)}
				<li class="flex min-h-14 items-center gap-3 py-2 pr-2 pl-4">
					<Fingerprint class="size-5 shrink-0 text-muted-foreground" aria-hidden="true" />
					<div class="min-w-0 flex-1">
						<p class="text-sm font-medium wrap-anywhere">{p.name}</p>
						<p class="text-xs wrap-anywhere text-muted-foreground">
							{p.used
								? t('For {domain}, last used {when}', { domain: p.domain, when: ago(p.used) })
								: t('For {domain}, not used yet', { domain: p.domain })}
						</p>
					</div>
					<Button
						variant="ghost"
						size="icon"
						class="text-muted-foreground"
						aria-label={t('Delete {name}', { name: p.name })}
						onclick={() => ((gone = p), (deleting = true))}
					>
						<Trash2 />
					</Button>
				</li>
			{/each}
		</ul>
	{/if}
</div>

<Panel
	bind:open={adding}
	title={t('Add a passkey')}
	about={t(
		'Your password first. Then your browser asks where to keep the passkey: in this device, in your phone or in a security key.'
	)}
	error={wrong.form ?? ''}
	typed
	onsubmit={add}
>
	<Field.Group class="gap-6">
		<!-- For password managers to know whose password this is. -->
		<input class="hidden" autocomplete="username" value={session.me?.name} readonly />
		<FormField id="passkey-password" label={t('Your password')} error={wrong.password}>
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
		<FormField
			id="passkey-name"
			label={t('Name')}
			help={t('To know later which one it is')}
			error={wrong.name}
		>
			{#snippet children(p)}
				<Input
					{...p}
					bind:value={name}
					oninput={typed}
					maxlength={60}
					autocomplete="off"
					required
				/>
			{/snippet}
		</FormField>
	</Field.Group>
	{#snippet footer()}
		<Button variant="outline" onclick={() => (adding = false)}>{t('Cancel')}</Button>
		<Button type="submit" disabled={busy}>
			{#if busy}<Spinner data-icon="inline-start" />{/if}
			{t('Continue')}
		</Button>
	{/snippet}
</Panel>

<Confirm
	bind:open={deleting}
	title={t('Delete {name}?', { name: gone?.name ?? '' })}
	action={t('Delete')}
	danger
	run={remove}
>
	{t('It does not open this server anymore. Your device can still show it: delete it there too.')}
</Confirm>
