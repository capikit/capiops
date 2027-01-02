<script lang="ts">
	import SquareTerminal from '@lucide/svelte/icons/square-terminal';
	import Terminal from '@lucide/svelte/icons/terminal';
	import { condition, type Condition } from '#lib/fleet.svelte.js';
	import { address, ago, diskUse, gb, os, silent } from '#lib/format.js';
	import { link } from '#lib/here.js';
	import { t } from '#lib/i18n/text.js';
	import { ask, isAdmin, session } from '#lib/session.svelte.js';
	import type { Host } from '#lib/types.js';
	import * as Table from '#lib/components/ui/table/index.js';
	import Disk from './Disk.svelte';
	import RowActions, { type RowAction } from './RowActions.svelte';

	// The hosts, in parts when they have a title: how the last execution went there
	// and what it read. On a phone each one is a block.
	let { parts }: { parts: { title?: string; hosts: Host[] }[] } = $props();

	const tone: Record<Condition['light'], string> = {
		ok: '',
		unknown: 'text-muted-foreground',
		failed: 'font-medium text-destructive',
		running: 'font-medium text-warning'
	};
	function word(h: Host, c: Condition) {
		if (c.light !== 'failed')
			return {
				ok: t('Worked'),
				running: t('Running'),
				unknown: c.run ? t('Stopped') : t('Nothing ran yet')
			}[c.light];
		const end = c.run?.summary?.hosts.find((x) => x.host === h.name);
		return end && silent(end) ? t('No connection') : t('Failed');
	}
	const actionsOf = (h: Host): RowAction[] => [
		// What is typed in a terminal cannot be approved before.
		...(h.protected
			? []
			: [{ label: t('Open terminal'), icon: Terminal, run: () => (session.terminal = h.name) }]),
		{ label: t('Run a command'), icon: SquareTerminal, run: () => ask({ hosts: [h.name] }) }
	];
	const head = 'h-10 px-4 text-[13.5px] font-normal text-muted-foreground';
	const cell = 'px-4 max-md:p-0';
</script>

<div class="overflow-hidden rounded-xl bg-card">
	<Table.Root class="text-[14.5px] max-md:block" aria-label={t('Hosts')}>
		<Table.Header class="max-md:hidden">
			<Table.Row class="hover:bg-transparent">
				<Table.Head class={head}>{t('Host')}</Table.Head>
				<Table.Head class={head}>{t('Address')}</Table.Head>
				<Table.Head class={head}>{t('Last execution')}</Table.Head>
				<Table.Head class={[head, 'max-xl:hidden']}>{t('System')}</Table.Head>
				<Table.Head class={[head, 'max-[1400px]:hidden']}>{t('Memory')}</Table.Head>
				<Table.Head class={[head, 'max-xl:hidden']}>{t('Disk')}</Table.Head>
				{#if isAdmin()}
					<Table.Head class="w-0"><span class="sr-only">{t('Actions')}</span></Table.Head>
				{/if}
			</Table.Row>
		</Table.Header>
		{#each parts as part (part.title ?? '')}
			<Table.Body class="border-b last:border-b-0 max-md:block">
				{#if part.title}
					<Table.Row class="bg-muted hover:bg-muted max-md:block">
						<th
							scope="rowgroup"
							colspan={isAdmin() ? 7 : 6}
							class="h-[38px] px-4 text-left font-medium max-md:flex max-md:items-center"
						>
							{part.title}
						</th>
					</Table.Row>
				{/if}
				{#each part.hosts as h (h.name)}
					{const c = $derived(condition(h.name))}
					<Table.Row
						class="h-12 max-md:relative max-md:grid max-md:h-auto max-md:grid-cols-[minmax(0,1fr)_auto] max-md:gap-x-2 max-md:gap-y-0.5 max-md:py-3 max-md:pr-2 max-md:pl-4"
					>
						<Table.Cell class={[cell, 'max-w-60']}>
							<a
								class="touch-area relative block truncate font-medium hover:underline max-md:static max-md:after:absolute max-md:after:inset-0"
								href={link(`/hosts/${encodeURIComponent(h.name)}`)}
							>
								{h.name}
							</a>
						</Table.Cell>
						<Table.Cell
							class={[cell, 'max-w-44 truncate text-muted-foreground max-md:row-start-3']}
							title={address(h)}
						>
							{address(h)}
						</Table.Cell>
						<Table.Cell
							class={[cell, 'whitespace-normal max-md:row-start-2 md:w-2/5']}
							title={c.why}
						>
							<span class="line-clamp-2 leading-5 wrap-anywhere">
								<span class={tone[c.light]}>{word(h, c)}</span>
								{#if c.run}<span class="text-muted-foreground">
										{c.why ? c.why + ', ' : ''}<span class="whitespace-nowrap">
											{ago(c.run.started)}
										</span>
									</span>{/if}
							</span>
						</Table.Cell>
						<Table.Cell class={[cell, 'max-xl:hidden']}>
							{#if os(h)}{os(h)}{:else}<span class="text-muted-foreground">
									{t('Not read yet')}
								</span>{/if}
						</Table.Cell>
						<Table.Cell class={[cell, 'tabular-nums max-[1400px]:hidden']}>
							{gb(h.facts?.memory_mb)}
						</Table.Cell>
						<Table.Cell class={[cell, 'max-xl:hidden']}><Disk use={diskUse(h)} of="" /></Table.Cell>
						{#if isAdmin()}
							<Table.Cell
								class="py-0 pr-3 pl-0 max-md:relative max-md:z-10 max-md:col-start-2 max-md:row-span-3 max-md:row-start-1 max-md:self-center max-md:p-0"
							>
								<RowActions of={t('on {name}', { name: h.name })} actions={actionsOf(h)} />
							</Table.Cell>
						{/if}
					</Table.Row>
				{/each}
			</Table.Body>
		{/each}
	</Table.Root>
</div>
