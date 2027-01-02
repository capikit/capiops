<script lang="ts">
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { t } from '#lib/i18n/text.js';
	import { get, message } from '#lib/api.js';
	import { changeText, readWhich, toAsk, whoDid, writeWhich, type Which } from '#lib/audit.js';
	import { when } from '#lib/format.js';
	import { seesAudit, session } from '#lib/session.svelte.js';
	import type { Change, Project } from '#lib/types.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import * as Table from '#lib/components/ui/table/index.js';
	import Nothing from '#lib/components/Nothing.svelte';
	import ListBox, { cell, row, small, title } from '#lib/components/ListBox.svelte';
	import ListWaiting from '#lib/components/ListWaiting.svelte';
	import LoadFailed from '#lib/components/LoadFailed.svelte';
	import ListPage from '#lib/components/ListPage.svelte';
	import SideList from '#lib/components/SideList.svelte';

	const step = 100;
	const most = 500; // of the API

	const which = $derived(readWhich(page.url.searchParams));
	const query = $derived(writeWhich(which));
	let limit = $state(step);
	let found = $state<{ query: string; changes: Change[] }>();
	let error = $state('');
	let projects = $state<string[]>([]);
	let again = $state(0);
	const changes = $derived(found?.query === query ? found.changes : undefined);

	$effect(() => {
		void again;
		if (!session.me || !seesAudit()) return;
		const mine = query;
		let late = false;
		get<Change[]>(`/audit?limit=${limit}&${toAsk(which)}`).then(
			(changes) => {
				if (late) return;
				found = { query: mine, changes };
				error = '';
			},
			(e) => late || (error = message(e))
		);
		return () => (late = true);
	});
	get<Project[]>('/projects').then(
		(all) => (projects = all.map((p) => p.name)),
		() => {}
	);

	const named = $derived(
		[...new Set([...projects.filter((p) => seesAudit(p)), which.project])].filter(Boolean).sort()
	);

	function choose(change: Partial<Which>) {
		const to = writeWhich({ ...which, ...change });
		limit = step;
		return goto('/audit' + (to && '?' + to), { replace: true, reset: false });
	}
	const clear = () => choose({ user: '', since: '', until: '' });
</script>

{#snippet parted()}
	<SideList
		bind:value={() => which.project, (project) => choose({ project })}
		parts={['', ...named].map((id) => ({ id, label: id || t('All changes'), plain: true }))}
		label={t('Projects')}
	/>
{/snippet}

{#snippet day(name: 'since' | 'until', label: string)}
	<label
		class="flex items-center gap-2 text-[14.5px] text-muted-foreground max-md:flex-1 max-md:basis-36 max-md:flex-col max-md:items-start max-md:gap-1"
	>
		{label}
		<Input
			class="h-10 w-auto text-foreground max-md:w-full"
			type="date"
			value={which[name]}
			onchange={(e) => choose({ [name]: e.currentTarget.value })}
		/>
	</label>
{/snippet}

{#snippet tools()}
	<Input
		class="h-10 w-full md:w-44"
		type="search"
		value={which.user}
		aria-label={t('User')}
		placeholder={t('A user, or owner')}
		autocapitalize="none"
		onchange={(e) => choose({ user: e.currentTarget.value.trim() })}
	/>
	{@render day('since', t('Since'))}
	{@render day('until', t('Until'))}
	{#if which.user || which.since || which.until}
		<Button variant="ghost" onclick={clear}>{t('Take the filters out')}</Button>
	{/if}
{/snippet}

<ListPage
	title={t('Audit')}
	heading={which.project || t('Audit')}
	side={seesAudit() && named.length > 1 ? parted : undefined}
	tools={seesAudit() ? tools : undefined}
>
	{#if !seesAudit()}
		<Nothing title={t('Only an admin sees the audit')} />
	{:else}
		<LoadFailed text={error} retry={() => again++} class="mb-6" />
		{#if changes?.length}
			<ListBox
				label={t('Changes')}
				heads={[
					t('What'),
					t('What changed'),
					...(which.project ? [] : [t('Project')]),
					t('Who'),
					t('When')
				]}
			>
				{#each changes as c (c.id)}
					<Table.Row class={row}>
						<Table.Cell class={[cell, title, 'md:w-1/4']}>
							{t(`${c.action}|audit`)}
							{c.target}
						</Table.Cell>
						<Table.Cell class={[small, 'wrap-anywhere', !changeText(c) && 'max-md:hidden']}>
							{changeText(c)}
						</Table.Cell>
						{#if !which.project}
							<Table.Cell class={[small, 'wrap-anywhere', !c.project && 'max-md:hidden']}>
								{#if c.project}<span class="md:hidden">{t('In|before the name of a project')}</span>
									{c.project}{/if}
							</Table.Cell>
						{/if}
						<Table.Cell class={[cell, 'whitespace-nowrap max-md:col-span-1']}>
							{whoDid(c)}
							{#if c.address}<span class="text-muted-foreground">{c.address}</span>{/if}
						</Table.Cell>
						<Table.Cell class={[small, 'whitespace-nowrap tabular-nums max-md:col-span-1']}>
							{when(c.at)}
						</Table.Cell>
					</Table.Row>
				{/each}
			</ListBox>
			{#if changes.length >= limit}
				<div class="py-4 text-center">
					{#if limit < most}
						<Button variant="outline" onclick={() => (limit = most)}>{t('Show older ones')}</Button>
					{:else}
						<p class="text-sm text-muted-foreground">
							{t('These are the last {n}. For older ones, choose the day in Until.', { n: most })}
						</p>
					{/if}
				</div>
			{/if}
		{:else if changes}
			<Nothing
				title={query ? t('No change like this') : t('Nothing was changed yet')}
				text={query
					? t('Take the filters out, or choose other days.')
					: t('Each change of a file, a user, a password or a setting shows up here by itself.')}
			/>
		{:else if !error}
			<ListWaiting rows={8} />
		{/if}
	{/if}
</ListPage>
