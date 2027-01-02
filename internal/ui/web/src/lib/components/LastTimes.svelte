<script lang="ts">
	import { ago, many } from '#lib/format.js';
	import { link } from '#lib/here.js';
	import { t } from '#lib/i18n/text.js';
	import type { Cell, Times } from '#lib/overview.js';
	import * as Table from '#lib/components/ui/table/index.js';

	// Each task and how its last time was in each group. Only what needs a look has
	// a color. On a phone each task is a block, with the groups that it is for.
	let { times, partial = false }: { times: Times; partial?: boolean } = $props();

	function text(c: Cell) {
		if (c.state === 'ok') return ago(c.run!.started);
		if (c.state === 'running') return t('Running');
		if (c.state === 'waiting') return t('Waits for approval');
		if (c.state === 'never') return partial ? t('Not lately') : t('Not yet');
		if (c.mute) return t('No connection');
		return c.of > 1 ? many(c.n, 'failed', 'failed|several') : t('Failed');
	}
	const colors: Record<Cell['state'], string> = {
		none: 'max-md:hidden',
		never: 'text-muted-foreground',
		ok: '',
		running: 'bg-warning/15 font-medium text-warning',
		waiting: 'bg-warning/15 font-medium text-warning',
		failed: 'bg-destructive/15 font-medium text-destructive'
	};
	const head = 'h-10 px-3.5 text-[13.5px] font-normal text-muted-foreground';
	const line = 'md:border-r md:last:border-r-0';
	// The names stay in sight while the groups go to the side.
	const first = 'sticky left-0 z-10 bg-card';
</script>

<div class="overflow-hidden rounded-xl bg-card">
	<Table.Root class="text-[14.5px] max-md:block" aria-label={t('The last time of each task')}>
		<Table.Header class="max-md:hidden">
			<Table.Row class="hover:bg-transparent">
				<Table.Head class={[head, line, first, 'w-1/5']}>{t('Task')}</Table.Head>
				{#each times.columns as c (c)}<Table.Head class={[head, line]}>{c}</Table.Head>{/each}
			</Table.Row>
		</Table.Header>
		<Table.Body class="max-md:block">
			{#each times.rows as r (r.task)}
				<Table.Row
					class="h-[42px] hover:bg-transparent max-md:flex max-md:h-auto max-md:flex-wrap max-md:gap-1.5 max-md:px-4 max-md:py-3"
				>
					<th
						scope="row"
						class={[
							'max-w-64 px-3.5 text-left font-medium max-md:w-full max-md:max-w-none max-md:p-0',
							line,
							'md:sticky md:left-0 md:z-10 md:bg-card'
						]}
					>
						<a
							href={link(`/tasks/${encodeURIComponent(r.task)}`)}
							class="touch-area relative block truncate hover:underline"
						>
							{r.task}
						</a>
					</th>
					{#each r.cells as c, i (times.columns[i])}
						<Table.Cell
							class={[
								'relative px-3.5 first-letter:uppercase max-md:flex max-md:min-h-8 max-md:items-center max-md:rounded-md max-md:px-2.5 max-md:py-0 max-md:text-[13.5px]',
								line,
								colors[c.state],
								(c.state === 'ok' || c.state === 'never') && 'max-md:bg-background'
							]}
						>
							{#if c.state === 'none'}<span class="sr-only">{t('It is not for here')}</span>
							{:else}
								<span class="mr-1 md:hidden">{times.columns[i]}:</span>
								{#if c.run || c.approval}
									<a
										href={c.run
											? link(`/executions/${c.run.id}`)
											: link(`/approvals/${c.approval!.id}`)}
										class="inline-block whitespace-nowrap after:absolute after:inset-0 hover:underline md:first-letter:uppercase"
									>
										{text(c)}
									</a>
								{:else}{text(c)}{/if}
							{/if}
						</Table.Cell>
					{/each}
				</Table.Row>
			{/each}
		</Table.Body>
	</Table.Root>
</div>
