<script lang="ts">
	import LockKeyhole from '@lucide/svelte/icons/lock-keyhole';
	import LockKeyholeOpen from '@lucide/svelte/icons/lock-keyhole-open';
	import Pencil from '@lucide/svelte/icons/pencil';
	import Plus from '@lucide/svelte/icons/plus';
	import Trash2 from '@lucide/svelte/icons/trash-2';
	import { toast } from 'svelte-sonner';
	import { api, get, message, withVault } from '#lib/api.js';
	import { here } from '#lib/here.js';
	import { ago, when } from '#lib/format.js';
	import { isAdmin, keepsVault, session } from '#lib/session.svelte.js';
	import type { Secret, Vault } from '#lib/types.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import * as Field from '#lib/components/ui/field/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import { Spinner } from '#lib/components/ui/spinner/index.js';
	import * as Table from '#lib/components/ui/table/index.js';
	import Nothing from '#lib/components/Nothing.svelte';
	import Confirm from '#lib/components/Confirm.svelte';
	import CopyButton from '#lib/components/CopyButton.svelte';
	import FormField from '#lib/components/FormField.svelte';
	import ListBox, { cell, first, row, small } from '#lib/components/ListBox.svelte';
	import ListWaiting from '#lib/components/ListWaiting.svelte';
	import LoadFailed from '#lib/components/LoadFailed.svelte';
	import MasterPassword from '#lib/components/MasterPassword.svelte';
	import Page from '#lib/components/Page.svelte';
	import Panel from '#lib/components/Panel.svelte';
	import RowActions from '#lib/components/RowActions.svelte';

	let vault = $state<Vault>();
	let secrets = $state<Secret[]>([]);
	let failed = $state('');

	let adding = $state(false);
	/** The one that gets another value. Without it, a new one. */
	let old = $state('');
	let name = $state('');
	let value = $state('');
	let changing = $state(false);
	let one = $state('');
	let two = $state('');
	let different = $state('');
	let formError = $state('');
	let busy = $state(false);
	let deleting = $state(false);
	let gone = $state('');

	async function load() {
		try {
			[vault, secrets] = await Promise.all([get<Vault>('/vault'), get<Secret[]>(here('/secrets'))]);
			failed = '';
		} catch (e) {
			failed = message(e);
		}
	}
	if (keepsVault()) load();

	/** Runs a form: one at a time, with its mistake shown in it. */
	async function submit(what: () => Promise<unknown>) {
		busy = true;
		formError = '';
		try {
			await what();
		} catch (e) {
			formError = message(e);
		} finally {
			busy = false;
		}
	}

	function change() {
		different = one === two ? '' : 'The two passwords are different.';
		if (different) return;
		submit(async () => {
			const ok = await withVault(() => api('PUT', '/vault/password', { password: one }));
			if (!ok) return;
			changing = false;
			one = two = '';
			toast.success('Master password changed');
			await load();
		});
	}

	const add = () =>
		submit(async () => {
			const ok = await withVault(() =>
				api('PUT', here('/secrets/' + encodeURIComponent(name)), { value })
			);
			if (!ok) return;
			toast.success(`Saved ${name}`);
			adding = false;
			value = '';
			await load();
		});
	function start(of = '') {
		old = name = of;
		value = formError = '';
		adding = true;
	}

	async function remove() {
		await api('DELETE', here('/secrets/' + encodeURIComponent(gone)));
		toast.success(`Deleted ${gone}`);
		await load();
	}

	async function open() {
		if (await new Promise<boolean>((done) => (session.unlock = done))) await load();
	}
	async function close() {
		try {
			await api('POST', '/vault/close');
			toast.success('The vault is closed');
		} catch (e) {
			toast.error(message(e));
		}
		await load();
	}
	/** How it is used: a key opens the hosts, and of the others a task takes what is secret. */
	function inTask(s: Secret) {
		if (s.kind === 'ssh_key') return `access: ${s.name}`;
		const ref = s.refs.find((r) => r === s.name || s.hidden.includes(r.split('.')[1]));
		return `\${{ vault.${ref ?? s.name} }}`;
	}
	/** This page only writes the ones with one value. */
	const single = (s: Secret) => s.kind === 'text' || s.kind === 'token';
	/** Saved already, so it would get another value. */
	const taken = $derived(!old && secrets.some((s) => s.name === name));
</script>

