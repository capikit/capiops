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
	import { t } from '#lib/i18n/text.js';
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

<Command.Dialog
	bind:open={session.searching}
	title={t('Search')}
	description={t('Hosts, tasks and pages')}
>
	<Command.Input placeholder={t('Search hosts, tasks and pages')} />
	<Command.List class="max-h-[60dvh]">
		<Command.Empty>{t('Nothing with this name.')}</Command.Empty>
		<Command.Group heading={t('Hosts')}>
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
		<Command.Group heading={t('Tasks')}>
			{#each (fleet.tasks ?? []).filter((x) => x.name) as x (x.file + x.line)}
				<Command.Item
					value="{t('task')} {x.name}"
					onSelect={() => then(() => goto(link(`/tasks/${encodeURIComponent(x.name)}`)))}
				>
					<ListChecks />
					{x.name}
				</Command.Item>
			{/each}
		</Command.Group>
		{#if secrets.length}
			<Command.Group heading={t('Vault')}>
				{#each secrets as s (s.name)}
					<Command.Item
						value="{t('Vault')} {s.name} {s.description ?? ''}"
						onSelect={() => then(() => goto(link(`/vault/${encodeURIComponent(s.name)}`)))}
					>
						<KeyRound />
						{s.name}
						<Command.Shortcut>{kindOf(s.kind).label}</Command.Shortcut>
					</Command.Item>
				{/each}
			</Command.Group>
		{/if}
		<Command.Group heading={t('Run')}>
			{#if isAdmin()}
				<Command.Item value={t('Run a command')} onSelect={() => then(() => ask({}))}>
					<SquareTerminal />
					{t('Run a command')}
				</Command.Item>
				{#each (fleet.hosts ?? []).filter((h) => !h.protected) as h (h.name)}
					<Command.Item
						value="{t('Open {name} in a terminal', { name: h.name })} ssh"
						onSelect={() => then(() => (session.terminal = h.name))}
					>
						<Terminal />
						{t('Open {name} in a terminal', { name: h.name })}
					</Command.Item>
				{/each}
			{/if}
			{#each (fleet.tasks ?? []).filter((x) => x.name && !x.error && canRun(x)) as x (x.file + x.line)}
				<Command.Item
					value={t('Run {name}', { name: x.name })}
					onSelect={() => then(() => ask({ task: x }))}
				>
					<Play />
					{t('Run {name}', { name: x.name })}
				</Command.Item>
			{/each}
		</Command.Group>
		<Command.Group heading={t('Projects')}>
			{#each projects.filter((p) => p.name !== project()) as p (p.name)}
				<Command.Item
					value="{t('project')} {p.name}"
					onSelect={() => then(() => goto(linkIn(p.name)))}
				>
					<FolderOpen />
					{p.name}
				</Command.Item>
			{/each}
			<Command.Item value={t('All projects')} onSelect={() => then(() => goto('/'))}>
				<LayoutGrid />
				{t('All projects')}
			</Command.Item>
		</Command.Group>
		<Command.Group heading={t('Pages')}>
			{#each places as p (p.href)}
				<Command.Item
					value="{t('page')} {p.label}{p.href.endsWith('/vault')
						? ' ' + t('credentials keys passwords')
						: ''}"
					onSelect={() => then(() => goto(p.href))}
				>
					<CornerDownRight />
					{p.label}
				</Command.Item>
			{/each}
		</Command.Group>
	</Command.List>
</Command.Dialog>
