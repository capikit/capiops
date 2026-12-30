<script lang="ts">
	import LockKeyhole from '@lucide/svelte/icons/lock-keyhole';
	import Plus from '@lucide/svelte/icons/plus';
	import Trash2 from '@lucide/svelte/icons/trash-2';
	import { toast } from 'svelte-sonner';
	import { api, get, message, withVault } from '#lib/api.js';
	import { here } from '#lib/here.js';
	import { when } from '#lib/format.js';
	import { isAdmin, session } from '#lib/session.svelte.js';
	import type { Secret, Vault } from '#lib/types.js';
	import * as AlertDialog from '#lib/components/ui/alert-dialog/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import { Label } from '#lib/components/ui/label/index.js';
	import MasterPassword from '#lib/components/MasterPassword.svelte';
	import Page from '#lib/components/Page.svelte';
	import Panel from '#lib/components/Panel.svelte';
	import Problem from '#lib/components/Problem.svelte';

	let vault = $state<Vault>();
	let secrets = $state<Secret[]>([]);
	let error = $state('');

	let adding = $state(false);
	let name = $state('');
	let value = $state('');
	let changing = $state(false);
	let one = $state('');
	let two = $state('');
	let formError = $state('');
	let busy = $state(false);
	let deleting = $state<string | null>(null);

	async function load() {
		try {
			[vault, secrets] = await Promise.all([get<Vault>('/vault'), get<Secret[]>(here('/secrets'))]);
			error = '';
		} catch (e) {
			error = message(e);
		}
	}
	if (isAdmin()) load();
	else error = 'Only an admin uses the vault.';

	/** Runs a form: one at a time, with its mistake shown in it. */
	async function submit(what: () => Promise<boolean>) {
		busy = true;
		formError = '';
		try {
			if (await what()) await load();
		} catch (e) {
			formError = message(e);
		} finally {
			busy = false;
		}
	}

	const same = () => {
		if (one !== two) throw new Error('The two passwords are different.');
	};

	const change = () =>
		submit(async () => {
			same();
			const ok = await withVault(() => api('PUT', '/vault/password', { password: one }));
			if (!ok) return false;
			changing = false;
			one = two = '';
			toast.success('Master password changed');
			return true;
		});

	const add = () =>
		submit(async () => {
			const ok = await withVault(() =>
				api('PUT', here('/secrets/' + encodeURIComponent(name)), { value })
			);
			if (!ok) return false;
			toast.success(`Saved. Use \${{ vault.${name} }}`);
			adding = false;
			name = value = '';
			return true;
		});

	async function remove(name: string) {
		deleting = null; // the window does not close by itself
		try {
			await api('DELETE', here('/secrets/' + encodeURIComponent(name)));
			await load();
		} catch (e) {
			error = message(e);
		}
	}

	async function open() {
		if (await new Promise<boolean>((done) => (session.unlock = done))) await load();
	}
</script>

{#snippet passwords(label: string)}
	<div class="space-y-2">
		<Label for="one">{label}</Label>
		<Input
			id="one"
			type="password"
			bind:value={one}
			autocomplete="new-password"
			minlength={10}
			required
		/>
	</div>
	<div class="space-y-2">
		<Label for="two">Again</Label>
		<Input id="two" type="password" bind:value={two} autocomplete="new-password" required />
	</div>
{/snippet}

<Page
	title="Vault"
	about={vault?.alone
		? 'The server opens it alone, and only the tasks use what is in it'
		: vault?.exists
			? vault.open
				? 'Open'
				: 'Closed'
			: undefined}
	bar={vault?.exists ? bar : undefined}
>
	{#snippet actions()}
		{#if vault?.exists && !vault.alone}
			{#if isAdmin('all')}<Button
					variant="ghost"
					onclick={() => ((one = two = formError = ''), (changing = true))}
				>
					Change password
				</Button>{/if}
		{/if}
	{/snippet}
	<Problem text={error} />
	{#if vault && !vault.exists && !isAdmin('all')}
		<p class="text-muted-foreground">
			There is no vault yet. Who looks after all projects creates it.
		</p>
	{:else if vault && !vault.exists}
		<div class="max-w-md">
			<h2 class="mb-1 font-medium">Create your master password</h2>
			<MasterPassword done={load} />
		</div>
	{:else if vault}
		{#if secrets.length === 0}
			<p class="py-10 text-center text-muted-foreground">No passwords saved.</p>
		{/if}
		<ul class="divide-y">
			{#each secrets as s (s.name)}
				<li class="flex min-h-16 items-center gap-3 py-3">
					<div class="min-w-0 flex-1">
						<p class="font-mono text-sm font-medium break-all">{s.name}</p>
						<p class="text-sm text-muted-foreground">Updated {when(s.updated)}</p>
					</div>
					<Button
						variant="ghost"
						onclick={() => ((name = s.name), (value = formError = ''), (adding = true))}
					>
						Change
					</Button>
					<Button
						variant="ghost"
						size="icon"
						aria-label="Delete {s.name}"
						onclick={() => (deleting = s.name)}
					>
						<Trash2 />
					</Button>
				</li>
			{/each}
		</ul>
	{/if}
</Page>

{#snippet bar()}
	{#if !vault?.open && !vault?.alone && isAdmin('all')}
		<Button variant="outline" onclick={open}><LockKeyhole /> Open</Button>
	{/if}
	<Button onclick={() => ((name = value = formError = ''), (adding = true))}>
		<Plus /> Save a password
	</Button>
{/snippet}

<Panel
	bind:open={adding}
	title="Save a password"
	about="Once saved, it is never shown again, not even here."
	onsubmit={add}
>
	<div class="space-y-2">
		<Label for="name">Name, with lowercase letters, numbers and _</Label>
		<Input
			id="name"
			bind:value={name}
			placeholder="db_password"
			pattern="[a-z_][a-z0-9_]*"
			autocapitalize="off"
			autocomplete="off"
			required
		/>
	</div>
	<div class="space-y-2">
		<Label for="value">Value</Label>
		<Input id="value" type="password" bind:value autocomplete="new-password" required />
	</div>
	<Problem text={formError} />
	{#snippet footer()}<Button type="submit" disabled={busy}>Save</Button>{/snippet}
</Panel>

<Panel
	bind:open={changing}
	title="Change the master password"
	about="It is one for all projects. Backups that you already have still open with the one before."
	onsubmit={change}
>
	{@render passwords('New master password')}
	<Problem text={formError} />
	{#snippet footer()}<Button type="submit" disabled={busy}>Change</Button>{/snippet}
</Panel>

<AlertDialog.Root bind:open={() => deleting !== null, (o) => !o && (deleting = null)}>
	<AlertDialog.Content>
		<AlertDialog.Header>
			<AlertDialog.Title>Delete {deleting}?</AlertDialog.Title>
			<AlertDialog.Description>
				This cannot be undone. Whatever uses this password stops running.
			</AlertDialog.Description>
		</AlertDialog.Header>
		<AlertDialog.Footer>
			<AlertDialog.Cancel>Cancel</AlertDialog.Cancel>
			<AlertDialog.Action variant="destructive" onclick={() => deleting && remove(deleting)}>
				Delete
			</AlertDialog.Action>
		</AlertDialog.Footer>
	</AlertDialog.Content>
</AlertDialog.Root>
