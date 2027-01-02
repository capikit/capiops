<script lang="ts">
	import { goto } from '$app/navigation';
	import { get, api, message, waitsAs, withVault } from '#lib/api.js';
	import { here, link } from '#lib/here.js';
	import { many, reach, reachesHere } from '#lib/format.js';
	import { stillThere } from '#lib/history.js';
	import { reachable, readRuns } from '#lib/fleet.svelte.js';
	import { checks, commands, isAdmin, type Asked } from '#lib/session.svelte.js';
	import type { Host, RunRequest } from '#lib/types.js';
	import { t } from '#lib/i18n/text.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Checkbox } from '#lib/components/ui/checkbox/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import { Label } from '#lib/components/ui/label/index.js';
	import { Skeleton } from '#lib/components/ui/skeleton/index.js';
	import { Spinner } from '#lib/components/ui/spinner/index.js';
	import { Textarea } from '#lib/components/ui/textarea/index.js';
	import HostPicker from './HostPicker.svelte';
	import Panel from './Panel.svelte';
	import Problem from './Problem.svelte';

	// A task, or a command when there is none.
	let {
		open = $bindable(),
		task,
		hosts: first = [],
		command: again = '',
		old = false,
		about
	}: { open: boolean } & Asked = $props();

	let hosts = $state<Host[]>();
	let targets = $state<string[]>([]);
	let command = $state('');
	let vars = $state<Record<string, string>>({});
	let sudo = $state(false);
	let trace = $state(false);
	/** How many hosts at the same time. Empty, it is the setting. */
	let forks = $state<number | null>();
	let password = $state('');
	let reason = $state('');
	let missing = $state('');
	let error = $state('');
	let busy = $state(false);
	/** Which of the two buttons was pressed. */
	let looking = $state(false);

	const local = $derived(reachesHere(hosts ?? [], targets));
	const reached = $derived(reach(hosts ?? [], targets).length + (local ? 1 : 0));
	const waits = $derived(reach(hosts ?? [], targets).filter((h) => h.protected));
	const mine = $derived(reachable(hosts ?? []));
	// An operator gives only the values that the task asks for.
	const asked = $derived(
		Object.entries(task?.vars ?? {}).filter(([k]) => isAdmin() || task?.needs?.includes(k))
	);

	$effect(() => {
		if (!open) return;
		let late = false;
		hosts = undefined; // nothing runs before it is known which hosts there are now
		targets = [...(first.length || old ? first : (task?.hosts ?? []))];
		vars = {};
		if (again) command = again;
		sudo = task?.sudo ?? false;
		password = reason = error = missing = '';
		forks = undefined;
		get<Host[]>(here('/hosts')).then(
			(h) => {
				if (late) return;
				hosts = h;
				if (old) {
					const { can, gone, refused } = stillThere(targets, h, reachable(h));
					targets = can;
					missing = [
						gone.length && t('Not in the project anymore: {hosts}.', { hosts: gone.join(', ') }),
						refused.length && t('You cannot run on: {hosts}.', { hosts: refused.join(', ') }),
						(gone.length || refused.length) && t('Nothing will run there.')
					]
						.filter(Boolean)
						.join(' ');
					return;
				}
				const can = reachable(h);
				// What they cannot reach leaves the choice, and a group becomes its hosts.
				if (reach(h, targets).some((x) => !can.includes(x)))
					targets = [
						...reach(can, targets).map((x) => x.name),
						...(reachesHere(h, targets) ? ['here'] : [])
					];
			},
			(e) => late || (error = message(e))
		);
		return () => (late = true);
	});

	async function run(check: boolean) {
		error = '';
		if (!task && !command.trim()) return (error = t('Write the command.'));
		if (!reached) return (error = t('Choose at least one host.'));
		const request: RunRequest = {
			hosts: targets,
			sudo,
			trace,
			sudo_password: sudo ? password : '',
			reason: waits.length ? reason : '',
			...(forks && reached > 1 && { forks }),
			...(task
				? {
						task: task.name,
						check,
						vars: Object.fromEntries(Object.entries(vars).filter(([, v]) => v !== ''))
					}
				: { command })
		};
		busy = true;
		looking = check;
		try {
			const started = await withVault(() => api<{ id: number }>('POST', here('/runs'), request));
			if (!started) return;
			if (task && check) checks.set(started.id, request);
			if (!task) commands.set(started.id, command);
			open = false;
			readRuns();
			await goto(link(`/executions/${started.id}`));
		} catch (e) {
			const asked = waitsAs(e);
			if (asked) {
				open = false;
				readRuns();
				return await goto(link(`/approvals/${asked}`));
			}
			error = message(e);
		} finally {
			busy = false;
		}
	}
