<script lang="ts">
	import ChevronDown from '@lucide/svelte/icons/chevron-down';
	import Download from '@lucide/svelte/icons/download';
	import FileUp from '@lucide/svelte/icons/file-up';
	import { toast } from 'svelte-sonner';
	import { api, get, message } from '#lib/api.js';
	import { here, link } from '#lib/here.js';
	import { grouped, short, situation, told } from '#lib/modules.js';
	import { isAdmin } from '#lib/session.svelte.js';
	import type { Module, ModuleChange } from '#lib/types.js';
	import * as AlertDialog from '#lib/components/ui/alert-dialog/index.js';
	import { Badge } from '#lib/components/ui/badge/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import ModuleFile from '#lib/components/ModuleFile.svelte';
	import ModuleIcon from '#lib/components/ModuleIcon.svelte';
	import Page from '#lib/components/Page.svelte';
	import Problem from '#lib/components/Problem.svelte';

	let modules = $state<Module[]>([]);
	let error = $state('');
	let unseen = $state('');
	let search = $state('');
	let busy = $state(false);
	let sending = $state(false);
	let deleting = $state<Module | null>(null);

	async function load() {
		try {
			modules = await get<Module[]>(here('/modules'));
		} catch (e) {
			error = message(e);
			return;
		}
		// The ones that are not here come from the internet, that can be slow or not exist.
		try {
			modules = await get<Module[]>(here('/modules?available=true'));
			unseen = '';
		} catch (e) {
			unseen = message(e);
		}
	}
	load();

	async function act(what: () => Promise<string>) {
		busy = true;
		error = '';
		try {
			const said = await what();
			if (said) toast.success(said);
			await load();
		} catch (e) {
			error = message(e);
		} finally {
			busy = false;
		}
	}

	const bring = (path: string, names: string[]) =>
		act(async () => {
			const { done, kept } = told(await api<ModuleChange[]>('POST', here(path), { names }));
			if (kept) throw new Error(kept);
			return done && `Installed ${done}`;
		});

	const turn = (m: Module) =>
		act(async () => {
			await api('PUT', here('/modules/' + encodeURIComponent(m.name)), { disabled: !m.disabled });
			return `${short(m)} is ${m.disabled ? 'enabled' : 'disabled'}`;
		});

	const remove = (m: Module) =>
		act(async () => {
			await api('DELETE', here('/modules/' + encodeURIComponent(m.name)));
			return `Deleted ${short(m)}`;
		});

	const groups = $derived(
		grouped(
			modules.filter((m) =>
				`${m.name} ${m.help}`.toLowerCase().includes(search.trim().toLowerCase())
			)
		)
	);
	const missing = $derived(modules.some((m) => m.missing));
</script>

<Page
	title="Modules"
	about="What a step of a task can do"
	back={link('/tasks')}
	bar={isAdmin() ? bar : undefined}
