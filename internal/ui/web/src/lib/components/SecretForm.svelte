<script lang="ts">
	import Plus from '@lucide/svelte/icons/plus';
	import Trash2 from '@lucide/svelte/icons/trash-2';
	import { untrack } from 'svelte';
	import { api, ApiError, get, message, withVault } from '#lib/api.js';
	import { here } from '#lib/here.js';
	import { t } from '#lib/i18n/text.js';
	import { said } from '#lib/i18n/said.js';
	import type { KindInfo, Secret, SecretKind } from '#lib/types.js';
	import { fieldName, inOrder, kindOf, NAME, wrongSecret } from '#lib/vault.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Checkbox } from '#lib/components/ui/checkbox/index.js';
	import * as Field from '#lib/components/ui/field/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import { Skeleton } from '#lib/components/ui/skeleton/index.js';
	import { Spinner } from '#lib/components/ui/spinner/index.js';
	import FormField from './FormField.svelte';
	import KindIcon from './KindIcon.svelte';
	import LetIn from './LetIn.svelte';
	import Panel from './Panel.svelte';
	import Problem from './Problem.svelte';
	import SecretValue from './SecretValue.svelte';

	// Saves something new in the vault, or puts another value in what is there. What
	// is typed stays only in this window, and is gone when it closes.
	let {
		open = $bindable(),
		old,
		inside = 0,
		taken = [],
		forHost = false,
		first,
		anyway = false,
		needed,
		saved
	}: {
		open: boolean;
		/** The one that gets another value. Without it, a new one. */
		old?: Secret;
		/** How many hosts get in with the old one. */
		inside?: number;
		/** The names that exist already. */
		taken?: string[];
		/** Only what gets into a host, and the page behind says what comes next. */
		forHost?: boolean;
		/** The kind that is chosen already. */
		first?: SecretKind;
		/** They know that what gets in with the old key stops. */
		anyway?: boolean;
		/** The API says that hosts get in with it, and nobody was asked about that yet. */
		needed?: () => void;
		saved: (s: Secret, generated: boolean) => void;
	} = $props();

	let all = $state<KindInfo[]>();
	let kind = $state<SecretKind>();
	let name = $state('');
	let values = $state<Record<string, string>>({});
	/** The ones with names that the person gives. */
	let rows = $state<{ name: string; value: string; had?: boolean; gone?: boolean }[]>([]);
	/** Capiops makes the value. */
	let make = $state(false);
	let lines = $state(false);
	let more = $state(false);
	let description = $state('');
	let expires = $state('');
	let wrong = $state<Record<string, string>>({});
	let busy = $state(false);
	/** A new key, whose public part goes now to the hosts. */
	let made = $state<Secret>();
	/** It did not exist before, so it is on no host. */
	let brandNew = $state(false);

	function clear() {
		kind = old?.kind ?? first;
		name = description = expires = '';
		values = {};
		rows = old ? old.hidden.map((n) => ({ name: n, value: '', had: true })) : [];
		if (!old) rows.push({ name: '', value: '' });
		make = kind === 'ssh_key';
		lines = more = busy = false;
		wrong = {};
		made = undefined;
	}
	$effect(() => {
		void open; // when it opens, and also when it closes: nothing secret stays
		untrack(() => {
			clear();
			if (!all) load(); // before it opens, so that the first kind gets the focus
		});
	});
	async function load() {
		try {
			all = inOrder(await get<KindInfo[]>('/vault/kinds'));
		} catch (e) {
			if (open) wrong = { form: message(e) };
		}
	}

	const shown = $derived((all ?? []).filter((k) => !forHost || k.access));
	const info = $derived(all?.find((k) => k.kind === kind));
	/** What there is to fill in. Who gets in, of what is there, is not a value: it is edited apart. */
	const fields = $derived(
		(info?.fields ?? [])
			.filter(
				(f) =>
					!f.made &&
					!(make && (f.name === info?.generates || (f.secret && kind === 'ssh_key'))) &&
					!(old && f.name === 'user')
			)
			// What is optional goes after what is not.
			.sort((a, b) => Number(!!b.required) - Number(!!a.required))
	);
	/** The password of a login that nobody sees does not open a host by itself. */
	const canMake = $derived(!!info?.generates && kind !== 'ssh_key' && !forHost);
	const names = $derived(['name', 'description', 'expires', ...fields.map((f) => f.name)]);
	const what = $derived(kind ? kindOf(kind).label : '');

	function choose(k: SecretKind) {
		kind = k;
		make = k === 'ssh_key';
		wrong = {};
	}

	async function save() {
		wrong = {};
		if (!info || !kind) return;
		if (!old && taken.includes(name))
			return void (wrong = { name: t('There is already one with this name in the vault.') });
		const sent: Record<string, string> = {};
		if (info.free) {
			for (const r of rows) {
				if (r.gone) sent[r.name] = '';
				else if (r.value) sent[r.name] = r.value;
			}
			const typed = rows.filter((r) => !r.gone).map((r) => r.name);
			if (new Set(typed).size < typed.length)
				return void (wrong = { form: t('Two fields have the same name.') });
			if (!typed.length) return void (wrong = { form: t('Leave at least one field.') });
		} else for (const f of fields) if (values[f.name]) sent[f.name] = values[f.name];
		if (old && !make && !Object.keys(sent).length)
			return void (wrong = { form: t('Nothing was filled in yet.') });
		const body = {
			...(old ? {} : { kind, new: true }),
			fields: sent,
			generate: make || undefined,
			description: description.trim() || undefined,
			expires: expires || undefined
		};
		const at = here('/secrets/' + encodeURIComponent(old?.name ?? name));
		busy = true;
		try {
			const put = (force: boolean): Promise<Secret> =>
				api<Secret>('PUT', at, force ? { ...body, force } : body).catch((e) => {
					const used = e instanceof ApiError && e.code === 'used';
					if (used && anyway && !force) return put(true);
					throw e;
				});
			const s = await withVault(() => put(false));
			if (!s) return;
			const generated = make;
			saved(s, generated);
			values = {};
			rows = [];
			brandNew = generated;
			if (s.kind === 'ssh_key' && !forHost) made = s;
			else open = false;
		} catch (e) {
			if (e instanceof ApiError && e.code === 'used' && needed) {
				open = false;
				return needed();
			}
			wrong = wrongSecret(e, names);
			if (wrong.description || wrong.expires) more = true;
		} finally {
			busy = false;
		}
	}

	const title = $derived(
		made
			? t('{name} is saved', { name: made.name })
			: old
				? t('Replace {name}', { name: old.name })
				: kind
					? t('New: {kind}', { kind: what })
					: forHost
						? t('New credential')
						: t('What do you want to save?')
	);
	const about = $derived.by(() => {
		if (made)
			return brandNew
				? t('One thing is left: let the key into the hosts.')
				: t('If the key is not on the hosts yet, let it in.');
		if (!kind) return forHost ? t('What gets into the host. It stays in the vault.') : undefined;
		if (!old) return t('Once saved, nobody sees it again, not even you.');
		return kind === 'fields' || kind === 'certificate'
			? t('What uses it takes the new one from now on. What you leave empty stays as it is.')
			: t('What uses it takes the new one from now on.');
	});
	const ways = $derived([
		[true, t('Make a new one')],
		[false, t('Paste one that I have')]
	] as const);
