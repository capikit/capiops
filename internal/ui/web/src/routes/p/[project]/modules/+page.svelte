<script lang="ts">
	import ChevronDown from '@lucide/svelte/icons/chevron-down';
	import { get, message } from '#lib/api.js';
	import { here, link } from '#lib/here.js';
	import type { Module } from '#lib/types.js';
	import { Badge } from '#lib/components/ui/badge/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import ModuleIcon from '#lib/components/ModuleIcon.svelte';
	import Page from '#lib/components/Page.svelte';
	import Problem from '#lib/components/Problem.svelte';

	let modules = $state<Module[]>([]);
	let error = $state('');
	let search = $state('');

	get<Module[]>(here('/modules')).then(
		(m) => (modules = m),
		(e) => (error = message(e))
	);

	const shown = $derived(
		modules.filter((m) => `${m.name} ${m.help}`.toLowerCase().includes(search.trim().toLowerCase()))
	);
</script>

<Page title="Modules" about="What a step of a task can do" back={link('/tasks')}>
	<Problem text={error} />
	<Input
		bind:value={search}
		type="search"
		placeholder="Search modules"
		aria-label="Search modules"
		class="mb-3"
	/>
	<ul class="divide-y">
		{#each shown as m (m.name)}
			<li>
				<details class="group">
					<summary
						class="-mx-2 flex min-h-14 cursor-pointer list-none items-center gap-3 rounded-md px-2 py-3 hover:bg-accent"
					>
						<ModuleIcon module={m.name} class="size-4 shrink-0 text-changed" />
						<div class="min-w-0 flex-1">
							<p class="flex items-center gap-2 font-medium">
								{m.name}
								{#if !m.built_in}<Badge variant="secondary">yours</Badge>{/if}
							</p>
							<p class="text-sm text-muted-foreground">{m.help}</p>
						</div>
						<ChevronDown
							class="size-4 shrink-0 text-muted-foreground transition-transform group-open:rotate-180"
						/>
					</summary>
					<dl class="grid gap-x-4 gap-y-1 pt-1 pb-4 text-sm md:grid-cols-[9rem_1fr]">
						{#each m.options ?? [] as o (o.name)}
							<dt class="font-mono text-changed">{o.name}</dt>
							<dd class="mb-2 text-muted-foreground md:mb-0">{o.help}</dd>
						{:else}
							<dd class="text-muted-foreground md:col-span-2">It has no options.</dd>
						{/each}
					</dl>
				</details>
			</li>
		{:else}
			{#if modules.length}<li class="py-10 text-center text-muted-foreground">
					No module like this.
				</li>{/if}
		{/each}
	</ul>
</Page>
