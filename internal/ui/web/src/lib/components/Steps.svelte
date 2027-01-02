<script lang="ts">
	import ChevronRight from '@lucide/svelte/icons/chevron-right';
	import type { Step } from '#lib/types.js';
	import { t } from '#lib/i18n/text.js';
	import ModuleIcon from './ModuleIcon.svelte';

	let { steps, onpick }: { steps: Step[]; onpick: (s: Step) => void } = $props();
</script>

{#snippet note(before: string, code = '')}
	<span class="block text-xs wrap-anywhere text-muted-foreground">
		{before}
		{#if code}<code class="text-foreground">{code}</code>{/if}
	</span>
{/snippet}

<ol class="divide-y overflow-hidden rounded-xl bg-card">
	{#each steps as s, i (s.line)}
		<li>
			<button
				type="button"
				onclick={() => onpick(s)}
				title={t('Line {n}', { n: s.line })}
				class="flex min-h-14 w-full items-center gap-3 px-4 py-2.5 text-left hover:bg-muted/60"
			>
				<span
					class="w-4 shrink-0 self-start pt-0.5 text-right text-xs text-muted-foreground tabular-nums"
				>
					{i + 1}
				</span>
				<span class="min-w-0 flex-1 space-y-0.5">
					<span class="block text-sm font-medium wrap-anywhere">
						{s.name || s.about || s.module}
					</span>
					<span class="flex items-center gap-1.5 text-xs text-muted-foreground">
						<ModuleIcon module={s.module} class="size-3.5 shrink-0" />
						<span class="shrink-0">{s.module}{s.state ? `, ${s.state}` : ''}</span>
						{#if s.name && s.about}<code class="min-w-0 truncate">{s.about}</code>{/if}
					</span>
					{#if s.for}{@render note(t('Once for each'), s.for)}{/if}
					{#if s.if}{@render note(t('Only if'), s.if)}{/if}
					{#if s.if_changed?.length}
						{@render note(t('Only if this changed:'), s.if_changed.join(', '))}
					{/if}
					{#if s.save_as}{@render note(t('Keeps the answer in'), `saved.${s.save_as}`)}{/if}
					{#if s.time_limit}{@render note(t('Stopped if it does not end in'), s.time_limit)}{/if}
					{#if s.always}{@render note(t('Even if a step before it failed'))}{/if}
					{#if s.here}
						{@render note(
							s.once
								? t('Where capiops runs, one time only')
								: t('Where capiops runs, not on the host')
						)}
					{/if}
				</span>
				<ChevronRight class="size-4 shrink-0 text-muted-foreground" aria-hidden="true" />
			</button>
		</li>
	{:else}
		<li class="px-4 py-5 text-sm text-muted-foreground">{t('This task has no steps yet.')}</li>
	{/each}
</ol>
