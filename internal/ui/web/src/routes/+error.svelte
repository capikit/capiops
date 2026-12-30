<script lang="ts">
	import { page } from '$app/state';
	import { Button } from '#lib/components/ui/button/index.js';
	import Mascot from '#lib/components/Mascot.svelte';
	import Page from '#lib/components/Page.svelte';
</script>

<Page title={page.status === 404 ? 'This page does not exist' : 'Something went wrong'}>
	<Mascot pose="oops" class="mb-6 w-36 sm:w-44" />
	<p class="mb-4 text-muted-foreground">
		{page.status === 404 ? 'There is nothing at this address.' : page.error?.message}
	</p>
	<Button href="/">Go to the projects</Button>
</Page>
