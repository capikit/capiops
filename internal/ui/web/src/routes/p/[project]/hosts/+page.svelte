<script lang="ts">
	import Pencil from '@lucide/svelte/icons/pencil';
	import Plus from '@lucide/svelte/icons/plus';
	import SquareTerminal from '@lucide/svelte/icons/square-terminal';
	import { fleet } from '#lib/fleet.svelte.js';
	import { link } from '#lib/here.js';
	import { ask, isAdmin } from '#lib/session.svelte.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import Page from '#lib/components/Page.svelte';
	import Problem from '#lib/components/Problem.svelte';
	import Rack from '#lib/components/Rack.svelte';

	let search = $state('');
	let group = $state('');
	const groups = $derived([...new Set((fleet.hosts ?? []).flatMap((h) => h.groups))].sort());
	const shown = $derived(
		(fleet.hosts ?? []).filter(
			(h) =>
				(!group || h.groups.includes(group)) &&
				`${h.name} ${h.address} ${h.facts?.os ?? ''}`
					.toLowerCase()
					.includes(search.trim().toLowerCase())
		)
	);
</script>

<Page title="Hosts">
	{#snippet bar()}
		{#if isAdmin()}
			<Button variant="outline" href={link('/hosts/edit')}><Pencil /> Edit</Button>
			<Button variant={fleet.hosts?.length ? 'outline' : 'default'} href={link('/hosts/new')}>
				<Plus /> Add a host
			</Button>
		{/if}
		{#if fleet.hosts?.length && isAdmin()}
			<Button onclick={() => ask({ hosts: [group || 'all'] })}>
				<SquareTerminal /> Run on {group || 'all'}
			</Button>
		{/if}
	{/snippet}
	<Problem text={fleet.error} />
	{#if fleet.hosts?.length === 0}
		<p class="py-10 text-center text-muted-foreground">No hosts yet.</p>
	{:else if fleet.hosts}
		<div class="mb-4 flex flex-wrap gap-2">
			{#if fleet.hosts.length > 5}
				<Input
					bind:value={search}
					type="search"
					placeholder="Name, address or system"
					aria-label="Search hosts"
					class="md:w-64"
				/>
			{/if}
			{#each groups as g (g)}
				<Button
					variant="outline"
					aria-pressed={group === g}
					onclick={() => (group = group === g ? '' : g)}
				>
					{g}
				</Button>
			{/each}
		</div>
		{#if shown.length}
			<Rack hosts={shown} />
		{:else}
			<p class="py-10 text-center text-muted-foreground">No host like this.</p>
		{/if}
	{/if}
</Page>
