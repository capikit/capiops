<script lang="ts">
	// Who did not come in yet sees this in the place of any page. The address does
	// not change, so after signing in they are where they were going, and nothing
	// that somebody else wrote says where that is.
	import { api, ApiError, get, message } from '#lib/api.js';
	import { cameIn, signIn } from '#lib/session.svelte.js';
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

	let setup = $state<SetupState>();
	let failed = $state('');
	let hasCode = $state(false);
	let code = $state('');
	let name = $state('');
	let password = $state('');
	let again = $state('');
	let token = $state('');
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
			: !setup.central
				? 'token'
				: !isPrivate(setup.secure, location)
					? 'open'
					: setup.needed
						? 'register'
						: hasCode
							? 'code'
							: 'enter'
	);
	const typed = () => (wrong = {});

	function change(to: boolean) {
		hasCode = to;
		password = again = code = '';
		wrong = {};
	}

	async function submit(e: SubmitEvent) {
		e.preventDefault();
		wrong = {};
		if (screen === 'token') {
			busy = true;
			wrong = { token: await signIn(token) };
			busy = false;
			return;
		}
		if (screen !== 'enter' && password !== again) {
			wrong = { again: differ };
			return;
		}
		busy = true;
		try {
			const [path, body] =
				screen === 'register'
					? ['/setup', { code, name, password }]
					: screen === 'code'
						? ['/auth/invitation', { code, name, password }]
						: ['/auth/login', { name, password }];
			cameIn(await api<Me>('POST', path, body));
		} catch (e) {
			wrong = wrongIn(e, ['code', 'name', 'password']);
			// Somebody else did it meanwhile, so this is another screen now.
			if (e instanceof ApiError && ['already_setup', 'needs_setup'].includes(e.code)) await look();
		} finally {
			busy = false;
		}
	}
</script>

{#snippet nameField(help: string)}
	<FormField id="name" label="Name" {help} error={wrong.name}>
		{#snippet children(p)}
			<Input
				{...p}
				name="username"
				bind:value={name}
				oninput={typed}
				autocomplete="username"
				autocapitalize="off"
				spellcheck={false}
				maxlength={40}
				class="h-10"
				required
			/>
		{/snippet}
	</FormField>
{/snippet}

{#snippet codeField(help: string)}
	<FormField id="code" label="Code" {help} error={wrong.code}>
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
		<p class="text-muted-foreground">In a terminal of the server:</p>
		<CommandLine command="sudo cops server setup" />
		<p class="mt-1 text-muted-foreground">Or, if capiops is in Docker:</p>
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
		title="Register the administrator"
		about="This server is new, and you are the first one here. A code proves that the server is yours."
	>
		<form class="flex flex-col gap-6" onsubmit={submit}>
			<section class="flex flex-col gap-4">
				<h2 class="text-[15px] font-semibold">1. Get the code</h2>
				{@render whereToAsk()}
				{@render codeField('Good for one hour, and only once')}
			</section>
			<section class="flex flex-col gap-4">
				<h2 class="text-[15px] font-semibold">2. Choose how you sign in</h2>
				{@render nameField('Lowercase letters, numbers and _')}
				<PasswordTwice
					bind:value={password}
					bind:again
					error={wrong.password}
					different={wrong.again}
					{typed}
				/>
			</section>
			{@render send('Register and come in')}
			<p class="text-sm text-pretty text-muted-foreground">
				Did you come in with a link before? Links do not work anymore. Register once, and the
				projects, the users and the history are as you left them.
			</p>
		</form>
	</AuthShell>
{:else if screen === 'enter'}
	<AuthShell title="Sign in" about="With the name and the password that you chose here.">
		<form class="flex flex-col gap-5" onsubmit={submit}>
			{@render nameField('')}
			<FormField id="password" label="Password" error={wrong.password}>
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
			{@render send('Sign in')}
			<div class="flex flex-col gap-3 border-t pt-5 text-sm">
				<p class="text-pretty text-muted-foreground">
					Were you invited, or did you lose your password? An admin gives you a code.
				</p>
				<Button variant="outline" size="lg" onclick={() => change(true)}>I have a code</Button>
			</div>
		</form>
	</AuthShell>
{:else if screen === 'code'}
	<AuthShell
		title="Choose your password"
		about="With the name and the code that an admin gave you. Only you will know the password."
	>
		<form class="flex flex-col gap-5" onsubmit={submit}>
			{@render nameField('The one that came with the code')}
			{@render codeField('Good only once')}
			<PasswordTwice
				bind:value={password}
				bind:again
				label="New password"
				error={wrong.password}
				different={wrong.again}
				{typed}
			/>
			{@render send('Save and come in')}
			<Button variant="ghost" size="lg" onclick={() => change(false)}>Back to sign in</Button>
			<div class="flex flex-col gap-3 border-t pt-5">
				<p class="text-sm text-pretty text-muted-foreground">
					Are you the owner of this server? Then you get the code yourself.
				</p>
				{@render whereToAsk()}
			</div>
		</form>
	</AuthShell>
{:else if screen === 'open'}
	<AuthShell
		title="This address is not safe"
		about="What you type here could be read on the way, so capiops does not take a password in it."
	>
		<div class="flex flex-col gap-4 text-sm">
			<p class="text-pretty">
				Open the same address with <code>https://</code> at the beginning. If there is a proxy in front
				of capiops, it has to use https on both sides, or be in the same computer.
			</p>
			<Button size="lg" href="https://{location.host}{location.pathname}{location.search}">
				Open with https
			</Button>
		</div>
	</AuthShell>
{:else if screen === 'token'}
	<AuthShell
		title="Open it from the terminal"
		about="In your own computer there is no password: cops ui opens this page for you, already signed in."
	>
		<form class="flex flex-col gap-5" onsubmit={submit}>
			<CommandLine command="cops ui" />
			<FormField
				id="token"
				label="Or paste the token"
				help="The end of the link that the terminal shows"
				error={wrong.token}
			>
				{#snippet children(p)}
					<Input
						{...p}
						type="password"
						bind:value={token}
						oninput={typed}
						autocomplete="off"
						class="h-10"
						required
					/>
				{/snippet}
			</FormField>
			{@render send('Open')}
		</form>
	</AuthShell>
{:else if failed}
	<main class="mx-auto flex min-h-dvh max-w-md flex-col justify-center p-6">
		<LoadFailed text={failed} retry={look} />
	</main>
{/if}
