<script lang="ts">
	import { condition, type Condition } from '#lib/fleet.svelte.js';
	import { ago, diskUse, gb, silent } from '#lib/format.js';
	import { link } from '#lib/here.js';
	import type { Host } from '#lib/types.js';
	import * as Item from '#lib/components/ui/item/index.js';
	import * as Table from '#lib/components/ui/table/index.js';
	import Disk from './Disk.svelte';
	import StateDot, { type Tone } from './StateDot.svelte';

	// The hosts with how the last execution went there and what it read.
	let { hosts }: { hosts: Host[] } = $props();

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
		return end && silent(end) ? 'No answer' : 'Failed';
	}
	const system = (h: Host) => [h.facts?.os, h.facts?.os_version].filter(Boolean).join(' ');
	const page = (h: Host) => link(`/hosts/${encodeURIComponent(h.name)}`);
</script>

<Item.Group class="gap-0! rounded-xl border bg-card sm:hidden">
	{#each hosts as h, i (h.name)}
		{const c = $derived(condition(h.name))}
		{#if i > 0}<Item.Separator class="my-0" />{/if}
		<Item.Root size="sm" class="relative">
			<Item.Content class="min-w-0">
				<Item.Title class="w-full justify-between gap-3">
					<a class="truncate after:absolute after:inset-0" href={page(h)}>{h.name}</a>
					<StateDot tone={tones[c.light]} label={word(h, c)} />
				</Item.Title>
				<Item.Description class="flex flex-wrap gap-x-4 text-xs">
					{#if system(h)}
						<span>{system(h)}</span><span>{gb(h.facts?.memory_mb)}</span>
						{#if diskUse(h) !== undefined}<span>{diskUse(h)}% of the disk</span>{/if}
					{/if}
					{#if c.run}<span class="ml-auto">{ago(c.run.started)}</span>{/if}
				</Item.Description>
			</Item.Content>
		</Item.Root>
	{/each}
</Item.Group>
<div class="hidden overflow-x-auto rounded-xl border bg-card sm:block">
	<Table.Root class="text-[13px]">
		<Table.Header class="list-head">
			<Table.Row>
				<Table.Head class="px-4">Host</Table.Head>
				<Table.Head>Last time</Table.Head>
				<Table.Head>System</Table.Head>
				<Table.Head>Memory</Table.Head>
				<Table.Head class="pr-4">Disk</Table.Head>
			</Table.Row>
		</Table.Header>
		<Table.Body>
			{#each hosts as h (h.name)}
				{const c = $derived(condition(h.name))}
				<Table.Row class="h-11">
					<Table.Cell class="max-w-44 px-4 font-medium">
						<a class="touch-area relative block truncate hover:underline" href={page(h)}>
							{h.name}
						</a>
					</Table.Cell>
					<Table.Cell>
						<StateDot tone={tones[c.light]} label={word(h, c)} />
						{#if c.run}
							<span class="ml-1.5 text-xs text-muted-foreground">{ago(c.run.started)}</span>
						{/if}
					</Table.Cell>
					<Table.Cell class="text-muted-foreground">{system(h) || 'Not read yet'}</Table.Cell>
					<Table.Cell class="text-muted-foreground tabular-nums">
						{gb(h.facts?.memory_mb)}
					</Table.Cell>
					<Table.Cell class="pr-4"><Disk use={diskUse(h)} of="" /></Table.Cell>
				</Table.Row>
			{/each}
		</Table.Body>
	</Table.Root>
</div>
