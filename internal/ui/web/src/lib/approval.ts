import { many } from './format';
import { t } from './i18n/text';
import { called } from './people';
import type { Approval, HostSummary, Me, Run } from './types';

/** Each one in English: stateOf is what is shown. */
export const states: [Approval['state'], string][] = [
	['waiting', 'waiting'],
	['approved', 'approved'],
	['refused', 'refused'],
	['withdrawn', 'taken back'],
	['expired', 'expired'],
	['outdated', 'outdated']
];
export const stateOf = (a: Approval) => t(states.find(([s]) => s === a.state)?.[1] ?? a.state);

export const askedBy = (a: Approval) =>
	a.agent
		? a.by
			? t('{name}, with an AI agent', { name: called(a.by) })
			: t('the owner, with an AI agent')
		: called(a.by ?? '') || t('the owner');

export const whatOf = (a: Approval) =>
	a.schedule
		? t('Schedule {name}: {task}', { name: a.schedule, task: a.task })
		: a.command || a.task;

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
	if (h.failed) return t('the check failed');
	if (h.not_run) return t('not checked');
	if (h.changed && h.ran)
		return t('would change {steps} and run {n}', { steps: many(h.changed, 'step'), n: h.ran });
	if (h.changed) return t('would change {steps}', { steps: many(h.changed, 'step') });
	return h.ran ? t('would run {steps}', { steps: many(h.ran, 'step') }) : t('already right');
}

/** The same, of all the hosts, in a sentence for who is about to approve. */
export function wouldDoAll(hosts: HostSummary[]): string {
	const well = hosts.filter((h) => !h.failed && !h.not_run);
	const all = hosts.length;
	const changed = well.filter((h) => h.changed).length;
	const ran = well.filter((h) => h.ran).length;
	const out = [];
	if (changed)
		out.push(
			changed < all
				? t('It would change {n} of {all}.', { n: changed, all })
				: all === 1
					? t('It would change this host.')
					: t('It would change all of them.')
		);
	if (ran)
		out.push(
			ran < all
				? t('It would run commands on {n} of {all}, and nobody can know before what they change.', {
						n: ran,
						all
					})
				: all === 1
					? t('It would run commands on this host, and nobody can know before what they change.')
					: t('It would run commands on all of them, and nobody can know before what they change.')
		);
	if (well.length < all) out.push(t('The check did not end well on all of them.'));
	return out.join(' ') || t('There is nothing to change now.');
}
