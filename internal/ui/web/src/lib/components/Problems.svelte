<script lang="ts">
	import ChevronRight from '@lucide/svelte/icons/chevron-right';
	import { fleet } from '#lib/fleet.svelte.js';
	import { many } from '#lib/format.js';
	import { t } from '#lib/i18n/text.js';
	import { said } from '#lib/i18n/said.js';
	import { placeOfProblem } from '#lib/problems.js';
	import Section from './Section.svelte';
	import { box } from './ListBox.svelte';
	import { Button } from '#lib/components/ui/button/index.js';

	// The mistakes first: with a warning everything still runs.
	const FEW = 5;
	const list = $derived(
		[...fleet.problems].sort((a, b) => Number(!!a.warning) - Number(!!b.warning))
	);
	const mistakes = $derived(list.filter((p) => !p.warning).length);
	let all = $state(false);
</script>

{#if list.length}
	<div class="mb-8">
		<Section
			title={t('{many} in the files', {
				many: mistakes ? many(mistakes, 'mistake') : many(list.length, 'warning')
			})}
		>
			<ul class="divide-y text-[14.5px] {box}">
				{#each all ? list : list.slice(0, FEW) as p, i (i)}
					{const href = $derived(placeOfProblem(p))}
					<li>
						<svelte:element
							this={href ? 'a' : 'div'}
							{href}
							class={[
								'grid min-h-12 grid-cols-[8px_minmax(0,1fr)_1rem] items-center gap-x-3.5 px-4 py-2.5 md:grid-cols-[8px_minmax(0,1.6fr)_minmax(0,1fr)_1rem]',
								href && 'hover:bg-muted'
							]}
						>
							<span
								class={['size-2 rounded-full', p.warning ? 'bg-warning' : 'bg-destructive']}
								aria-hidden="true"
							></span>
							<span class="wrap-anywhere">{said(p.message)}</span>
							<span class="wrap-anywhere text-muted-foreground max-md:col-start-2">
								{p.warning && mistakes
									? t('{file}, line {line}, a warning', { file: p.file, line: p.line })
									: t('{file}, line {line}', { file: p.file, line: p.line })}{p.rule
									? ` (${p.rule})`
									: ''}
							</span>
							<span class="max-md:col-start-3 max-md:row-span-2 max-md:row-start-1">
								{#if href}<ChevronRight
										class="size-4 text-muted-foreground"
										aria-hidden="true"
									/>{/if}
							</span>
						</svelte:element>
					</li>
				{/each}
			</ul>
			{#if list.length > FEW}
				<Button variant="ghost" class="mt-2" onclick={() => (all = !all)}>
					{all ? t('Show fewer') : t('Show {n} more', { n: list.length - FEW })}
				</Button>
			{/if}
		</Section>
	</div>
{/if}
