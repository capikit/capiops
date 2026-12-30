<script lang="ts">
	import { get, message } from '#lib/api.js';
	import { session } from '#lib/session.svelte.js';
	import type { Places, Project } from '#lib/types.js';
	import Problem from './Problem.svelte';

	let places = $state<[string, string][]>([]);
	let error = $state('');

	async function load() {
		try {
			const [s, projects] = await Promise.all([
				get<Places>('/status'),
				get<Project[]>('/projects')
			]);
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

<section class="space-y-3">
	<div>
		<h2 class="text-sm font-medium">Where things are</h2>
		<p class="text-sm text-muted-foreground">
			{session.me?.central ? 'In the server.' : 'In this computer.'}
		</p>
	</div>
	<Problem text={error} />
	<dl class="space-y-3 text-sm">
		{#each places as [name, where] (name)}
			<div>
				<dt class="text-muted-foreground">{name}</dt>
				<dd class="font-mono wrap-anywhere">{where}</dd>
			</div>
		{/each}
	</dl>
</section>
