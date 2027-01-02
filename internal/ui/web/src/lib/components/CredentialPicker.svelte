<script lang="ts">
	import Plus from '@lucide/svelte/icons/plus';
	import { t } from '#lib/i18n/text.js';
	import type { Secret } from '#lib/types.js';
	import { kindOf } from '#lib/vault.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Input } from '#lib/components/ui/input/index.js';

	// One of the credentials of the vault to get into a host, or the key that the
	// server itself has, which is the empty one.
	let {
		all,
		value = $bindable(),
		usual = '',
		create
	}: {
		all: Secret[];
		value: string | undefined;
		/** The one of all the hosts that choose nothing else. */
		usual?: string;
		/** Opens the window of a new one, for who can make it. */
		create?: () => void;
	} = $props();

	/** The API says "expired on 2027-01-10", or "expires on" it. */
	function late(warning: string) {
		const day = warning.split(' ').at(-1)!;
		return warning.startsWith('expired')
			? t('This one expired on {day}', { day })
			: t('This one expires on {day}', { day });
	}

	const MANY = 6;
	let search = $state('');
	const options = $derived([
		...[...all]
			.sort((a, b) => Number(b.name === usual) - Number(a.name === usual))
			.map((s) => ({
				value: s.name,
				label: s.name,
				about: [
					kindOf(s.kind).label,
					s.fields.user && t('gets in as {user}', { user: s.fields.user }),
					s.name === usual && t('the one of this project')
				]
					.filter(Boolean)
					.join(', '),
				find: `${s.name} ${s.description ?? ''} ${s.fields.user ?? ''}`.toLowerCase(),
				warning: s.warning && late(s.warning)
			})),
		// When the project has one for all, a host cannot say that it wants none.
		...(usual
			? []
			: [
					{
						value: '',
						label: t("The server's own key"),
						about: t('Every project of this server can use it'),
						find: '',
						warning: ''
					}
				])
	]);
	const shown = $derived(
		options.filter((o) => !o.value || o.find.includes(search.trim().toLowerCase()))
	);
</script>

<fieldset>
	<legend class="mb-2 text-sm font-medium">{t('How does capiops get in?')}</legend>
	{#if !all.length && create}
		<!-- The way that is good for most people comes first, and does not look like one more option. -->
		<div class="mb-4 space-y-3 rounded-xl border bg-card p-4">
			<p class="text-sm text-muted-foreground">
				{t(
					'A credential is an SSH key, or a user and a password. You save it once, in the vault, and use it in as many hosts as you want.'
				)}
			</p>
			<Button variant="outline" onclick={create}>
				<Plus data-icon="inline-start" />
				{t('Create the first credential')}
			</Button>
		</div>
		<p class="mb-2 text-sm text-muted-foreground">{t('Or, without saving anything:')}</p>
	{/if}
	<div class="overflow-hidden rounded-xl border bg-card">
		{#if all.length > MANY}
			<Input
				bind:value={search}
				type="search"
				placeholder={t('Search credentials')}
				aria-label={t('Search credentials')}
				class="rounded-none border-0 border-b shadow-none focus-visible:ring-0 dark:bg-transparent"
				onkeydown={(e) => e.key === 'Enter' && e.preventDefault()}
			/>
		{/if}
		<div class="max-h-72 divide-y overflow-y-auto overscroll-contain">
			{#each shown as o (o.value)}
				<label
					class="flex min-h-14 cursor-pointer items-center gap-3 px-4 py-2.5 hover:bg-muted/60 has-checked:bg-primary/10"
				>
					<input
						type="radio"
						name="credential"
						value={o.value}
						bind:group={value}
						required
						class="size-4 shrink-0 accent-primary"
					/>
					<span class="min-w-0">
						<span class="block text-sm font-medium wrap-anywhere">{o.label}</span>
						<span class="block text-xs wrap-anywhere text-muted-foreground">{o.about}</span>
						{#if o.warning}
							<span class="block text-xs text-warning">{o.warning}</span>
						{/if}
					</span>
				</label>
			{/each}
		</div>
	</div>
	{#if create && all.length}
		<Button variant="outline" class="mt-3" onclick={create}>
			<Plus data-icon="inline-start" />
			{t('New credential')}
		</Button>
	{/if}
</fieldset>
