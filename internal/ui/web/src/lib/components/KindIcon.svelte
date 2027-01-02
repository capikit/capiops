<script lang="ts" module>
	import type { Component } from 'svelte';
	import FileBadge from '@lucide/svelte/icons/file-badge';
	import FileText from '@lucide/svelte/icons/file-text';
	import KeyRound from '@lucide/svelte/icons/key-round';
	import Rows3 from '@lucide/svelte/icons/rows-3';
	import Ticket from '@lucide/svelte/icons/ticket';
	import UserRound from '@lucide/svelte/icons/user-round';

	const icons: Record<string, Component<{ class?: string }>> = {
		ssh_key: KeyRound,
		login: UserRound,
		token: Ticket,
		text: FileText,
		certificate: FileBadge,
		fields: Rows3
	};
</script>

<script lang="ts">
	import Tile from './Tile.svelte';

	// The picture of a kind of secret, always beside its name.
	let { kind }: { kind: string } = $props();
	const icon = $derived(icons[kind] ?? FileText);
</script>

<Tile {icon} />
