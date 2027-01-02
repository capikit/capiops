<script lang="ts" module>
	import type { Component } from 'svelte';

	export type RowAction = {
		label: string;
		icon: Component<{ class?: string }>;
		/** What it does, when the name is not enough. */
		tip?: string;
		danger?: boolean;
		run: () => void;
	};
</script>

<script lang="ts">
	import Ellipsis from '@lucide/svelte/icons/ellipsis';
	import { t } from '#lib/i18n/text.js';
	import { Button, buttonVariants } from '#lib/components/ui/button/index.js';
	import * as DropdownMenu from '#lib/components/ui/dropdown-menu/index.js';
	import Tip from './Tip.svelte';

	// What can be done with one row of a list: small buttons on a computer and, on
	// a phone, one button that opens them with their names.
	let {
		of,
		actions,
		disabled = false
	}: {
		/** Its name. */ of: string;
		actions: RowAction[];
		disabled?: boolean;
	} = $props();
</script>

<div class="flex justify-end gap-1.5 max-md:hidden">
	{#each actions as a (a.label)}
		<Tip text={a.tip ?? a.label}>
			{#snippet trigger(tip)}
				<Button
					variant="ghost"
					size="icon"
					class="text-muted-foreground"
					aria-label="{a.label} {of}"
					{disabled}
					onclick={a.run}
					{...tip}
				>
					<a.icon />
				</Button>
			{/snippet}
		</Tip>
	{/each}
</div>
<div class="md:hidden">
	<DropdownMenu.Root>
		<DropdownMenu.Trigger
			class={buttonVariants({ variant: 'ghost', size: 'icon-lg' })}
			aria-label={t('Actions of {name}', { name: of })}
			{disabled}
		>
			<Ellipsis />
		</DropdownMenu.Trigger>
		<DropdownMenu.Content align="end" class="w-48">
			<DropdownMenu.Group>
				{#each actions as a (a.label)}
					<DropdownMenu.Item
						class="min-h-10"
						variant={a.danger ? 'destructive' : 'default'}
						onclick={a.run}
					>
						<a.icon />
						{a.label}
					</DropdownMenu.Item>
				{/each}
			</DropdownMenu.Group>
		</DropdownMenu.Content>
	</DropdownMenu.Root>
</div>
