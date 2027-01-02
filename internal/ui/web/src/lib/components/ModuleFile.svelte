<script lang="ts">
	import TriangleAlert from '@lucide/svelte/icons/triangle-alert';
	import { toast } from 'svelte-sonner';
	import { t } from '#lib/i18n/text.js';
	import { said } from '#lib/i18n/said.js';
	import { api, message } from '#lib/api.js';
	import { here } from '#lib/here.js';
	import { size, told } from '#lib/modules.js';
	import type { ModuleFile } from '#lib/types.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import * as Alert from '#lib/components/ui/alert/index.js';
	import { Spinner } from '#lib/components/ui/spinner/index.js';
	import Chip from './Chip.svelte';
	import FormField from './FormField.svelte';
	import Panel from './Panel.svelte';

	// First it shows what is in the file. Only then somebody can install it.
	let { open = $bindable(), done }: { open: boolean; done: () => unknown } = $props();

	let files = $state<FileList>();
	let inside = $state<ModuleFile>();
	let chosen = $state<string[]>([]);
	let error = $state('');
	let busy = $state(false);

	$effect(() => {
		if (!open) return;
		files = inside = undefined;
		chosen = [];
		error = '';
	});

	const useful = $derived(
		(inside?.official ?? []).filter((m) => (m.available || m.newer || m.missing) && !m.problem)
	);

	async function send(fields: Record<string, string>) {
		const form = new FormData();
		for (const [name, value] of Object.entries(fields)) form.append(name, value);
		form.append('file', files![0]); // the last one: the API reads it as it arrives
		return api<ModuleFile>('POST', here('/modules/file'), form);
	}

	async function submit() {
		error = '';
		busy = true;
		try {
			if (!inside) {
				inside = await send({});
				return;
			}
			const changes = [];
			if (inside.official) {
				const of = (newer: boolean) =>
					useful.filter((m) => chosen.includes(m.name) && !!m.newer === newer).map((m) => m.name);
				if (of(false).length)
					changes.push(...((await send({ names: of(false).join() })).changes ?? []));
				if (of(true).length)
					changes.push(...((await send({ names: of(true).join(), update: 'true' })).changes ?? []));
			} else {
				changes.push(...((await send({ trust: inside.sha256! })).changes ?? []));
			}
			open = false;
			toast.success(t('Installed {what}', { what: told(changes).done }));
			done();
		} catch (e) {
			error = message(e);
		} finally {
			busy = false;
		}
	}

	const toggle = (name: string) =>
		(chosen = chosen.includes(name) ? chosen.filter((n) => n !== name) : [...chosen, name]);
</script>

<Panel
	bind:open
	{error}
	typed={!!inside}
	title={inside?.name ? t('Install {name}?', { name: inside.name }) : t('Install from a file')}
	about={inside?.name
		? `${inside.version ?? t('No version')}. ${said(inside.description ?? '')}`
		: t(
				'Any module in a .tar.gz or .zip, or capiops-modules.tar.gz, that has the official ones for a place with no internet.'
			)}
	onsubmit={submit}
>
	{#if !inside}
		<FormField
			id="module-file"
			label={t('The file')}
			help={t('You see what is inside before anything is installed.')}
		>
			{#snippet children(p)}
				<Input {...p} type="file" bind:files accept=".gz,.tgz,.zip" required />
			{/snippet}
		</FormField>
	{:else if inside.official}
		<p>{t('The signature of capiops is right. Which ones do you want?')}</p>
		<div class="flex flex-wrap gap-2" role="group" aria-label={t('Official modules')}>
			{#each useful as m (m.name)}
				<Chip
					label="{m.name} {m.newer ?? m.version}"
					on={chosen.includes(m.name)}
					onclick={() => toggle(m.name)}
				/>
			{:else}
				<p class="text-muted-foreground">{t('This project already has all that is in it.')}</p>
			{/each}
		</div>
	{:else}
		<Alert.Root variant="destructive">
			<TriangleAlert />
			<Alert.Title>{t('Nobody signed this module')}</Alert.Title>
			<Alert.Description class="text-foreground!">
				{t(
					'It is not an official one of capiops. It runs on your hosts, and with sudo it can do anything there. Install it only if you know who made it.'
				)}
			</Alert.Description>
		</Alert.Root>
		<ul class="divide-y rounded-lg border text-sm">
			{#each inside.files ?? [] as f (f.name)}
				<li class="flex items-baseline gap-3 px-3 py-2">
					<span class="min-w-0 flex-1 font-mono break-all">{f.name}</span>
					{#if f.program}<span class="shrink-0 text-xs font-medium">
							{t('runs on the hosts')}
						</span>{/if}
					<span class="shrink-0 text-muted-foreground">{size(f.size)}</span>
				</li>
			{/each}
		</ul>
		<p class="text-sm text-muted-foreground">
			SHA-256 <span class="font-mono break-all">{inside.sha256}</span>
		</p>
	{/if}
	{#snippet footer()}
		<Button variant="outline" onclick={() => (open = false)}>{t('Cancel')}</Button>
		<Button type="submit" disabled={busy || (!!inside?.official && !chosen.length)}>
			{#if busy}<Spinner data-icon="inline-start" />{/if}
			{inside ? t('Install') : t('See what is inside')}
		</Button>
	{/snippet}
</Panel>
