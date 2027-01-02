<script lang="ts">
	import Trash2 from '@lucide/svelte/icons/trash-2';
	import { toast } from 'svelte-sonner';
	import { api, ApiError, get, message } from '#lib/api.js';
	import { t } from '#lib/i18n/text.js';
	import Rich from '#lib/i18n/Rich.svelte';
	import { ago } from '#lib/format.js';
	import type { Key } from '#lib/types.js';
	import { Badge } from '#lib/components/ui/badge/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Checkbox } from '#lib/components/ui/checkbox/index.js';
	import * as Field from '#lib/components/ui/field/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import { Label } from '#lib/components/ui/label/index.js';
	import { Spinner } from '#lib/components/ui/spinner/index.js';
	import Confirm from './Confirm.svelte';
	import FormField from './FormField.svelte';
	import LoadFailed from './LoadFailed.svelte';
	import Panel from './Panel.svelte';
	import Section from './Section.svelte';
	import TokenOnce from './TokenOnce.svelte';

	let keys = $state<Key[]>();
	let error = $state('');
	let creating = $state(false);
	let name = $state('');
	let readOnly = $state(true);
	let formError = $state('');
	let busy = $state(false);
	let nameError = $state('');
	/** Shown only once. */
	let given = $state('');
	let deleting = $state(false);
	let gone = $state<Key>();

	const load = () =>
		get<Key[]>('/api-keys').then(
			(k) => ((keys = k), (error = '')),
			(e) => (error = message(e))
		);
	load();

	function start() {
		name = formError = nameError = '';
		readOnly = true;
		creating = true;
	}

	async function create() {
		busy = true;
		formError = nameError = '';
		try {
			const { token } = await api<{ token: string }>('POST', '/api-keys', {
				name,
				read_only: readOnly
			});
			creating = false;
			given = token;
			await load();
		} catch (e) {
			if (e instanceof ApiError && e.code === 'exists') nameError = message(e);
			else formError = message(e);
		} finally {
			busy = false;
		}
	}

	async function remove() {
		if (!gone) return;
		await api('DELETE', `/api-keys/${gone.id}`);
		toast.success(t('Deleted {name}', { name: gone.name }));
		await load();
	}
</script>

<Section title={t('Your keys')}>
	<div class="overflow-hidden rounded-xl bg-card">
		<div class="flex flex-wrap items-center justify-between gap-x-6 gap-y-3 p-4">
			<p class="min-w-0 flex-1 basis-60 text-sm text-pretty text-muted-foreground">
				{t('For your terminals, your AI agents, and programs that use the API, like capiflow.')}
			</p>
			<Button variant="outline" onclick={start}>
				{t('New key')}
			</Button>
		</div>
		{#if error}<div class="px-4 pb-4"><LoadFailed text={error} retry={load} /></div>{/if}
		{#if keys?.length}
			<ul class="divide-y border-t">
				{#each keys as k (k.id)}
					<li class="flex min-h-14 items-center gap-3 py-2 pr-2 pl-4">
						<div class="min-w-0 flex-1">
							<p class="flex flex-wrap items-center gap-2 text-sm">
								<span class="font-medium wrap-anywhere">{k.name}</span>
								{#if k.agent}<Badge variant="outline">{t('AI agent')}</Badge>{/if}
								{#if k.read_only}<Badge variant="secondary">{t('read-only')}</Badge>{/if}
							</p>
							<p class="text-xs wrap-anywhere text-muted-foreground">
								{#snippet prefix()}<code>{k.prefix}</code>{/snippet}
								{#if k.used}
									<Rich
										text={'Starts with {prefix}, last used {when}'}
										vars={{ when: ago(k.used) }}
										{prefix}
									/>
								{:else}
									<Rich text={'Starts with {prefix}, not used yet'} {prefix} />
								{/if}
							</p>
						</div>
						<Button
							variant="ghost"
							size="icon"
							class="text-muted-foreground"
							aria-label={t('Delete {name}', { name: k.name })}
							onclick={() => ((gone = k), (deleting = true))}
						>
							<Trash2 />
						</Button>
					</li>
				{/each}
			</ul>
		{/if}
	</div>
</Section>

<Panel
	bind:open={creating}
	title={t('New key')}
	about={t('It opens the API as you, from a program or another device.')}
	error={formError}
	typed
	onsubmit={create}
>
	<Field.Group class="gap-6">
		<FormField
			id="key"
			label={t('Name')}
			help={t('Lowercase letters, numbers and _')}
			error={nameError}
		>
			{#snippet children(p)}
				<Input
					{...p}
					bind:value={name}
					oninput={() => (nameError = '')}
					placeholder="capiflow"
					pattern="[a-z_][a-z0-9_]*"
					title={t('Lowercase letters, numbers and _')}
					autocapitalize="off"
					autocomplete="off"
					spellcheck={false}
					required
				/>
			{/snippet}
		</FormField>
		<div class="flex flex-col gap-1">
			<Label class="min-h-11 font-normal md:min-h-0">
				<Checkbox bind:checked={readOnly} />
				{t('Read-only')}
			</Label>
			<p class="text-sm text-muted-foreground">
				{readOnly
					? t('It sees everything that you see, and changes nothing.')
					: t('It does everything that you do. Treat it like a password.')}
			</p>
		</div>
	</Field.Group>
	{#snippet footer()}
		<Button variant="outline" onclick={() => (creating = false)}>{t('Cancel')}</Button>
		<Button type="submit" disabled={busy}>
			{#if busy}<Spinner data-icon="inline-start" />{/if}
			{t('Create')}
		</Button>
	{/snippet}
</Panel>

<TokenOnce
	bind:value={given}
	title={t('Key {name}', { name })}
	about={t('It is shown only now. Keep it where the program reads it.')}
	copy={t('Copy the key')}
/>

<Confirm
	bind:open={deleting}
	title={t('Delete {name}?', { name: gone?.name ?? '' })}
	action={t('Delete')}
	danger
	run={remove}
>
	{t('What uses this key stops working at once.')}
</Confirm>
