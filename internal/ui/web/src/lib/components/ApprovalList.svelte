<script lang="ts">
	import { askedBy, stateOf, whatOf } from '#lib/approval.js';
	import { ago } from '#lib/format.js';
	import { link } from '#lib/here.js';
	import { called } from '#lib/people.js';
	import { names, until } from '#lib/overview.js';
	import type { Approval } from '#lib/types.js';
	import { t } from '#lib/i18n/text.js';
	import ListBox, { cell, first, row, small, title } from './ListBox.svelte';
	import ListPart from './ListPart.svelte';
	import * as Table from '#lib/components/ui/table/index.js';

	// What waits for a person, and then what had its answer.
	let { parts }: { parts: { title: string; all: Approval[] }[] } = $props();

	const capital = (s: string) => s[0].toUpperCase() + s.slice(1);
	const answer = (a: Approval) =>
		a.state === 'approved'
			? a.decided_by
				? t('Approved by {name}', { name: called(a.decided_by) })
				: t('Approved by the owner')
			: a.state === 'refused'
				? a.decided_by
					? t('Refused by {name}', { name: called(a.decided_by) })
					: t('Refused by the owner')
				: capital(stateOf(a));
</script>

<ListBox
	label={t('Approvals')}
	heads={[
		t('What was asked'),
		t('Who and where'),
		[t('Why'), 'max-lg:hidden'],
		t('State'),
		t('When')
	]}
>
	{#each parts as part (part.title)}
		<ListPart title={part.title} columns={5} />
		{#each part.all as a (a.id)}
			{const waits = $derived(a.state === 'waiting')}
			<Table.Row class={row}>
				<Table.Cell class={[first, 'md:w-1/4']}>
					<a
						href={link(`/approvals/${a.id}`)}
						class={[
							title,
							'line-clamp-2 after:absolute after:inset-0 hover:underline',
							a.task === 'exec' && 'font-mono text-[13.5px]'
						]}
					>
						{whatOf(a)}
					</a>
				</Table.Cell>
				<Table.Cell class={[small, 'wrap-anywhere']}>
					{waits
						? t('{who} wants to run it on {hosts}', { who: askedBy(a), hosts: names(a.hosts) })
						: t('{who} asked on {hosts}', { who: askedBy(a), hosts: names(a.hosts) })}
				</Table.Cell>
				<Table.Cell class={[small, 'max-lg:hidden']}>
					<span class="line-clamp-2 wrap-anywhere">{a.reason ?? ''}</span>
				</Table.Cell>
				<Table.Cell
					class={[cell, 'whitespace-nowrap max-md:col-span-1', waits && 'font-medium text-warning']}
				>
					{waits ? t('Ends {when}', { when: until(a.until) }) : answer(a)}
				</Table.Cell>
				<Table.Cell class={[small, 'whitespace-nowrap max-md:col-span-1 max-md:text-right']}>
					{ago(a.decided ?? a.asked)}
				</Table.Cell>
			</Table.Row>
		{/each}
	{/each}
</ListBox>
