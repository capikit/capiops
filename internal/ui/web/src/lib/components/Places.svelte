<script lang="ts">
	import { get, message } from '#lib/api.js';
	import { session } from '#lib/session.svelte.js';
	import type { Places, Project } from '#lib/types.js';
	import CopyButton from './CopyButton.svelte';
	import LoadFailed from './LoadFailed.svelte';
	import Section from './Section.svelte';

	let places = $state<[string, string][]>([]);
	let error = $state('');

	async function load() {
		try {
			const [s, projects] = await Promise.all([
				get<Places>('/status'),
				get<Project[]>('/projects')
			]);
			error = '';
			places = [
				['Program', s.program],
				['Data', s.data],
				[
					'Settings',
					s.settings + (s.settings_written ? '' : ' (no file yet: all are the defaults)')
				],
				...(s.ssh_key ? [['SSH key, for the hosts', s.ssh_key] as [string, string]] : []),
				...projects.map((p): [string, string] => [`Project ${p.name}`, p.dir ?? p.error ?? ''])
			];
		} catch (e) {
			error = message(e);
		}
	}
	load();
</script>

<Section title="Where things are, in {session.me?.central ? 'the server' : 'this computer'}">
	<LoadFailed text={error} retry={load} />
	{#if places.length}
		<dl class="divide-y rounded-xl border bg-card text-sm">
			{#each places as [name, where] (name)}
				<div
					class="grid min-h-11 grid-cols-[minmax(0,1fr)_auto] items-center gap-x-6 py-1.5 pr-2 pl-4 md:grid-cols-[14rem_minmax(0,1fr)_auto]"
				>
					<dt class="wrap-anywhere text-muted-foreground max-md:text-xs">{name}</dt>
					<dd class="font-mono text-[13px] wrap-anywhere max-md:row-start-2">{where}</dd>
					<dd class="max-md:col-start-2 max-md:row-span-2 max-md:row-start-1">
						<CopyButton value={where} label="Copy: {name}" />
					</dd>
				</div>
			{/each}
		</dl>
	{/if}
</Section>
