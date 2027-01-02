<script lang="ts">
	import { t } from '#lib/i18n/text.js';
	import { Checkbox } from '#lib/components/ui/checkbox/index.js';
	import { Input } from '#lib/components/ui/input/index.js';

	let {
		tasks,
		value = $bindable()
	}: {
		/** The names. */
		tasks: string[];
		/** Some of them, or only all. */
		value: string[];
	} = $props();

	let search = $state('');
	// A name that no task has now is still seen, so it can be taken out. One that
	// is called all cannot be given alone: the word is of every task.
	const names = $derived([...new Set([...tasks, ...value])].filter((n) => n && n !== 'all').sort());
	const shown = $derived(
		names.filter((n) => value.includes(n) || n.toLowerCase().includes(search.trim().toLowerCase()))
	);

	function toggle(name: string) {
		if (value.includes(name)) value = value.filter((v) => v !== name);
		else if (name === 'all') value = ['all'];
		else value = [...value.filter((v) => v !== 'all'), name];
	}
	const all = $derived(value.includes('all'));
</script>

<!-- The same as the choice of hosts, that is beside it. -->
<div class="overflow-hidden rounded-xl border bg-card">
	{#if names.length > 8}
		<Input
			bind:value={search}
			type="search"
			placeholder={t('Search tasks')}
			aria-label={t('Search tasks')}
			class="rounded-none border-0 border-b shadow-none focus-visible:ring-0 dark:bg-transparent"
			onkeydown={(e) => e.key === 'Enter' && e.preventDefault()}
		/>
	{/if}
	<ul class="max-h-60 divide-y overflow-y-auto overscroll-contain">
		{#if !search.trim()}{@render row(
				'all',
				t('All tasks'),
				t('also the new ones'),
				all,
				false
			)}{/if}
		{#each shown as n (n)}
			{@render row(
				n,
				n,
				all ? t('in all tasks') : tasks.includes(n) ? '' : t('not there now'),
				all || value.includes(n),
				all
			)}
		{:else}
			{#if search.trim()}
				<li class="px-3 py-3 text-sm text-muted-foreground">{t('No task like this.')}</li>
			{/if}
		{/each}
	</ul>
</div>

{#snippet row(name: string, label: string, about: string, checked: boolean, disabled: boolean)}
	<li>
		<label
			class="flex min-h-11 cursor-pointer items-center gap-3 px-3 py-1.5 text-sm hover:bg-muted/60 has-disabled:cursor-default md:min-h-9"
		>
			<Checkbox {checked} {disabled} onCheckedChange={() => toggle(name)} />
			<span class="min-w-0 flex-1 wrap-anywhere">{label}</span>
			<span class="shrink-0 text-xs text-muted-foreground">{about}</span>
		</label>
	</li>
{/snippet}
