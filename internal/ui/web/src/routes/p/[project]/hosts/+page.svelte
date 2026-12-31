<script lang="ts">
	import Pencil from '@lucide/svelte/icons/pencil';
	import Plus from '@lucide/svelte/icons/plus';
	import SquareTerminal from '@lucide/svelte/icons/square-terminal';
	import { condition, fleet, readProject, readRuns } from '#lib/fleet.svelte.js';
	import { link } from '#lib/here.js';
	import { address } from '#lib/format.js';
	import { ask, isAdmin } from '#lib/session.svelte.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import { Skeleton } from '#lib/components/ui/skeleton/index.js';
	import HostTable from '#lib/components/HostTable.svelte';
	import LoadFailed from '#lib/components/LoadFailed.svelte';
	import Nothing from '#lib/components/Nothing.svelte';
	import Page from '#lib/components/Page.svelte';

	let search = $state('');
	let group = $state('');
	const all = $derived(fleet.hosts ?? []);
	const groups = $derived([...new Set(all.flatMap((h) => h.groups))].sort());
	// The ones with a problem first; the others stay where they are.
	const shown = $derived(
		all
			.filter(
				(h) =>
					(!group || h.groups.includes(group)) &&
					`${h.name} ${address(h)} ${h.facts?.os ?? ''} ${h.facts?.os_version ?? ''}`
						.toLowerCase()
						.includes(search.trim().toLowerCase())
			)
			.map((h) => ({ h, bad: condition(h.name).light === 'failed' ? 0 : 1 }))
			.sort((a, b) => a.bad - b.bad)
			.map((x) => x.h)
	);
	const ready = $derived(!!fleet.hosts && !!fleet.runs);
	const clear = () => (search = group = '');
</script>

{#snippet tools()}
	<Button variant="outline" href={link('/hosts/edit')}>
		<Pencil data-icon="inline-start" /> Edit
	</Button>
	<Button variant="outline" href={link('/hosts/new')}>
		<Plus data-icon="inline-start" /> Add a host
	</Button>
	<Button onclick={() => ask({ hosts: [group || 'all'] })}>
		<SquareTerminal data-icon="inline-start" /> Run on {group || 'all'}
	</Button>
{/snippet}

<Page
	title="Hosts"
	count={all.length || undefined}
	tools={all.length && isAdmin() ? tools : undefined}
>
	<LoadFailed text={fleet.error} retry={() => (readProject(), readRuns())} class="mb-6" />
	{#if !ready}
		{#if !fleet.error}
			<Skeleton class="h-96 rounded-xl" aria-hidden="true" />
			<p class="sr-only" role="status">Loading</p>
		{/if}
	{:else if !all.length}
		<Nothing
			pose="waving"
			title="No hosts yet"
			text={isAdmin()
				? 'A host is a machine that capiops reaches by SSH. Nothing is installed on it.'
				: 'Who is an admin of this project can add them.'}
		>
			{#if isAdmin()}
				<Button href={link('/hosts/new')}><Plus data-icon="inline-start" /> Add a host</Button>
				<Button variant="outline" href={link('/hosts/edit')}>
					<Pencil data-icon="inline-start" /> Write hosts.yaml
				</Button>
			{/if}
		</Nothing>
	{:else}
		{#if all.length > 5 || groups.length > 1}
			<div class="mb-4 flex flex-wrap gap-2">
				{#if all.length > 5}
					<Input
						bind:value={search}
						type="search"
						placeholder="Name, address or system"
						aria-label="Search hosts"
						class="md:w-64"
					/>
				{/if}
				{#if groups.length > 1}
					<div class="flex flex-wrap gap-2" role="group" aria-label="Groups">
						{#each groups as g (g)}
							<Button
								variant="outline"
								class="max-w-full"
								aria-pressed={group === g}
								onclick={() => (group = group === g ? '' : g)}
							>
								<span class="truncate">{g}</span>
								<span class="text-xs font-normal text-muted-foreground tabular-nums">
									{all.filter((h) => h.groups.includes(g)).length}
								</span>
							</Button>
						{/each}
					</div>
				{/if}
			</div>
		{/if}
		{#if shown.length}
			<HostTable hosts={shown} full />
		{:else}
			<Nothing title="No host like this">
				<Button variant="outline" onclick={clear}>Take the filters out</Button>
			</Nothing>
		{/if}
	{/if}
</Page>