</script>

<Panel
	bind:open
	{title}
	{about}
	error={made ? '' : (wrong.form ?? '')}
	typed={!!kind && !made}
	onsubmit={() => (made ? (open = false) : save())}
>
	{#if made}
		<LetIn publicKey={made.fields.public_key} user={made.fields.user} many />
		<p class="text-sm text-muted-foreground">
			{t(
				'This is only the public part, that can be shown. You find it again in the page of the key.'
			)}
		</p>
	{:else if !kind}
		{#if all}
			<ul class="divide-y overflow-hidden rounded-xl border bg-card">
				{#each shown as k (k.kind)}
					<li>
						<button
							type="button"
							class="flex min-h-14 w-full items-center gap-3 px-4 py-2.5 text-left -outline-offset-2 hover:bg-muted/60"
							onclick={() => choose(k.kind)}
						>
							<KindIcon kind={k.kind} />
							<span class="min-w-0">
								<span class="block text-sm font-medium">{kindOf(k.kind).label}</span>
								<span class="block text-xs text-muted-foreground">
									{kindOf(k.kind).about || said(k.help)}
								</span>
							</span>
						</button>
					</li>
				{/each}
			</ul>
		{:else if !wrong.form}
			<Skeleton class="h-80 rounded-xl" aria-hidden="true" />
			<p class="sr-only" role="status">{t('Loading')}</p>
		{/if}
	{:else if info}
		<Field.Group class="gap-6">
			{#if old && kind === 'ssh_key' && inside}
				<Problem
					warning
					text={inside === 1
						? t(
								'The current key stops working at once. Put the new one on the host that uses it, or capiops does not get in.'
							)
						: t(
								'The current key stops working at once. Put the new one on the {n} hosts that use it, or capiops does not get in.',
								{ n: inside }
							)}
				/>
			{/if}
			{#if !old}
				<FormField
					id="secret-name"
					label={t('Name')}
					help={t('Lowercase letters, numbers and _')}
					error={wrong.name}
				>
					{#snippet children(p)}
						<Input
							{...p}
							bind:value={name}
							oninput={() => (wrong.name = '')}
							placeholder={info.access ? 'production' : 'db_password'}
							pattern={NAME}
							title={t('Lowercase letters, numbers and _')}
							autocapitalize="off"
							autocomplete="off"
							spellcheck={false}
							required
						/>
					{/snippet}
				</FormField>
			{/if}
			{#if kind === 'ssh_key'}
				<fieldset>
					<legend class="mb-2 text-sm font-medium">{t('The key')}</legend>
					<div class="grid grid-cols-2 gap-2">
						{#each ways as [mine, label] (label)}
							<Button
								variant="outline"
								class="h-auto min-h-9 py-1.5 whitespace-normal"
								aria-pressed={make === mine}
								onclick={() => (
									(make = mine),
									(values = { user: values.user ?? '' }),
									(wrong = {})
								)}
							>
								{label}
							</Button>
						{/each}
					</div>
					{#if make}
						<p class="mt-2 text-sm text-muted-foreground">
							{t(
								'Capiops makes the key and keeps the private part. You get the public one, to put on the hosts.'
							)}
						</p>
					{/if}
				</fieldset>
			{/if}
			{#if info.free}
				<Field.Set class="gap-3">
					<Field.Legend variant="label" class="mb-0">{t('The fields')}</Field.Legend>
					{#each rows as r, i (i)}
						{#if !r.gone}
							<div class="flex items-center gap-2">
								{#if r.had}
									<code class="min-w-0 flex-1 truncate text-sm">{r.name}</code>
								{:else}
									<Input
										bind:value={r.name}
										class="flex-1"
										aria-label={t('Name of the field {n}', { n: i + 1 })}
										placeholder={t('name')}
										pattern={NAME}
										title={t('Lowercase letters, numbers and _')}
										autocapitalize="off"
										autocomplete="off"
										spellcheck={false}
										required
									/>
								{/if}
								<Input
									type="password"
									bind:value={r.value}
									class="flex-1"
									aria-label={r.name
										? t('Value of {name}', { name: r.name })
										: t('Value of the field {n}', { n: i + 1 })}
									placeholder={r.had ? t('stays as it is') : t('value')}
									autocomplete="new-password"
									required={!r.had}
								/>
								<Button
									variant="ghost"
									size="icon"
									class="text-muted-foreground"
									aria-label={r.name
										? t('Take out {name}', { name: r.name })
										: t('Take out the field {n}', { n: i + 1 })}
									disabled={rows.filter((x) => !x.gone).length < 2}
									onclick={() => (r.had ? (r.gone = true) : rows.splice(i, 1))}
								>
									<Trash2 />
								</Button>
							</div>
						{/if}
					{/each}
					<Button
						variant="ghost"
						size="sm"
						class="-ml-2 w-fit self-start"
						onclick={() => rows.push({ name: '', value: '' })}
					>
						<Plus data-icon="inline-start" />
						{t('Another field')}
					</Button>
				</Field.Set>
			{/if}
			{#each fields as f (f.name)}
				{#if f.secret || f.lines}
					<div class="space-y-3">
						<SecretValue
							id="secret-{f.name}"
							label={fieldName(kind, f.name)}
							bind:value={() => values[f.name] ?? '', (v) => (values[f.name] = v)}
							bind:error={() => wrong[f.name] ?? '', (v) => (wrong[f.name] = v)}
							lines={!!f.lines && (kind !== 'text' || lines)}
							required={!!f.required && !(old && kind === 'certificate')}
							placeholder={f.lines && kind !== 'text' ? '-----BEGIN …' : ''}
							help={kind === 'ssh_key' && f.name === 'password'
								? t('Only if the key asks for one.')
								: kind === 'certificate' && f.name === 'chain'
									? t('Only if who gave you the certificate sent this too.')
									: ''}
						/>
						{#if kind === 'text'}
							<Button
								variant="ghost"
								size="sm"
								class="-ml-2.5"
								aria-pressed={lines}
								onclick={() => (lines = !lines)}
							>
								{lines ? t('It is only one line') : t('It has several lines, or is a file')}
							</Button>
						{/if}
					</div>
				{:else}
					<FormField
						id="secret-{f.name}"
						label={f.required
							? fieldName(kind, f.name)
							: t('{field} (optional)', { field: fieldName(kind, f.name) })}
						error={wrong[f.name]}
						help={f.name === 'user'
							? kind === 'ssh_key'
								? t('Who gets in with it, like root. A host can have another.')
								: t('As it is written on the host, or in the program.')
							: said(f.help)}
					>
						{#snippet children(p)}
							<Input
								{...p}
								bind:value={() => values[f.name] ?? '', (v) => (values[f.name] = v)}
								oninput={() => (wrong[f.name] = '')}
								autocapitalize="off"
								autocomplete="off"
								spellcheck={false}
								required={f.required}
							/>
						{/snippet}
					</FormField>
				{/if}
			{/each}
			{#if canMake}
				<Field.Field orientation="horizontal">
					<Checkbox
						id="secret-make"
						bind:checked={() => make, (on) => ((make = on), (values[info.generates!] = ''))}
					/>
					<Field.Content>
						<Field.Label for="secret-make">{t('Make a strong one for me')}</Field.Label>
						<Field.Description>
							{t('Nobody sees it, not even you. A task uses it by its name.')}
						</Field.Description>
					</Field.Content>
				</Field.Field>
			{/if}
			{#if !old}
				{#if more}
					<FormField
						id="secret-description"
						label={t('What it is for (optional)')}
						error={wrong.description}
					>
						{#snippet children(p)}
							<Input
								{...p}
								bind:value={description}
								oninput={() => (wrong.description = '')}
								maxlength={300}
								autocomplete="off"
							/>
						{/snippet}
					</FormField>
					{#if kind !== 'certificate'}
						<FormField
							id="secret-expires"
							label={t('Last day that it is good (optional)')}
							help={t('The vault warns you 30 days before.')}
							error={wrong.expires}
						>
							{#snippet children(p)}
								<Input
									{...p}
									type="date"
									bind:value={expires}
									oninput={() => (wrong.expires = '')}
								/>
							{/snippet}
						</FormField>
					{/if}
				{:else}
					<Button
						variant="ghost"
						size="sm"
						class="-ml-2 w-fit self-start"
						onclick={() => (more = true)}
					>
						<Plus data-icon="inline-start" />
						{kind === 'certificate' ? t('Description') : t('Description and last day')}
					</Button>
				{/if}
			{/if}
		</Field.Group>
	{:else if !wrong.form}
		<Skeleton class="h-56 rounded-xl" aria-hidden="true" />
	{/if}
	{#snippet footer()}
		{#if made}
			<Button type="submit">{t('Done')}</Button>
		{:else}
			{#if kind && !old}
				<Button variant="outline" onclick={() => (first ? (open = false) : clear())}>
					{t('Back')}
				</Button>
			{:else}
				<Button variant="outline" onclick={() => (open = false)}>{t('Cancel')}</Button>
			{/if}
			{#if kind}
				<Button type="submit" disabled={busy || !info}>
					{#if busy}<Spinner data-icon="inline-start" />{/if}
					{kind === 'ssh_key' && make ? t('Make the key') : old ? t('Replace') : t('Save')}
				</Button>
			{/if}
		{/if}
	{/snippet}
</Panel>
