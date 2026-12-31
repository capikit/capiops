<script lang="ts">
	import ChevronRight from '@lucide/svelte/icons/chevron-right';
	import ShieldCheck from '@lucide/svelte/icons/shield-check';
	import { askedBy, stateOf, whatOf } from '#lib/approval.js';
	import { ago } from '#lib/format.js';
	import { link } from '#lib/here.js';
	import { names, until } from '#lib/overview.js';
	import type { Approval } from '#lib/types.js';

	let { all }: { all: Approval[] } = $props();

	const capital = (s: string) => s[0].toUpperCase() + s.slice(1);
	const answer = (a: Approval) =>
		capital(stateOf(a)) +
		(['approved', 'refused'].includes(a.state) ? ` by ${a.decided_by || 'the owner'}` : '');
</script>

<ul class="divide-y overflow-hidden rounded-xl border bg-card">
	{#each all as a (a.id)}
		{const waits = $derived(a.state === 'waiting')}
		<li>
			<a
				href={link(`/approvals/${a.id}`)}
				class="flex min-h-14 items-center gap-3 px-4 py-2.5 hover:bg-muted/60"
			>
				<ShieldCheck
					class={['size-4 shrink-0', waits ? 'text-warning' : 'text-muted-foreground']}
					aria-hidden="true"
				/>
				<span class="min-w-0 flex-1">
					<span class="line-clamp-2 text-sm font-medium wrap-anywhere">{whatOf(a)}</span>
					<span class="line-clamp-2 text-xs wrap-anywhere text-muted-foreground">
						{askedBy(a)}
						{waits ? 'wants to run it' : 'asked'} on {names(a.hosts)}{a.reason
							? `: ${a.reason}`
							: ''}
					</span>
				</span>
				<span class="max-w-[35%] shrink-0 text-right text-xs">
					<span class="block font-medium wrap-anywhere">
						{waits ? `Ends ${until(a.until)}` : answer(a)}
					</span>
					<span class="block text-muted-foreground">{ago(a.decided ?? a.asked)}</span>
				</span>
				<ChevronRight class="size-4 shrink-0 text-muted-foreground" aria-hidden="true" />
			</a>
		</li>
	{/each}
</ul>
