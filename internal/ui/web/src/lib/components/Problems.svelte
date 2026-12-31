<script lang="ts">
	import ChevronRight from '@lucide/svelte/icons/chevron-right';
	import CircleAlert from '@lucide/svelte/icons/circle-alert';
	import TriangleAlert from '@lucide/svelte/icons/triangle-alert';
	import { fleet } from '#lib/fleet.svelte.js';
	import { many } from '#lib/format.js';
	import { placeOfProblem } from '#lib/problems.js';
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
	<section
		class={[
			'mb-6 rounded-xl border p-2',
			mistakes ? 'border-destructive/40 bg-destructive/5' : 'bg-card'
		]}
		aria-labelledby="problems"
	>
		<h2 id="problems" class="flex items-center gap-2 px-2 pt-2 pb-1.5 text-[15px] font-semibold">
			{#if mistakes}
				<CircleAlert class="size-4 text-destructive" aria-hidden="true" />
			{:else}
				<TriangleAlert class="size-4 text-warning" aria-hidden="true" />
			{/if}
			{mistakes
				? `${many(mistakes, 'mistake')} in the files`
				: `${many(list.length, 'warning')} in the files`}
		</h2>
		<ul>
			{#each all ? list : list.slice(0, FEW) as p, i (i)}
				{const href = $derived(placeOfProblem(p))}
				<li>
					<svelte:element
						this={href ? 'a' : 'div'}
						{href}
						class={[
							'flex min-h-11 items-center gap-3 rounded-lg px-2 py-2 text-sm',
							href && (mistakes ? 'hover:bg-destructive/10' : 'hover:bg-muted')
						]}
					>
						<span class="min-w-0 flex-1 pl-6">
							<span class="wrap-anywhere">{p.message}</span>
							<span class="block text-xs wrap-anywhere text-muted-foreground">
								{p.file}, line {p.line}{p.warning && mistakes ? ', a warning' : ''}{p.rule
									? ` (${p.rule})`
									: ''}
							</span>
						</span>
						{#if href}
							<ChevronRight class="size-4 shrink-0 text-muted-foreground" aria-hidden="true" />
						{/if}
					</svelte:element>
				</li>
			{/each}
		</ul>
		{#if list.length > FEW}
			<Button variant="ghost" size="sm" class="ml-6" onclick={() => (all = !all)}>
				{all ? 'Show fewer' : `Show ${list.length - FEW} more`}
			</Button>
		{/if}
	</section>
{/if}
