<script lang="ts">
	import logo from '#lib/assets/logo.png';

	let { class: className = '' }: { class?: string } = $props();
</script>

<!-- The mark: the head of the mascot, the same in the tab, the app icon and the
     README. Made from brand/mascot by brand/tools/build.py. -->
<img src={logo} alt="" class={className} aria-hidden="true" />
