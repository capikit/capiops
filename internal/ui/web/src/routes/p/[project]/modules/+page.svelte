<script lang="ts">
	import ChevronDown from '@lucide/svelte/icons/chevron-down';
	import Download from '@lucide/svelte/icons/download';
	import { toast } from 'svelte-sonner';
	import { t } from '#lib/i18n/text.js';
	import { said } from '#lib/i18n/said.js';
	import { api, get, message } from '#lib/api.js';
	import { here } from '#lib/here.js';
	import { grouped, madeBy, short, situation, told } from '#lib/modules.js';
	import { isAdmin } from '#lib/session.svelte.js';
	import type { Module, ModuleChange, Part } from '#lib/types.js';
	import * as Alert from '#lib/components/ui/alert/index.js';
	import { Badge } from '#lib/components/ui/badge/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import * as Collapsible from '#lib/components/ui/collapsible/index.js';
	import { Spinner } from '#lib/components/ui/spinner/index.js';
	import Confirm from '#lib/components/Confirm.svelte';
	import { box } from '#lib/components/ListBox.svelte';
	import ListWaiting from '#lib/components/ListWaiting.svelte';
	import LoadFailed from '#lib/components/LoadFailed.svelte';
	import ModuleFile from '#lib/components/ModuleFile.svelte';
	import ListPage from '#lib/components/ListPage.svelte';
	import Nothing from '#lib/components/Nothing.svelte';
	import Problem from '#lib/components/Problem.svelte';
	import SearchBox from '#lib/components/SearchBox.svelte';
	import SideList, { type Part as Side } from '#lib/components/SideList.svelte';
	import Rich from '#lib/i18n/Rich.svelte';

	let modules = $state<Module[]>();
	let failed = $state(''); // to load
	let error = $state(''); // of a button
	let unseen = $state('');
	let search = $state('');
	/** All of them, or the name of a part. */
	let view = $state('');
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
			return done && t('Installed {what}', { what: done });
		});

	const turn = (m: Module) =>
		act(short(m), async () => {
			await api('PUT', here('/modules/' + encodeURIComponent(m.name)), { disabled: !m.disabled });
			return m.disabled
				? t('{name} is enabled', { name: short(m) })
				: t('{name} is disabled', { name: short(m) });
		});

	async function remove() {
		if (!gone) return;
		await api('DELETE', here('/modules/' + encodeURIComponent(gone.name)));
		toast.success(t('Deleted {name}', { name: short(gone) }));
		await load();
	}

	const groups = $derived(
		grouped(
			(modules ?? []).filter((m) =>
				`${m.name} ${said(m.help)}`.toLowerCase().includes(search.trim().toLowerCase())
			)
		)
	);
	const every = $derived(grouped(modules ?? []));
	const part = $derived(every.some((g) => g.title === view) ? view : '');
	const shown = $derived(groups.filter((g) => !part || g.title === part));
	const side = $derived<Side[]>([
		{ id: '', label: t('All modules'), count: modules?.length, plain: true },
		...every.map((g) => ({
			id: g.title,
			label: g.title,
			count: g.modules.length,
			bad: g.modules.some((m) => m.defect || m.problem),
			plain: !g.modules.some((m) => m.defect || m.problem)
		}))
	]);
	const missing = $derived(modules?.some((m) => m.missing));
	const line = 'flex min-h-12 w-full items-center gap-3.5 px-4 py-2.5 text-left';
</script>

