<script lang="ts">
	import { askedBy, stateOf, whatOf } from '#lib/approval.js';
	import { ago } from '#lib/format.js';
	import { link } from '#lib/here.js';
	import type { Approval } from '#lib/types.js';

	let { all }: { all: Approval[] } = $props();
</script>

<ul class="divide-y overflow-hidden rounded-xl border bg-card">
	{#each all as a (a.id)}
		<li>
			<a
				href={link(`/approvals/${a.id}`)}
				class="flex min-h-14 items-center gap-3 px-4 py-2.5 hover:bg-muted/60"
			>
				<span class="min-w-0 flex-1">
					<span class="block truncate font-medium">{whatOf(a)}</span>
					<span class="block truncate text-sm text-muted-foreground">
						On {a.hosts.length > 3
							? `${a.hosts.slice(0, 2).join(', ')} and ${a.hosts.length - 2} more`
							: a.hosts.join(', ')}, by {askedBy(a)}
					</span>
				</span>
				<span class="shrink-0 text-right text-sm">
					<span
						class={a.state === 'waiting' ? 'font-medium text-changed' : 'text-muted-foreground'}
					>
						{stateOf(a)}
					</span>
					<span class="block text-muted-foreground">{ago(a.asked)}</span>
				</span>
			</a>
		</li>
	{/each}
</ul>
