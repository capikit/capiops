<script lang="ts" module>
	import AlignLeft from '@lucide/svelte/icons/align-left';
	import Archive from '@lucide/svelte/icons/archive';
	import Blocks from '@lucide/svelte/icons/blocks';
	import BrickWallShield from '@lucide/svelte/icons/brick-wall-shield';
	import Clock from '@lucide/svelte/icons/clock';
	import FileText from '@lucide/svelte/icons/file-text';
	import Files from '@lucide/svelte/icons/files';
	import Folder from '@lucide/svelte/icons/folder';
	import GitBranch from '@lucide/svelte/icons/git-branch';
	import Globe from '@lucide/svelte/icons/globe';
	import Hourglass from '@lucide/svelte/icons/hourglass';
	import Link from '@lucide/svelte/icons/link';
	import ListChecks from '@lucide/svelte/icons/list-checks';
	import Package from '@lucide/svelte/icons/package';
	import Power from '@lucide/svelte/icons/power';
	import Server from '@lucide/svelte/icons/server';
	import SquareTerminal from '@lucide/svelte/icons/square-terminal';
	import Tag from '@lucide/svelte/icons/tag';
	import User from '@lucide/svelte/icons/user';
	import Users from '@lucide/svelte/icons/users';

	const icons: Record<string, typeof Package> = {
		archive: Archive,
		copy: Files,
		cron: Clock,
		directory: Folder,
		file: FileText,
		git: GitBranch,
		group: Users,
		host: Server,
		hostname: Tag,
		http: Globe,
		lines: AlignLeft,
		link: Link,
		package: Package,
		run: SquareTerminal,
		service: Power,
		task: ListChecks,
		user: User,
		wait: Hourglass,
		'module.firewall': BrickWallShield
	};
	export const moduleIcon = (module: string) => icons[module] ?? Blocks;
</script>

<script lang="ts">
	let { module, class: className = 'size-4' }: { module: string; class?: string } = $props();
	const Icon = $derived(moduleIcon(module));
</script>

<Icon class={className} aria-hidden="true" />
