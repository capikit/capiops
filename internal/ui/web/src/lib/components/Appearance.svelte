<script lang="ts">
	import { mode, setMode } from 'mode-watcher';
	import { t } from '#lib/i18n/text.js';
	import { setTheme, themeNow } from '#lib/theme.svelte.js';
	import { themes } from '#lib/themes.js';
	import Section from './Section.svelte';
	import Segments from './Segments.svelte';

	// The colours of the panel. Each theme shows itself in a small drawing of a page.
</script>

<Section title={t('Appearance')}>
	<div class="rounded-xl bg-card p-4">
		<div class="mb-4 flex flex-wrap items-center justify-between gap-x-6 gap-y-3">
			<p class="min-w-0 flex-1 basis-60 text-sm text-pretty text-muted-foreground">
				{t('Only for you, in this browser.')}
			</p>
			<Segments
				bind:value={() => mode.current ?? 'dark', (v) => setMode(v)}
				options={[
					['light', t('Light')],
					['dark', t('Dark')]
				]}
				label={t('Light or dark')}
			/>
		</div>
		<div class="grid grid-cols-2 gap-3 lg:grid-cols-4" role="group" aria-label={t('Theme')}>
			{#each themes as one (one.id)}
				<button
					type="button"
					aria-pressed={themeNow() === one.id}
					onclick={() => setTheme(one.id)}
					class="group rounded-lg p-1.5 text-left ring-1 ring-border hover:ring-muted-foreground aria-pressed:ring-2 aria-pressed:ring-primary"
				>
					<span
						data-colours={one.id}
						class="block space-y-2 rounded-md bg-background p-3"
						aria-hidden="true"
					>
						<span class="flex items-center justify-between">
							<span class="h-1.5 w-10 rounded-full bg-foreground"></span>
							<span class="h-3.5 w-8 rounded-sm bg-primary"></span>
						</span>
						<span class="block space-y-2 rounded-sm bg-card p-2">
							<span class="block h-1.5 w-3/4 rounded-full bg-muted-foreground"></span>
							<span class="block h-1.5 w-1/2 rounded-full bg-done"></span>
							<span class="flex gap-1.5">
								<span class="h-1.5 w-5 rounded-full bg-destructive"></span>
								<span class="h-1.5 w-5 rounded-full bg-warning"></span>
							</span>
						</span>
					</span>
					<span class="block px-1.5 pt-2 pb-1 text-sm group-aria-pressed:font-medium">
						{t(one.label)}
					</span>
				</button>
			{/each}
		</div>
	</div>
</Section>
