<script lang="ts">
	import Plus from '@lucide/svelte/icons/plus';
	import { get, message } from '#lib/api.js';
	import { fleet } from '#lib/fleet.svelte.js';
	import { here, link } from '#lib/here.js';
	import { keepsVault } from '#lib/session.svelte.js';
	import type { Secret, SecretKind } from '#lib/types.js';
	import { kindOf, kinds, usage } from '#lib/vault.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import * as Table from '#lib/components/ui/table/index.js';
	import Chip from '#lib/components/Chip.svelte';
	import Ending from '#lib/components/Ending.svelte';
	import KindIcon from '#lib/components/KindIcon.svelte';
	import ListBox, { cell, first, row, small } from '#lib/components/ListBox.svelte';
	import ListWaiting from '#lib/components/ListWaiting.svelte';
	import LoadFailed from '#lib/components/LoadFailed.svelte';
	import Nothing from '#lib/components/Nothing.svelte';
	import Page from '#lib/components/Page.svelte';
	import SecretForm from '#lib/components/SecretForm.svelte';

	let secrets = $state<Secret[]>();
	let failed = $state('');
	let adding = $state(false);
	let search = $state('');
	let only = $state<SecretKind>();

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

	/** With fewer than this, one sees them all. */
	const MANY = 8;
	const all = $derived(secrets ?? []);
	const has = $derived(
		(Object.keys(kinds) as SecretKind[]).filter((k) => all.some((s) => s.kind === k))
	);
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

{#snippet add()}
	<Button onclick={() => (adding = true)}><Plus data-icon="inline-start" /> New</Button>
{/snippet}

<Page
	title="Vault"
	count={all.length}
	about="Keys and passwords, encrypted. Once saved, nobody sees a value again."
	tools={all.length ? add : undefined}
>
	<LoadFailed text={failed} retry={load} class="mb-6" />
	{#if !keepsVault()}
		<Nothing title="Only an admin, or who looks after the vault, comes in here" />
	{:else if secrets && !secrets.length}
		<Nothing
			title="Nothing is saved in this project yet"
			text="Save the SSH key that gets into your hosts, or a password that a task needs. The files of the project have only its name."
		>
			<Button onclick={() => (adding = true)}>
				<Plus data-icon="inline-start" /> Save the first one
			</Button>
		</Nothing>
	{:else if secrets}
		{#if all.length > MANY}
			<div class="mb-4 flex flex-wrap items-center gap-2">
				<Input
					bind:value={search}
					type="search"
					placeholder="Search the vault"
					aria-label="Search the vault"
					class="sm:w-64"
				/>
				{#if has.length > 1}
					<div class="flex flex-wrap gap-2" role="group" aria-label="Show only">
						{#each has as k (k)}
							<Chip
								label={kindOf(k).label}
								on={only === k}
								onclick={() => (only = only === k ? undefined : k)}
							/>
						{/each}
					</div>
				{/if}
			</div>
		{/if}
		{#if shown.length}
			<ListBox label="What is saved" heads={['Name', 'Kind', 'Where it is used', 'Good until']}>
				{#each shown as s (s.name)}
					<Table.Row class="{row} max-md:grid-cols-1">
						<Table.Cell class="{first} md:w-2/5">
							<div class="flex items-center gap-3">
								<KindIcon kind={s.kind} />
								<div class="min-w-0">
									<a
										href={link(`/vault/${encodeURIComponent(s.name)}`)}
										class="block text-sm font-medium wrap-anywhere after:absolute after:inset-0"
									>
										{s.name}
									</a>
									{#if s.description}
										<span class="line-clamp-1 text-xs wrap-anywhere text-muted-foreground">
											{s.description}
										</span>
									{/if}
								</div>
							</div>
						</Table.Cell>
						<Table.Cell class="{small} max-md:pl-11">
							<span class="md:hidden">{inWords(s)}</span>
							<span class="max-md:hidden">
								{kindOf(s.kind).label}
								{#if s.fields.user}<span class="block text-xs">{s.fields.user}</span>{/if}
							</span>
						</Table.Cell>
						<Table.Cell class="{cell} text-muted-foreground max-md:hidden">
							{fleet.hosts ? usage(s, fleet.hosts) : ''}
						</Table.Cell>
						<Table.Cell class="{small} max-md:pl-11 {s.expires ? '' : 'max-md:hidden'} md:w-44">
							<Ending secret={s} none="No end" />
						</Table.Cell>
					</Table.Row>
				{/each}
			</ListBox>
		{:else}
			<Nothing title="Nothing like this">
				<Button variant="outline" onclick={() => ((search = ''), (only = undefined))}>
					Take the filters out
				</Button>
			</Nothing>
		{/if}
	{:else if !failed}
		<ListWaiting />
	{/if}
</Page>

<SecretForm bind:open={adding} taken={all.map((s) => s.name)} saved={load} />
