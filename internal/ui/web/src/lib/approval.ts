import type { Approval, Me, Run } from './types';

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