>
	<Problem text={error} />
	{#if missing && isAdmin()}
		<div class="mb-3 flex flex-wrap items-center gap-3 rounded-md border p-3 text-sm">
			<p class="min-w-0 flex-1 basis-60">
				This project uses modules whose files are not here. They are in modules.yaml, with their
				versions.
			</p>
			<Button disabled={busy} onclick={() => bring('/modules', [])}>Bring them</Button>
		</div>
	{/if}
	<Input
		bind:value={search}
		type="search"
		placeholder="Search modules"
		aria-label="Search modules"
		class="mb-3"
	/>
	{#each groups as g (g.title)}
		<h2 class="mt-6 mb-1 text-sm font-medium text-muted-foreground first-of-type:mt-2">
			{g.title}
		</h2>
		<ul class="divide-y">
			{#each g.modules as m (m.name)}
				<li class={m.available ? 'flex items-center gap-3' : ''}>
					{#if m.available}
						<div class="flex min-h-14 min-w-0 flex-1 items-center gap-3 py-3">
							{@render about(m)}
						</div>
						{#if isAdmin() && !m.problem}
							<Button
								variant="outline"
								disabled={busy}
								aria-label="Install {short(m)}"
								onclick={() => bring('/modules', [short(m)])}
							>
								<Download /> Install
							</Button>
						{/if}
					{:else}
						<details class="group">
							<summary
								class="-mx-2 flex min-h-14 cursor-pointer list-none items-center gap-3 rounded-md px-2 py-3 hover:bg-accent"
							>
								{@render about(m)}
								<ChevronDown
									class="size-4 shrink-0 text-muted-foreground transition-transform group-open:rotate-180"
								/>
							</summary>
							{#if !m.built_in}{@render more(m)}{/if}
							{#if !m.missing}
								<dl class="grid gap-x-4 gap-y-1 pt-1 pb-4 text-sm md:grid-cols-[9rem_1fr]">
									{#each m.options ?? [] as o (o.name)}
										<dt class="font-mono text-changed">{o.name}</dt>
										<dd class="mb-2 text-muted-foreground md:mb-0">{o.help}</dd>
									{:else}
										<dd class="text-muted-foreground md:col-span-2">It has no options.</dd>
									{/each}
								</dl>
							{/if}
						</details>
					{/if}
				</li>
			{/each}
		</ul>
	{:else}
		{#if modules.length}
			<p class="py-10 text-center text-muted-foreground">No module like this.</p>
		{/if}
	{/each}
	{#if unseen}
		<p class="mt-6 text-sm text-muted-foreground">
			The official modules that you can install are not here: {unseen}
		</p>
	{/if}
</Page>

{#snippet about(m: Module)}
	<ModuleIcon module={m.name} class="size-4 shrink-0 text-changed" />
	<div class="min-w-0 flex-1">
		<p class="flex flex-wrap items-center gap-x-2 gap-y-1 font-medium">
			{m.name}
			{#if m.version}
				<span class="text-sm font-normal text-muted-foreground">{m.version}</span>
			{/if}
			{#if !m.built_in && !m.available}<Badge variant="secondary">{m.source}</Badge>{/if}
			{#each situation(m) as s (s.text)}
				<Badge variant={s.bad ? 'destructive' : 'outline'}>{s.text}</Badge>
			{/each}
		</p>
		<p class="text-sm wrap-anywhere text-muted-foreground">{m.help}</p>
	</div>
{/snippet}

{#snippet more(m: Module)}
	<div class="space-y-3 pt-1 pb-3 text-sm">
		{#if m.defect}
			<p>
				This version has a serious defect: {m.defect}.
				{m.newer ? 'Update it to correct that.' : 'It still works: nothing was turned off.'}
			</p>
		{/if}
		<p class="text-muted-foreground">
			{m.used_by?.length ? `Used by ${m.used_by.join(', ')}.` : 'No task uses it.'}
		</p>
		{#if isAdmin()}
			<div class="flex flex-wrap gap-2">
				{#if m.newer && !m.problem}
					<Button disabled={busy} onclick={() => bring('/modules/update', [short(m)])}>
						Update to {m.newer}
					</Button>
				{/if}
				<Button variant="outline" disabled={busy} onclick={() => turn(m)}>
					{m.disabled ? 'Enable' : 'Disable'}
				</Button>
				<Button variant="outline" disabled={busy} onclick={() => (deleting = m)}>Delete</Button>
			</div>
		{/if}
	</div>
{/snippet}

{#snippet bar()}
	<Button variant="outline" onclick={() => (sending = true)}><FileUp /> Install from a file</Button>
{/snippet}

<ModuleFile bind:open={sending} done={load} />

<AlertDialog.Root bind:open={() => deleting !== null, (o) => !o && (deleting = null)}>
	<AlertDialog.Content>
		<AlertDialog.Header>
			<AlertDialog.Title>Delete {deleting && short(deleting)}?</AlertDialog.Title>
			<AlertDialog.Description>
				{deleting?.used_by?.length
					? `These tasks use it, and will not run: ${deleting.used_by.join(', ')}.`
					: 'No task uses it.'}
				{#if deleting && (deleting.source !== 'official' || deleting.changed)}
					It has files that cannot be downloaded again.
				{/if}
			</AlertDialog.Description>
		</AlertDialog.Header>
		<AlertDialog.Footer>
			<AlertDialog.Cancel>Cancel</AlertDialog.Cancel>
			<AlertDialog.Action
				variant="destructive"
				onclick={() => {
					const m = deleting;
					deleting = null; // the window does not close by itself
					if (m) remove(m);
				}}
			>
				Delete
			</AlertDialog.Action>
		</AlertDialog.Footer>
	</AlertDialog.Content>
</AlertDialog.Root>
