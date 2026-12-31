<script lang="ts">
	import { goto } from '$app/navigation';
	import FolderInput from '@lucide/svelte/icons/folder-input';
	import Plus from '@lucide/svelte/icons/plus';
	import { api, get, message } from '#lib/api.js';
	import { light, readProject } from '#lib/fleet.svelte.js';
	import { ago, many, runName } from '#lib/format.js';
	import { linkIn } from '#lib/here.js';
	import { isAdmin, session } from '#lib/session.svelte.js';
	import type { Project, Run, Vault } from '#lib/types.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import { Label } from '#lib/components/ui/label/index.js';
	import Lamp from '#lib/components/Lamp.svelte';
	import Mascot from '#lib/components/Mascot.svelte';
	import MasterPassword from '#lib/components/MasterPassword.svelte';
	import Page from '#lib/components/Page.svelte';
	import Panel from '#lib/components/Panel.svelte';
	import Problem from '#lib/components/Problem.svelte';
	import Restore from '#lib/components/Restore.svelte';

	let projects = $state<Project[]>();
	let vault = $state<Vault>();
	let error = $state('');
	let creating = $state(false);
	let restoring = $state(false);
	let name = $state('');
	let dir = $state('');
	let elsewhere = $state(false);
	let formError = $state('');
	let busy = $state(false);
	const first = $derived(projects?.length === 0 && isAdmin());

	async function load() {
		try {
			[projects, vault] = await Promise.all([get<Project[]>('/projects'), get<Vault>('/vault')]);
			error = '';
			// Who has only one does not need to choose it, when they arrive.
			if (!session.arrived && projects.length === 1)
				await goto(linkIn(projects[0].name), { replaceState: true });
		} catch (e) {
			error = message(e);
		}
		session.arrived = true;
	}
	load();

	async function create() {
		formError = '';
		busy = true;
		const start = first;
		try {
			await api('POST', '/projects', { name, dir: dir.trim() });
			await goto(linkIn(name, start ? '/hosts/new' : '/'));
		} catch (e) {
			formError = message(e);
		} finally {
			busy = false;
		}
	}

	/** A change is a good end too. */
	function ended(r: Run) {
		const how = light(r);
		return how === 'changed' ? 'ok' : how === 'missed' || how === 'stopped' ? 'unknown' : how;
	}

	const restored = () => (readProject(), load());
</script>

<svelte:window onfocus={load} />

{#snippet nameField()}
	<div class="space-y-2">
		<Label for="project-name">Name, with lowercase letters, numbers, - and _</Label>
		<Input
			id="project-name"
			bind:value={name}
			placeholder="my-servers"
			pattern="[a-z0-9][a-z0-9_\-]*"
			autocapitalize="off"
			autocomplete="off"
			required
		/>
	</div>
	{#if elsewhere}
		<div class="space-y-2">
			<Label for="project-dir">
				Directory, in {session.me?.central ? 'the server' : 'this computer'}
			</Label>
			<Input
				id="project-dir"
				bind:value={dir}
				placeholder="~/work/servers"
				autocapitalize="off"
				autocomplete="off"
				spellcheck="false"
				autofocus
			/>
			<p class="text-sm text-muted-foreground">
				If there is a project there already, it comes in as it is. Empty, it stays with the others.
			</p>
		</div>
	{:else}
		<Button variant="link" class="h-auto p-0" onclick={() => (elsewhere = true)}>
			Choose where its files stay
		</Button>
	{/if}
{/snippet}

{#if first && vault}
	<Page title={vault.exists ? 'Your first project' : 'Welcome to capiops'}>
		<div class="mx-auto max-w-md space-y-6 pb-8 md:mx-0">
			<Mascot pose="waving" class="w-28" />
			{#if !vault.exists}
				<div class="space-y-1">
					<h2 class="font-medium">First, your master password</h2>
					<MasterPassword done={load} />
				</div>
				<p class="border-t pt-4 text-sm text-muted-foreground">
					Coming from another computer?
					<Button variant="link" class="h-auto p-0" onclick={() => (restoring = true)}>
						Restore a backup
					</Button>
				</p>
			{:else}
				<form
					class="space-y-5"
					onsubmit={(e) => {
						e.preventDefault();
						create();
					}}
				>
					<p class="text-sm text-muted-foreground">
						A project keeps servers that go together, like the ones of a company or of your house.
						You can have as many as you want.
					</p>
					{@render nameField()}
					<Problem text={formError} />
					<Button type="submit" disabled={busy}>Create and add a server</Button>
				</form>
			{/if}
		</div>
	</Page>
{:else}
	<Page title="Projects" bar={isAdmin() ? bar : undefined}>
		<Problem text={error} />
		{#if projects?.length === 0}
			<p class="py-10 text-center text-muted-foreground">
				There is no project for you yet. Ask who gave you the link.
			</p>
		{:else if projects}
			<ul class="grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
				{#each projects as p (p.name)}
					<li class="relative space-y-3 rounded-lg border bg-card p-4 hover:bg-accent">
						<div>
							<a
								href={linkIn(p.name)}
								class="font-medium wrap-anywhere after:absolute after:inset-0"
							>
								{p.name}
							</a>
							{#if !p.error}<p class="text-sm text-muted-foreground">
									{many(p.hosts, 'host')}
								</p>{/if}
						</div>
						{#if p.error}
							<p class="text-sm wrap-anywhere text-destructive">{p.error}</p>
						{:else if p.last}
							<p class="flex items-center gap-2 text-sm">
								<Lamp light={ended(p.last)} />
								<span class="truncate">{runName(p.last)}</span>
								<span class="ml-auto shrink-0 text-muted-foreground">{ago(p.last.started)}</span>
							</p>
						{:else}
							<p class="text-sm text-muted-foreground">Nothing has run yet.</p>
						{/if}
						{#if p.waiting}
							<a
								href={linkIn(p.name, '/approvals')}
								class="relative z-10 text-sm font-medium text-changed hover:underline"
							>
								{p.waiting === 1 ? '1 request waits' : `${p.waiting} requests wait`} for approval
							</a>
						{/if}
					</li>
				{/each}
			</ul>
		{/if}
	</Page>
{/if}

{#snippet bar()}
	<Button variant="outline" onclick={() => (restoring = true)}>
		<FolderInput /> Restore a backup
	</Button>
	<Button onclick={() => ((name = dir = formError = ''), (elsewhere = false), (creating = true))}>
		<Plus /> New project
	</Button>
{/snippet}

<Panel bind:open={creating} title="New project" error={formError} onsubmit={create}>
	{#if creating}{@render nameField()}{/if}
	{#snippet footer()}<Button type="submit" disabled={busy}>Create</Button>{/snippet}
</Panel>

<Restore bind:open={restoring} done={restored} />
