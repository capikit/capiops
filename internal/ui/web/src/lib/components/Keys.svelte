<script lang="ts">
	import Copy from '@lucide/svelte/icons/copy';
	import Plus from '@lucide/svelte/icons/plus';
	import Trash2 from '@lucide/svelte/icons/trash-2';
	import { toast } from 'svelte-sonner';
	import { api, get, message } from '#lib/api.js';
	import { ago } from '#lib/format.js';
	import { session } from '#lib/session.svelte.js';
	import type { Key } from '#lib/types.js';
	import * as AlertDialog from '#lib/components/ui/alert-dialog/index.js';
	import { Badge } from '#lib/components/ui/badge/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Checkbox } from '#lib/components/ui/checkbox/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import { Label } from '#lib/components/ui/label/index.js';
	import Panel from './Panel.svelte';
	import Problem from './Problem.svelte';

	let keys = $state<Key[]>([]);
	let error = $state('');
	let creating = $state(false);
	let name = $state('');
	let readOnly = $state(true);
	let formError = $state('');
	let busy = $state(false);
	let given = $state<{ name: string; token: string }>();
	let sure = $state<Key>();

	const looks = $derived(session.me?.read_only);

	const load = () =>
		get<Key[]>('/api-keys').then(
			(k) => ((keys = k), (error = '')),
			(e) => (error = message(e))
		);
	load();

	function start() {
		name = formError = '';
		readOnly = true;
		creating = true;
	}

	async function create() {
		busy = true;
		formError = '';
		try {
			const { token } = await api<{ token: string }>('POST', '/api-keys', {
				name,
				read_only: readOnly
			});
			creating = false;
			given = { name, token };
			await load();
		} catch (e) {
			formError = message(e);
		} finally {
			busy = false;
		}
	}

	async function remove() {
		const key = sure;
		sure = undefined;
		if (!key) return;
		try {
			await api('DELETE', `/api-keys/${key.id}`);
			await load();
		} catch (e) {
			error = message(e);
		}
	}

	async function copy() {
		try {
			await navigator.clipboard.writeText(given!.token);
			toast.success('Copied');
		} catch {
			toast.error('The browser did not let it copy. Select the text instead.');
		}
	}
</script>

<section class="space-y-3">
	<div class="flex flex-wrap items-center justify-between gap-3">
		<div class="min-w-0 flex-1 basis-60">
			<h2 class="text-sm font-medium">Your keys</h2>
			<p class="text-sm text-muted-foreground">
				For your terminals, your AI agents, and programs that use the API, like capiflow.
			</p>
		</div>
		{#if !looks}<Button variant="outline" onclick={start}><Plus /> New key</Button>{/if}
	</div>
	<Problem text={error} />
	{#if keys.length}
		<ul class="divide-y rounded-lg border bg-card">
			{#each keys as k (k.id)}
				<li class="flex min-h-14 items-center gap-3 px-3 py-2 md:px-4">
					<div class="min-w-0 flex-1">
						<p class="flex flex-wrap items-center gap-2">
							<span class="font-medium wrap-anywhere">{k.name}</span>
							{#if k.agent}<Badge variant="outline">AI agent</Badge>{/if}
							{#if k.read_only}<Badge variant="secondary">read-only</Badge>{/if}
						</p>
						<p class="text-sm wrap-anywhere text-muted-foreground">
							Starts with <code>{k.prefix}</code>. {k.used
								? `Last used ${ago(k.used)}.`
								: 'Not used yet.'}
						</p>
					</div>
					{#if !looks}
						<Button
							variant="ghost"
							size="icon"
							aria-label="Delete {k.name}"
							onclick={() => (sure = k)}
						>
							<Trash2 />
						</Button>
					{/if}
				</li>
			{/each}
		</ul>
	{/if}
</section>

<Panel bind:open={creating} title="New key" error={formError} onsubmit={create}>
	<div class="space-y-2">
		<Label for="key">Name, with lowercase letters, numbers and _</Label>
		<Input
			id="key"
			bind:value={name}
			placeholder="capiflow"
			pattern="[a-z_][a-z0-9_]*"
			autocapitalize="off"
			autocomplete="off"
			required
		/>
	</div>
	<div class="space-y-1">
		<Label class="min-h-11 font-normal md:min-h-0">
			<Checkbox bind:checked={readOnly} /> Read-only
		</Label>
		<p class="text-sm text-muted-foreground">
			{readOnly
				? 'It sees everything that you see, and changes nothing.'
				: 'It does everything that you do. Treat it like a password.'}
		</p>
	</div>
	{#snippet footer()}
		<Button type="submit" disabled={busy}>Create</Button>
	{/snippet}
</Panel>

<Panel
	bind:open={() => !!given, (o) => !o && (given = undefined)}
	title="Key {given?.name}"
	about="It is not shown again."
	onsubmit={copy}
>
	<code class="block rounded-md bg-muted px-3 py-2 text-sm wrap-anywhere select-all">
		{given?.token}
	</code>
	{#snippet footer()}
		<Button variant="outline" onclick={() => (given = undefined)}>Close</Button>
		<Button type="submit"><Copy /> Copy the key</Button>
	{/snippet}
</Panel>

<AlertDialog.Root bind:open={() => !!sure, (o) => !o && (sure = undefined)}>
	<AlertDialog.Content>
		<AlertDialog.Header>
			<AlertDialog.Title>Delete {sure?.name}?</AlertDialog.Title>
			<AlertDialog.Description>
				What uses this key stops working at once, also a browser that came in with it.
			</AlertDialog.Description>
		</AlertDialog.Header>
		<AlertDialog.Footer>
			<AlertDialog.Cancel>Cancel</AlertDialog.Cancel>
			<AlertDialog.Action variant="destructive" onclick={remove}>Delete</AlertDialog.Action>
		</AlertDialog.Footer>
	</AlertDialog.Content>
</AlertDialog.Root>
