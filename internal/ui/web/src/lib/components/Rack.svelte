<script lang="ts">
	import SquareTerminal from '@lucide/svelte/icons/square-terminal';
	import { condition, runsOf } from '#lib/fleet.svelte.js';
	import { link } from '#lib/here.js';
	import { address, ago, diskUse } from '#lib/format.js';
	import { ask, isAdmin } from '#lib/session.svelte.js';
	import type { Host } from '#lib/types.js';
	import { Badge } from '#lib/components/ui/badge/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import Disk from './Disk.svelte';
	import Lamp from './Lamp.svelte';
	import Lights from './Lights.svelte';

	let { hosts }: { hosts: Host[] } = $props();
</script>

<div class="flex overflow-hidden rounded-lg border">
	<div class="w-3.5 shrink-0 rail" aria-hidden="true"></div>
	<ul class="min-w-0 flex-1 space-y-1 bg-(--rail) py-1 dark:bg-background">
		{#each hosts as h (h.name)}
			{const now = $derived(condition(h.name))}
			<!-- The columns follow the width of this list, which shares some pages with others. -->
			<li
				class="@container relative flex items-center gap-3 bg-card px-3 py-3 hover:bg-accent md:px-4"
			>
				<Lamp light={now.light} />
				<div
					class="grid min-w-0 flex-1 items-center gap-x-4 gap-y-1.5 @min-[34rem]:grid-cols-[minmax(0,1.5fr)_minmax(0,1fr)_auto_8.5rem]"
				>
					<div class="min-w-0">
						<p class="flex flex-wrap items-center gap-x-2 gap-y-1">
							<a
								href={link(`/hosts/${encodeURIComponent(h.name)}`)}
								class="font-medium after:absolute after:inset-0"
							>
								{h.name}
							</a>
							{#each h.groups as g (g)}<Badge variant="secondary">{g}</Badge>{/each}
						</p>
						<p class="truncate font-mono text-xs text-muted-foreground">{address(h)}</p>
					</div>
					<p
						class="truncate text-sm {now.light === 'failed'
							? 'text-destructive'
							: 'text-muted-foreground'}"
					>
						{#if now.light === 'failed' || now.light === 'running' || !h.facts}
							{now.text}
						{:else}
							{[h.facts.os, h.facts.os_version].filter(Boolean).join(' ')}
							{#if h.read}<span class="block text-xs @max-[34rem]:inline">
									read {ago(h.read)}
								</span>{/if}
						{/if}
					</p>
					<Lights runs={runsOf(h.name)} host={h.name} />
					<span class="@max-[34rem]:hidden"><Disk use={diskUse(h)} /></span>
				</div>
				{#if isAdmin()}<Button
						variant="ghost"
						size="icon"
						class="relative z-10"
						aria-label="Run a command on {h.name}"
						onclick={() => ask({ hosts: [h.name] })}
					>
						<SquareTerminal />
					</Button>{/if}
			</li>
		{/each}
	</ul>
	<div class="w-3.5 shrink-0 rail" aria-hidden="true"></div>
</div>
