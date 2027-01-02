import { reachesHere } from './format';
import { t } from './i18n/text';
import type { Host, Run } from './types';

/** Which executions the page shows. It is in its address, so it can be kept and shared. */
export type Filter = { task: string; failed: boolean };

export const readFilter = (q: Pick<URLSearchParams, 'get'>): Filter => ({
	task: q.get('task') ?? '',
	failed: q.get('failed') === 'true'
});

/** The same words in the address and in the API. Empty when it is all of them. */
export function writeFilter(f: Filter) {
	const q = new URLSearchParams();
	if (f.task) q.set('task', f.task);
	if (f.failed) q.set('failed', 'true');
	return q.toString();
}

/** What to say when the filter finds nothing. */
export function noneOf(f: Filter) {
	const { task, failed } = f;
	if (task === 'exec') return failed ? t('No command failed.') : t('No command in the history.');
	if (task)
		return failed
			? t('No execution of {task} failed.', { task })
			: t('No execution of {task} in the history.', { task });
	return failed ? t('No execution failed.') : t('No execution like this.');
}

/**
 * The hosts that did not get to the end of a task in this execution: it failed
 * or was stopped there, or did not get to them because of that. Empty when there is nothing to repeat, or when it is
 * all of them, which is just to run it again.
 */
export function unfinished(run?: Run): string[] {
	if (!run?.summary || run.state !== 'ended' || run.check || run.task === 'exec') return [];
	const left = run.summary.hosts
		.filter((h) => h.failed || h.stopped || h.not_run)
		.map((h) => h.host);
	return left.length < run.hosts.length ? left : [];
}

/**
 * The hosts of an old execution, as they are now: the ones where this person
 * can run, the ones that do not exist anymore and the ones that they cannot
 * use. By name, because the name of one that is gone can be of a group now.
 */
export function stillThere(names: string[], hosts: Host[], mine: Host[]) {
	const has = (list: Host[], name: string) => list.some((h) => h.name === name);
	const local = (name: string) => reachesHere(hosts, [name]);
	return {
		can: names.filter((n) => has(mine, n) || local(n)),
		gone: names.filter((n) => !has(hosts, n) && !local(n)),
		refused: names.filter((n) => has(hosts, n) && !has(mine, n))
	};
}