{#snippet state()}
	{#if vault?.exists && !vault.alone}
		<span class="flex items-center gap-1.5 text-xs font-medium">
			{#if vault.open}<LockKeyholeOpen class="size-4" aria-hidden="true" /> Open{:else}<LockKeyhole
					class="size-4"
					aria-hidden="true"
				/> Closed{/if}
		</span>
	{/if}
{/snippet}

{#snippet save()}
	<Button onclick={() => start()}><Plus data-icon="inline-start" /> Save a password</Button>
{/snippet}

{#snippet tools()}
	{#if vault && !vault.alone && isAdmin('all')}
		{#if vault.open}
			<Button variant="outline" onclick={close}>Close the vault</Button>
		{:else}
			<Button variant="outline" onclick={open}>Open the vault</Button>
		{/if}
		<Button
			variant="outline"
			onclick={() => ((one = two = different = formError = ''), (changing = true))}
		>
			Change the master password
		</Button>
	{/if}
	{#if secrets.length}{@render save()}{/if}
{/snippet}

<Page
	title="Vault"
	count={secrets.length}
	about={vault?.alone
		? 'The passwords that the tasks use, encrypted. The server opens it by itself, and nobody sees a value here.'
		: 'The passwords that the tasks use, encrypted. Nobody sees a value here.'}
	actions={state}
	tools={vault?.exists ? tools : undefined}
>
	<LoadFailed text={failed} retry={load} class="mb-6" />
	{#if !keepsVault()}
		<Nothing title="Only an admin, or who looks after the vault, comes in here" />
	{:else if vault && !vault.exists && !isAdmin('all')}
		<Nothing title="There is no vault yet" text="Who looks after all projects creates it." />
	{:else if vault && !vault.exists}
		<section class="max-w-2xl rounded-xl border bg-card p-5 sm:p-6" aria-labelledby="create">
			<h2 id="create" class="mb-1 text-[17px] font-semibold tracking-tight">
				Create your master password
			</h2>
			<MasterPassword done={load} />
		</section>
	{:else if vault && !secrets.length}
		<Nothing
			title="No password is saved in this project"
			text="Save here what a task needs and nobody should read, like the password of a database. In the task goes only its name."
		>
			{@render save()}
		</Nothing>
	{:else if vault}
		<ListBox label="Passwords" heads={['Name', 'In a task', 'Saved', '.Actions']}>
			{#each secrets as s (s.name)}
				<Table.Row class={row}>
					<Table.Cell class="{first} text-sm font-medium wrap-anywhere">{s.name}</Table.Cell>
					<Table.Cell class={small}>
						<span class="flex items-center gap-1 max-md:justify-between">
							<code class="text-xs wrap-anywhere">{inTask(s)}</code>
							<CopyButton value={inTask(s)} label="Copy how a task uses {s.name}" />
						</span>
					</Table.Cell>
					<Table.Cell class={small}>
						<span title={when(s.updated)}>
							<span class="md:hidden">Saved</span>
							{ago(s.updated)}
						</span>
					</Table.Cell>
					<Table.Cell class="{first} max-md:-mr-2 md:w-24">
						<RowActions
							of={s.name}
							actions={[
								...(single(s)
									? [
											{
												label: 'Change',
												icon: Pencil,
												tip: 'Change: write another value',
												run: () => start(s.name)
											}
										]
									: []),
								{
									label: 'Delete',
									icon: Trash2,
									danger: true,
									run: () => ((gone = s.name), (deleting = true))
								}
							]}
						/>
					</Table.Cell>
				</Table.Row>
			{/each}
		</ListBox>
	{:else if !failed}
		<ListWaiting />
	{/if}
</Page>

<Panel
	bind:open={adding}
	title={old ? `Change ${old}` : 'Save a password'}
	about="Once saved, it is never shown again, not even here."
	error={formError}
	typed
	onsubmit={add}
>
	<Field.Group class="gap-6">
		{#if !old}
			<FormField
				id="secret-name"
				label="Name"
				help={taken
					? 'There is one with this name already: it gets the new value.'
					: 'Lowercase letters, numbers and _'}
			>
				{#snippet children(p)}
					<Input
						{...p}
						bind:value={name}
						placeholder="db_password"
						pattern="[a-z_][a-z0-9_]*"
						title="Lowercase letters, numbers and _"
						autocapitalize="off"
						autocomplete="off"
						spellcheck={false}
						required
					/>
				{/snippet}
			</FormField>
		{/if}
		<FormField id="secret-value" label={old ? 'New value' : 'Value'}>
			{#snippet children(p)}
				<Input {...p} type="password" bind:value autocomplete="new-password" required />
			{/snippet}
		</FormField>
	</Field.Group>
	{#snippet footer()}
		<Button variant="outline" onclick={() => (adding = false)}>Cancel</Button>
		<Button type="submit" disabled={busy}>
			{#if busy}<Spinner data-icon="inline-start" />{/if} Save
		</Button>
	{/snippet}
</Panel>

<Panel
	bind:open={changing}
	title="Change the master password"
	about="It is one for all projects. Backups that you already have still open with the one before."
	error={formError}
	typed
	onsubmit={change}
>
	<Field.Group class="gap-6">
		<FormField id="one" label="New master password" help="With at least 10 characters">
			{#snippet children(p)}
				<Input
					{...p}
					type="password"
					bind:value={one}
					autocomplete="new-password"
					minlength={10}
					required
				/>
			{/snippet}
		</FormField>
		<FormField id="two" label="Again" error={different}>
			{#snippet children(p)}
				<Input
					{...p}
					type="password"
					bind:value={two}
					oninput={() => (different = '')}
					autocomplete="new-password"
					required
				/>
			{/snippet}
		</FormField>
	</Field.Group>
	{#snippet footer()}
		<Button variant="outline" onclick={() => (changing = false)}>Cancel</Button>
		<Button type="submit" disabled={busy}>
			{#if busy}<Spinner data-icon="inline-start" />{/if} Change
		</Button>
	{/snippet}
</Panel>

<Confirm bind:open={deleting} title="Delete {gone}?" action="Delete" danger run={remove}>
	The value is lost for good, and whatever uses it stops running.
</Confirm>
