<script lang="ts">
	import '@xterm/xterm/css/xterm.css';
	import { Terminal } from '@xterm/xterm';
	import { FitAddon } from '@xterm/addon-fit';
	import RotateCw from '@lucide/svelte/icons/rotate-cw';
	import { ApiError, message, withVault } from '#lib/api.js';
	import { here } from '#lib/here.js';
	import { t } from '#lib/i18n/text.js';
	import { session } from '#lib/session.svelte.js';
	import { howItEnded, type ShellEnd } from '#lib/shell.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import * as Dialog from '#lib/components/ui/dialog/index.js';

	// A host opened in the browser, as cops ssh does in a terminal. It lives only
	// while this window is open.
	let { host }: { host: string } = $props();

	let place = $state<HTMLDivElement>();
	let ended = $state('');
	let round = $state(0);

	// This window gives its place to the one of the master password. When it is
	// back, it connects again.
	async function unlock(why: ShellEnd) {
		let asked = false;
		try {
			const opened = await withVault(async () => {
				if (asked) return true;
				asked = true;
				throw new ApiError(why.message ?? '', String(why.code));
			});
			if (!opened) session.terminal = '';
		} catch (e) {
			ended = message(e);
		}
	}

	$effect(() => {
		void round;
		if (!place) return;
		ended = '';
		const color = (name: string) => getComputedStyle(place!).getPropertyValue(name).trim();
		const term = new Terminal({
			cursorBlink: true,
			fontSize: 13,
			fontFamily: color('--font-mono') || 'monospace',
			theme: {
				background: color('--background'),
				foreground: color('--foreground'),
				cursor: color('--primary'),
				cursorAccent: color('--background'),
				selectionBackground: color('--input')
			}
		});
		const fit = new FitAddon();
		term.loadAddon(fit);
		term.open(place);
		fit.fit();
		// With something selected, Ctrl+C copies it. With nothing, it goes there.
		term.attachCustomKeyEventHandler(
			(e) => !(e.ctrlKey && !e.shiftKey && e.key === 'c' && term.hasSelection())
		);
		const socket = new WebSocket(
			location.origin.replace(/^http/, 'ws') +
				'/api/v1' +
				here(`/hosts/${encodeURIComponent(host)}/terminal`)
		);
		socket.binaryType = 'arraybuffer';
		let left = false;
		const open = () => socket.readyState === WebSocket.OPEN;
		const size = () => socket.send(JSON.stringify({ rows: term.rows, cols: term.cols }));
		const text = new TextEncoder();
		socket.onopen = () => (size(), term.focus());
		socket.onmessage = (e) => {
			if (left) return;
			if (typeof e.data !== 'string') return term.write(new Uint8Array(e.data));
			const end = JSON.parse(e.data) as ShellEnd;
			ended = howItEnded(end);
			if (end.code === 'vault_locked') unlock(end);
		};
		socket.onclose = () => left || (ended ||= t('The connection with capiops was lost.'));
		term.onData((d) => open() && socket.send(text.encode(d)));
		term.onBinary((d) => open() && socket.send(Uint8Array.from(d, (c) => c.charCodeAt(0))));
		term.onResize(() => open() && size());
		const watch = new ResizeObserver(() => fit.fit());
		watch.observe(place);
		return () => {
			left = true;
			watch.disconnect();
			socket.close();
			term.dispose();
		};
	});
</script>

<!-- Esc is for the programs there, and a click outside does not end the work. -->
<Dialog.Root
	bind:open={() => !session.unlock, (o) => o || session.unlock || (session.terminal = '')}
>
	<Dialog.Content
		class="flex h-[85dvh] flex-col gap-0 overflow-hidden p-0 max-sm:h-dvh max-sm:max-h-dvh max-sm:max-w-none max-sm:rounded-none sm:max-w-[min(64rem,calc(100%-2rem))]"
		escapeKeydownBehavior="ignore"
		interactOutsideBehavior="ignore"
	>
		<Dialog.Header class="gap-1 border-b py-3 pr-14 pl-4">
			<Dialog.Title>{host}</Dialog.Title>
			<Dialog.Description class="text-xs">
				{t('Closing this window ends what runs in it. Ctrl+Shift+V pastes.')}
			</Dialog.Description>
		</Dialog.Header>
		<!-- Dark also in the light mode: the programs there choose their colors for it. -->
		<div class="dark min-h-0 flex-1 bg-background p-3">
			<div bind:this={place} class="size-full"></div>
		</div>
		{#if ended}
			<div class="flex items-center gap-3 border-t py-3 pr-3 pl-4" role="status">
				<span class="min-w-0 flex-1 text-sm wrap-anywhere text-muted-foreground">{ended}</span>
				<Button variant="outline" onclick={() => round++}>
					<RotateCw data-icon="inline-start" />
					{t('Open again')}
				</Button>
			</div>
		{/if}
	</Dialog.Content>
</Dialog.Root>
