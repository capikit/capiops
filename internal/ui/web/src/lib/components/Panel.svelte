<script lang="ts">
	import type { Snippet } from 'svelte';
	import Problem from './Problem.svelte';
	import * as Dialog from '#lib/components/ui/dialog/index.js';

	// The whole screen on a phone, a centered window on a computer. What closes it
	// is at the height of the title.
	let {
		open = $bindable(),
		title,
		about,
		error = '',
		typed = false,
		onsubmit,
		children,
		footer
	}: {
		open: boolean;
		title: string;
		about?: string;
		error?: string;
		/** There is something to lose in it, so a click outside does not close it. */
		typed?: boolean;
		onsubmit: () => void;
		children: Snippet;
		footer: Snippet;
	} = $props();
</script>

<Dialog.Root bind:open>
	<Dialog.Content
		interactOutsideBehavior={typed ? 'ignore' : 'close'}
		class="p-0 **:data-[slot=dialog-close]:top-2 max-sm:top-0 max-sm:left-0 max-sm:h-dvh max-sm:max-h-none max-sm:w-screen max-sm:max-w-none max-sm:translate-x-0 max-sm:translate-y-0 max-sm:rounded-none sm:max-w-lg"
	>
		<form
			class="flex max-h-dvh min-h-0 flex-col max-sm:h-dvh sm:max-h-[85dvh]"
			onsubmit={(e) => {
				e.preventDefault();
				onsubmit();
			}}
		>
			<Dialog.Header class="p-4 pr-12 text-left">
				<Dialog.Title>{title}</Dialog.Title>
				<Dialog.Description class={about ? '' : 'sr-only'}>{about ?? title}</Dialog.Description>
			</Dialog.Header>
			<div class="min-h-0 flex-1 space-y-5 overflow-y-auto px-4 pt-1 pb-4">
				{@render children()}
			</div>
			<!-- Beside the button that was pressed, wherever the form is. -->
			{#if error}<div class="px-4 pb-3"><Problem text={error} /></div>{/if}
			<div class="flex gap-2 border-t p-3 *:flex-1 sm:justify-end sm:*:flex-none">
				{@render footer()}
			</div>
		</form>
	</Dialog.Content>
</Dialog.Root>
