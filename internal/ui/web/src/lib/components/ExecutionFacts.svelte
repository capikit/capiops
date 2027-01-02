<script lang="ts">
	import { cut } from '#lib/audit.js';
	import { counting, endWord, ends, type End } from '#lib/execution.js';
	import { ago, runBy, took, when } from '#lib/format.js';
	import { link } from '#lib/here.js';
	import { keepsVault, session } from '#lib/session.svelte.js';
	import type { Run } from '#lib/types.js';
	import { t } from '#lib/i18n/text.js';

	// How an execution is in all its hosts, in one bar, and then who, when, how
	// long and with which files. A part of the bar also chooses its hosts.
	let {
		run,
		n,
		clock,
		only = $bindable()
	}: { run: Run; n: Record<End, number>; clock: number; only?: End } = $props();

	const colors: Record<End, string> = {
		failed: 'bg-destructive',
		stopped: 'bg-done',
		changed: 'bg-changed',
		ok: 'bg-done',
		running: 'bg-warning motion-safe:animate-pulse',
		waiting: 'bg-todo',
		not_run: 'bg-done/40'
	};
	const parts = $derived(ends.filter((e) => n[e]));
	const by = $derived(runBy(run) || t('the owner'));
	let every = $state(false);
	const files = $derived(run.files ?? []);
	const FEW = 2;
</script>

<div class="rounded-xl bg-card">
	{#if run.hosts.length > 1 && run.state !== 'missed'}
		<div class="border-b p-4">
			<div class="flex h-2 gap-0.5 overflow-hidden rounded-full" aria-hidden="true">
				{#each ends as e (e)}
					<span
						class={['transition-[flex-grow] duration-(--motion)', colors[e], !n[e] && '-ml-0.5']}
						style:flex-grow={n[e]}
						style:min-width={n[e] ? '6px' : '0'}
					></span>
				{/each}
			</div>
			<div
				class="mt-3 -mb-1 -ml-2.5 flex flex-wrap gap-1"
				role="group"
				aria-label={t('Show only the hosts')}
			>
				{#each parts as e (e)}
					<button
						type="button"
						aria-pressed={only === e}
						onclick={() => (only = only === e ? undefined : e)}
						class="flex min-h-8 items-center gap-2 rounded-md px-2.5 text-sm hover:bg-accent aria-pressed:bg-accent pointer-coarse:min-h-10"
					>
						<span class={['size-2 rounded-full', colors[e]]} aria-hidden="true"></span>
						<span>
							<span class="font-semibold tabular-nums">{n[e]}</span>
							{endWord(e, run.check, n[e])}
						</span>
					</button>
				{/each}
			</div>
		</div>
	{/if}
	<dl
		class="flex flex-wrap gap-x-8 gap-y-3 p-4 text-sm *:min-w-0 [&_dd]:wrap-anywhere [&_dt]:text-xs [&_dt]:text-muted-foreground"
	>
		<div>
			<dt>{run.state === 'missed' ? t('It was for') : t('Started')}</dt>
			<dd>{when(run.started)} <span class="text-muted-foreground">{ago(run.started)}</span></dd>
		</div>
		{#if run.state === 'running'}
			<div>
				<dt>{t('Running for')}</dt>
				<dd class="tabular-nums">{counting(clock - Date.parse(run.started))}</dd>
			</div>
		{:else if run.summary}
			<div>
				<dt>{t('Took')}</dt>
				<dd class="tabular-nums">{took(run.summary.took_ns)}</dd>
			</div>
		{/if}
		{#if by}<div>
				<dt>{t('Started by')}</dt>
				<dd>{by}</dd>
			</div>{/if}
		{#if run.approval}
			<div>
				<dt>{t('Approved by')}</dt>
				<dd>
					{run.approved_by || t('the owner')},
					<a
						href={link(`/approvals/${run.approval}`)}
						class="touch-area relative underline underline-offset-4"
					>
						{t('request {id}', { id: run.approval })}
					</a>
				</dd>
			</div>
		{/if}
		{#if run.task !== 'exec'}
			<div>
				<dt>{t('Task')}</dt>
				<dd>
					<a
						href={link(`/tasks/${encodeURIComponent(run.task)}`)}
						class="touch-area relative underline underline-offset-4"
					>
						{run.task}
					</a>
				</dd>
			</div>
		{/if}
		{#if run.secrets?.length}
			<div>
				<dt>{t('Used from the vault')}</dt>
				<dd class="flex flex-wrap gap-x-3">
					{#each run.secrets as s (s)}
						{#if keepsVault()}
							<a
								href={link(`/vault/${encodeURIComponent(s)}`)}
								class="touch-area relative underline underline-offset-4"
							>
								{s}
							</a>
						{:else}<span>{s}</span>{/if}
					{/each}
				</dd>
			</div>
		{/if}
		{#if files.length}
			<div>
				<dt>{t('Version of the files')}</dt>
				<dd>
					{#each every ? files : files.slice(0, FEW) as f (f.file + f.mark)}
						<span class="mr-3 inline-block">
							{f.file}
							<code class="text-xs text-muted-foreground" title={f.mark}>{cut(f.mark)}</code>
						</span>
					{/each}
					{#if files.length > FEW}
						<button
							type="button"
							class="touch-area relative text-muted-foreground underline underline-offset-4 hover:text-foreground"
							onclick={() => (every = !every)}
						>
							{every ? t('Show fewer') : t('and {n} more', { n: files.length - FEW })}
						</button>
					{/if}
				</dd>
			</div>
		{/if}
	</dl>
</div>
