<script lang="ts">
	import Plus from '@lucide/svelte/icons/plus';
	import Trash2 from '@lucide/svelte/icons/trash-2';
	import { toast } from 'svelte-sonner';
	import { api, get, message } from '#lib/api.js';
	import { t } from '#lib/i18n/text.js';
	import Rich from '#lib/i18n/Rich.svelte';
	import { wrongIn } from '#lib/signin.js';
	import type { Company, CompanyGroup, Project, Role } from '#lib/types.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import * as Field from '#lib/components/ui/field/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import * as Select from '#lib/components/ui/select/index.js';
	import { Spinner } from '#lib/components/ui/spinner/index.js';
	import { Textarea } from '#lib/components/ui/textarea/index.js';
	import CommandLine from './CommandLine.svelte';
	import Confirm from './Confirm.svelte';
	import FormField from './FormField.svelte';
	import LoadFailed from './LoadFailed.svelte';
	import Panel from './Panel.svelte';
	import Section from './Section.svelte';

	/** After a change, what the person sees of their own is another. */
	let { changed }: { changed: () => void } = $props();

	type What = 'oidc' | 'ldap' | 'groups';
	type Text = {
		id: string;
		label: string;
		help?: string;
		example?: string;
		optional?: boolean;
	};

	const parts: Record<'oidc' | 'ldap', { name: string; about: string; fields: Text[] }> = {
		oidc: {
			name: 'OpenID Connect',
			about: 'For Keycloak, Entra ID, Authentik and others. People sign in with one button.',
			fields: [
				{
					id: 'title',
					label: 'Name of the company',
					help: 'The button says: Sign in with this.',
					example: 'My company'
				},
				{
					id: 'issuer',
					label: 'Address of the provider',
					help: 'They call it issuer.',
					example: 'https://keycloak.example.com/realms/company'
				},
				{ id: 'client', label: 'Client ID', example: 'capiops' }
			]
		},
		ldap: {
			name: 'Directory (LDAP)',
			about:
				'For Active Directory, OpenLDAP and others. People type their name and password of the company.',
			fields: [
				{ id: 'address', label: 'Address of the directory', example: 'ldaps://ldap.example.com' },
				{
					id: 'base',
					label: 'Where the people are',
					help: 'They call it base DN.',
					example: 'dc=example,dc=com'
				},
				{
					id: 'account',
					label: 'Account that can search',
					help: 'It only reads.',
					example: 'cn=reader,dc=example,dc=com'
				}
			]
		}
	};
	const more: Record<'oidc' | 'ldap', Text> = {
		oidc: {
			id: 'groups_claim',
			label: 'Where the groups come',
			help: 'The name of the claim. Empty is groups.',
			example: 'groups',
			optional: true
		},
		ldap: {
			id: 'login',
			label: 'Attribute with the name that they type',
			help: 'Empty is uid. In Active Directory it is sAMAccountName.',
			example: 'uid',
			optional: true
		}
	};
	const roles: Role[] = ['viewer', 'operator', 'admin'];
	const capital = (s: string) => s[0].toUpperCase() + s.slice(1);

	let now = $state<Company>();
	let projects = $state<string[]>([]);
	let failed = $state('');
	let what = $state<What>('oidc');
	let open = $state(false);
	let removing = $state(false);
	let form = $state<Record<string, string>>({});
	let secret = $state('');
	let groups = $state<CompanyGroup[]>([]);
	let wrong = $state<Record<string, string>>({});
	let busy = $state(false);

	const part = $derived(what === 'groups' ? undefined : parts[what]);
	const some = $derived(!!now?.oidc || !!now?.ldap);
	/** The secret goes only to the place that it is of. */
	const keeps = $derived.by(() => {
		const before = what === 'groups' ? undefined : (now?.[what] as Record<string, string>);
		const same = what === 'oidc' ? ['issuer', 'client', 'ca'] : ['address', 'account', 'ca'];
		return !!before && same.every((k) => (before[k] ?? '').trim() === (form[k] ?? '').trim());
	});
	const typed = () => (wrong = {});

	async function load() {
		try {
			const [c, all] = await Promise.all([get<Company>('/sign-in'), get<Project[]>('/projects')]);
			now = c;
			projects = all.map((p) => p.name);
			failed = '';
		} catch (e) {
			failed = message(e);
		}
	}
	load();

	function start(x: What) {
		what = x;
		form = x === 'groups' ? {} : { ...((now?.[x] as Record<string, string>) ?? {}) };
		groups = $state.snapshot(now?.groups ?? []);
		if (!groups.length) groups.push({ group: '', role: 'viewer' });
		secret = '';
		wrong = {};
		open = true;
	}

	async function save() {
		wrong = {};
		busy = true;
		const next: Company = { oidc: now?.oidc, ldap: now?.ldap, groups: now?.groups };
		if (what === 'groups') next.groups = groups;
		else (next as Record<string, unknown>)[what] = form;
		try {
			now = await api<Company>('PUT', '/sign-in', {
				...next,
				oidc_secret: what === 'oidc' ? secret : '',
				ldap_password: what === 'ldap' ? secret : ''
			});
			open = false;
			secret = '';
			toast.success(t('Saved'));
			changed();
		} catch (e) {
			wrong = wrongIn(e, []);
		} finally {
			busy = false;
		}
	}

	async function remove() {
		if (what === 'groups') return;
		const next = { ...now, [what]: undefined };
		// The groups are of the login: without any, they are nothing.
		if (!next.oidc && !next.ldap) next.groups = undefined;
		now = await api<Company>('PUT', '/sign-in', next);
		changed();
	}

	/** Empty is all of them. */
	const where = (g: CompanyGroup) =>
		!g.projects?.length || g.projects.includes('all') ? '' : g.projects.join(', ');
	/** What only the terminal changes, for the page not to hide it. */
	const limits = (g: CompanyGroup) =>
		[
			g.role === 'operator' &&
				g.hosts?.length &&
				!g.hosts.includes('all') &&
				t('on {names}', { names: g.hosts.join(', ') }),
			g.role === 'operator' &&
				g.tasks?.length &&
				!g.tasks.includes('all') &&
				t('only {names}', { names: g.tasks.join(', ') }),
			g.vault && t('looks after the vault')
		]
			.filter(Boolean)
			.join(', ');
