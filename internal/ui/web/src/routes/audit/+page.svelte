<script lang="ts">
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import ScrollText from '@lucide/svelte/icons/scroll-text';
	import { get, message } from '#lib/api.js';
	import { changeText, readWhich, toAsk, whoDid, writeWhich, type Which } from '#lib/audit.js';
	import { when } from '#lib/format.js';
	import { seesAudit, session } from '#lib/session.svelte.js';
	import type { Change, Project } from '#lib/types.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import * as Select from '#lib/components/ui/select/index.js';
	import * as Table from '#lib/components/ui/table/index.js';
	import Blank from '#lib/components/Blank.svelte';
	import FormField from '#lib/components/FormField.svelte';
	import ListBox, { cell, row, small } from '#lib/components/ListBox.svelte';
	import ListWaiting from '#lib/components/ListWaiting.svelte';
	import LoadFailed from '#lib/components/LoadFailed.svelte';
	import Page from '#lib/components/Page.svelte';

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
	const clear = () => choose({ project: '', user: '', since: '', until: '' });
</script>

<Page
	title="Audit"
	about="Who changed what, when and from where. What ran on the hosts is in the executions of each project."
>
	{#if !seesAudit()}
		<Blank icon={ScrollText} title="Only an admin sees the audit" />
	{:else}
		<LoadFailed text={error} retry={() => again++} class="mb-6" />
		<div class="mb-6 grid grid-cols-2 items-end gap-3 md:flex md:flex-wrap" role="search">
			<div class="md:w-48">
				<FormField id="project" label="Project">
					{#snippet children(p)}
						<Select.Root
							type="single"
							value={which.project}
							onValueChange={(project) => choose({ project })}
						>
							<Select.Trigger {...p} class="w-full">
								<span class="truncate">{which.project || 'All'}</span>
							</Select.Trigger>
							<Select.Content class="max-h-72">
								<Select.Group>
									{#each ['', ...named] as x (x)}
										<Select.Item value={x} class="min-h-10">{x || 'All'}</Select.Item>
									{/each}
								</Select.Group>
							</Select.Content>
						</Select.Root>
					{/snippet}
				</FormField>
			</div>
			{#if session.me?.central}
				<div class="md:w-40">
					<FormField id="user" label="User">
						{#snippet children(p)}
							<Input
								{...p}
								type="search"
								value={which.user}
								placeholder="All, or owner"
								autocapitalize="none"
								onchange={(e) => choose({ user: e.currentTarget.value.trim() })}
							/>
						{/snippet}
					</FormField>
				</div>
			{/if}
			<div>
				<FormField id="since" label="Since">
					{#snippet children(p)}
						<Input
							{...p}
							type="date"
							value={which.since}
							onchange={(e) => choose({ since: e.currentTarget.value })}
						/>
					{/snippet}
				</FormField>
			</div>
			<div>
				<FormField id="until" label="Until">
					{#snippet children(p)}
						<Input
							{...p}
							type="date"
							value={which.until}
							onchange={(e) => choose({ until: e.currentTarget.value })}
						/>
					{/snippet}
				</FormField>
			</div>
			{#if query}
				<Button variant="ghost" class="max-md:col-span-2" onclick={clear}>
					Take the filters out
				</Button>
			{/if}
		</div>
		{#if changes?.length}
			<ListBox label="Changes" heads={['What', 'Project', 'Who', 'When']}>
				{#each changes as c (c.id)}
					<Table.Row class={row}>
						<Table.Cell class="{cell} md:py-2.5">
							<span class="text-sm font-medium wrap-anywhere">{c.action} {c.target}</span>
							{#if changeText(c)}
								<span class="block text-xs wrap-anywhere text-muted-foreground">
									{changeText(c)}
								</span>
							{/if}
						</Table.Cell>
						<Table.Cell class="{small} wrap-anywhere md:w-40 {c.project ? '' : 'max-md:hidden'}">
							{#if c.project}<span class="md:hidden">In</span> {c.project}{/if}
						</Table.Cell>
						<Table.Cell class="{cell} wrap-anywhere max-md:col-span-1 max-md:text-xs md:w-44">
							{whoDid(c)}
							{#if c.address}
								<span class="text-xs text-muted-foreground max-md:ml-1.5 md:block">
									{c.address}
								</span>
							{/if}
						</Table.Cell>
						<Table.Cell class="{small} whitespace-nowrap tabular-nums max-md:col-span-1 md:w-36">
							{when(c.at)}
						</Table.Cell>
					</Table.Row>
				{/each}
			</ListBox>
			{#if changes.length >= limit}
				<div class="py-4 text-center">
					{#if limit < most}
						<Button variant="outline" onclick={() => (limit = most)}>Show older ones</Button>
					{:else}
						<p class="text-sm text-muted-foreground">
							These are the last {most}. For older ones, choose the day in Until.
						</p>
					{/if}
				</div>
			{/if}
		{:else if changes}
			<Blank
				icon={ScrollText}
				title={query ? 'No change like this' : 'Nothing was changed yet'}
				text={query
					? 'Take the filters out, or choose other days.'
					: 'Each change of a file, a user, a password or a setting shows up here by itself.'}
			/>
		{:else if !error}
			<ListWaiting rows={8} />
		{/if}
	{/if}
</Page>
