<script lang="ts">
	import { toast } from 'svelte-sonner';
	import { t } from '#lib/i18n/text.js';
	import { said } from '#lib/i18n/said.js';
	import { api, get, message } from '#lib/api.js';
	import { session } from '#lib/session.svelte.js';
	import { partOf, titleOf, valueText, type PartOfSettings } from '#lib/settings.js';
	import type { Setting } from '#lib/types.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import * as Field from '#lib/components/ui/field/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import * as Select from '#lib/components/ui/select/index.js';
	import { Skeleton } from '#lib/components/ui/skeleton/index.js';
	import LoadFailed from './LoadFailed.svelte';

	let {
		path,
		part,
		fixed = false
	}: {
		/** The route of the API that has them. */
		path: string;
		/** Only these. */
		part?: PartOfSettings;
		/** Only to look. */
		fixed?: boolean;
	} = $props();

	let settings = $state<Setting[]>();
	let edited = $state<Record<string, string>>({});
	let wrong = $state<Record<string, string>>({});
	let failed = $state('');
	let busy = $state('');

	const load = () =>
		get<Setting[]>(path).then(
			(s) => ((settings = s), (failed = '')),
			(e) => (failed = message(e))
		);
	$effect(() => void load());

	async function save(name: string, value: string) {
		delete wrong[name];
		busy = name;
		try {
			await api('PUT', path + '/' + name, { value });
			delete edited[name];
			await load();
			toast.success(t('Saved'));
		} catch (e) {
			wrong[name] = message(e);
		} finally {
			busy = '';
		}
	}
	const numbers = ['audit_days', 'forks', 'keep_runs', 'ssh_seconds', 'vault_minutes'];
</script>

<!-- Someone can have changed the file meanwhile. -->
<svelte:window onfocus={load} />

<LoadFailed text={failed} retry={load} class="mb-4" />
{#if settings}
	<ul class="divide-y rounded-xl bg-card">
		{#each settings.filter((s) => !part || partOf(s) === part) as s (s.name)}
			{const value = $derived(edited[s.name] ?? s.value)}
			{const id = $derived(`setting-${s.name}`)}
			<li>
				<form
					class="grid gap-x-10 gap-y-3 p-4 lg:grid-cols-[minmax(0,1fr)_22rem]"
					onsubmit={(e) => {
						e.preventDefault();
						save(s.name, value);
					}}
				>
					<div class="min-w-0">
						<p class="flex flex-wrap items-baseline gap-x-2.5">
							<Field.Label for={fixed ? undefined : id}>{titleOf(s)}</Field.Label>
							<code class="text-xs text-muted-foreground">{s.name}</code>
						</p>
						<p id="{id}-help" class="mt-1 text-[13px] text-pretty text-muted-foreground">
							{said(s.help).replaceAll('`', '')}.
						</p>
					</div>
					{#if fixed}
						<p class="text-sm wrap-anywhere lg:text-right">
							{valueText(s.value) || t('Nothing')}
						</p>
					{:else}
						<Field.Field class="gap-2" data-invalid={wrong[s.name] ? 'true' : undefined}>
							<div class="flex gap-2">
								{#if s.values}
									<Select.Root
										type="single"
										{value}
										onValueChange={(v) => save(s.name, v)}
										disabled={!!s.env || busy === s.name}
									>
										<Select.Trigger {id} class="w-full" aria-describedby="{id}-help">
											{valueText(value)}
										</Select.Trigger>
										<Select.Content>
											<Select.Group>
												{#each s.values as v (v)}
													<Select.Item value={v} class="min-h-10">{valueText(v)}</Select.Item>
												{/each}
											</Select.Group>
										</Select.Content>
									</Select.Root>
								{:else}
									<Input
										{id}
										bind:value={() => value, (v) => ((edited[s.name] = v), delete wrong[s.name])}
										placeholder={t('Nothing')}
										aria-describedby="{id}-help"
										aria-invalid={wrong[s.name] ? 'true' : undefined}
										inputmode={numbers.includes(s.name) ? 'numeric' : undefined}
										autocapitalize="off"
										autocomplete="off"
										spellcheck={false}
										disabled={!!s.env}
									/>
								{/if}
								{#if value !== s.value}
									<Button type="submit" disabled={busy === s.name}>{t('Save')}</Button>
								{:else if s.value !== s.default && !s.env}
									<Button
										variant="ghost"
										class="text-muted-foreground"
										aria-label={t('Back to the default of {name}', { name: titleOf(s) })}
										onclick={() => save(s.name, '')}
									>
										{t('Back to default')}
									</Button>
								{/if}
							</div>
							{#if wrong[s.name]}
								<Field.Error class="wrap-anywhere">{wrong[s.name]}</Field.Error>
							{/if}
							{#if s.env}
								<Field.Description>
									{t('Comes from the variable {name}, which wins over the file.', { name: s.env })}
								</Field.Description>
							{:else if s.name === 'listen' && value !== s.value}
								<Field.Description>
									{t(
										'Changes right away. If the new address is not this one, the page stops answering. Then open the new one, and sign in again.'
									)}
								</Field.Description>
							{/if}
						</Field.Field>
					{/if}
				</form>
			</li>
		{/each}
	</ul>
{:else if !failed}
	<div class="divide-y rounded-xl bg-card" aria-hidden="true">
		{#each { length: 5 }, i (i)}
			<div class="flex h-20 items-center justify-between gap-10 px-4">
				<Skeleton class="h-4 w-48 bg-accent" /><Skeleton class="h-9 w-80 max-w-1/2 bg-accent" />
			</div>
		{/each}
	</div>
{/if}