</script>

{#snippet field(f: Text)}
	<FormField id="company-{f.id}" label={t(f.label)} help={t(f.help ?? '')}>
		{#snippet children(p)}
			<Input
				{...p}
				bind:value={() => form[f.id] ?? '', (v) => (form[f.id] = v)}
				oninput={typed}
				placeholder={t(f.example ?? '')}
				autocapitalize="off"
				autocomplete="off"
				spellcheck={false}
				required={!f.optional}
			/>
		{/snippet}
	</FormField>
{/snippet}

<Section title={t('Login of a company')}>
	<LoadFailed text={failed} retry={load} />
	{#if now}
		<div class="divide-y rounded-xl bg-card">
			{#each ['oidc', 'ldap'] as const as k (k)}
				<div class="flex flex-wrap items-center justify-between gap-x-6 gap-y-3 p-4 text-sm">
					<div class="min-w-0 flex-1 basis-60">
						<p class="text-[15px] font-medium">{t(parts[k].name)}</p>
						<p class="mt-1 text-pretty wrap-anywhere text-muted-foreground">
							{#if k === 'oidc' && now.oidc}
								{t('{company}, at {address}', {
									company: now.oidc.title ?? '',
									address: now.oidc.issuer
								})}
							{:else if k === 'ldap' && now.ldap}
								{now.ldap.address}
							{:else}
								{t(parts[k].about)}
							{/if}
						</p>
					</div>
					<div class="flex flex-wrap gap-2">
						<Button variant="outline" onclick={() => start(k)}>
							{now[k] ? t('Change') : t('Set up')}
						</Button>
						{#if now[k]}
							<Button
								variant="ghost"
								class="text-muted-foreground"
								aria-label={t('Take out {name}', { name: t(parts[k].name) })}
								onclick={() => ((what = k), (removing = true))}
							>
								{t('Take out')}
							</Button>
						{/if}
					</div>
				</div>
			{/each}
			{#if some}
				<div class="flex flex-wrap items-start justify-between gap-x-6 gap-y-3 p-4 text-sm">
					<div class="min-w-0 flex-1 basis-60">
						<p class="text-[15px] font-medium">{t('What each group can do')}</p>
						{#if now.groups?.length}
							<ul class="mt-1 flex flex-col gap-0.5 text-muted-foreground">
								{#each now.groups as g, i (i)}
									<li class="wrap-anywhere">
										<span class="text-foreground">{g.group}</span>: {t(g.role)}
										{[
											where(g) ? t('of {project}', { project: where(g) }) : t('of all projects'),
											limits(g)
										]
											.filter(Boolean)
											.join(', ')}
									</li>
								{/each}
							</ul>
						{:else}
							<p class="mt-1 text-pretty text-muted-foreground">
								{t(
									'No groups. Anybody of the company comes in, and can do nothing until you say so in Users.'
								)}
							</p>
						{/if}
					</div>
					<Button variant="outline" onclick={() => start('groups')}>
						{now.groups?.length ? t('Change') : t('Choose groups')}
					</Button>
				</div>
			{/if}
		</div>
	{/if}
</Section>

<Panel
	bind:open
	title={part ? t(part.name) : t('What each group can do')}
	about={part
		? t(part.about)
		: t(
				'The groups are the ones of the company. Who is in none of them does not come in. Of two about the same project, the first counts. What changes here counts at once.'
			)}
	error={wrong.form ?? ''}
	typed
	onsubmit={save}
>
	{#if part && what !== 'groups'}
		<Field.Group class="gap-6">
			<p class="text-sm text-pretty text-muted-foreground">
				{t(
					'The keys of a person who does not sign in with the company for 7 days stop working until they do.'
				)}
				{#if now?.[what]}
					{t(
						'If you change it to another one, who got their user from the one before is out at once.'
					)}
				{/if}
			</p>
			{#if what === 'oidc'}
				<div class="flex flex-col gap-2 text-sm">
					<p class="text-pretty text-muted-foreground">
						{t(
							'Create a client for capiops in the provider. It asks for the address to come back to:'
						)}
					</p>
					<CommandLine command="{location.origin}/auth/callback" />
				</div>
			{/if}
			{#each part.fields as f (f.id)}{@render field(f)}{/each}
			<FormField
				id="company-secret"
				label={what === 'oidc' ? t('Secret of the client') : t('Password of this account')}
				help={keeps
					? t('Empty keeps the one that is there.')
					: t('It stays in the vault of this server, and nobody sees it again.')}
			>
				{#snippet children(p)}
					<Input
						{...p}
						type="password"
						bind:value={secret}
						oninput={typed}
						autocomplete="off"
						required={what === 'ldap' && !keeps}
					/>
				{/snippet}
			</FormField>
			{@render field(more[what])}
			<FormField
				id="company-ca"
				label={t('Certificate of the company')}
				help={t(
					'Only if the company signs its own certificates. Empty trusts the same ones as this server.'
				)}
			>
				{#snippet children(p)}
					<Textarea
						{...p}
						bind:value={() => form.ca ?? '', (v) => (form.ca = v)}
						oninput={typed}
						placeholder="-----BEGIN CERTIFICATE-----"
						spellcheck={false}
						class="max-h-40 font-mono text-xs"
					/>
				{/snippet}
			</FormField>
		</Field.Group>
	{:else}
		{#if now?.ldap}
			<p class="text-sm text-pretty wrap-anywhere text-muted-foreground">
				<Rich
					text={'In a directory, a group that makes somebody an admin or gives the vault needs its whole name, like {example}.'}
				>
					{#snippet example()}<code>cn=infra,ou=groups,dc=example,dc=com</code>{/snippet}
				</Rich>
			</p>
		{/if}
		{#each groups as g, i (i)}
			<Field.Set class="gap-4 rounded-lg border p-4">
				<Field.Legend class="sr-only">{g.group || t('New group')}</Field.Legend>
				<div class="flex items-end gap-2">
					<FormField id="group-{i}" label={t('Group')}>
						{#snippet children(p)}
							<Input
								{...p}
								bind:value={g.group}
								oninput={typed}
								placeholder="infra"
								autocapitalize="off"
								autocomplete="off"
								spellcheck={false}
								class="h-10"
								required
							/>
						{/snippet}
					</FormField>
					<Button
						type="button"
						variant="ghost"
						size="icon-lg"
						aria-label={g.group ? t('Remove {name}', { name: g.group }) : t('Remove this group')}
						onclick={() => groups.splice(i, 1)}
					>
						<Trash2 />
					</Button>
				</div>
				<div class="flex gap-2">
					<FormField id="group-role-{i}" label={t('Role')}>
						{#snippet children(p)}
							<Select.Root type="single" value={g.role} onValueChange={(v) => (g.role = v as Role)}>
								<Select.Trigger {...p} class="h-10 w-full min-w-0">
									{capital(t(g.role))}
								</Select.Trigger>
								<Select.Content>
									<Select.Group>
										{#each roles as r (r)}
											<Select.Item value={r} class="min-h-10">{capital(t(r))}</Select.Item>
										{/each}
									</Select.Group>
								</Select.Content>
							</Select.Root>
						{/snippet}
					</FormField>
					<FormField id="group-where-{i}" label={t('Where')}>
						{#snippet children(p)}
							<Select.Root
								type="multiple"
								value={g.projects?.filter((x) => x !== 'all') ?? []}
								onValueChange={(v) => {
									g.projects = v;
									// They are of the projects that were there.
									g.hosts = g.tasks = undefined;
								}}
							>
								<Select.Trigger {...p} class="h-10 w-full min-w-0">
									<span class="truncate">{where(g) || t('All projects')}</span>
								</Select.Trigger>
								<Select.Content class="max-h-72">
									<Select.Group>
										{#each projects as x (x)}
											<Select.Item value={x} class="min-h-10">{x}</Select.Item>
										{/each}
									</Select.Group>
								</Select.Content>
							</Select.Root>
						{/snippet}
					</FormField>
				</div>
				{#if limits(g)}
					<Field.Description>
						{capital(limits(g))}. {t('This is changed in a terminal:')}
						<code>cops config edit sign_in</code>
					</Field.Description>
				{/if}
			</Field.Set>
		{/each}
		<Button
			type="button"
			variant="outline"
			onclick={() => groups.push({ group: '', role: 'viewer' })}
		>
			<Plus data-icon="inline-start" />
			{t('Another group')}
		</Button>
	{/if}
	{#snippet footer()}
		<Button type="button" variant="outline" onclick={() => (open = false)}>{t('Cancel')}</Button>
		<Button type="submit" disabled={busy}>
			{#if busy}<Spinner data-icon="inline-start" />{/if}
			{part ? t('Try and save') : t('Save')}
		</Button>
	{/snippet}
</Panel>

<Confirm
	bind:open={removing}
	title={t('Take out {name}?', { name: t(part?.name ?? '') })}
	action={t('Take it out')}
	danger
	run={remove}
>
	{t(
		'Nobody comes in this way anymore, and who got their user from it is out at once. To let one of them in again, invite them in Users.'
	)}
</Confirm>
