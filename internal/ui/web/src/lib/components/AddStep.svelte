<script lang="ts">
	import ArrowLeft from '@lucide/svelte/icons/arrow-left';
	import ChevronRight from '@lucide/svelte/icons/chevron-right';
	import { get, message } from '#lib/api.js';
	import { here } from '#lib/here.js';
	import { usable } from '#lib/modules.js';
	import type { Module, Option } from '#lib/types.js';
	import { stepText } from '#lib/writing.js';
	import { t } from '#lib/i18n/text.js';
	import { said } from '#lib/i18n/said.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import { Label } from '#lib/components/ui/label/index.js';
	import { Skeleton } from '#lib/components/ui/skeleton/index.js';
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
	let loading = $state(false);

	$effect(() => {
		if (!open) return;
		error = ''; // what was typed stays, for when it was closed by accident
		loading = true;
		get<Module[]>(here('/modules')).then(
			// Without the ones that a step cannot use.
			(m) => ((modules = usable(m.filter((x) => !x.disabled && !x.missing))), (loading = false)),
			(e) => ((error = message(e)), (loading = false))
		);
	});

	const shown = $derived(
		modules.filter((m) =>
			`${m.name} ${said(m.help)}`.toLowerCase().includes(search.trim().toLowerCase())
		)
	);
	/** The others only suggest: a mode can also be 0640. */
	const closed = (o: Option) =>
		!!o.values?.length &&
		(!chosen?.built_in || o.name === 'state' || o.values.join() === 'true,false');
	const long = ['content', 'script', 'body', 'keys'];

	function choose(m: Module) {
		chosen = m;
		values = {};
		name = condition = error = '';
	}

	function add() {
		if (!chosen) return;
		const missing = chosen.options?.filter((o) => o.required && !values[o.name]?.trim());
		if (missing?.length)
			return (error = t('Missing: {names}.', { names: missing.map((o) => o.name).join(', ') }));
		onadd(stepText(chosen.name, values, { name, if: condition }));
		open = false;
		chosen = undefined;
		search = '';
	}
</script>

<Panel
	{error}
	bind:open
	title={chosen ? t('New step: {module}', { module: chosen.name }) : t('What should the step do?')}
	about={chosen && said(chosen.help)}
	onsubmit={add}
	typed={!!chosen}
>
	{#if !chosen}
		<Input
			bind:value={search}
			type="search"
			placeholder={t('Search')}
			aria-label={t('Search modules')}
		/>
		{#if loading && !modules.length}
			<Skeleton class="h-72 rounded-xl" aria-hidden="true" />
		{:else if shown.length}
			<ul class="divide-y overflow-hidden rounded-xl border bg-card">
				{#each shown as m (m.name)}
					<li>
						<button
							type="button"
							class="flex min-h-14 w-full items-center gap-3 px-4 py-2.5 text-left -outline-offset-2 hover:bg-muted/60"
							onclick={() => choose(m)}
						>
							<ModuleIcon module={m.name} class="size-4 shrink-0 text-muted-foreground" />
							<span class="min-w-0 flex-1">
								<span class="block text-sm font-medium">{m.name}</span>
								<span class="line-clamp-2 text-xs text-muted-foreground">{said(m.help)}</span>
							</span>
							<ChevronRight class="size-4 shrink-0 text-muted-foreground" aria-hidden="true" />
						</button>
					</li>
				{/each}
			</ul>
		{:else}
			<p class="py-6 text-center text-sm text-muted-foreground">{t('No module like this.')}</p>
		{/if}
	{:else}
		<div class="space-y-1.5">
			<Label for="step-name">{t('Name of the step')}</Label>
			<Input id="step-name" bind:value={name} autocomplete="off" />
			<p class="text-xs text-muted-foreground">{t('What you see while it runs.')}</p>
		</div>
		{#each chosen.options ?? [] as o (o.name)}
			<div class="space-y-1.5">
				<Label for="opt-{o.name}">
					{o.name}{#if o.required}<span class="font-normal text-muted-foreground">
							{t('required')}
						</span>{/if}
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
				<p class="text-xs text-muted-foreground">{said(o.help.replace(' Required.', ''))}</p>
			</div>
		{/each}
		<div class="space-y-1.5 border-t pt-4">
			<Label for="step-if">{t('Only if this test succeeds')}</Label>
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
			<Button variant="outline" onclick={() => (chosen = undefined)}>
				<ArrowLeft data-icon="inline-start" />
				{t('Modules')}
			</Button>
			<Button type="submit">{t('Add to the task')}</Button>
		{:else}
			<Button variant="outline" onclick={() => (open = false)}>{t('Cancel')}</Button>
		{/if}
	{/snippet}
</Panel>
