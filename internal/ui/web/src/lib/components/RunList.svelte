<script lang="ts">
	import { light, tint } from '#lib/fleet.svelte.js';
	import { link } from '#lib/here.js';
	import { ago, outcome, runBy, runName, took } from '#lib/format.js';
	import { commands } from '#lib/session.svelte.js';
	import type { Run } from '#lib/types.js';
	import { many, t } from '#lib/i18n/text.js';
	import ListBox, { cell, first, row, small } from './ListBox.svelte';
	import ListPart from './ListPart.svelte';
	import * as Table from '#lib/components/ui/table/index.js';
	import { Badge } from '#lib/components/ui/badge/index.js';

	// The executions as a table, with a name on each column as in every list.
	/** host says that only that one matters. */
	let {
		runs = [],
		days,
		host
	}: {
		runs?: Run[];
		/** The whole page is the list, and it is separated by day. */
		days?: { name: string; runs: Run[] }[];
		host?: string;
	} = $props();
	const parts = $derived(days ?? [{ name: '', runs }]);

	const capital = (s: string) => s[0].toUpperCase() + s.slice(1);
	function where(r: Run) {
		return r.hosts.length > 3
			? t('{hosts} and {n} more', {
					hosts: r.hosts.slice(0, 2).join(', '),
					n: r.hosts.length - 2
				})
			: r.hosts.join(', ');
	}
	function result(r: Run) {
		const all = outcome(r);
		const now = light(r, host);
		if (now === 'running' || now === 'missed' || now === 'stopped' || r.state === 'lost')
			return all.text;
		if (now === 'failed') return host ? t('Failed') : all.text;
		const of = (r.summary?.hosts ?? []).filter((h) => !host || h.host === host);
		const n = of.reduce((sum, h) => sum + h.changed, 0);
		if (n)
			return r.check
				? many(n, 'would change', 'would change|several')
				: many(n, 'changed', 'changed|several');
		const ran = r.check ? of.reduce((sum, h) => sum + h.ran, 0) : 0;
		return ran ? many(ran, 'would run', 'would run|several') : t('Worked');
	}
</script>

<ListBox
	label={t('Executions')}
	heads={[
		t('Name'),
		t('State'),
		...(host ? [] : [t('Hosts')]),
		[t('Who'), 'max-lg:hidden'],
		t('When'),
		[t('Took'), 'text-right max-lg:hidden']
	]}
>
	{#each parts as d (d.name + d.runs[0]?.id)}
		{#if d.name}<ListPart title={d.name} columns={host ? 5 : 6} />{/if}
		{#each d.runs as r (r.id)}
			{const command = $derived(r.task === 'exec')}
			<Table.Row class={row}>
				<Table.Cell class={[first, 'md:w-2/5 md:max-w-0']}>
					<div class="flex items-center gap-2.5">
						<a
							href={link(`/executions/${r.id}`)}
							class={[
								'truncate font-medium after:absolute after:inset-0 hover:underline',
								command && 'font-mono text-[13.5px]'
							]}
						>
							{commands.get(r.id) ?? runName(r)}
						</a>
						{#if r.check}<Badge variant="secondary">{t('check only')}</Badge>{/if}
					</div>
				</Table.Cell>
				<Table.Cell
					class={[
						cell,
						'whitespace-nowrap max-md:col-span-1 max-md:row-start-1 max-md:text-right',
						tint[light(r, host)]
					]}
				>
					{capital(result(r))}
				</Table.Cell>
				{#if !host}
					<Table.Cell
						class={[
							small,
							'truncate whitespace-nowrap max-md:col-span-1 max-md:max-w-full md:max-w-32 xl:max-w-56'
						]}
					>
						{where(r)}
					</Table.Cell>
				{/if}
				<Table.Cell class={[small, 'max-lg:hidden']}>{runBy(r) || t('you')}</Table.Cell>
				<Table.Cell
					class={[small, 'whitespace-nowrap', host ? '' : 'max-md:col-span-1 max-md:text-right']}
				>
					{ago(r.started)}
				</Table.Cell>
				<Table.Cell class={[small, 'text-right tabular-nums max-lg:hidden']}>
					{r.summary ? took(r.summary.took_ns) : ''}
				</Table.Cell>
			</Table.Row>
		{/each}
	{/each}
</ListBox>
