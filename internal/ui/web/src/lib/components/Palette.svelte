<script lang="ts">
	import { goto } from '$app/navigation';
	import FolderOpen from '@lucide/svelte/icons/folder-open';
	import LayoutGrid from '@lucide/svelte/icons/layout-grid';
	import Play from '@lucide/svelte/icons/play';
	import Server from '@lucide/svelte/icons/server';
	import ListChecks from '@lucide/svelte/icons/list-checks';
	import SquareTerminal from '@lucide/svelte/icons/square-terminal';
	import KeyRound from '@lucide/svelte/icons/key-round';
	import Terminal from '@lucide/svelte/icons/terminal';
	import CornerDownRight from '@lucide/svelte/icons/corner-down-right';
	import { canRun, fleet } from '#lib/fleet.svelte.js';
	import { get } from '#lib/api.js';
	import { here, link, linkIn, project } from '#lib/here.js';
	import { ask, isAdmin, keepsVault, session } from '#lib/session.svelte.js';
	import type { Project, Secret } from '#lib/types.js';
	import { kindOf } from '#lib/vault.js';
	import * as Command from '#lib/components/ui/command/index.js';

	let { places, projects }: { places: { href: string; label: string }[]; projects: Project[] } =
		$props();

	/** The names of the vault, read each time that the search opens. */
	let secrets = $state<Secret[]>([]);
	$effect(() => {
		if (!session.searching) return;
		secrets = [];
		if (project() && keepsVault())
			get<Secret[]>(here('/secrets')).then(
				(all) => (secrets = all),
				() => {}
			);
	});

	function then(what: () => unknown) {
		session.searching = false;
		what();
	}
</script>

<svelte:window
	onkeydown={(e) => {
		if (session.terminal) return; // there, it is of the shell
		if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === 'k') {
			e.preventDefault();
			session.searching = !session.searching;
		}
	}}
/>

<Command.Dialog bind:open={session.searching} title="Search" description="Hosts, tasks and pages">
	<Command.Input placeholder="Search hosts, tasks and pages" />
	<Command.List class="max-h-[60dvh]">
		<Command.Empty>Nothing with this name.</Command.Empty>
		<Command.Group heading="Hosts">
			{#each fleet.hosts ?? [] as h (h.name)}
				<Command.Item
					value="host {h.name} {h.groups.join(' ')}"
					onSelect={() => then(() => goto(link(`/hosts/${encodeURIComponent(h.name)}`)))}
				>
					<Server />
					{h.name}
					<Command.Shortcut>{h.address}</Command.Shortcut>
				</Command.Item>
			{/each}
		</Command.Group>
		<Command.Group heading="Tasks">
			{#each (fleet.tasks ?? []).filter((t) => t.name) as t (t.file + t.line)}
				<Command.Item
					value="task {t.name}"
					onSelect={() => then(() => goto(link(`/tasks/${encodeURIComponent(t.name)}`)))}
				>
					<ListChecks />
					{t.name}
				</Command.Item>
			{/each}
		</Command.Group>
		{#if secrets.length}
			<Command.Group heading="Vault">
				{#each secrets as s (s.name)}
					<Command.Item
						value="vault {s.name} {s.description ?? ''}"
						onSelect={() => then(() => goto(link(`/vault/${encodeURIComponent(s.name)}`)))}
					>
						<KeyRound />
						{s.name}
						<Command.Shortcut>{kindOf(s.kind).label}</Command.Shortcut>
					</Command.Item>
				{/each}
			</Command.Group>
		{/if}
		<Command.Group heading="Run">
			{#if isAdmin()}
				<Command.Item value="run a command" onSelect={() => then(() => ask({}))}>
					<SquareTerminal /> Run a command
				</Command.Item>
				{#each (fleet.hosts ?? []).filter((h) => !h.protected) as h (h.name)}
					<Command.Item
						value="open terminal ssh {h.name}"
						onSelect={() => then(() => (session.terminal = h.name))}
					>
						<Terminal /> Open {h.name} in a terminal
					</Command.Item>
				{/each}
			{/if}
			{#each (fleet.tasks ?? []).filter((t) => t.name && !t.error && canRun(t)) as t (t.file + t.line)}
				<Command.Item value="run {t.name}" onSelect={() => then(() => ask({ task: t }))}>
					<Play /> Run {t.name}
				</Command.Item>
			{/each}
		</Command.Group>
		<Command.Group heading="Projects">
			{#each projects.filter((p) => p.name !== project()) as p (p.name)}
				<Command.Item value="project {p.name}" onSelect={() => then(() => goto(linkIn(p.name)))}>
					<FolderOpen />
					{p.name}
				</Command.Item>
			{/each}
			<Command.Item value="all projects" onSelect={() => then(() => goto('/'))}>
				<LayoutGrid /> All projects
			</Command.Item>
		</Command.Group>
		<Command.Group heading="Pages">
			{#each places as p (p.href)}
				<Command.Item
					value="page {p.label}{p.label === 'Vault' ? ' credentials keys passwords' : ''}"
					onSelect={() => then(() => goto(p.href))}
				>
					<CornerDownRight />
					{p.label}
				</Command.Item>
			{/each}
		</Command.Group>
	</Command.List>
</Command.Dialog>
