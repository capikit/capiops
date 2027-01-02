<script lang="ts">
	// The name of a part inside a list, as a day or a group.
	let { title, columns }: { title: string; columns: number } = $props();
</script>

<tr class="border-b bg-muted max-md:block">
	<th
		scope="rowgroup"
		colspan={columns}
		class="h-[38px] px-4 text-left font-medium max-md:flex max-md:items-center"
	>
		{title}
	</th>
</tr>
