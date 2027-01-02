import { t } from './i18n/text';
import { said } from './i18n/said';
import type { Approval, Host, HostSummary, Run, Task } from './types';
import { diskUse, reach, reachesHere, runName, silent } from './format';

/** Something that somebody should look at. */
export type Trouble = {
	key: string;
	/** What is wrong, in a few words: certificates failed on web2. */
	title: string;
	/** Why, as far as it is known. */
	why: string;
	/** Where to look at it. */
	run?: Run;
	host?: string;
};

const WEEK = 7 * 24 * 3600e3;
/** From this much, a disk is a problem. */
const FULL = 90;

/** web1, web2 and 5 more */
export function names(list: string[], most = 3) {
	if (list.length > most)
		return t('{names} and {n} more', {
			names: list.slice(0, most - 1).join(', '),
			n: list.length - most + 1
		});
	return list.length > 1
		? t('{names} and {last}', { names: list.slice(0, -1).join(', '), last: list.at(-1)! })
		: (list[0] ?? '');
}

const endOf = (r: Run, host: string) => r.summary?.hosts.find((h) => h.host === host);
/** One reason for all, or the first one and how many others there are. */
function reasons(ends: (HostSummary | undefined)[]) {
	const all = [...new Set(ends.map((e) => (e?.error && said(e.error)) || t('it stopped halfway')))];
	if (all.length === 2) return t('{reason}, and 1 other reason', { reason: all[0] });
	return all.length > 2
		? t('{reason}, and {n} other reasons', { reason: all[0], n: all.length - 1 })
		: all[0];
}

/**
 * What is wrong, from what the executions say: the hosts that it could not get into
 * the last time, then the tasks that failed on a host and did not run well
 * there since, then the commands, then the disks that are almost full. The
 * same cause is one line, however many hosts it has. A task that failed more
 * than a week ago is history. The runs come with the newest first.
 */
export function troubles(hosts: Host[], runs: Run[], now = Date.now()): Trouble[] {
	const ended = runs.filter((r) => r.state !== 'running' && r.state !== 'missed');
	// Where it was not reached, or a person stopped it, it says nothing of the host.
	const there = (r: Run) => (h: Host) => {
		const end = endOf(r, h.name);
		return r.hosts.includes(h.name) && !(end && (end.not_run || end.stopped));
	};
	const out: Trouble[] = [];

	const last = new Map(hosts.map((h) => [h.name, ended.find((r) => there(r)(h))]));
	const quiet = new Map<string, { hosts: string[]; run: Run }>();
	for (const [name, run] of last) {
		const end = run && endOf(run, name);
		if (!run || !end || !silent(end)) continue;
		const why = (end.error && said(end.error)) || t('no connection');
		const same = quiet.get(why) ?? { hosts: [], run };
		same.hosts.push(name);
		if (run.id > same.run.id) same.run = run;
		quiet.set(why, same);
	}
	const mute = new Set([...quiet.values()].flatMap((q) => q.hosts));
	for (const [why, q] of quiet)
		out.push({
			key: `host ${why}`,
			title: t('Could not connect to {hosts}', { hosts: names(q.hosts) }),
			why,
			run: q.run
		});

	const failed = new Map<number, { run: Run; hosts: string[] }>();
	const add = (run: Run, host: string) => {
		const one = failed.get(run.id) ?? { run, hosts: [] };
		if (!one.hosts.includes(host)) one.hosts.push(host);
		failed.set(run.id, one);
	};
	const bad = (r: Run, host: string) => !endOf(r, host) || endOf(r, host)!.failed;
	for (const h of hosts) {
		if (mute.has(h.name)) continue;
		const seen = new Set<string>();
		for (const r of ended) {
			if (r.check || r.task === 'exec' || seen.has(r.task) || !there(r)(h)) continue;
			seen.add(r.task);
			if (bad(r, h.name) && now - Date.parse(r.started) < WEEK) add(r, h.name);
		}
		const run = last.get(h.name);
		// The check of a task that already is here says the same thing twice.
		const told = [...failed.values()].some(
			(f) => f.run.task === run?.task && f.run.task !== 'exec' && f.hosts.includes(h.name)
		);
		if (run && !told && (run.task === 'exec' || run.check) && bad(run, h.name)) add(run, h.name);
	}
	for (const { run, hosts: where } of [...failed.values()].sort((a, b) => b.run.id - a.run.id))
		out.push({
			key: `run ${run.id}`,
			title: run.summary
				? t('{name} failed on {hosts}', { name: runName(run), hosts: names(where) })
				: t('{name} stopped halfway on {hosts}', { name: runName(run), hosts: names(where) }),
			why: run.summary
				? reasons(where.map((w) => endOf(run, w)))
				: t('capiops closed while it was running'),
			run
		});

	for (const h of hosts) {
		const use = diskUse(h);
		if (use !== undefined && use >= FULL)
			out.push({
				key: `disk ${h.name}`,
				title: t('The disk of {host} is {use}% full', { host: h.name, use }),
				why: t('when it was last read'),
				host: h.name
			});
	}
	return out;
}

