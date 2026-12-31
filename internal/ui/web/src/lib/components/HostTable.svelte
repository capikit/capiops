<script lang="ts">
	import SquareTerminal from '@lucide/svelte/icons/square-terminal';
	import Terminal from '@lucide/svelte/icons/terminal';
	import { condition, runsOf, type Condition } from '#lib/fleet.svelte.js';
	import { address, ago, diskUse, gb, silent } from '#lib/format.js';
	import { link } from '#lib/here.js';
	import { ask, isAdmin, session } from '#lib/session.svelte.js';
	import type { Host } from '#lib/types.js';
	import { Badge } from '#lib/components/ui/badge/index.js';
	import * as Table from '#lib/components/ui/table/index.js';
	import Disk from './Disk.svelte';
	import Lights from './Lights.svelte';
	import RowActions, { type RowAction } from './RowActions.svelte';
	import StateDot, { type Tone } from './StateDot.svelte';

	// The hosts with how the last execution went there and what it read.
	let {
		hosts,
		full = false
	}: {
		hosts: Host[];
		/** With the address, the groups, why it failed and a way to run there. */
		full?: boolean;
	} = $props();

	const tones: Record<Condition['light'], Tone> = {
		ok: 'off',
		unknown: 'off',
		failed: 'bad',
		running: 'busy'
	};
	function word(h: Host, c: Condition) {
		if (c.light !== 'failed')
			return { ok: 'Worked', running: 'Running', unknown: c.run ? 'Stopped' : 'Nothing ran yet' }[
				c.light
			];
		const end = c.run?.summary?.hosts.find((x) => x.host === h.name);
		return end && silent(end) ? 'No connection' : 'Failed';
	}
	const why = (c: Condition) =>
		full && c.light === 'failed' ? c.text.replace(/^Failed: /, '') : '';
	const system = (h: Host) => [h.facts?.os, h.facts?.os_version].filter(Boolean).join(' ');
	const actionsOf = (h: Host): RowAction[] => [
		// What is typed in a terminal cannot be approved before.
		...(h.protected
			? []
			: [{ label: 'Open terminal', icon: Terminal, run: () => (session.terminal = h.name) }]),
		{ label: 'Run a command', icon: SquareTerminal, run: () => ask({ hosts: [h.name] }) }
	];
	const page = (h: Host) => link(`/hosts/${encodeURIComponent(h.name)}`);
</script>

{#snippet run(h: Host)}
	<RowActions of="on {h.name}" actions={actionsOf(h)} />
{/snippet}

{#snippet groups(h: Host)}
	{#each h.groups as g (g)}<Badge variant="secondary">{g}</Badge>{/each}
{/snippet}

<ul class="divide-y overflow-hidden rounded-xl border bg-card sm:hidden">
	{#each hosts as h (h.name)}
		{const c = $derived(condition(h.name))}
		<li class="relative flex items-center gap-1 py-3 pr-2 pl-4 active:bg-muted/60">
			<div class={['min-w-0 flex-1', !(full && isAdmin()) && 'pr-2']}>
				<p class="flex items-center justify-between gap-3">
					<a class="truncate text-sm font-medium after:absolute after:inset-0" href={page(h)}>
						{h.name}
					</a>
					<span class="shrink-0">
						<StateDot tone={tones[c.light]} label={word(h, c)} />
						{#if c.run}
							<span class="ml-1 text-xs text-muted-foreground">{ago(c.run.started)}</span>
						{/if}
					</span>
				</p>
				{#if why(c)}
					<p class="mt-0.5 line-clamp-2 text-xs wrap-anywhere text-muted-foreground">{why(c)}</p>
				{/if}
				{#if full}
					<div class="mt-1 flex flex-wrap items-center gap-1.5">
						<span class="mr-1 max-w-full truncate font-mono text-xs text-muted-foreground">
							{address(h)}
						</span>
						{@render groups(h)}
					</div>
				{/if}
				<p class="mt-1 flex flex-wrap gap-x-3 text-xs text-muted-foreground">
					{#if system(h)}
						<span>{system(h)}</span><span>{gb(h.facts?.memory_mb)}</span>
						{#if diskUse(h) !== undefined}<span>{diskUse(h)}% of the disk</span>{/if}
					{/if}
				</p>
			</div>
			{#if full && isAdmin()}<div class="relative z-10">{@render run(h)}</div>{/if}
		</li>
	{/each}
</ul>
<div class="hidden overflow-x-auto rounded-xl border bg-card sm:block">
	<Table.Root class="text-[13px]">
		<Table.Header class="list-head">
			<Table.Row>
				<Table.Head class="px-4">Host</Table.Head>
				<Table.Head>Last time</Table.Head>
				{#if full}<Table.Head class="max-xl:hidden">Last 12</Table.Head>{/if}
				<Table.Head>System</Table.Head>
				<Table.Head class={full ? 'max-lg:hidden' : ''}>Memory</Table.Head>
				<Table.Head class="pr-4">Disk</Table.Head>
				{#if full && isAdmin()}
					<Table.Head class="w-0"><span class="sr-only">Actions</span></Table.Head>
				{/if}
			</Table.Row>
		</Table.Header>
		<Table.Body>
			{#each hosts as h (h.name)}
				{const c = $derived(condition(h.name))}
				<Table.Row class={full ? 'h-14' : 'h-11'}>
					<Table.Cell class={['px-4 font-medium', full ? 'max-w-64' : 'max-w-44']}>
						{#if full}
							<div class="flex items-center gap-2">
								<a class="touch-area relative truncate text-sm hover:underline" href={page(h)}>
									{h.name}
								</a>
								{@render groups(h)}
							</div>
							<span class="block truncate font-mono text-xs font-normal text-muted-foreground">
								{address(h)}
							</span>
						{:else}
							<a class="touch-area relative block truncate hover:underline" href={page(h)}>
								{h.name}
							</a>
						{/if}
					</Table.Cell>
					<Table.Cell class={full ? 'max-w-44 lg:max-w-60' : ''}>
						<StateDot tone={tones[c.light]} label={word(h, c)} />
						{#if c.run}
							<span class="ml-1.5 text-xs text-muted-foreground">{ago(c.run.started)}</span>
						{/if}
						{#if why(c)}
							<span class="block truncate text-xs text-muted-foreground" title={why(c)}>
								{why(c)}
							</span>
						{/if}
					</Table.Cell>
					{#if full}
						<Table.Cell class="max-xl:hidden">
							<Lights runs={runsOf(h.name)} host={h.name} />
						</Table.Cell>
					{/if}
					<Table.Cell class="text-muted-foreground">
						{system(h) || 'Not read yet'}
						{#if full && h.read}<span class="block text-xs">read {ago(h.read)}</span>{/if}
					</Table.Cell>
					<Table.Cell class={['text-muted-foreground tabular-nums', full && 'max-lg:hidden']}>
						{gb(h.facts?.memory_mb)}
					</Table.Cell>
					<Table.Cell class="pr-4"><Disk use={diskUse(h)} of="" /></Table.Cell>
					{#if full && isAdmin()}<Table.Cell class="pr-2 pl-0">{@render run(h)}</Table.Cell>{/if}
				</Table.Row>
			{/each}
		</Table.Body>
	</Table.Root>
</div>
