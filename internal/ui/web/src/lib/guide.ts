import { silent } from './format';
import { light } from './light';
import type { Host, Run, Schedule, Task } from './types';

/** What comes next in the first steps, from what the project already has. */
export type Stage =
	| { step: 1; is: 'project' }
	| { step: 2; is: 'host' }
	| { step: 2; is: 'reach'; host: string }
	| { step: 3; is: 'write' }
	| { step: 3; is: 'check'; task: string }
	| { step: 3; is: 'running' | 'apply' | 'failed'; task: string; run: Run }
	| { step: 4; is: 'schedule'; task: string; run: Run }
	| { step: 5; is: 'end'; task: string; run: Run };

export type Has = { hosts: Host[]; tasks: Task[]; runs: Run[]; schedules: Schedule[] };

/** The ready task that the first steps use. */
export const FIRST = 'hello';

/**
 * Nothing of this is kept: who did a step in another place, like the terminal, did
 * it. The runs come with the newest first.
 */
export function stageOf({ hosts, tasks, runs, schedules }: Has): Stage {
	if (!hosts.length) return { step: 2, is: 'host' };
	// It can be added before capiops gets in, and only then it is connected.
	const reached = (r: Run) =>
		r.summary?.hosts.some((h) => !h.not_run && !silent(h) && hosts.some((x) => x.name === h.host));
	if (!hosts.some((h) => Object.keys(h.facts ?? {}).length) && !runs.some(reached))
		return { step: 2, is: 'reach', host: hosts[0].name };
	const named = tasks.filter((t) => t.name && !t.error);
	const mine = runs.filter((r) => r.state !== 'missed' && named.some((t) => t.name === r.task));
	const good = (r: Run) => ['ok', 'changed'].includes(light(r));
	const changes = (r: Run) => !!r.summary?.hosts.some((h) => h.changed);
	// A check that finds all of it right has nothing to apply.
	const worked = mine.find((r) => good(r) && !(r.check && changes(r)));
	if (worked) {
		const scheduled = schedules.find((s) => named.some((t) => t.name === s.task));
		return scheduled
			? { step: 5, is: 'end', task: worked.task, run: worked }
			: { step: 4, is: 'schedule', task: worked.task, run: worked };
	}
	if (!named.length) return { step: 3, is: 'write' };
	const last = mine[0];
	const task = last?.task ?? (named.find((t) => t.name === FIRST) ?? named[0]).name;
	if (!last || light(last) === 'stopped') return { step: 3, is: 'check', task };
	if (last.state === 'running') return { step: 3, is: 'running', task, run: last };
	return { step: 3, is: good(last) ? 'apply' : 'failed', task, run: last };
}
