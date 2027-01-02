<script lang="ts" module>
	export type Part = {
		/** What is kept when it is chosen. */
		id: string;
		label: string;
		/** Not there when it is not known. */
		count?: number;
		/** Something in it needs a person. */
		bad?: boolean;
		/** Without the dot: it is not a part, it is a way to look at all. */
		plain?: boolean;
	};
</script>

<script lang="ts">
	import type { Snippet } from 'svelte';
	import { t } from '#lib/i18n/text.js';

	// The parts of a list, at its side. On a small screen they are a line that one
	// pushes with the finger.
	let {
		value = $bindable(),
		parts,
		label,
		children
	}: { value: string; parts: Part[]; label: string; children?: Snippet } = $props();
</script>

<aside
	aria-label={label}
	class="relative flex shrink-0 gap-1.5 overflow-x-auto pt-3 max-lg:-mx-4 max-lg:px-4 max-lg:sm:-mx-8 max-lg:sm:px-8 lg:sticky lg:top-16 lg:h-[calc(100dvh-4rem)] lg:w-56 lg:flex-col lg:gap-0.5 lg:overflow-y-auto lg:pt-7 lg:pb-6"
>
	{#each parts as p (p.id)}
		<button
			type="button"
			aria-pressed={value === p.id}
			onclick={() => (value = p.id)}
			title={p.label}
			class="relative flex h-10 shrink-0 items-center gap-2.5 rounded-lg px-2.5 text-[14.5px] hover:bg-muted aria-pressed:bg-accent aria-pressed:font-medium max-lg:bg-card lg:h-[38px]"
		>
			{#if !p.plain}<span
					class={['size-[7px] shrink-0 rounded-full', p.bad ? 'bg-destructive' : 'bg-done/60']}
				></span>{/if}
			<span class="truncate">{p.label}</span>
			{#if p.bad && !p.plain}<span class="sr-only">{t('With a problem')}</span>{/if}
			{#if p.count !== undefined}
				<span class={['tabular-nums lg:ml-auto', value === p.id ? '' : 'text-muted-foreground']}>
					{p.count}
				</span>
			{/if}
		</button>
	{/each}
	{@render children?.()}
</aside>
