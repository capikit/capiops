<script lang="ts">
	import { fleet } from '#lib/fleet.svelte.js';
	import { many } from '#lib/format.js';
	import { link } from '#lib/here.js';
	import type { Problem } from '#lib/types.js';

	/** Where a problem can be fixed, if it can be here. */
	function place(p: Problem) {
		if (p.file === 'hosts.yaml') return link(`/hosts/edit?line=${p.line}`);
		if (p.file === 'config.yaml') return link('/settings');
		const t = fleet.tasks?.findLast((t) => t.file === p.file && t.line <= p.line);
		return t && link(`/tasks/${encodeURIComponent(t.name || t.file)}?line=${p.line}`);
	}
</script>

{#if fleet.problems.length}
	<section class="mb-6 rounded-lg border bg-card p-1">
		<h2 class="px-3 pt-2 pb-1 text-sm font-medium">
			{many(fleet.problems.length, 'problem')} in the project
		</h2>
		<ul>
			{#each fleet.problems as p, i (i)}
				{const href = $derived(place(p))}
				<li>
					<svelte:element
						this={href ? 'a' : 'div'}
						{href}
						class="block rounded-md px-3 py-2 text-sm {href ? 'hover:bg-accent' : ''}"
					>
						<span class={p.warning ? 'text-warning' : 'text-destructive'}>{p.file}:{p.line}</span>
						<span class="wrap-anywhere">
							{p.message}{#if p.rule}<span class="text-muted-foreground">
									&nbsp;[{p.rule}]
								</span>{/if}
						</span>
					</svelte:element>
				</li>
			{/each}
		</ul>
	</section>
{/if}
