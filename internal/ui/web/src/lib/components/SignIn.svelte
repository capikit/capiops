<script lang="ts">
	import Building from '@lucide/svelte/icons/building-2';
	import Fingerprint from '@lucide/svelte/icons/fingerprint-pattern';
	// Who did not come in yet sees this in the place of any page. The address does
	// not change, so after signing in they are where they were going, and nothing
	// that somebody else wrote says where that is.
	import { api, ApiError, get, message } from '#lib/api.js';
	import { t } from '#lib/i18n/text.js';
	import Rich from '#lib/i18n/Rich.svelte';
	import { leave } from '#lib/company.js';
	import { deviceSaid, hasPasskeys, usePasskey } from '#lib/passkey.js';
	import { cameIn } from '#lib/session.svelte.js';
	import { differ, isPrivate, wrongIn, type SetupState } from '#lib/signin.js';
	import type { Me } from '#lib/types.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import { Spinner } from '#lib/components/ui/spinner/index.js';
	import AuthShell from './AuthShell.svelte';
	import CommandLine from './CommandLine.svelte';
	import FormField from './FormField.svelte';
	import LoadFailed from './LoadFailed.svelte';
	import PasswordTwice from './PasswordTwice.svelte';
	import Problem from './Problem.svelte';
	import ProfileFields from './ProfileFields.svelte';

	let setup = $state<SetupState>();
	let failed = $state('');
	let hasCode = $state(false);
	/** The password was right, and now comes the code of their phone. */
	let second = $state(false);
	let code = $state('');
	let name = $state('');
	let full = $state('');
	let email = $state('');
	let password = $state('');
	let again = $state('');
	/** By field. */
	let wrong = $state<Record<string, string>>({});
	let busy = $state(false);

	const look = () =>
		get<SetupState>('/setup').then(
			(s) => ((setup = s), (failed = '')),
			(e) => (failed = message(e))
		);
	look();

	const screen = $derived(
		!setup
			? ''
			: !isPrivate(setup.secure, location)
				? 'open'
				: setup.needed
					? 'register'
					: hasCode
						? 'code'
						: second
							? 'second'
							: 'enter'
	);
	const device = $derived(!!setup?.passkeys && hasPasskeys());
	const typed = () => (wrong = {});

	function change(to: boolean) {
		hasCode = to;
		second = false;
		password = again = code = '';
		wrong = {};
	}

	async function withDevice() {
		wrong = {};
		busy = true;
		try {
			cameIn(await usePasskey<Me>());
		} catch (e) {
			const said = deviceSaid(e);
			wrong = said ? { device: said } : { device: wrongIn(e, []).form };
		} finally {
			busy = false;
		}
	}

	async function withCompany() {
		wrong = {};
		busy = true;
		try {
			await leave();
		} catch (e) {
			wrong = { device: wrongIn(e, []).form };
			busy = false;
		}
	}

	async function submit(e: SubmitEvent) {
		e.preventDefault();
		wrong = {};
		if (['register', 'code'].includes(screen) && password !== again) {
			wrong = { again: t(differ) };
			return;
		}
		busy = true;
		try {
			const [path, body] =
				screen === 'register'
					? ['/setup', { code, name, full_name: full, email, password }]
					: screen === 'code'
						? ['/auth/invitation', { code, name, password }]
						: ['/auth/login', { name, password, code: screen === 'second' ? code : '' }];
			cameIn(await api<Me>('POST', path, body));
		} catch (e) {
			if (e instanceof ApiError && e.code === 'second_step') {
				code = '';
				second = true;
				return;
			}
			wrong = wrongIn(e, ['code', 'name', 'full_name', 'email', 'password']);
			// Somebody else did it meanwhile, so this is another screen now.
			if (e instanceof ApiError && ['already_setup', 'needs_setup'].includes(e.code)) await look();
		} finally {
			busy = false;
		}
	}
</script>

