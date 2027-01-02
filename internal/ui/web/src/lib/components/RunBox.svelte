<script lang="ts">
	import ChevronsUpDown from '@lucide/svelte/icons/chevrons-up-down';
	import { canRun, fleet, runsOfTask } from '#lib/fleet.svelte.js';
	import { many } from '#lib/format.js';
	import { t } from '#lib/i18n/text.js';
	import { ask, isAdmin } from '#lib/session.svelte.js';
	import type { Task } from '#lib/types.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import * as DropdownMenu from '#lib/components/ui/dropdown-menu/index.js';

	// Where most visits begin: a command to write, or one of the tasks of every day.
	// Nothing runs from here: it opens the window that says where, and asks.
	const id = $props.id();
	let command = $state('');
	let where = $state('all');
	let input = $state<HTMLInputElement>();

	const hosts = $derived(fleet.hosts ?? []);
	const groups = $derived([...new Set(hosts.flatMap((h) => h.groups))].sort());
	const target = $derived(where === 'all' || groups.includes(where) ? where : 'all');
	const everywhere = $derived(
		hosts.length === 1
			? t('On {name}', { name: hosts[0].name })
			: t('On all {n} hosts', { n: hosts.length })
	);
	/** The ones that they used last come first. */
	const tasks = $derived(
		(fleet.tasks ?? [])
			.filter((x) => x.name && !x.error && canRun(x))
			.map((task) => ({ task, last: runsOfTask(task.name)[0]?.id ?? 0 }))
			.sort((a, b) => b.last - a.last)
			.slice(0, 3)
			.map((x) => x.task)
	);

	// The group only takes the place of the hosts of the task when it was chosen.
	const open = (task: Task) => ask({ task, hosts: target === 'all' ? undefined : [target] });
	function submit(e: SubmitEvent) {
		e.preventDefault();
		const text = command.trim();
		if (!text) return input?.focus();
		const task = (fleet.tasks ?? []).find((x) => x.name === text && !x.error);
		if (task) open(task);
		else ask({ command: text, hosts: [target] });
	}
	const chip =
		'h-9 rounded-lg border-transparent bg-background shadow-none px-3.5 text-[14.5px] max-md:h-10 dark:bg-background';
</script>

{#snippet ready()}
	{#each tasks as task (task.name)}
		<Button variant="outline" class={[chip, 'max-w-60']} onclick={() => open(task)}>
			<span class="truncate">{task.name}</span>
		</Button>
	{/each}
{/snippet}

{#if isAdmin()}
	<form
		onsubmit={submit}
		class="rounded-2xl bg-card px-4 pt-4 pb-4 ring-primary focus-within:has-[input:focus-visible]:ring-2 sm:px-5"
	>
		<label class="sr-only" for={id}>{t('Command or task')}</label>
		<input
			{id}
			bind:this={input}
			bind:value={command}
			placeholder={t('Write a command, or choose a task')}
			class="w-full bg-transparent font-mono text-base leading-8 tracking-tight outline-none placeholder:font-sans placeholder:text-muted-foreground placeholder-shown:font-sans sm:text-[22px]"
			autocapitalize="off"
			autocomplete="off"
			spellcheck="false"
		/>
		<div class="mt-4 flex flex-wrap items-center gap-2">
			<DropdownMenu.Root>
				<DropdownMenu.Trigger>
					{#snippet child({ props })}
						<Button {...props} variant="outline" class={[chip, 'max-w-full']}>
							<span class="truncate">
								{target === 'all' ? everywhere : t('On {name}', { name: target })}
							</span>
							<ChevronsUpDown class="size-3.5 text-muted-foreground" />
						</Button>
					{/snippet}
				</DropdownMenu.Trigger>
				<DropdownMenu.Content align="start" class="max-h-80 w-64">
					<DropdownMenu.RadioGroup value={target} onValueChange={(v) => (where = v)}>
						<DropdownMenu.RadioItem closeOnSelect value="all">{everywhere}</DropdownMenu.RadioItem>
						{#each groups as g (g)}
							<DropdownMenu.RadioItem closeOnSelect value={g}>
								<span class="min-w-0 flex-1 truncate">{g}</span>
								<span class="text-xs text-muted-foreground">
									{many(hosts.filter((h) => h.groups.includes(g)).length, 'host')}
								</span>
							</DropdownMenu.RadioItem>
						{/each}
					</DropdownMenu.RadioGroup>
					<DropdownMenu.Separator />
					<DropdownMenu.Group>
						<DropdownMenu.Item onclick={() => ask({ command: command.trim(), hosts: [] })}>
							{t('Choose the hosts…')}
						</DropdownMenu.Item>
					</DropdownMenu.Group>
				</DropdownMenu.Content>
			</DropdownMenu.Root>
			{@render ready()}
			<Button
				type="submit"
				class="h-9 px-5 text-[14.5px] max-md:mt-1 max-md:h-11 max-md:w-full md:ml-auto"
			>
				{t('Run')}
			</Button>
		</div>
	</form>
{:else if tasks.length}
	<div class="flex flex-wrap gap-2 rounded-2xl bg-card p-4 sm:px-5">{@render ready()}</div>
{/if}
