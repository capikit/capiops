import { fleet } from './fleet.svelte';
import { link } from './here';
import type { Problem } from './types';

/** Where a problem of the files can be fixed, if it can be here. */
export function placeOfProblem(p: Problem) {
	if (p.file === 'hosts.yaml') return link(`/hosts/edit?line=${p.line}`);
	if (p.file.startsWith('hosts/') || fleet.hosts?.some((h) => h.file === p.file))
		return link(`/hosts/edit?file=${encodeURIComponent(p.file)}&line=${p.line}`);
	if (p.file === 'config.yaml') return link('/settings');
	const t = fleet.tasks?.findLast((t) => t.file === p.file && t.line <= p.line);
	return t && link(`/tasks/${encodeURIComponent(t.name || t.file)}?line=${p.line}`);
}
