<script lang="ts">
	import CornerDownRight from '@lucide/svelte/icons/corner-down-right';
	import Filter from '@lucide/svelte/icons/filter';
	import Monitor from '@lucide/svelte/icons/monitor';
	import Repeat from '@lucide/svelte/icons/repeat';
	import Save from '@lucide/svelte/icons/save';
	import ShieldCheck from '@lucide/svelte/icons/shield-check';
	import type { Step } from '#lib/types.js';
	import ModuleIcon from './ModuleIcon.svelte';

	let { steps, onpick }: { steps: Step[]; onpick: (s: Step) => void } = $props();
</script>

{#snippet note(Icon: typeof Filter, before: string, code: string)}
	<span class="flex items-start gap-1.5 text-sm text-muted-foreground">
		<Icon class="mt-0.5 size-3.5 shrink-0" aria-hidden="true" />
		<span class="min-w-0 wrap-anywhere">{before} <code class="text-xs">{code}</code></span>
	</span>
{/snippet}

<ol>
	{#each steps as s, i (s.line)}
		<li class="relative flex gap-3 pb-2">
			{#if i < steps.length - 1}
				<span class="absolute top-10 bottom-0 left-[17px] w-px bg-border" aria-hidden="true"></span>
			{/if}
			<span
				class="mt-1.5 grid size-9 shrink-0 place-items-center rounded-md border bg-card text-changed"
			>
				<ModuleIcon module={s.module} />
			</span>
			<button
				type="button"
				onclick={() => onpick(s)}
				class="min-w-0 flex-1 space-y-1 rounded-md px-2 py-2 text-left hover:bg-accent"
			>
				<span class="flex flex-wrap items-baseline gap-x-2">
					<span class="font-medium wrap-anywhere">{s.name || s.about || s.module}</span>
					<span class="text-sm text-muted-foreground">
						{s.module}{s.state ? `, ${s.state}` : ''}
					</span>
				</span>
				{#if s.name && s.about}
					<code class="block truncate text-xs text-muted-foreground">{s.about}</code>
				{/if}
				{#if s.for}{@render note(Repeat, 'once for each', s.for)}{/if}
				{#if s.if}{@render note(Filter, 'only if', s.if)}{/if}
				{#if s.if_changed?.length}
					{@render note(CornerDownRight, 'only if this changed:', s.if_changed.join(', '))}
				{/if}
				{#if s.save_as}{@render note(Save, 'keeps the answer in', `saved.${s.save_as}`)}{/if}
				{#if s.always}{@render note(ShieldCheck, 'even if a step before it failed', '')}{/if}
				{#if s.here}{@render note(
						Monitor,
						s.once ? 'where capiops runs, one time only' : 'where capiops runs, not on the host',
						''
					)}{/if}
			</button>
		</li>
	{/each}
</ol>
