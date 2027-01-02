<script lang="ts">
	import ChevronDown from '@lucide/svelte/icons/chevron-down';
	import { counting, endWord, hasMore, noStart, type End } from '#lib/execution.js';
	import { colors, took, words } from '#lib/format.js';
	import type { Began, Event, Run, Status } from '#lib/types.js';
	import { many, t } from '#lib/i18n/text.js';
	import { said } from '#lib/i18n/said.js';
	import * as Collapsible from '#lib/components/ui/collapsible/index.js';
	import Output from './Output.svelte';
	import StateDot, { type Tone } from './StateDot.svelte';

	// An execution in one host: a line with all its steps, and each step inside.
	let {
		run,
		host,
		events,
		end,
		at,
		clock,
		open,
		onopen,
		alone = false,
		behind = true
	}: {
		run: Run;
		host: string;
		events: Event[];
		end: End;
		/** The step that it is at, and since when. */
		at?: Began & { at: number };
		clock: number;
		open: boolean;
		onopen: (open: boolean) => void;
		/** The only host: there is nothing to fold. */
		alone?: boolean;
		/** Show what was done behind each step, when it is known. */
		behind?: boolean;
	} = $props();

	const tones: Record<End, Tone> = {
		failed: 'bad',
		stopped: 'off',
		changed: 'changed',
		ok: 'off',
		running: 'busy',
		waiting: 'off',
		not_run: 'off'
	};
	const isCommand = $derived(run.task === 'exec');
	const word = $derived(words(run.check));
	const sum = $derived(run.summary?.hosts.find((h) => h.host === host));
	const reason = $derived(noStart(run, host, events));
	const only = $derived(isCommand ? events[0]?.result : undefined);
	const firstLine = $derived(only?.output?.trim().split('\n')[0] ?? '');
	const inside = $derived(hasMore(run, host, events, at));
	const unfolded = $derived(inside && (alone || open));

	const says = $derived.by(() => {
		if (end === 'failed') {
			const i = events.findIndex((e) => e.result?.status === 'failed');
			if (!isCommand && i >= 0) return t('failed at step {n}', { n: i + 1 });
			return run.state === 'lost' && !sum ? t('stopped halfway') : t('failed');
		}
		if (end === 'stopped' && run.steps > 1)
			return t('stopped at step {n}', { n: Math.min(events.length + 1, run.steps) });
		if (end === 'running' && run.steps > 1)
			return t('step {n} of {all}', {
				n: Math.min(events.length + 1, run.steps),
				all: run.steps
			});
		if (end === 'changed' && sum?.changed && !run.check)
			return many(sum.changed, 'changed', 'changed|several');
		return endWord(end, run.check);
	});
	const time = $derived(
		sum && !sum.not_run ? took(sum.took_ns) : at ? counting(clock - at.at) : ''
	);
	const dot = (s?: Status) => (s ? colors[s] : 'bg-destructive');
</script>

