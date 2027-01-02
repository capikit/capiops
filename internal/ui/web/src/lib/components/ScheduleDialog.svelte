<script lang="ts">
	import { toast } from 'svelte-sonner';
	import { api, ApiError, get, message } from '#lib/api.js';
	import { fleet } from '#lib/fleet.svelte.js';
	import { reach } from '#lib/format.js';
	import { here } from '#lib/here.js';
	import { session } from '#lib/session.svelte.js';
	import {
		dayName,
		days,
		everyText,
		kinds,
		nameFor,
		read,
		usual,
		waits,
		write,
		zoneOf
	} from '#lib/times.js';
	import type { Kind } from '#lib/times.js';
	import type { Schedule } from '#lib/types.js';
	import { t } from '#lib/i18n/text.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import * as Field from '#lib/components/ui/field/index.js';
	import { Spinner } from '#lib/components/ui/spinner/index.js';
	import * as Select from '#lib/components/ui/select/index.js';
	import Chip from './Chip.svelte';
	import FormField from './FormField.svelte';
	import HostPicker from './HostPicker.svelte';
	import Panel from './Panel.svelte';
	import Problem from './Problem.svelte';

	let {
		open = $bindable(),
		old,
		task: first = '',
		onsaved
	}: {
		open: boolean;
		/** The one to change. Without it, a new one. */
		old?: Schedule;
		task?: string;
		onsaved: () => void;
	} = $props();

	let task = $state('');
	let name = $state('');
	/** They wrote a name, so the task does not suggest another. */
	let named = $state(false);
	let taken = $state<string[]>([]);
	let times = $state(usual());
	let hosts = $state<string[]>([]);
	let vars = $state<Record<string, string>>({});
	let reason = $state('');
	let error = $state('');
	/** What is wrong with one field, beside it. */
	let wrong = $state<{ task?: string; name?: string; when?: string; where?: string }>({});
	let busy = $state(false);

	const tasks = $derived((fleet.tasks ?? []).filter((t) => t.name && !t.error));
	const chosen = $derived(tasks.find((t) => t.name === task));
	const guarded = $derived(
		reach(fleet.hosts ?? [], hosts.length ? hosts : (chosen?.hosts ?? [])).some((h) => h.protected)
	);
	// The ones that it needs come first.
	const asked = $derived(
		Object.entries(chosen?.vars ?? {}).sort(
			([a], [b]) => Number(chosen!.needs?.includes(b)) - Number(chosen!.needs?.includes(a))
		)
	);
	const zone = $derived(session.me?.zone);
	const far = $derived(!!zone && zone !== zoneOf(new Date()));
	const choices = $derived(waits.includes(times.often) ? waits : [times.often, ...waits]);

	$effect(() => {
		if (!open) return;
		task = old?.task ?? first;
		name = old?.name ?? '';
		named = !!old;
		times = old ? read(old.when) : usual();
		hosts = [...(old?.hosts ?? [])];
		vars = { ...old?.vars };
		reason = error = '';
		wrong = {};
		if (old) return;
		name = nameFor(first, []);
		get<Schedule[]>(here('/schedules')).then(
			(all) => {
				taken = all.map((s) => s.name);
				if (!named) name = nameFor(task, taken);
			},
			() => {} // saving says what is wrong
		);
	});

	function choose(t: string) {
		task = t;
		wrong = {};
		hosts = [];
		vars = {};
		if (!named) name = nameFor(t, taken);
	}

	async function save() {
		wrong = {
			task: task ? '' : t('Choose the task.'),
			when: times.kind === 'week' && !times.days.length ? t('Choose at least one day.') : '',
			where:
				chosen && !chosen.hosts?.length && !hosts.length
					? t('Choose where: this task does not say on which hosts it runs.')
					: ''
		};
		if (Object.values(wrong).some(Boolean)) return;
		const body = {
			task,
			hosts,
			// A variable that the task does not have anymore goes away.
			vars: Object.fromEntries(
				Object.entries(vars).filter(([k, v]) => v !== '' && (!chosen || k in (chosen.vars ?? {})))
			),
			when: write(times),
			paused: old?.paused ?? false,
			reason: guarded ? reason : ''
		};
		busy = true;
		error = '';
		try {
			if (old) await api('PUT', here('/schedules/' + encodeURIComponent(old.name)), body);
			else await api('POST', here('/schedules'), { name, ...body });
			open = false;
			toast.success(old ? t('Saved {name}', { name: old.name }) : t('Created {name}', { name }));
			onsaved();
		} catch (e) {
			if (e instanceof ApiError && e.code === 'exists') wrong.name = message(e);
			else error = message(e);
		} finally {
			busy = false;
		}
	}

	const flip = (d: string) =>
		(times.days = times.days.includes(d) ? times.days.filter((x) => x !== d) : [...times.days, d]);
	const capital = (s: string) => s[0].toUpperCase() + s.slice(1);
