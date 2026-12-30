<script lang="ts" module>
	import oops from '#lib/assets/mascot-oops.webp';
	import waving from '#lib/assets/mascot-waving.webp';

	/** The capybara's poses: waving (welcomes) and oops (errors). */
	export type MascotPose = 'waving' | 'oops';
	const poses: Record<MascotPose, string> = { waving, oops };
</script>

<script lang="ts">
	// The capybara mascot on a transparent background, for welcomes and
	// errors. Decorative, so screen readers skip it.
	import { cn } from '#lib/utils.js';

	let { pose, class: className = '' }: { pose: MascotPose; class?: string } = $props();
</script>

<img
	src={poses[pose]}
	alt=""
	aria-hidden="true"
	draggable="false"
	class={cn('pointer-events-none h-auto select-none', className)}
/>
