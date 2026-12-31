<script lang="ts">
	import ArrowLeft from '@lucide/svelte/icons/arrow-left';
	import { get, message } from '#lib/api.js';
	import { here } from '#lib/here.js';
	import type { Module, Option } from '#lib/types.js';
	import { stepText } from '#lib/writing.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import { Label } from '#lib/components/ui/label/index.js';
	import { Textarea } from '#lib/components/ui/textarea/index.js';
	import ModuleIcon from './ModuleIcon.svelte';
	import Panel from './Panel.svelte';

	// Writes a step from a form. The file is still what counts: it goes there.
	let { open = $bindable(), onadd }: { open: boolean; onadd: (text: string[]) => void } = $props();

	let modules = $state<Module[]>([]);
	let chosen = $state<Module>();
	let search = $state('');
	let name = $state('');
	let condition = $state('');
	let values = $state<Record<string, string>>({});
	let error = $state('');

	$effect(() => {
		if (!open) return;
		chosen = undefined;
		search = error = '';
		get<Module[]>(here('/modules')).then(
			// Without the ones that a step cannot use.
			(m) => (modules = m.filter((x) => !x.disabled && !x.missing)),
			(e) => (error = message(e))
		);
	});

	const shown = $derived(
		modules.filter((m) => `${m.name} ${m.help}`.toLowerCase().includes(search.trim().toLowerCase()))
	);
	/** The others only suggest: a mode can also be 0640. */
	const closed = (o: Option) =>
		!!o.values?.length && (o.name === 'state' || o.values.join() === 'true,false');
	const long = ['content', 'script', 'body', 'keys'];

	function choose(m: Module) {
		chosen = m;
		values = {};
		name = condition = error = '';
	}

	function add() {
		if (!chosen) return;
		const missing = chosen.options?.filter((o) => o.required && !values[o.name]?.trim());
		if (missing?.length) return (error = `Missing: ${missing.map((o) => o.name).join(', ')}.`);
		onadd(stepText(chosen.name, values, { name, if: condition }));
		open = false;
	}
</script>

<Panel
	{error}
	bind:open
	title={chosen ? `New step: ${chosen.name}` : 'What should the step do?'}
	about={chosen?.help}
	onsubmit={add}
>
	{#if !chosen}
		<Input bind:value={search} type="search" placeholder="Search" aria-label="Search modules" />
		<div class="grid gap-2 sm:grid-cols-2">
			{#each shown as m (m.name)}
				<Button
					variant="outline"
					class="h-auto min-h-16 items-start justify-start gap-3 py-2.5 text-left whitespace-normal"
					onclick={() => choose(m)}
				>
					<ModuleIcon module={m.name} class="mt-0.5 size-4 shrink-0 text-changed" />
					<span class="min-w-0">
						<span class="block">{m.name}</span>
						<span class="line-clamp-2 text-sm font-normal text-muted-foreground">{m.help}</span>
					</span>
				</Button>
			{:else}
				<p class="text-muted-foreground sm:col-span-2">No module like this.</p>
			{/each}
		</div>
	{:else}
		<div class="space-y-1.5">
			<Label for="step-name">Name of the step</Label>
			<Input id="step-name" bind:value={name} autocomplete="off" />
			<p class="text-sm text-muted-foreground">What you see while it runs.</p>
		</div>
		{#each chosen.options ?? [] as o (o.name)}
			<div class="space-y-1.5">
				<Label for="opt-{o.name}">
					{o.name}{#if o.required}<span class="font-normal text-changed">required</span>{/if}
				</Label>
				{#if o.values?.length}
					<div class="flex flex-wrap gap-2" role="group" aria-label={o.name}>
						{#each o.values as v (v)}
							<Button
								variant="outline"
								size="sm"
								aria-pressed={values[o.name] === v}
								onclick={() => (values[o.name] = values[o.name] === v ? '' : v)}
							>
								{v}
							</Button>
						{/each}
					</div>
				{/if}
				{#if closed(o)}
					<!-- The buttons are all there is. -->
				{:else if long.includes(o.name)}
					<Textarea
						id="opt-{o.name}"
						rows={4}
						class="font-mono"
						spellcheck={false}
						autocapitalize="off"
						bind:value={() => values[o.name] ?? '', (v) => (values[o.name] = v)}
					/>
				{:else}
					<Input
						id="opt-{o.name}"
						autocapitalize="off"
						autocomplete="off"
						bind:value={() => values[o.name] ?? '', (v) => (values[o.name] = v)}
					/>
				{/if}
				<p class="text-sm text-muted-foreground">{o.help.replace(' Required.', '')}</p>
			</div>
		{/each}
		<div class="space-y-1.5 border-t pt-4">
			<Label for="step-if">Only if this test succeeds</Label>
			<Input
				id="step-if"
				bind:value={condition}
				placeholder="test -f /etc/debian_version"
				class="font-mono"
				autocapitalize="off"
				autocomplete="off"
			/>
		</div>
	{/if}
	{#snippet footer()}
		{#if chosen}
			<Button variant="outline" onclick={() => (chosen = undefined)}><ArrowLeft /> Modules</Button>
			<Button type="submit">Add to the task</Button>
		{:else}
			<Button variant="outline" onclick={() => (open = false)}>Cancel</Button>
		{/if}
	{/snippet}
</Panel>
