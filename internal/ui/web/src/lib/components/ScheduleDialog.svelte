<script lang="ts">
	import { api, get, message } from '#lib/api.js';
	import { fleet } from '#lib/fleet.svelte.js';
	import { reach } from '#lib/format.js';
	import { here } from '#lib/here.js';
	import { session } from '#lib/session.svelte.js';
	import { days, kinds, nameFor, read, usual, waits, write, zoneOf } from '#lib/times.js';
	import type { Kind } from '#lib/times.js';
	import type { Schedule } from '#lib/types.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import { Label } from '#lib/components/ui/label/index.js';
	import * as Select from '#lib/components/ui/select/index.js';
	import HostPicker from './HostPicker.svelte';
	import Panel from './Panel.svelte';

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
		hosts = [];
		vars = {};
		if (!named) name = nameFor(t, taken);
	}

	async function save() {
		if (!task) return (error = 'Choose the task.');
		if (times.kind === 'week' && !times.days.length)
			return (error = 'Choose at least one day of the week.');
		if (chosen && !chosen.hosts?.length && !hosts.length)
			return (error = 'Choose where: this task does not say on which hosts it runs.');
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
			onsaved();
		} catch (e) {
			error = message(e);
		} finally {
			busy = false;
		}
	}

	const flip = (d: string) =>
		(times.days = times.days.includes(d) ? times.days.filter((x) => x !== d) : [...times.days, d]);
	const capital = (s: string) => s[0].toUpperCase() + s.slice(1);
</script>

<Panel bind:open {error} title={old ? `Edit ${old.name}` : 'New schedule'} onsubmit={save}>
	<div class="space-y-2">
		<Label for="schedule-task">Task</Label>
		<Select.Root type="single" value={task} onValueChange={choose}>
			<Select.Trigger id="schedule-task" class="h-10 w-full">
				<span class="truncate">{task || 'Choose one'}</span>
			</Select.Trigger>
			<Select.Content>
				{#each tasks as t (t.name)}
					<Select.Item value={t.name} class="min-h-10">{t.name}</Select.Item>
				{/each}
			</Select.Content>
		</Select.Root>
	</div>
	{#if !old}
		<div class="space-y-2">
			<Label for="schedule-name">Name, with lowercase letters, numbers, - and _</Label>
			<Input
				id="schedule-name"
				bind:value={name}
				oninput={() => (named = name !== '')}
				placeholder="nightly-backup"
				autocapitalize="off"
				autocomplete="off"
				spellcheck={false}
				required
			/>
		</div>
	{/if}
	<fieldset class="space-y-3">
		<legend class="mb-2 text-sm font-medium">When</legend>
		<Select.Root
			type="single"
			value={times.kind}
			onValueChange={(v) => {
				// By hand, it starts from what was chosen.
				if (v === 'hand') times.hand ||= write(times);
				times.kind = v as Kind;
			}}
		>
			<Select.Trigger class="h-10 w-full" aria-label="How often">
				{kinds.find(([k]) => k === times.kind)?.[1]}
			</Select.Trigger>
			<Select.Content>
				{#each kinds as [value, label] (value)}
					<Select.Item {value} class="min-h-10">{label}</Select.Item>
				{/each}
			</Select.Content>
		</Select.Root>
		{#if times.kind === 'week'}
			<div class="flex flex-wrap gap-2">
				{#each days as d (d)}
					<button
						type="button"
						aria-pressed={times.days.includes(d)}
						aria-label={capital(d)}
						onclick={() => flip(d)}
						class="min-h-11 rounded-md border border-input px-3 text-sm transition-colors hover:bg-accent aria-pressed:border-primary aria-pressed:bg-primary/15 aria-pressed:font-medium md:min-h-8"
					>
						{capital(d.slice(0, 3))}
					</button>
				{/each}
			</div>
		{/if}
		{#if times.kind === 'often'}
			<Select.Root type="single" bind:value={times.often}>
				<Select.Trigger class="h-10 w-full" aria-label="Wait">Every {times.often}</Select.Trigger>
				<Select.Content>
					{#each choices as w (w)}
						<Select.Item value={w} class="min-h-10">Every {w}</Select.Item>
					{/each}
				</Select.Content>
			</Select.Root>
		{:else if times.kind === 'hand'}
			<div class="space-y-1">
				<Input
					bind:value={times.hand}
					class="font-mono"
					placeholder="0 3 * * *"
					aria-label="The time"
					autocapitalize="off"
					autocomplete="off"
					spellcheck={false}
					required
				/>
				<p class="text-sm text-muted-foreground">
					As cron does (minute, hour, day, month, day of the week), or a sentence.
				</p>
			</div>
		{:else}
			<div class="flex gap-3">
				{#if times.kind === 'month'}
					<div class="flex-1 space-y-1">
						<Label for="schedule-day" class="font-normal">Day of the month</Label>
						<Input
							id="schedule-day"
							type="number"
							min="1"
							max="31"
							bind:value={times.day}
							required
						/>
					</div>
				{/if}
				<div class="flex-1 space-y-1">
					<Label for="schedule-at" class="font-normal">At</Label>
					<Input id="schedule-at" type="time" bind:value={times.at} required />
				</div>
			</div>
			{#if times.kind === 'month' && times.day > 28}
				<p class="text-sm text-muted-foreground">A month without this day is skipped.</p>
			{/if}
		{/if}
		{#if far && times.kind !== 'often'}
			<p class="text-sm text-muted-foreground">
				This is the time of the server (UTC{zone}), and not of this device.
			</p>
		{/if}
	</fieldset>
	<fieldset>
		<legend class="mb-2 text-sm font-medium">Where</legend>
		{#if chosen?.hosts?.length && !hosts.length}
			<p class="mb-2 text-sm text-muted-foreground">
				Where the task says: {chosen.hosts.join(', ')}. Choose here to change it.
			</p>
		{/if}
		<HostPicker hosts={fleet.hosts ?? []} bind:value={hosts} />
	</fieldset>
	{#if asked.length}
		<fieldset class="space-y-3">
			<legend class="mb-2 text-sm font-medium">Variables, only for this schedule</legend>
			<p class="text-sm text-muted-foreground">
				Everybody in the project sees them. A password goes in the vault.
			</p>
			{#each asked as [k, value] (k)}
				{const needed = $derived(!!chosen?.needs?.includes(k))}
				<div class="space-y-1">
					<Label for="schedule-var-{k}" class="font-mono font-normal">{k}</Label>
					<Input
						id="schedule-var-{k}"
						bind:value={() => vars[k] ?? '', (v) => (vars[k] = v)}
						placeholder={needed ? 'required' : value}
						required={needed}
						autocapitalize="off"
						autocomplete="off"
					/>
				</div>
			{/each}
		</fieldset>
	{/if}
	{#if guarded}
		<div class="space-y-2">
			<p class="text-sm">
				It reaches a protected host, so it does not run before another person approves it.
			</p>
			<Label for="schedule-reason">Why, for who approves it</Label>
			<Input id="schedule-reason" bind:value={reason} maxlength={500} autocomplete="off" />
		</div>
	{/if}
	{#snippet footer()}
		<Button type="submit" disabled={busy}>{old ? 'Save' : 'Create'}</Button>
	{/snippet}
</Panel>
