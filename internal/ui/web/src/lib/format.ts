import type { Host, HostSummary, Run, Status } from './types';

export function took(ns: number) {
	const s = ns / 1e9;
	if (s < 1) return `${Math.round(s * 1000)}ms`;
	if (s < 60) return `${s.toFixed(1)}s`;
	return `${Math.floor(s / 60)}min ${Math.round(s % 60)}s`;
}

// Like the terminal: 2026-12-29 10:41.
const date = new Intl.DateTimeFormat('sv-SE', { dateStyle: 'short', timeStyle: 'short' });
export const when = (iso: string) => date.format(new Date(iso));

export const many = (n: number, one: string, more = one + 's') => `${n} ${n === 1 ? one : more}`;

// Nothing for the owner, who is the only one on their own computer.
export const runBy = (r: Run) =>
	r.schedule
		? `the schedule ${r.schedule}`
		: r.agent
			? r.by
				? `${r.by}, with an AI agent`
				: 'an AI agent'
			: (r.by ?? '');
export const runName = (r: Run) => (r.task === 'exec' ? r.command || 'Command' : r.task);

export function outcome(r: Run): { text: string; bad: boolean } {
	if (r.state === 'running') return { text: 'running', bad: false };
	if (r.state === 'missed') return { text: 'did not run', bad: false };
	if (r.state === 'lost' || !r.summary) return { text: 'stopped without notice', bad: true };
	const failed = r.summary.hosts.filter((h) => h.failed).length;
	const cut = r.summary.hosts.filter((h) => h.stopped).length;
	const rest = r.summary.hosts.filter((h) => h.not_run).length;
	if (!failed && cut) return { text: 'stopped', bad: false };
	return failed
		? {
				text: `${failed} failed${cut ? `, ${cut} stopped` : ''}${rest ? `, ${rest} not run` : ''}`,
				bad: true
			}
		: { text: 'ok', bad: false };
}

export const words = (check: boolean): Record<Status, string> => ({
	ok: 'already right',
	changed: check ? 'would change' : 'changed',
	ran: 'ran',
	skipped: 'skipped',
	failed: 'failed',
	unknown: 'would run'
});

export const colors: Record<Status, string> = {
	ok: 'bg-done',
	ran: 'bg-done',
	skipped: 'bg-done/40',
	changed: 'bg-changed',
	unknown: 'bg-changed/50',
	failed: 'bg-destructive'
};

export function address(h: Host) {
	return (h.user ? h.user + '@' : '') + h.address + (h.port ? ':' + h.port : '');
}

/** What the last run read from it: ubuntu 24.04 · 4 CPUs · 7.6 GB. */
export function system(h: Host) {
	const f = h.facts ?? {};
	const gb = (mb: string) => `${(Number(mb) / 1024).toFixed(1)} GB`;
	return [
		[f.os, f.os_version].filter(Boolean).join(' '),
		f.cpus && many(Number(f.cpus), 'CPU'),
		f.memory_mb && gb(f.memory_mb)
	]
		.filter(Boolean)
		.join(' · ');
}

/** The hosts that a choice of names, groups and "all" reaches. web+production is who is in both. */
export function reach(hosts: Host[], targets: string[]) {
	const is = (h: Host, name: string) =>
		name === 'all' || name === h.name || h.groups.includes(name);
	return hosts.filter((h) =>
		targets.some((t) => is(h, t) || t.split('+').every((name) => is(h, name.trim())))
	);
}

/** Whether a choice has the computer of capiops itself, which is no host of the project. */
export const reachesHere = (hosts: Host[], targets: string[]) =>
	targets.includes('here') && !hosts.some((h) => h.name === 'here' || h.groups.includes('here'));

const units: [Intl.RelativeTimeFormatUnit, number][] = [
	['day', 86400],
	['hour', 3600],
	['minute', 60]
];
const relative = new Intl.RelativeTimeFormat('en', { numeric: 'auto', style: 'short' });
/** 2 hr. ago, yesterday, just now. */
export function ago(iso: string) {
	const s = (new Date(iso).getTime() - Date.now()) / 1000;
	const unit = units.find(([, n]) => Math.abs(s) >= n);
	return unit ? relative.format(Math.round(s / unit[1]), unit[0]) : 'just now';
}

export const gb = (mb?: string) => (mb ? `${(Number(mb) / 1024).toFixed(1)} GB` : '');

/** It could not even start there. */
export const silent = (h: HostSummary) => h.failed && !!h.unmet;

/** How much of the disk is in use, from 0 to 100. */
export function diskUse(h: Host) {
	const all = Number(h.facts?.disk_mb);
	return all ? Math.round(100 - (Number(h.facts?.disk_free_mb) / all) * 100) : undefined;
}
