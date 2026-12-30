<script lang="ts">
	import { toast } from 'svelte-sonner';
	import { api, get, message } from '#lib/api.js';
	import { session } from '#lib/session.svelte.js';
	import type { Setting } from '#lib/types.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import { Label } from '#lib/components/ui/label/index.js';
	import * as Select from '#lib/components/ui/select/index.js';
	import Problem from './Problem.svelte';

	/** The route of the API that has them. */
	let { path }: { path: string } = $props();

	let settings = $state<Setting[]>([]);
	let edited = $state<Record<string, string>>({});
	let error = $state('');

	const load = () =>
		get<Setting[]>(path).then(
			(s) => (settings = s),
			(e) => (error = message(e))
		);
	$effect(() => void load());

	async function save(name: string, value: string) {
		error = '';
		try {
			await api('PUT', path + '/' + name, { value });
			delete edited[name];
			await load();
			toast.success('Saved');
		} catch (e) {
			error = message(e);
		}
	}
</script>

<!-- Someone can have changed the file meanwhile. -->
<svelte:window onfocus={load} />

<Problem text={error} />
{#each settings as s (s.name)}
	{const value = $derived(edited[s.name] ?? s.value)}
	<form
		class="space-y-2"
		onsubmit={(e) => {
			e.preventDefault();
			save(s.name, value);
		}}
	>
		<Label for={s.name} class="leading-snug font-normal">
			{s.help.replaceAll('`', '')}
		</Label>
		<div class="flex gap-2">
			{#if s.values}
				<Select.Root
					type="single"
					{value}
					onValueChange={(v) => save(s.name, v)}
					disabled={!!s.env}
				>
					<Select.Trigger id={s.name} class="h-10 w-full">{value}</Select.Trigger>
					<Select.Content>
						{#each s.values as v (v)}
							<Select.Item value={v} class="min-h-10">{v}</Select.Item>
						{/each}
					</Select.Content>
				</Select.Root>
			{:else}
				<Input
					id={s.name}
					bind:value={() => value, (v) => (edited[s.name] = v)}
					inputmode={s.name === 'forks' || s.name === 'keep_runs' ? 'numeric' : undefined}
					autocapitalize="off"
					autocomplete="off"
					disabled={!!s.env}
				/>
			{/if}
			{#if value !== s.value}
				<Button type="submit">Save</Button>
			{:else if s.value !== s.default && !s.env}
				<Button type="button" variant="ghost" onclick={() => save(s.name, '')}>
					Back to default
				</Button>
			{/if}
		</div>
		{#if s.env}
			<p class="text-sm text-muted-foreground">
				Comes from the variable {s.env}, which wins over the file.
			</p>
		{:else if s.name === 'listen' && value !== s.value}
			<p class="text-sm text-muted-foreground">
				Changes right away. If the new address is not this one, the page stops answering. {session
					.me?.central
					? 'On the server, `sudo cops server link` shows a new link.'
					: 'The new link shows up in the terminal where cops ui is open.'}
			</p>
		{/if}
	</form>
{/each}
