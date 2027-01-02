<script lang="ts">
	import { untrack } from 'svelte';
	import { many, reach, reachesHere } from '#lib/format.js';
	import { t } from '#lib/i18n/text.js';
	import { session } from '#lib/session.svelte.js';
	import { Checkbox } from '#lib/components/ui/checkbox/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import type { Host } from '#lib/types.js';

	let {
		hosts,
		only = hosts,
		value = $bindable()
	}: {
		hosts: Host[];
		/** The ones that can be chosen, when they are not all. */
		only?: Host[];
		value: string[];
	} = $props();

	let search = $state('');
	const names = $derived(new Set(only.map((h) => h.name)));
	// A group with a host that cannot be chosen would be refused.
	const groups = $derived(
		[...new Set(hosts.flatMap((h) => h.groups))]
			.filter((g) => hosts.every((h) => !h.groups.includes(g) || names.has(h.name)))
			.sort()
	);
	// What a task asks for, like web+production: seen, so it can be taken out.
	const both = $derived(value.filter((v) => v.includes('+') && !groups.includes(v)));
	const like = (name: string) =>
		value.includes(name) || name.toLowerCase().includes(search.trim().toLowerCase());
	// What was already chosen comes first, and nothing moves while it is used.
	const early = untrack(() => new Set(value));
	// On a server it is off at first, so it is offered only where it is used already.
	const local = $derived(reachesHere(hosts, ['here']) && early.has('here'));
	const rows = $derived(
		[
			...(only.length === hosts.length && hosts.length && like('all')
				? [{ name: 'all', label: t('All hosts'), about: String(hosts.length) }]
				: []),
			...(local
				? [
						{
							name: 'here',
							label: t('The server of capiops'),
							about: t('here, without SSH')
						}
					]
				: []),
			...[...groups, ...both].filter(like).map((g) => ({
				name: g,
				label: g,
				about: t('group, {hosts}', { hosts: many(reach(hosts, [g]).length, 'host') }),
				group: true
			})),
			...only
				.filter((h) => like(h.name))
				.map((h) => ({
					name: h.name,
					label: h.name,
					about: h.protected ? t('protected') : ''
				}))
		].sort((a, b) => Number(early.has(b.name)) - Number(early.has(a.name)))
	);
	// A host that is already in a group that was chosen.
	const inside = (name: string) => {
		if (value.includes(name)) return '';
		if (value.includes('all')) return name === 'all' ? '' : t('in all hosts');
		const host = hosts.find((h) => h.name === name);
		const by = host && value.find((v) => v !== name && reach([host], [v]).length);
		return by ? t('in {group}', { group: by }) : '';
	};

	function toggle(name: string) {
		if (value.includes(name)) value = value.filter((v) => v !== name);
		else if (name === 'all') value = ['all'];
		else value = [...value.filter((v) => v !== 'all'), name];
	}
</script>

<div class="overflow-hidden rounded-xl border bg-card">
	{#if hosts.length > 8}
		<Input
			bind:value={search}
			type="search"
			placeholder={t('Search hosts and groups')}
			aria-label={t('Search hosts and groups')}
			class="rounded-none border-0 border-b shadow-none focus-visible:ring-0 dark:bg-transparent"
			onkeydown={(e) => e.key === 'Enter' && e.preventDefault()}
		/>
	{/if}
	<ul class="max-h-60 divide-y overflow-y-auto overscroll-contain">
		{#each rows as r, i (r.name + (i && 'group' in r ? ' group' : ''))}
			{const by = $derived(inside(r.name))}
			<li>
				<label
					class="flex min-h-11 cursor-pointer items-center gap-3 px-3 py-1.5 text-sm hover:bg-muted/60 has-disabled:cursor-default md:min-h-9"
				>
					<Checkbox
						checked={!!by || value.includes(r.name)}
						disabled={!!by}
						onCheckedChange={() => toggle(r.name)}
					/>
					<span class="min-w-0 flex-1 wrap-anywhere">{r.label}</span>
					<span class="shrink-0 text-xs text-muted-foreground">
						{[r.about, by].filter(Boolean).join(', ')}
					</span>
				</label>
			</li>
		{:else}
			<li class="px-3 py-3 text-sm text-muted-foreground">
				{hosts.length ? t('No host like this.') : t('No hosts here.')}
			</li>
		{/each}
	</ul>
</div>