{#snippet parted()}
	<SideList bind:value={view} parts={side} label={t('Parts')} />
{/snippet}

{#snippet tools()}
	<SearchBox bind:value={search} placeholder={t('Search modules')} />
	{#if isAdmin()}
		<Button variant="outline" onclick={() => (sending = true)}>{t('Install from a file')}</Button>
	{/if}
{/snippet}

<ListPage
	title={t('Modules')}
	heading={part || t('Modules')}
	side={modules ? parted : undefined}
	tools={modules ? tools : undefined}
>
	<div class="flex flex-col gap-6">
		<LoadFailed text={failed} retry={load} />
		{#if error}<Problem text={error} />{/if}
		{#if missing && isAdmin()}
			<Alert.Root class="flex flex-wrap items-center gap-x-6 gap-y-3">
				<div class="min-w-0 flex-1 basis-60">
					<Alert.Title>{t('Some modules are not here yet')}</Alert.Title>
					<Alert.Description>
						{t('This project uses them, with the versions of modules.yaml.')}
					</Alert.Description>
				</div>
				<Button disabled={!!busy} onclick={() => bring('/modules', [])}>
					{#if busy === 'all'}<Spinner data-icon="inline-start" />{:else}<Download
							data-icon="inline-start"
						/>{/if}
					{t('Bring them')}
				</Button>
			</Alert.Root>
		{/if}
		{#if modules}
			{#if shown.length}
				<ul class="divide-y text-[14.5px] {box}">
					{#each shown as g (g.title)}
						{#if !part}
							<li class="flex h-[38px] items-center bg-muted px-4 font-medium">{g.title}</li>
						{/if}
						{#each g.modules as m (m.name)}
							<li>
								{#if m.available}
									<div class={[line, 'max-sm:flex-wrap']}>
										{@render about(m)}
										{#if isAdmin() && !m.problem}
											<Button
												variant="outline"
												class="-my-1"
												disabled={!!busy}
												aria-label={t('Install {name}', { name: short(m) })}
												onclick={() => bring('/modules', [short(m)])}
											>
												{#if busy === short(m)}<Spinner data-icon="inline-start" />{:else}<Download
														data-icon="inline-start"
													/>{/if}
												{t('Install')}
											</Button>
										{/if}
									</div>
								{:else}
									<Collapsible.Root>
										<Collapsible.Trigger
											class="{line} group cursor-pointer hover:bg-muted focus-visible:-outline-offset-2"
										>
											{@render about(m)}
											<ChevronDown
												class="size-4 shrink-0 text-muted-foreground transition-transform duration-(--motion) group-data-[state=open]:rotate-180"
												aria-hidden="true"
											/>
										</Collapsible.Trigger>
										<Collapsible.Content>
											<div class="flex flex-col gap-4 px-4 pt-1 pb-5 text-sm">
												{#if !m.built_in}{@render more(m)}{/if}
												{#if m.parts?.length}
													{#each m.parts as p (p.name)}
														<div class="flex flex-col gap-2.5 border-t pt-4">
															<div>
																<h3 class="font-mono text-[13px] font-medium">{p.name}</h3>
																<p class="text-muted-foreground">{said(p.help)}</p>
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
					{/each}
				</ul>
			{:else}
				<Nothing
					title={t('No module has “{text}” in its name or in what it does.', {
						text: search.trim()
					})}
				>
					<Button variant="outline" onclick={() => (search = view = '')}>
						{t('Take the filters out')}
					</Button>
				</Nothing>
			{/if}
			{#if unseen}
				<div class="flex flex-wrap items-center gap-x-6 gap-y-3 rounded-xl bg-card p-4">
					<p class="min-w-0 flex-1 basis-60 text-sm wrap-anywhere text-muted-foreground">
						{t('The official modules that you can install are not here: {why}', { why: unseen })}
					</p>
					<Button variant="outline" onclick={load}>{t('Try again')}</Button>
				</div>
			{/if}
		{:else if !failed}
			<ListWaiting rows={8} />
		{/if}
	</div>
</ListPage>

{#snippet about(m: Module)}
	<span
		class="grid min-w-0 flex-1 items-center gap-x-6 gap-y-0.5 lg:grid-cols-[15rem_minmax(0,1fr)]"
	>
		<span class="flex flex-wrap items-center gap-x-2 gap-y-1 font-medium">
			<span class="wrap-anywhere">{m.built_in ? m.name : short(m)}</span>
			{#if m.version}
				<span class="text-xs font-normal text-muted-foreground">{m.version}</span>
			{/if}
			{#if !m.built_in && !m.available}<Badge variant="secondary">{madeBy(m.source)}</Badge>{/if}
			{#each situation(m) as s (s.text)}
				<Badge variant={s.bad ? 'destructive' : 'outline'}>{s.text}</Badge>
			{/each}
		</span>
		<span class="text-pretty wrap-anywhere text-muted-foreground">
			{said(m.help).replaceAll('`', '')}
		</span>
	</span>
{/snippet}

{#snippet options(m: Module | Part)}
	{#if m.options?.length}
		<dl class="grid gap-x-6 gap-y-1.5 md:grid-cols-[9rem_minmax(0,1fr)]">
			{#each m.options as o (o.name)}
				<dt class="font-mono text-[13px]">{o.name}</dt>
				<dd class="mb-1.5 text-muted-foreground md:mb-0">
					{said(o.help.replace(/\s*Required\.$/, ''))}{#if o.required}<span class="text-foreground">
							{' ' + t('Required.')}
						</span>{/if}
				</dd>
			{/each}
		</dl>
	{:else}
		<p class="text-muted-foreground">{t('It has no options.')}</p>
	{/if}
	{#if m.returns?.length}
		<p class="text-muted-foreground">
			<Rich text={'With {save} it gives {values}.'}>
				{#snippet save()}<code>save_as</code>{/snippet}
				{#snippet values()}{#each m.returns ?? [] as r, i (r.name)}{i ? ', ' : ''}<code
							title={said(r.help)}
						>
							{r.name}
						</code>{/each}{/snippet}
			</Rich>
		</p>
	{/if}
{/snippet}

{#snippet more(m: Module)}
	{#if m.defect}
		<Problem
			text={m.newer
				? t('This version has a serious defect: {what}. Update it to correct that.', {
						what: said(m.defect)
					})
				: t('This version has a serious defect: {what}. It still works: nothing was turned off.', {
						what: said(m.defect)
					})}
		/>
	{/if}
	<p class="text-muted-foreground">
		{#if m.parts?.length}{t('A step uses one of its parts.')}{:else}<Rich
				text={'In a step, it is {name}.'}
			>
				{#snippet name()}<code>{m.name}</code>{/snippet}
			</Rich>{/if}
		{m.used_by?.length
			? t('Used by {tasks}.', { tasks: m.used_by.join(', ') })
			: t('No task uses it.')}
	</p>
	{#if m.dir}
		<p class="wrap-anywhere text-muted-foreground">
			<Rich text={'It is in {dir}, that other projects can use too, so it is only deleted there.'}>
				{#snippet dir()}<code>{m.dir}</code>{/snippet}
			</Rich>
		</p>
	{/if}
	{#if isAdmin()}
		<div class="flex flex-wrap gap-2.5">
			{#if m.newer && !m.problem}
				<Button disabled={!!busy} onclick={() => bring('/modules/update', [short(m)])}>
					{#if busy === short(m)}<Spinner data-icon="inline-start" />{/if}
					{t('Update to {version}', { version: m.newer })}
				</Button>
			{/if}
			<Button variant="outline" disabled={!!busy} onclick={() => turn(m)}>
				{m.disabled ? t('Enable') : t('Disable')}
			</Button>
			{#if !m.dir}
				<Button variant="outline" disabled={!!busy} onclick={() => ((gone = m), (deleting = true))}>
					{t('Delete')}
				</Button>
			{/if}
		</div>
	{/if}
{/snippet}

<ModuleFile bind:open={sending} done={load} />

<Confirm
	bind:open={deleting}
	title={t('Delete {name}?', { name: gone ? short(gone) : '' })}
	action={t('Delete')}
	danger
	run={remove}
>
	{gone?.used_by?.length
		? t('These tasks use it, and will not run: {tasks}.', { tasks: gone.used_by.join(', ') })
		: t('No task uses it.')}
	{#if gone && (gone.source !== 'official' || gone.changed)}
		{t('It has files that cannot be downloaded again.')}
	{/if}
</Confirm>