/** How the last time of a task was in a group of hosts. */
export type Cell = {
	/** None when the task is not for there, and never when it is but did not run yet. */
	state: 'none' | 'never' | 'ok' | 'running' | 'failed' | 'waiting';
	/** On how many hosts it failed, and of how many. */
	n: number;
	of: number;
	/** It could not get into any of them. */
	mute?: boolean;
	run?: Run;
	approval?: Approval;
};
export type Times = { columns: string[]; rows: { task: string; cells: Cell[] }[] };

/**
 * The tasks by the groups, each with its last time there: of each host counts the
 * last run that got to it and was not only a check. The tasks that ran last come
 * first. The runs come with the newest first.
 */
export function lastTimes(
	tasks: Task[],
	hosts: Host[],
	runs: Run[],
	waiting: Approval[] = []
): Times {
	const real = runs.filter((r) => !r.check && r.state !== 'missed' && r.task !== 'exec');
	const named = tasks.filter((x) => x.name && !x.error);
	const groups = [...new Set(hosts.flatMap((h) => h.groups))].sort();
	const loose = hosts.filter((h) => !h.groups.length);
	const columns = groups.map((g) => ({
		label: g,
		hosts: hosts.filter((h) => h.groups.includes(g)).map((h) => h.name)
	}));
	if (loose.length)
		columns.push({
			label: groups.length ? t('Without a group') : t('All hosts'),
			hosts: loose.map((h) => h.name)
		});
	if (named.some((x) => reachesHere(hosts, x.hosts ?? [])))
		columns.push({ label: t('The server of capiops'), hosts: ['here'] });

	const rows = named.map((task) => {
		const mine = real.filter((r) => r.task === task.name);
		const targets = task.hosts ?? [];
		const meant = new Set([
			...reach(hosts, targets).map((h) => h.name),
			...(reachesHere(hosts, targets) ? ['here'] : [])
		]);
		const cells = columns.map((c): Cell => {
			const ends = c.hosts.flatMap((h) => {
				const run = mine.find((r) => {
					const end = endOf(r, h);
					return r.hosts.includes(h) && !(end && (end.not_run || end.stopped));
				});
				return run ? [{ run, end: endOf(run, h) }] : [];
			});
			const cell = { n: 0, of: c.hosts.length };
			const going = ends.find((e) => e.run.state === 'running');
			if (going) return { ...cell, state: 'running', run: going.run };
			const bad = ends.filter((e) => !e.end || e.end.failed);
			if (bad.length)
				return {
					...cell,
					state: 'failed',
					n: bad.length,
					mute: bad.every((e) => e.end && silent(e.end)),
					run: newest(bad.map((e) => e.run))
				};
			const approval = waiting.find(
				(a) => a.task === task.name && a.hosts.some((h) => c.hosts.includes(h))
			);
			if (approval) return { ...cell, state: 'waiting', approval };
			if (ends.length) return { ...cell, state: 'ok', run: newest(ends.map((e) => e.run)) };
			return { ...cell, state: c.hosts.some((h) => meant.has(h)) ? 'never' : 'none' };
		});
		return { task: task.name, cells, last: mine[0]?.id ?? 0 };
	});
	return {
		columns: columns.map((c) => c.label),
		rows: rows.sort((a, b) => b.last - a.last).map(({ task, cells }) => ({ task, cells }))
	};
}
const newest = (list: Run[]) => list.reduce((a, b) => (b.id > a.id ? b : a));

/** in 5 min., in 2 hr., tomorrow */
export function until(iso: string, now = Date.now()) {
	const s = (Date.parse(iso) - now) / 1000;
	if (s < 60) return t('in a moment');
	if (s < 3600) return t('in {n} min.', { n: Math.round(s / 60) });
	if (s < 86400) return t('in {n} hr.', { n: Math.round(s / 3600) });
	const days = Math.round(s / 86400);
	return days === 1 ? t('in 1 day') : t('in {n} days', { n: days });
}
