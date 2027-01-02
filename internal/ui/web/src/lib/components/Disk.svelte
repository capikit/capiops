<script lang="ts">
	import { t } from '#lib/i18n/text.js';
	let { use, of }: { use?: number; of?: string } = $props();
</script>

{#if use !== undefined}
	<span class="flex items-center gap-2 text-sm text-muted-foreground tabular-nums">
		<span class="h-1.5 w-16 overflow-hidden rounded-full bg-todo" aria-hidden="true">
			<span
				class="block h-full {use >= 90 ? 'bg-destructive' : use >= 75 ? 'bg-warning' : 'bg-done'}"
				style:width="{use}%"
			></span>
		</span>
		<span class={use >= 90 ? 'text-destructive' : ''}>{use}% {of ?? t('disk')}</span>
	</span>
{/if}
