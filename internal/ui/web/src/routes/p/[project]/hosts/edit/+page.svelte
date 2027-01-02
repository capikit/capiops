<script lang="ts">
	import { page } from '$app/state';
	import { t } from '#lib/i18n/text.js';
	import { link } from '#lib/here.js';
	import { isAdmin } from '#lib/session.svelte.js';
	import FileEditor from '#lib/components/FileEditor.svelte';

	const line = Number(page.url.searchParams.get('line')) || 0;
	const host = page.url.searchParams.get('host');
	const file = page.url.searchParams.get('file') || 'hosts.yaml';
	const find = host ? new RegExp(`^\\s+["']?${host.replace(/[^\w-]/g, '\\$&')}["']?:`) : undefined;
	const template = `hosts:
  web1:
    address: 192.0.2.10
    user: root
`;
</script>

<FileEditor
	name={file}
	title={isAdmin() ? t('Edit hosts') : t('Hosts')}
	back={link(host ? `/hosts/${encodeURIComponent(host)}` : '/hosts')}
	template={file === 'hosts.yaml' ? template : ''}
	{line}
	{find}
/>
