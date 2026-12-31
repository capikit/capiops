import { many } from './format';
import type { Approval, HostSummary, Me, Run } from './types';

export const states: [Approval['state'], string][] = [
	['waiting', 'waiting'],
	['approved', 'approved'],
	['refused', 'refused'],
	['withdrawn', 'taken back'],
	['expired', 'expired'],
	['outdated', 'outdated']
];
export const stateOf = (a: Approval) => states.find(([s]) => s === a.state)?.[1] ?? a.state;

export const askedBy = (a: Approval) =>
	(a.by || 'the owner') + (a.agent ? ', with an AI agent' : '');

export const whatOf = (a: Approval) =>
	a.schedule ? `Schedule ${a.schedule}: ${a.task}` : a.command || a.task;

/** Whether it is theirs, to take back. */
export const isMine = (a: Approval, me?: Me) => !!me && (a.by ?? '') === me.name;

/**
 * Who asked does not approve it, unless it was an AI agent for them, or they are
 * the owner. The API is what decides.
 */
export const canApprove = (a: Approval, me: Me | undefined, admin: boolean) =>
	admin && !!me && (me.owner || !isMine(a, me) || !!a.agent);

/** Only a file of the project has a text to compare: hosts.yaml has the ones of all the hosts. */
const ofTasks = (f: { file: string }) => f.file.startsWith('tasks/');

/** The files of tasks that a request is about. */
export const taskFiles = (a: Approval) => (a.files ?? []).filter(ofTasks);

/** The last time that the same task ran for real, among some executions, the newest first. */
export const lastTime = (a: Approval, runs: Run[]) =>
	a.command
		? undefined
		: runs.find((r) => r.task === a.task && !r.check && r.state === 'ended' && r.id !== a.run);

/** The files that are not the ones of another time: tasks, and the modules of the project. */
export function filesSince(a: Approval, r: Run): string[] {
	const then = new Map((r.files ?? []).map((f) => [f.file, f.mark]));
	return [
		...new Set(
			(a.files ?? [])
				.filter((f) => ofTasks(f) || f.file.startsWith('modules/'))
				.filter((f) => then.get(f.file) !== f.mark)
				.map((f) => f.file)
		)
	];
}

/** The check that this browser made of a request. It has to be of the same thing. */
const key = (project: string, id: number) => `capiops.check.${project}.${id}`;
export const keepCheck = (project: string, id: number, run: number) =>
	sessionStorage.setItem(key(project, id), String(run));
export const checkOf = (project: string, id: number) =>
	Number(sessionStorage.getItem(key(project, id))) || 0;

/** What a check says of a host. A command cannot be tried, so it only would run. */
export function wouldDo(h: HostSummary): string {
	if (h.failed) return 'the check failed';
	if (h.not_run) return 'not checked';
	if (h.changed && h.ran) return `would change ${many(h.changed, 'step')} and run ${h.ran}`;
	if (h.changed) return `would change ${many(h.changed, 'step')}`;
	return h.ran ? `would run ${many(h.ran, 'step')}` : 'already right';
}

/** The same, of all the hosts, in a sentence for who is about to approve. */
export function wouldDoAll(hosts: HostSummary[]): string {
	const well = hosts.filter((h) => !h.failed && !h.not_run);
	const on = (n: number) =>
		n < hosts.length ? `${n} of ${hosts.length}` : n === 1 ? 'this host' : 'all of them';
	const changed = well.filter((h) => h.changed).length;
	const ran = well.filter((h) => h.ran).length;
	const all = [];
	if (changed) all.push(`It would change ${on(changed)}.`);
	if (ran)
		all.push(`It would run commands on ${on(ran)}, and nobody can know before what they change.`);
	if (well.length < hosts.length) all.push('The check did not end well on all of them.');
	return all.join(' ') || 'There is nothing to change now.';
}
