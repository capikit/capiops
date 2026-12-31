import type { Host, HostSummary, Run, Task } from './types';
import { diskUse, halted, many, runName, silent } from './format';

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
		return `${list.slice(0, most - 1).join(', ')} and ${list.length - most + 1} more`;
	return list.length > 1 ? `${list.slice(0, -1).join(', ')} and ${list.at(-1)}` : (list[0] ?? '');
}

const endOf = (r: Run, host: string) => r.summary?.hosts.find((h) => h.host === host);
/** One reason for all, or the first one and how many others there are. */
function reasons(ends: (HostSummary | undefined)[]) {
	const all = [...new Set(ends.map((e) => e?.error || 'it stopped halfway'))];
	return all.length > 1 ? `${all[0]}, and ${many(all.length - 1, 'other reason')}` : all[0];
}

/**
 * What is wrong, from what the executions say: the hosts that did not answer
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
		return r.hosts.includes(h.name) && !(end && (end.not_run || halted(end)));
	};
	const out: Trouble[] = [];

	const last = new Map(hosts.map((h) => [h.name, ended.find((r) => there(r)(h))]));
	const quiet = new Map<string, { hosts: string[]; run: Run }>();
	for (const [name, run] of last) {
		const end = run && endOf(run, name);
		if (!run || !end || !silent(end)) continue;
		const why = end.error || 'no answer';
		const same = quiet.get(why) ?? { hosts: [], run };
		same.hosts.push(name);
		if (run.id > same.run.id) same.run = run;
		quiet.set(why, same);
	}
	const mute = new Set([...quiet.values()].flatMap((q) => q.hosts));
	for (const [why, q] of quiet)
		out.push({
			key: `host ${why}`,
			title: `${names(q.hosts)} ${q.hosts.length > 1 ? 'do' : 'does'} not answer`,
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
		if (run && (run.task === 'exec' || run.check) && bad(run, h.name)) add(run, h.name);
	}
	for (const { run, hosts: where } of [...failed.values()].sort((a, b) => b.run.id - a.run.id))
		out.push({
			key: `run ${run.id}`,
			title: `${runName(run)} ${run.summary ? 'failed' : 'stopped halfway'} on ${names(where)}`,
			why: run.summary
				? reasons(where.map((w) => endOf(run, w)))
				: 'capiops closed while it was running',
			run
		});

	for (const h of hosts) {
		const use = diskUse(h);
		if (use !== undefined && use >= FULL)
			out.push({
				key: `disk ${h.name}`,
				title: `The disk of ${h.name} is ${use}% full`,
				why: 'when it was last read',
				host: h.name
			});
	}
	return out;
}

/** The tasks that ran most in the history, and then the others. */
export function habits(tasks: Task[], runs: Run[]) {
	return tasks
		.filter((t) => t.name && !t.error)
		.map((task) => {
			const mine = runs.filter((r) => r.task === task.name && !r.check && r.state !== 'missed');
			return { task, times: mine.length, last: mine[0] };
		})
		.sort((a, b) => b.times - a.times || (b.last?.id ?? 0) - (a.last?.id ?? 0));
}

/** in 5 min., in 2 hr., tomorrow */
export function until(iso: string, now = Date.now()) {
	const s = (Date.parse(iso) - now) / 1000;
	if (s < 60) return 'in a moment';
	const [n, unit] =
		s < 3600 ? [s / 60, 'min.'] : s < 86400 ? [s / 3600, 'hr.'] : [s / 86400, 'days'];
	const whole = Math.round(n);
	return `in ${whole} ${unit === 'days' && whole === 1 ? 'day' : unit}`;
}
