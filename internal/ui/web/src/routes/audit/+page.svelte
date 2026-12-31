<script lang="ts">
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { get, message } from '#lib/api.js';
	import { changeText, readWhich, toAsk, whoDid, writeWhich, type Which } from '#lib/audit.js';
	import { when } from '#lib/format.js';
	import { seesAudit, session } from '#lib/session.svelte.js';
	import type { Change, Project } from '#lib/types.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import { Label } from '#lib/components/ui/label/index.js';
	import * as Select from '#lib/components/ui/select/index.js';
	import Page from '#lib/components/Page.svelte';
	import Problem from '#lib/components/Problem.svelte';

	const step = 100;
	const most = 500; // of the API

	const which = $derived(readWhich(page.url.searchParams));
	const query = $derived(writeWhich(which));
	let limit = $state(step);
	let found = $state<{ query: string; changes: Change[] }>();
	let error = $state('');
	let projects = $state<string[]>([]);
	const changes = $derived(found?.query === query ? found.changes : undefined);

	$effect(() => {
		if (!session.me) return;
		if (!seesAudit()) {
			error = 'Only an admin sees the audit.';
			return;
		}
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
	<Problem text={error} />
	{#if seesAudit()}
		<div class="mb-5 grid grid-cols-2 gap-2 md:flex md:flex-wrap">
			<div class="space-y-1 md:w-48">
				<Label for="project">Project</Label>
				<Select.Root
					type="single"
					value={which.project}
					onValueChange={(project) => choose({ project })}
				>
					<Select.Trigger id="project" class="w-full">
						<span class="truncate">{which.project || 'All'}</span>
					</Select.Trigger>
					<Select.Content>
						{#each ['', ...named] as p (p)}
							<Select.Item value={p} class="min-h-10">{p || 'All'}</Select.Item>
						{/each}
					</Select.Content>
				</Select.Root>
			</div>
			{#if session.me?.central}
				<div class="space-y-1 md:w-40">
					<Label for="user">User</Label>
					<Input
						id="user"
						type="search"
						value={which.user}
						placeholder="All, or owner"
						autocapitalize="none"
						onchange={(e) => choose({ user: e.currentTarget.value.trim() })}
					/>
				</div>
			{/if}
			<div class="space-y-1">
				<Label for="since">Since</Label>
				<Input
					id="since"
					type="date"
					value={which.since}
					onchange={(e) => choose({ since: e.currentTarget.value })}
				/>
			</div>
			<div class="space-y-1">
				<Label for="until">Until</Label>
				<Input
					id="until"
					type="date"
					value={which.until}
					onchange={(e) => choose({ until: e.currentTarget.value })}
				/>
			</div>
		</div>
		{#if changes?.length}
			<ul class="divide-y rounded-lg border bg-card">
				{#each changes as c (c.id)}
					<li
						class="grid gap-x-4 gap-y-0.5 px-3 py-2.5 text-sm md:grid-cols-[8.5rem_11rem_minmax(0,1fr)]"
					>
						<span class="text-muted-foreground tabular-nums">{when(c.at)}</span>
						<span class="min-w-0 wrap-anywhere max-md:text-muted-foreground">
							{whoDid(c)}
							{#if c.address}
								<span class="text-xs text-muted-foreground md:block">{c.address}</span>
							{/if}
						</span>
						<span class="min-w-0 wrap-anywhere max-md:order-first">
							<span class="font-medium">{c.action} {c.target}</span>
							{#if c.project && c.project !== c.target}
								<span class="text-muted-foreground"> in {c.project}</span>
							{/if}
							{#if changeText(c)}
								<span class="block text-muted-foreground">{changeText(c)}</span>
							{/if}
						</span>
					</li>
				{/each}
			</ul>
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
			<div class="space-y-3 py-10 text-center">
				<p class="text-muted-foreground">
					{query ? 'No change like this.' : 'Nothing was changed yet.'}
				</p>
				{#if query}<Button variant="outline" onclick={clear}>Take the filters out</Button>{/if}
			</div>
		{/if}
	{/if}
</Page>