</script>

<Panel
	{error}
	typed={(!task && !!command.trim()) || !!reason || Object.values(vars).some(Boolean)}
	bind:open
	title={task ? t('Run {name}', { name: task.name }) : t('Run a command')}
	about={about ??
		(task
			? waits.length
				? t('See first what would change, or ask to run it.')
				: t('See first what would change, or run it at once.')
			: undefined)}
	onsubmit={() => run(!!task)}
>
	{#if !task}
		<div class="space-y-2">
			<Label for="command">{t('Command')}</Label>
			<Textarea
				id="command"
				bind:value={command}
				rows={3}
				placeholder="df -h /"
				class="font-mono"
				autocapitalize="off"
				autocomplete="off"
				spellcheck={false}
			/>
		</div>
	{/if}
	<fieldset class="space-y-2">
		<legend class="mb-2 text-sm font-medium">
			{t('Where')}
			{#if hosts}<span class="ml-1 font-normal text-muted-foreground">
					{local && reached === 1 ? '' : many(reached, 'host')}
				</span>{/if}
		</legend>
		<Problem text={missing} warning />
		{#if hosts}
			<HostPicker {hosts} only={mine} bind:value={targets} />
		{:else if !error}
			<Skeleton class="h-40 rounded-xl" aria-hidden="true" />
		{/if}
	</fieldset>
	{#if asked.length}
		<fieldset class="space-y-3">
			<legend class="mb-2 text-sm font-medium">{t('Variables, just for this time')}</legend>
			{#each asked as [name, value] (name)}
				<div class="space-y-1">
					<Label for="var-{name}" class="font-mono font-normal">{name}</Label>
					<Input
						id="var-{name}"
						bind:value={() => vars[name] ?? '', (v) => (vars[name] = v)}
						placeholder={task?.needs?.includes(name) ? t('required') : value}
						autocapitalize="off"
						autocomplete="off"
					/>
				</div>
			{/each}
		</fieldset>
	{/if}
	<div class="space-y-3">
		{#if isAdmin() || task?.sudo}
			<Label class="min-h-11 font-normal md:min-h-0">
				<Checkbox bind:checked={sudo} disabled={task?.sudo} />
				{t('Run as root (sudo)')}
			</Label>
		{/if}
		{#if sudo}
			<div class="space-y-1">
				<Label for="sudo">{t('Sudo password, if it asks for one that is not in the vault')}</Label>
				<Input id="sudo" type="password" bind:value={password} autocomplete="off" />
			</div>
		{/if}
		<Label class="min-h-11 font-normal md:min-h-0">
			<Checkbox bind:checked={trace} />
			{t('Show each command that runs on the hosts')}
		</Label>
		{#if reached > 1}
			<div class="flex flex-wrap items-center gap-x-3 gap-y-1">
				<Label for="forks" class="font-normal">{t('Hosts at the same time')}</Label>
				<Input
					id="forks"
					type="number"
					bind:value={forks}
					min={1}
					step={1}
					inputmode="numeric"
					placeholder={t('as in the settings')}
					class="w-44"
					autocomplete="off"
				/>
			</div>
		{/if}
	</div>
	{#if waits.length}
		<div class="space-y-2 border-t pt-4">
			<p class="text-sm">
				{waits.length === 1
					? t('{host} is protected: it runs only after another person approves it.', {
							host: waits[0].name
						})
					: t('{hosts} are protected: it runs only after another person approves it.', {
							hosts:
								waits.length > 3 ? many(waits.length, 'host') : waits.map((h) => h.name).join(', ')
						})}
			</p>
			<Label for="reason">{t('Why, for who approves it')}</Label>
			<Input id="reason" bind:value={reason} maxlength={500} autocomplete="off" />
		</div>
	{/if}
	{#snippet footer()}
		{#if task}
			<Button variant="outline" disabled={busy || !hosts} onclick={() => run(false)}>
				{#if busy && !looking}<Spinner data-icon="inline-start" />{/if}
				{waits.length ? t('Ask to run it') : t('Run now')}
			</Button>
		{/if}
		<Button type="submit" disabled={busy || !hosts}>
			{#if busy && (looking || !task)}<Spinner data-icon="inline-start" />{/if}
			{task
				? t('See what would change')
				: waits.length
					? t('Ask to run on {hosts}', { hosts: many(reached, 'host') })
					: t('Run on {hosts}', { hosts: many(reached, 'host') })}
		</Button>
	{/snippet}
</Panel>
