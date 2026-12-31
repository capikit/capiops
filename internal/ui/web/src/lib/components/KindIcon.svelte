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
	// The picture of a kind of secret, always beside its name.
	let { kind }: { kind: string } = $props();
	const Icon = $derived(icons[kind] ?? FileText);
</script>

<span
	class="grid size-8 shrink-0 place-items-center rounded-md bg-muted text-foreground"
	aria-hidden="true"
>
	<Icon class="size-4" />
</span>
