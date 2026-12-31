import { get, message } from './api';
import { reach, silent } from './format';
import { here, project } from './here';
import { checks, commands, isAdmin, isOperator, places, session } from './session.svelte';
import type { Approval, Host, Me, Problem, Run, Task } from './types';

/** What the project has and what has run, kept up to date for every page. */
export const fleet = $state({
	/** Which project this is of. */
	name: '',
	hosts: undefined as Host[] | undefined,
	tasks: undefined as Task[] | undefined,
	runs: undefined as Run[] | undefined,
	/** What waits for approval. */
	waiting: [] as Approval[],
	problems: [] as Problem[],
	error: ''
});

const KEEP = 200;

/** Starts again when the page is of another project. */
export function enter(name: string) {
	if (fleet.name === name) return;
	checks.clear(); // the numbers of the executions start again in each project
	commands.clear();
	Object.assign(fleet, {
		name,
		hosts: undefined,
		tasks: undefined,
		runs: undefined,
		waiting: [],
		problems: [],
		error: ''
	});
}

/** The files: they change here, in an editor or by git. */
export async function readProject() {
	const name = project();
	const late = () => project() !== name; // the person is in another one now
	try {
		session.me = await get<Me>('/auth/me'); // first: the files can have a mistake
		fleet.error = '';
		if (!name || late()) return;
		readWaiting(late); // it had to know first whether this is a server
		const [hosts, tasks] = await Promise.all([
			get<Host[]>(here('/hosts')),
			get<Task[]>(here('/tasks'))
		]);
		if (late()) return;
		Object.assign(fleet, { hosts, tasks });
	} catch (e) {
		if (late()) return;
		fleet.error = message(e);
	}
	const problems = await get<Problem[]>(here('/lint')).catch(() => []);
	if (!late()) fleet.problems = problems;
}

/** The executions. After the first time only the newest ones are asked for. */
export async function readRuns() {
	const name = project();
	if (!name) return;
	const late = () => project() !== name;
	readWaiting(late);
	try {
		const before = fleet.runs;
		const news = await get<Run[]>(here(`/runs?limit=${before ? 20 : KEEP}`));
		if (late()) return;
		if (fleet.error) readProject();
		const mark = (r?: Run) => (r ? `${r.id} ${r.state}` : '');
		const same = before && news.every((r, i) => mark(r) === mark(before[i]));
		if (same) return;
		const known = new Set(news.map((r) => r.id));
		fleet.runs = [...news, ...(before ?? []).filter((r) => !known.has(r.id))].slice(0, KEEP);
		// Each execution reads the hosts again.
		if (!before) return;
		const hosts = await get<Host[]>(here('/hosts'));
		if (!late()) fleet.hosts = hosts;
	} catch (e) {
		if (!late()) fleet.error = message(e);
	}
}

async function readWaiting(late: () => boolean) {
	if (!session.me?.central) return;
	const all = await get<Approval[]>(here('/approvals?state=waiting&limit=100')).catch(() => null);
	const ids = (list: Approval[]) => list.map((a) => a.id).join();
	if (all && !late() && ids(all) !== ids(fleet.waiting)) fleet.waiting = all;
}

/** Missed is a time of a schedule when nothing ran: neither good nor bad. */
export type Light = 'ok' | 'changed' | 'failed' | 'stopped' | 'running' | 'missed';

/** How a run ended in a host, or in all of them. */
export function light(run: Run, host?: string): Light {
	if (run.state === 'running' || run.state === 'missed') return run.state;
	if (!run.summary) return 'failed';
	const ends = run.summary.hosts.filter((h) => !host || h.host === host);
	if (!ends.length || ends.some((h) => h.failed)) return 'failed';
	if (ends.some((h) => h.stopped)) return 'stopped';
	return !run.check && ends.some((h) => h.changed) ? 'changed' : 'ok';
}

/** What was missed got to no host, so it says nothing of them. */
const real = () => (fleet.runs ?? []).filter((r) => r.state !== 'missed');

/** The runs that got to a host, and not the ones that stopped before its turn. */
export const runsOf = (host: string) =>
	real().filter(
		(r) => r.hosts.includes(host) && !r.summary?.hosts.some((h) => h.host === host && h.not_run)
	);
export const runsOfTask = (task: string) => real().filter((r) => r.task === task);

export type Condition = { light: 'ok' | 'failed' | 'running' | 'unknown'; text: string; run?: Run };

/** How a host is, as far as the last run there knows. */
export function condition(host: string): Condition {
	const run = runsOf(host)[0];
	if (!run) return { light: 'unknown', text: 'Never reached' };
	if (run.state === 'running') return { light: 'running', text: 'Running now', run };
	const end = run.summary?.hosts.find((h) => h.host === host);
	if (!end) return { light: 'failed', text: 'Stopped halfway', run };
	if (end.stopped) return { light: 'unknown', text: 'Stopped before the end', run };
	if (silent(end)) return { light: 'failed', text: end.error || 'No connection', run };
	if (end.failed) return { light: 'failed', text: `Failed: ${end.error || run.task}`, run };
	return { light: 'ok', text: 'Working', run };
}

/** The hosts where this person can run. */
export const reachable = (hosts = fleet.hosts ?? []) =>
	isAdmin() ? hosts : isOperator() ? reach(hosts, places()) : [];

/** Whether they can run a task, or a command when there is none, at least in a part of the hosts. */
export function canRun(task?: Task, on?: string[]) {
	if (isAdmin()) return true;
	if (!task || task.error || task.not_given) return false;
	const targets = on ?? task.hosts ?? [];
	if (targets.includes('here') && places().includes('here')) return true;
	const mine = reachable();
	return mine.length > 0 && (!targets.length || reach(mine, targets).length > 0);
}