{#snippet nameField()}
	<FormField id="name" label={t('Username or e-mail')} error={wrong.name}>
		{#snippet children(p)}
			<Input
				{...p}
				name="username"
				bind:value={name}
				oninput={typed}
				autocomplete="username"
				autocapitalize="off"
				spellcheck={false}
				maxlength={100}
				class="h-10"
				required
			/>
		{/snippet}
	</FormField>
{/snippet}

{#snippet codeField(help: string)}
	<FormField id="code" label={t('Code')} {help} error={wrong.code}>
		{#snippet children(p)}
			<Input
				{...p}
				bind:value={code}
				oninput={typed}
				placeholder="ABCD-EFGH-JKMN-PQRS"
				autocomplete="one-time-code"
				autocapitalize="characters"
				spellcheck={false}
				class="h-10 font-mono uppercase placeholder:text-muted-foreground/60"
				required
			/>
		{/snippet}
	</FormField>
{/snippet}

{#snippet whereToAsk()}
	<div class="flex flex-col gap-2 text-sm">
		<p class="text-muted-foreground">{t('In a terminal of the server:')}</p>
		<CommandLine command="sudo cops server setup" />
		<p class="mt-1 text-muted-foreground">{t('Or, if capiops is in Docker:')}</p>
		<CommandLine command="docker exec capiops cops server setup" />
	</div>
{/snippet}

{#snippet send(label: string)}
	<div class="flex flex-col">
		<div class={wrong.form && 'mb-5'}><Problem text={wrong.form ?? ''} /></div>
		<Button type="submit" size="lg" class="w-full" disabled={busy}>
			{#if busy}<Spinner data-icon="inline-start" />{/if}
			{label}
		</Button>
	</div>
{/snippet}

{#if screen === 'register'}
	<AuthShell
		title={t('Register the administrator')}
		about={t(
			'This server is new, and you are the first one here. A code proves that the server is yours.'
		)}
	>
		<form class="flex flex-col gap-6" onsubmit={submit}>
			<section class="flex flex-col gap-4">
				<h2 class="text-[15px] font-semibold">{t('1. Get the code')}</h2>
				{@render whereToAsk()}
				{@render codeField(t('Good for one hour, and only once'))}
			</section>
			<section class="flex flex-col gap-4">
				<h2 class="text-[15px] font-semibold">{t('2. Who you are')}</h2>
				<ProfileFields bind:full bind:name bind:email {wrong} {typed} mine />
				<PasswordTwice
					bind:value={password}
					bind:again
					error={wrong.password}
					different={wrong.again}
					{typed}
				/>
			</section>
			{@render send(t('Register and come in'))}
		</form>
	</AuthShell>
{:else if screen === 'enter'}
	<AuthShell
		title={t('Sign in')}
		about={setup?.directory
			? t('With your username and password of the company, or the ones that you have here.')
			: device || setup?.company
				? t('Choose how, or type your username and password.')
				: t('With your username, or your e-mail, and your password.')}
	>
		{#if device || setup?.company}
			<div class="mb-5 flex flex-col gap-5">
				<div class="flex flex-col gap-3">
					{#if setup?.company}
						<Button
							variant="outline"
							size="lg"
							class="w-full min-w-0"
							disabled={busy}
							onclick={withCompany}
						>
							<Building data-icon="inline-start" />
							<span class="truncate">
								{t('Sign in with {company}', { company: setup.company })}
							</span>
						</Button>
					{/if}
					{#if device}
						<Button variant="outline" size="lg" class="w-full" disabled={busy} onclick={withDevice}>
							<Fingerprint data-icon="inline-start" />
							{t('Sign in with a passkey')}
						</Button>
					{/if}
				</div>
				{#if wrong.device}<Problem text={wrong.device} />{/if}
				<div class="border-t"></div>
			</div>
		{/if}
		<form class="flex flex-col gap-5" onsubmit={submit}>
			{@render nameField()}
			<FormField id="password" label={t('Password')} error={wrong.password}>
				{#snippet children(p)}
					<Input
						{...p}
						name="password"
						type="password"
						bind:value={password}
						oninput={typed}
						autocomplete="current-password"
						class="h-10"
						required
					/>
				{/snippet}
			</FormField>
			{@render send(t('Sign in'))}
			<div class="flex flex-col gap-3 border-t pt-5 text-sm">
				<p class="text-pretty text-muted-foreground">
					{t('Were you invited, or did you lose your password? An admin gives you a code.')}
				</p>
				<Button variant="outline" size="lg" onclick={() => change(true)}>
					{t('I have a code')}
				</Button>
			</div>
		</form>
	</AuthShell>
{:else if screen === 'second'}
	<AuthShell
		title={t('Now the code')}
		about={t('Open the app of codes in your phone, and type the one of capiops.')}
	>
		<form class="flex flex-col gap-5" onsubmit={submit}>
			<FormField
				id="second"
				label={t('Code')}
				help={t('Without the phone, type one of your reserve codes')}
				error={wrong.code}
			>
				{#snippet children(p)}
					<!-- The person has just asked for this field. -->
					<!-- svelte-ignore a11y_autofocus -->
					<Input
						{...p}
						bind:value={code}
						oninput={typed}
						autocomplete="one-time-code"
						autocapitalize="characters"
						spellcheck={false}
						autofocus
						class="h-10 font-mono"
						required
					/>
				{/snippet}
			</FormField>
			{@render send(t('Sign in'))}
			<Button variant="ghost" size="lg" onclick={() => change(false)}>{t('Back')}</Button>
		</form>
	</AuthShell>
{:else if screen === 'code'}
	<AuthShell
		title={t('Choose your password')}
		about={t(
			'With the username and the code that an admin gave you. Only you will know the password.'
		)}
	>
		<form class="flex flex-col gap-5" onsubmit={submit}>
			{@render nameField()}
			{@render codeField(t('Good only once'))}
			<PasswordTwice
				bind:value={password}
				bind:again
				label={t('New password')}
				error={wrong.password}
				different={wrong.again}
				{typed}
			/>
			{@render send(t('Save and come in'))}
			<Button variant="ghost" size="lg" onclick={() => change(false)}>
				{t('Back to sign in')}
			</Button>
			<div class="flex flex-col gap-3 border-t pt-5">
				<p class="text-sm text-pretty text-muted-foreground">
					{t('Are you the owner of this server? Then you get the code yourself.')}
				</p>
				{@render whereToAsk()}
			</div>
		</form>
	</AuthShell>
{:else if screen === 'open'}
	<AuthShell
		title={t('This address is not safe')}
		about={t(
			'What you type here could be read on the way, so capiops does not take a password in it.'
		)}
	>
		<div class="flex flex-col gap-4 text-sm">
			<p class="text-pretty">
				<Rich
					text={'Open the same address with {https} at the beginning. If there is a proxy in front of capiops, it has to use https on both sides.'}
				>
					{#snippet https()}<code>https://</code>{/snippet}
				</Rich>
			</p>
			<Button size="lg" href="https://{location.host}{location.pathname}{location.search}">
				{t('Open with https')}
			</Button>
		</div>
	</AuthShell>
{:else if failed}
	<main class="mx-auto flex min-h-dvh max-w-md flex-col justify-center p-6">
		<LoadFailed text={failed} retry={look} />
	</main>
{/if}
