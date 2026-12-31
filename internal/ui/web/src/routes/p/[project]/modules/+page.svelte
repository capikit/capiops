<script lang="ts">
	import ChevronDown from '@lucide/svelte/icons/chevron-down';
	import Download from '@lucide/svelte/icons/download';
	import FileUp from '@lucide/svelte/icons/file-up';
	import Search from '@lucide/svelte/icons/search';
	import { toast } from 'svelte-sonner';
	import { api, get, message } from '#lib/api.js';
	import { here } from '#lib/here.js';
	import { grouped, short, situation, told } from '#lib/modules.js';
	import { isAdmin } from '#lib/session.svelte.js';
	import type { Module, ModuleChange, Part } from '#lib/types.js';
	import * as Alert from '#lib/components/ui/alert/index.js';
	import { Badge } from '#lib/components/ui/badge/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import * as Collapsible from '#lib/components/ui/collapsible/index.js';
	import * as InputGroup from '#lib/components/ui/input-group/index.js';
	import { Spinner } from '#lib/components/ui/spinner/index.js';
	import Confirm from '#lib/components/Confirm.svelte';
	import ListWaiting from '#lib/components/ListWaiting.svelte';
	import LoadFailed from '#lib/components/LoadFailed.svelte';
	import ModuleFile from '#lib/components/ModuleFile.svelte';
	import ModuleIcon from '#lib/components/ModuleIcon.svelte';
	import Page from '#lib/components/Page.svelte';
	import Problem from '#lib/components/Problem.svelte';
	import Section from '#lib/components/Section.svelte';

	let modules = $state<Module[]>();
	let failed = $state(''); // to load
	let error = $state(''); // of a button
	let unseen = $state('');
	let search = $state('');
	/** The one that something is done with, or all. */
	let busy = $state('');
	let sending = $state(false);
	let deleting = $state(false);
	let gone = $state<Module>();

	async function load() {
		try {
			modules = await get<Module[]>(here('/modules'));
			failed = '';
		} catch (e) {
			failed = message(e);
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

	async function act(of: string, what: () => Promise<string>) {
		busy = of;
		error = '';
		try {
			const said = await what();
			if (said) toast.success(said);
			await load();
		} catch (e) {
			error = message(e);
		} finally {
			busy = '';
		}
	}

	const bring = (path: string, names: string[]) =>
		act(names.join() || 'all', async () => {
			const { done, kept } = told(await api<ModuleChange[]>('POST', here(path), { names }));
			if (kept) throw new Error(kept);
			return done && `Installed ${done}`;
		});

	const turn = (m: Module) =>
		act(short(m), async () => {
			await api('PUT', here('/modules/' + encodeURIComponent(m.name)), { disabled: !m.disabled });
			return `${short(m)} is ${m.disabled ? 'enabled' : 'disabled'}`;
		});

	async function remove() {
		if (!gone) return;
		await api('DELETE', here('/modules/' + encodeURIComponent(gone.name)));
		toast.success(`Deleted ${short(gone)}`);
		await load();
	}

	const groups = $derived(
		grouped(
			(modules ?? []).filter((m) =>
				`${m.name} ${m.help}`.toLowerCase().includes(search.trim().toLowerCase())
			)
		)
	);
	const missing = $derived(modules?.some((m) => m.missing));
	const line = 'flex min-h-14 w-full items-center gap-3 px-4 py-2.5 text-left';
</script>

{#snippet tools()}
	<Button variant="outline" onclick={() => (sending = true)}>
		<FileUp data-icon="inline-start" /> Install from a file
	</Button>
{/snippet}

<Page
	title="Modules"
	about="What a step of a task can do. Open one to see its options."
	tools={isAdmin() ? tools : undefined}
>
	<div class="flex flex-col gap-6">
		<LoadFailed text={failed} retry={load} />
		{#if error}<Problem text={error} />{/if}
		{#if missing && isAdmin()}
			<Alert.Root class="flex flex-wrap items-center gap-x-6 gap-y-3">
				<div class="min-w-0 flex-1 basis-60">
					<Alert.Title>Some modules are not here yet</Alert.Title>
					<Alert.Description>
						This project uses them, with the versions of modules.yaml.
					</Alert.Description>
				</div>
				<Button disabled={!!busy} onclick={() => bring('/modules', [])}>
					{#if busy === 'all'}<Spinner data-icon="inline-start" />{:else}<Download
							data-icon="inline-start"
						/>{/if}
					Bring them
				</Button>
			</Alert.Root>
		{/if}
		{#if modules}
			<InputGroup.Root class="h-10 max-w-md md:h-9">
				<InputGroup.Addon><Search /></InputGroup.Addon>
				<InputGroup.Input
					bind:value={search}
					type="search"
					placeholder="Search modules"
					aria-label="Search modules"
				/>
			</InputGroup.Root>
			{#each groups as g (g.title)}
				<Section title={g.title}>
					<ul class="divide-y overflow-hidden rounded-xl border bg-card">
						{#each g.modules as m (m.name)}
							<li>
								{#if m.available}
									<div class={[line, 'max-sm:flex-wrap']}>
										{@render about(m)}
										{#if isAdmin() && !m.problem}
											<Button
												variant="outline"
												class="max-sm:ml-7"
												disabled={!!busy}
												aria-label="Install {short(m)}"
												onclick={() => bring('/modules', [short(m)])}
											>
												{#if busy === short(m)}<Spinner data-icon="inline-start" />{:else}<Download
														data-icon="inline-start"
													/>{/if}
												Install
											</Button>
										{/if}
									</div>
								{:else}
									<Collapsible.Root>
										<Collapsible.Trigger
											class="{line} group cursor-pointer hover:bg-muted/60 focus-visible:-outline-offset-2"
										>
											{@render about(m)}
											<ChevronDown
												class="size-4 shrink-0 text-muted-foreground transition-transform duration-(--motion) group-data-[state=open]:rotate-180"
												aria-hidden="true"
											/>
										</Collapsible.Trigger>
										<Collapsible.Content>
											<div class="flex flex-col gap-4 px-4 pt-1 pb-5 text-sm sm:pl-11">
												{#if !m.built_in}{@render more(m)}{/if}
												{#if m.parts?.length}
													{#each m.parts as p (p.name)}
														<div class="flex flex-col gap-2.5 border-t pt-4">
															<div>
																<h3 class="font-mono text-[13px] font-medium">{p.name}</h3>
																<p class="text-muted-foreground">{p.help}</p>
															</div>
															{@render options(p)}
														</div>
													{/each}
												{:else if !m.missing}{@render options(m)}{/if}
											</div>
										</Collapsible.Content>
									</Collapsible.Root>
								{/if}
							</li>
						{/each}
					</ul>
				</Section>
			{:else}
				<p class="rounded-xl border border-dashed px-4 py-4 text-sm text-muted-foreground">
					No module has “{search.trim()}” in its name or in what it does.
				</p>
			{/each}
			{#if unseen}
				<div
					class="flex flex-wrap items-center gap-x-6 gap-y-3 rounded-xl border border-dashed p-4"
				>
					<p class="min-w-0 flex-1 basis-60 text-sm wrap-anywhere text-muted-foreground">
						The official modules that you can install are not here: {unseen}
					</p>
					<Button variant="outline" onclick={load}>Try again</Button>
				</div>
			{/if}
		{:else if !failed}
			<ListWaiting rows={8} head={false} />
		{/if}
	</div>
</Page>

{#snippet about(m: Module)}
	<ModuleIcon module={m.name} class="size-4 shrink-0 text-muted-foreground" />
	<span
		class="grid min-w-0 flex-1 items-center gap-x-6 gap-y-0.5 lg:grid-cols-[18rem_minmax(0,1fr)]"
	>
		<span class="flex flex-wrap items-center gap-x-2 gap-y-1 text-sm font-medium">
			<span class="wrap-anywhere">{m.built_in ? m.name : short(m)}</span>
			{#if m.version}
				<span class="text-xs font-normal text-muted-foreground">{m.version}</span>
			{/if}
			{#if !m.built_in && !m.available}<Badge variant="secondary">{m.source}</Badge>{/if}
			{#each situation(m) as s (s.text)}
				<Badge variant={s.bad ? 'destructive' : 'outline'}>{s.text}</Badge>
			{/each}
		</span>
		<span class="text-[13px] text-pretty wrap-anywhere text-muted-foreground">
			{m.help.replaceAll('`', '')}
		</span>
	</span>
{/snippet}

{#snippet options(m: Module | Part)}
	{#if m.options?.length}
		<dl class="grid gap-x-6 gap-y-1.5 md:grid-cols-[9rem_minmax(0,1fr)]">
			{#each m.options as o (o.name)}
				<dt class="font-mono text-[13px]">{o.name}</dt>
				<dd class="mb-1.5 text-muted-foreground md:mb-0">
					{o.help.replace(/\s*Required\.$/, '')}{#if o.required}<span class="text-foreground">
							Required.
						</span>{/if}
				</dd>
			{/each}
		</dl>
	{:else}
		<p class="text-muted-foreground">It has no options.</p>
	{/if}
	{#if m.returns?.length}
		<p class="text-muted-foreground">
			With <code>save_as</code> it gives {#each m.returns as r, i (r.name)}{i ? ', ' : ''}<code
					title={r.help}
				>
					{r.name}
				</code>{/each}.
		</p>
	{/if}
{/snippet}

{#snippet more(m: Module)}
	{#if m.defect}
		<Problem
			text="This version has a serious defect: {m.defect}. {m.newer
				? 'Update it to correct that.'
				: 'It still works: nothing was turned off.'}"
		/>
	{/if}
	<p class="text-muted-foreground">
		{#if m.parts?.length}A step uses one of its parts.{:else}In a step, it is <code>
				{m.name}
			</code>.{/if}
		{m.used_by?.length ? `Used by ${m.used_by.join(', ')}.` : 'No task uses it.'}
	</p>
	{#if m.dir}
		<p class="wrap-anywhere text-muted-foreground">
			It is in <code>{m.dir}</code>, that other projects can use too, so it is only deleted there.
		</p>
	{/if}
	{#if isAdmin()}
		<div class="flex flex-wrap gap-2.5">
			{#if m.newer && !m.problem}
				<Button disabled={!!busy} onclick={() => bring('/modules/update', [short(m)])}>
					{#if busy === short(m)}<Spinner data-icon="inline-start" />{/if}
					Update to {m.newer}
				</Button>
			{/if}
			<Button variant="outline" disabled={!!busy} onclick={() => turn(m)}>
				{m.disabled ? 'Enable' : 'Disable'}
			</Button>
			{#if !m.dir}
				<Button variant="outline" disabled={!!busy} onclick={() => ((gone = m), (deleting = true))}>
					Delete
				</Button>
			{/if}
		</div>
	{/if}
{/snippet}

<ModuleFile bind:open={sending} done={load} />

<Confirm
	bind:open={deleting}
	title="Delete {gone ? short(gone) : ''}?"
	action="Delete"
	danger
	run={remove}
>
	{gone?.used_by?.length
		? `These tasks use it, and will not run: ${gone.used_by.join(', ')}.`
		: 'No task uses it.'}
	{#if gone && (gone.source !== 'official' || gone.changed)}
		It has files that cannot be downloaded again.
	{/if}
</Confirm>
