<script lang="ts">
	import FileText from '@lucide/svelte/icons/file-text';
	import Pencil from '@lucide/svelte/icons/pencil';
	import Plus from '@lucide/svelte/icons/plus';
	import { condition, fleet, readProject, readRuns } from '#lib/fleet.svelte.js';
	import { t } from '#lib/i18n/text.js';
	import { link } from '#lib/here.js';
	import { address, os } from '#lib/format.js';
	import { ask, isAdmin } from '#lib/session.svelte.js';
	import type { Host } from '#lib/types.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import HostTable from '#lib/components/HostTable.svelte';
	import ListPage from '#lib/components/ListPage.svelte';
	import ListWaiting from '#lib/components/ListWaiting.svelte';
	import LoadFailed from '#lib/components/LoadFailed.svelte';
	import Nothing from '#lib/components/Nothing.svelte';
	import SearchBox from '#lib/components/SearchBox.svelte';
	import SideList, { type Part } from '#lib/components/SideList.svelte';

	let search = $state('');
	/** All of them, "bad", or "in " and the name of a group. */
	let view = $state('');
	const all = $derived(fleet.hosts ?? []);
	const isBad = (h: Host) => condition(h.name).light === 'failed';
	const bad = $derived(all.filter(isBad));
	const groups = $derived([...new Set(all.flatMap((h) => h.groups))].sort());
	const group = $derived(view.startsWith('in ') ? view.slice(3) : '');
	const inView = $derived(
		view === 'bad' ? bad : group ? all.filter((h) => h.groups.includes(group)) : all
	);
	// The ones with a problem first; the others stay where they are.
	const shown = $derived(
		inView
			.filter((h) =>
				`${h.name} ${address(h)} ${os(h)}`.toLowerCase().includes(search.trim().toLowerCase())
			)
			.sort((a, b) => Number(isBad(b)) - Number(isBad(a)))
	);
	/** All of them go by the first group that each one is in, so that none is there twice. */
	const parts = $derived.by(() => {
		if (view || !groups.length) return [{ hosts: shown }];
		return [...groups, '']
			.map((g) => ({
				title: g || t('Without a group'),
				hosts: shown.filter((h) => (h.groups[0] ?? '') === g)
			}))
			.filter((p) => p.hosts.length);
	});
	const side = $derived<Part[]>([
		{ id: '', label: t('All hosts'), count: all.length, plain: true },
		...(bad.length || view === 'bad'
			? [{ id: 'bad', label: t('With a problem'), count: bad.length, plain: true }]
			: []),
		...groups.map((g) => {
			const inside = all.filter((h) => h.groups.includes(g));
			return { id: `in ${g}`, label: g, count: inside.length, bad: inside.some(isBad) };
		})
	]);
	const ready = $derived(!!fleet.hosts && !!fleet.runs);
	const run = () => ask({ hosts: view === 'bad' ? bad.map((h) => h.name) : [group || 'all'] });
</script>

{#snippet parted()}
	<SideList bind:value={view} parts={side} label={t('Groups')}>
		{#if isAdmin()}
			<a
				href={link('/hosts/edit')}
				class="flex h-10 shrink-0 items-center gap-2.5 rounded-lg px-2.5 text-[14.5px] text-muted-foreground hover:text-foreground max-lg:bg-card lg:mt-auto"
			>
				<FileText class="size-4" />
				{t('Edit hosts.yaml')}
			</a>
		{/if}
	</SideList>
{/snippet}

{#snippet tools()}
	<SearchBox
		bind:value={search}
		placeholder={t('Name, address or system')}
		label={t('Search hosts')}
	/>
	{#if isAdmin()}
		<Button variant="outline" disabled={!inView.length} onclick={run}>
			{view === 'bad'
				? t('Run on these')
				: group
					? t('Run on {group}', { group })
					: t('Run on all')}
		</Button>
		<Button href={link('/hosts/new')}>{t('Add a host')}</Button>
	{/if}
{/snippet}

<ListPage
	title={t('Hosts')}
	heading={view === 'bad'
		? t('With a problem')
		: group || (all.length ? t('All hosts') : t('Hosts'))}
	side={ready && all.length ? parted : undefined}
	tools={ready && all.length ? tools : undefined}
>
	<LoadFailed text={fleet.error} retry={() => (readProject(), readRuns())} class="mb-6" />
	{#if !ready}
		{#if !fleet.error}
			<ListWaiting rows={6} />
		{/if}
	{:else if !all.length}
		<Nothing
			pose="waving"
			title={t('No hosts yet')}
			text={isAdmin()
				? t('A host is a machine that capiops reaches by SSH. Nothing is installed on it.')
				: t('Who is an admin of this project can add them.')}
		>
			{#if isAdmin()}
				<Button href={link('/hosts/new')}>
					<Plus data-icon="inline-start" />
					{t('Add a host')}
				</Button>
				<Button variant="outline" href={link('/hosts/edit')}>
					<Pencil data-icon="inline-start" />
					{t('Write hosts.yaml')}
				</Button>
			{/if}
		</Nothing>
	{:else if shown.length}
		<HostTable {parts} />
	{:else}
		<Nothing title={t('No host like this')}>
			<Button variant="outline" onclick={() => (search = view = '')}>
				{t('Take the filters out')}
			</Button>
		</Nothing>
	{/if}
</ListPage>