</script>

<Panel
	bind:open
	{error}
	typed
	title={old ? t('Edit {name}', { name: old.name }) : t('New schedule')}
	about={t('The server runs a task by itself, at this time.')}
	onsubmit={save}
>
	<Field.Group class="gap-6">
		<FormField id="schedule-task" label={t('Task')} error={wrong.task}>
			{#snippet children(p)}
				<Select.Root type="single" value={task} onValueChange={choose}>
					<Select.Trigger {...p} class="h-10 w-full">
						<span class="truncate">{task || t('Choose one')}</span>
					</Select.Trigger>
					<Select.Content class="max-h-72">
						<Select.Group>
							{#each tasks as t (t.name)}
								<Select.Item value={t.name} label={t.name} class="min-h-10">
									<span class="min-w-0">
										<span class="block truncate">{t.name}</span>
										{#if t.description}
											<span class="block truncate text-xs text-muted-foreground">
												{t.description}
											</span>
										{/if}
									</span>
								</Select.Item>
							{:else}
								<p class="px-2 py-3 text-sm text-muted-foreground">{t('There is no task yet.')}</p>
							{/each}
						</Select.Group>
					</Select.Content>
				</Select.Root>
			{/snippet}
		</FormField>
		{#if !old}
			<FormField
				id="schedule-name"
				label={t('Name')}
				help={t('Lowercase letters, numbers, - and _')}
				error={wrong.name}
			>
				{#snippet children(p)}
					<Input
						{...p}
						bind:value={name}
						oninput={() => ((named = name !== ''), (wrong.name = ''))}
						placeholder="nightly-backup"
						autocapitalize="off"
						autocomplete="off"
						spellcheck={false}
						required
					/>
				{/snippet}
			</FormField>
		{/if}
		<Field.Set class="gap-3">
			<Field.Legend variant="label" class="mb-2">{t('When')}</Field.Legend>
			<Select.Root
				type="single"
				value={times.kind}
				onValueChange={(v) => {
					// By hand, it starts from what was chosen.
					if (v === 'hand') times.hand ||= write(times);
					times.kind = v as Kind;
				}}
			>
				<Select.Trigger class="h-10 w-full" aria-label={t('How often')}>
					{t(kinds.find(([k]) => k === times.kind)![1])}
				</Select.Trigger>
				<Select.Content>
					<Select.Group>
						{#each kinds as [value, label] (value)}
							<Select.Item {value} class="min-h-10">{t(label)}</Select.Item>
						{/each}
					</Select.Group>
				</Select.Content>
			</Select.Root>
			{#if times.kind === 'week'}
				<div class="flex flex-wrap gap-2" role="group" aria-label={t('Days of the week')}>
					{#each days as d (d)}
						<Chip
							label={capital(dayName(d, 'short'))}
							on={times.days.includes(d)}
							onclick={() => ((wrong.when = ''), flip(d))}
						/>
					{/each}
				</div>
			{/if}
			{#if times.kind === 'often'}
				<Select.Root type="single" bind:value={times.often}>
					<Select.Trigger class="h-10 w-full" aria-label={t('Wait')}>
						{everyText(times.often)}
					</Select.Trigger>
					<Select.Content class="max-h-72">
						<Select.Group>
							{#each choices as w (w)}
								<Select.Item value={w} class="min-h-10">{everyText(w)}</Select.Item>
							{/each}
						</Select.Group>
					</Select.Content>
				</Select.Root>
			{:else if times.kind === 'hand'}
				<Input
					bind:value={times.hand}
					class="font-mono"
					placeholder="0 3 * * *"
					aria-label={t('The time')}
					aria-describedby="schedule-hand"
					autocapitalize="off"
					autocomplete="off"
					spellcheck={false}
					required
				/>
				<Field.Description id="schedule-hand">
					{t('As cron does (minute, hour, day, month, day of the week), or a sentence.')}
				</Field.Description>
			{:else}
				<div class="flex gap-3">
					{#if times.kind === 'month'}
						<FormField id="schedule-day" label={t('Day of the month')}>
							{#snippet children(p)}
								<Input {...p} type="number" min="1" max="31" bind:value={times.day} required />
							{/snippet}
						</FormField>
					{/if}
					<FormField id="schedule-at" label={t('At')}>
						{#snippet children(p)}
							<Input {...p} type="time" bind:value={times.at} required />
						{/snippet}
					</FormField>
				</div>
				{#if times.kind === 'month' && times.day > 28}
					<Field.Description>{t('A month without this day is skipped.')}</Field.Description>
				{/if}
			{/if}
			{#if far && times.kind !== 'often'}
				<Field.Description>
					{t('This is the time of the server (UTC{zone}), and not of this device.', {
						zone: zone ?? ''
					})}
				</Field.Description>
			{/if}
			{#if wrong.when}<Field.Error>{wrong.when}</Field.Error>{/if}
		</Field.Set>
		<Field.Set class="gap-3">
			<Field.Legend variant="label" class="mb-2">{t('Where')}</Field.Legend>
			{#if chosen?.hosts?.length && !hosts.length}
				<Field.Description>
					{t('Where the task says: {hosts}. Choose here to change it.', {
						hosts: chosen.hosts.join(', ')
					})}
				</Field.Description>
			{/if}
			<HostPicker hosts={fleet.hosts ?? []} bind:value={hosts} />
			{#if wrong.where && !hosts.length}<Field.Error>{wrong.where}</Field.Error>{/if}
		</Field.Set>
		{#if asked.length}
			<Field.Set class="gap-4">
				<Field.Legend variant="label" class="mb-2">
					{t('Variables, only for this schedule')}
				</Field.Legend>
				<Field.Description>
					{t('Everybody in the project sees them. A password goes in the vault.')}
				</Field.Description>
				{#each asked as [k, value] (k)}
					{const needed = $derived(!!chosen?.needs?.includes(k))}
					<FormField id="schedule-var-{k}" label={k}>
						{#snippet children(p)}
							<Input
								{...p}
								bind:value={() => vars[k] ?? '', (v) => (vars[k] = v)}
								placeholder={needed ? t('required') : value}
								required={needed}
								autocapitalize="off"
								autocomplete="off"
							/>
						{/snippet}
					</FormField>
				{/each}
			</Field.Set>
		{/if}
		{#if guarded}
			<Problem
				warning
				text={t(
					'It reaches a protected host, so it does not run before another person approves it.'
				)}
			/>
			<FormField id="schedule-reason" label={t('Why, for who approves it')}>
				{#snippet children(p)}
					<Input {...p} bind:value={reason} maxlength={500} autocomplete="off" />
				{/snippet}
			</FormField>
		{/if}
	</Field.Group>
	{#snippet footer()}
		<Button variant="outline" onclick={() => (open = false)}>{t('Cancel')}</Button>
		<Button type="submit" disabled={busy}>
			{#if busy}<Spinner data-icon="inline-start" />{/if}
			{old ? t('Save') : t('Create')}
		</Button>
	{/snippet}
</Panel>
