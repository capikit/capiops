<script lang="ts">
	import { get, message } from '#lib/api.js';
	import { t } from '#lib/i18n/text.js';
	import { said } from '#lib/i18n/said.js';
	import type { Places, Project } from '#lib/types.js';
	import CopyButton from './CopyButton.svelte';
	import LoadFailed from './LoadFailed.svelte';
	import Section from './Section.svelte';

	let known = $state.raw<{ s: Places; projects: Project[] }>();
	const places = $derived.by((): [string, string][] => {
		if (!known) return [];
		const { s, projects } = known;
		return [
			[t('Program'), s.program],
			[t('Data'), s.data],
			[
				t('Settings'),
				s.settings_written
					? s.settings
					: t('{file} (no file yet: all are the defaults)', { file: s.settings })
			],
			...(s.ssh_key ? [[t('SSH key, for the hosts'), s.ssh_key] as [string, string]] : []),
			...projects.map((p): [string, string] => [
				t('Project {name}', { name: p.name }),
				p.dir ?? said(p.error ?? '')
			])
		];
	});
	let error = $state('');

	async function load() {
		try {
			const [s, projects] = await Promise.all([
				get<Places>('/status'),
				get<Project[]>('/projects')
			]);
			error = '';
			known = { s, projects };
		} catch (e) {
			error = message(e);
		}
	}
	load();
</script>

<Section title={t('Where things are, in the server')}>
	<LoadFailed text={error} retry={load} />
	{#if places.length}
		<dl class="divide-y rounded-xl bg-card text-sm">
			{#each places as [name, where] (name)}
				<div
					class="grid min-h-11 grid-cols-[minmax(0,1fr)_auto] items-center gap-x-6 py-1.5 pr-2 pl-4 md:grid-cols-[14rem_minmax(0,1fr)_auto]"
				>
					<dt class="wrap-anywhere text-muted-foreground max-md:text-xs">{name}</dt>
					<dd class="font-mono text-[13px] wrap-anywhere max-md:row-start-2">{where}</dd>
					<dd class="max-md:col-start-2 max-md:row-span-2 max-md:row-start-1">
						<CopyButton value={where} label={t('Copy: {name}', { name })} />
					</dd>
				</div>
			{/each}
		</dl>
	{/if}
</Section>