{#snippet head()}
	<span class="flex min-w-0 items-center gap-2.5">
		<StateDot tone={tones[end]} />
		<span class="truncate text-sm font-medium">{host}</span>
	</span>
	<span class="min-w-0 max-md:order-last max-md:col-span-full max-md:pl-[18px]">
		{#if reason}
			<span class="block text-sm wrap-anywhere text-destructive">{reason}</span>
		{:else if only}
			{#if !unfolded}
				<span
					class={[
						'block truncate text-muted-foreground',
						end === 'failed' || !firstLine ? 'text-sm' : 'font-mono text-xs'
					]}
				>
					{end === 'failed' ? said(only.detail ?? '') : firstLine || t('It wrote nothing')}
				</span>
			{/if}
		{:else if run.steps > 1 && (events.length || end === 'running' || end === 'waiting' || end === 'stopped')}
			<span class="flex max-w-md gap-1" aria-hidden="true">
				{#each { length: Math.max(run.steps, events.length) } as _, i (i)}
					<span
						class={[
							'h-1.5 flex-1 rounded-full transition-colors duration-(--motion)',
							i < events.length
								? dot(events[i].result?.status)
								: at && i === events.length
									? 'bg-warning motion-safe:animate-pulse'
									: 'bg-todo'
						]}
					></span>
				{/each}
			</span>
		{/if}
	</span>
	<span
		class={[
			'text-right text-[13px]',
			end === 'failed' ? 'font-medium text-destructive' : 'text-muted-foreground'
		]}
	>
		{says}
	</span>
	<span class="text-right text-xs text-muted-foreground tabular-nums max-md:hidden">{time}</span>
	<ChevronDown
		class={[
			'size-4 text-muted-foreground transition-transform duration-(--motion-fast)',
			unfolded && 'rotate-180',
			(!inside || alone) && 'invisible',
			alone && 'hidden'
		]}
		aria-hidden="true"
	/>
{/snippet}

{#snippet told(texts?: string[])}
	{#if texts && behind}
		<pre
			class="my-1.5 border-l-2 pl-3 font-mono text-xs leading-relaxed wrap-anywhere whitespace-pre-wrap text-muted-foreground">{texts.join(
				'\n'
			)}</pre>
	{/if}
{/snippet}

{#snippet steps()}
	<ol class="flex flex-col gap-3 px-4 pt-1 pb-4 md:pl-[34px]">
		{#each events as e (e.id)}
			{const r = $derived(e.result)}
			<li>
				{@render told(e.way)}
				{#if r}
					{#if !isCommand}
						<div class="flex items-baseline gap-3 text-sm">
							<span class="min-w-0 flex-1">
								<span class="flex items-baseline gap-2.5">
									<span class="size-2 shrink-0 rounded-full {dot(r.status)}" aria-hidden="true"
									></span>
									<span class="min-w-0">
										<span class={['wrap-anywhere', r.status === 'failed' && 'font-medium']}>
											{r.name}
										</span>
										{#if r.name !== r.module}
											<span class="ml-1.5 text-xs text-muted-foreground">{r.module}</span>
										{/if}
										{#if r.detail}
											<span
												class={[
													'block wrap-anywhere',
													r.status === 'failed' ? 'text-destructive' : 'text-muted-foreground'
												]}
											>
												{said(r.detail)}
											</span>
										{/if}
									</span>
								</span>
							</span>
							<span
								class={[
									'shrink-0 text-right text-[13px]',
									r.status === 'failed'
										? 'font-medium text-destructive'
										: r.status === 'changed'
											? 'font-medium'
											: 'text-muted-foreground'
								]}
							>
								{#if r.took_ns >= 1e9}
									<span class="mr-2 text-xs font-normal text-muted-foreground tabular-nums">
										{took(r.took_ns)}
									</span>
								{/if}{word[r.status]}
							</span>
						</div>
					{:else if r.status === 'failed'}
						<p class="text-sm text-destructive">{said(r.detail ?? '')}</p>
					{/if}
					<div class={isCommand ? '' : 'pl-[18px]'}>
						{@render told(e.trace)}
						{#if r.output?.trim()}
							<Output text={r.output} failed={r.status === 'failed'} />
						{:else if isCommand && !e.no_output}
							<p class="text-sm text-muted-foreground">{t('It ended without writing anything.')}</p>
						{/if}
					</div>
				{:else}
					<p class="text-sm wrap-anywhere text-destructive">{said(e.error ?? '')}</p>
				{/if}
			</li>
		{/each}
		{#if at}
			<li class="flex items-baseline gap-2.5 text-sm">
				<StateDot tone="busy" />
				<span class="min-w-0 flex-1 wrap-anywhere">
					{isCommand ? t('Running') : at.name}
					{#if !isCommand && at.name !== at.module}
						<span class="ml-1 text-xs text-muted-foreground">{at.module}</span>
					{/if}
					{#if at.doing}
						<span class="block text-xs text-muted-foreground">{at.doing}</span>
					{/if}
				</span>
				<span class="shrink-0 text-[13px] tabular-nums">{counting(clock - at.at)}</span>
			</li>
		{/if}
	</ol>
{/snippet}

{const cols =
	'grid min-h-12 w-full grid-cols-[minmax(0,1fr)_auto_auto] items-center gap-x-3 gap-y-1.5 px-4 py-2.5 text-left md:grid-cols-[minmax(0,11rem)_minmax(0,1fr)_minmax(7rem,auto)_4.5rem_auto]'}
<li id="host-{host}">
	{#if inside && !alone}
		<Collapsible.Root {open} onOpenChange={onopen}>
			<Collapsible.Trigger class={[cols, 'hover:bg-muted/60 focus-visible:-outline-offset-2']}>
				{@render head()}
			</Collapsible.Trigger>
			<Collapsible.Content>{@render steps()}</Collapsible.Content>
		</Collapsible.Root>
	{:else}
		<div class={cols}>{@render head()}</div>
		{#if inside}{@render steps()}{/if}
	{/if}
</li>
