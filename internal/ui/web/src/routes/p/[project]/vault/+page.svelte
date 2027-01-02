<script lang="ts">
	import Plus from '@lucide/svelte/icons/plus';
	import { get, message } from '#lib/api.js';
	import { fleet } from '#lib/fleet.svelte.js';
	import { t } from '#lib/i18n/text.js';
	import { here, link } from '#lib/here.js';
	import { keepsVault } from '#lib/session.svelte.js';
	import type { Secret, SecretKind } from '#lib/types.js';
	import { kindOf, kinds, usage } from '#lib/vault.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import * as Table from '#lib/components/ui/table/index.js';
	import Ending from '#lib/components/Ending.svelte';
	import ListBox, { cell, first, row, small, title } from '#lib/components/ListBox.svelte';
	import ListWaiting from '#lib/components/ListWaiting.svelte';
	import LoadFailed from '#lib/components/LoadFailed.svelte';
	import Nothing from '#lib/components/Nothing.svelte';
	import ListPage from '#lib/components/ListPage.svelte';
	import SecretForm from '#lib/components/SecretForm.svelte';
	import SearchBox from '#lib/components/SearchBox.svelte';
	import SideList, { type Part } from '#lib/components/SideList.svelte';

	let secrets = $state<Secret[]>();
	let failed = $state('');
	let adding = $state(false);
	let search = $state('');
	/** All of them, or a kind. */
	let only = $state('');

	async function load() {
		if (!keepsVault()) return;
		try {
			secrets = await get<Secret[]>(here('/secrets'));
			failed = '';
		} catch (e) {
			failed = message(e);
		}
	}
	load();

	const all = $derived(secrets ?? []);
	const has = $derived(
		(Object.keys(kinds) as SecretKind[]).filter((k) => all.some((s) => s.kind === k))
	);
	const side = $derived<Part[]>([
		{ id: '', label: t('All kinds'), count: all.length, plain: true },
		...has.map((k) => ({
			id: k,
			label: kindOf(k).label,
			count: all.filter((s) => s.kind === k).length,
			plain: true
		}))
	]);
	/** The columns in one line, for a phone. */
	const inWords = (s: Secret) =>
		[kindOf(s.kind).label, s.fields.user, fleet.hosts && usage(s, fleet.hosts)]
			.filter(Boolean)
			.join(' · ');
	const shown = $derived(
		all.filter(
			(s) =>
				(!only || s.kind === only) &&
				`${s.name} ${s.description ?? ''} ${s.fields.user ?? ''}`
					.toLowerCase()
					.includes(search.trim().toLowerCase())
		)
	);
</script>

{#snippet parted()}
	<SideList bind:value={only} parts={side} label={t('Kind')} />
{/snippet}

{#snippet tools()}
	<SearchBox
		bind:value={search}
		placeholder={t('Name, description or user')}
		label={t('Search the vault')}
	/>
	<Button onclick={() => (adding = true)}>{t('New credential')}</Button>
{/snippet}

<ListPage
	title={t('Vault')}
	heading={only ? kindOf(only as SecretKind).label : t('Vault')}
	count={has.length > 1 ? undefined : all.length}
	side={has.length > 1 ? parted : undefined}
	tools={all.length ? tools : undefined}
>
	<LoadFailed text={failed} retry={load} class="mb-6" />
	{#if !keepsVault()}
		<Nothing title={t('Only an admin, or who looks after the vault, comes in here')} />
	{:else if secrets && !secrets.length}
		<Nothing
			title={t('Nothing is saved in this project yet')}
			text={t(
				'Save the SSH key that gets into your hosts, or a password that a task needs. The files of the project have only its name.'
			)}
		>
			<Button onclick={() => (adding = true)}>
				<Plus data-icon="inline-start" />
				{t('Save the first one')}
			</Button>
		</Nothing>
	{:else if secrets}
		{#if shown.length}
			<ListBox
				label={t('What is saved')}
				heads={[t('Name'), t('Kind'), t('Where it is used'), t('Good until')]}
			>
				{#each shown as s (s.name)}
					<Table.Row class="{row} max-md:grid-cols-1">
						<Table.Cell class={[first, 'md:w-1/3']}>
							<a
								href={link(`/vault/${encodeURIComponent(s.name)}`)}
								class={[title, 'after:absolute after:inset-0 hover:underline']}
							>
								{s.name}
							</a>
							{#if s.description}
								<span class="line-clamp-1 wrap-anywhere text-muted-foreground">
									{s.description}
								</span>
							{/if}
						</Table.Cell>
						<Table.Cell class={small}>
							<span class="md:hidden">{inWords(s)}</span>
							<span class="max-md:hidden">
								{[kindOf(s.kind).label, s.fields.user].filter(Boolean).join(', ')}
							</span>
						</Table.Cell>
						<Table.Cell class={[small, 'max-md:hidden']}>
							{fleet.hosts ? usage(s, fleet.hosts) : ''}
						</Table.Cell>
						<Table.Cell class={[small, 'md:w-48', !s.expires && 'max-md:hidden']}>
							<Ending secret={s} none={t('No end')} />
						</Table.Cell>
					</Table.Row>
				{/each}
			</ListBox>
		{:else}
			<Nothing title={t('Nothing like this')}>
				<Button variant="outline" onclick={() => ((search = ''), (only = ''))}>
					{t('Take the filters out')}
				</Button>
			</Nothing>
		{/if}
	{:else if !failed}
		<ListWaiting />
	{/if}
</ListPage>

<SecretForm bind:open={adding} taken={all.map((s) => s.name)} saved={load} />
