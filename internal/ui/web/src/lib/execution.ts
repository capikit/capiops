import type { Began, Event, Run, Status } from './types';
import { many, silent } from './format';
import { t } from './i18n/text';
import { said } from './i18n/said';

/** How an execution is in one host. */
export type End = 'failed' | 'stopped' | 'running' | 'changed' | 'ok' | 'waiting' | 'not_run';
/** What ended first, so that a bar of them grows from the left. */
export const ends: End[] = ['failed', 'stopped', 'changed', 'ok', 'running', 'waiting', 'not_run'];
/** What needs somebody first. */
const urgent: End[] = ['failed', 'stopped', 'not_run', 'changed', 'ok'];

const statusOf = (e: Event): Status => e.result?.status ?? 'failed';

export function endOf(run: Run, host: string, events: Event[], at?: Began): End {
	const end = run.summary?.hosts.find((h) => h.host === host);
	if (end?.stopped || events.some((e) => e.stopped)) return 'stopped';
	if (events.some((e) => statusOf(e) === 'failed')) return 'failed';
	if (end?.failed) return 'failed';
	if (end?.not_run) return 'not_run';
	if (!end && run.state === 'lost') return 'failed';
	if (!end && run.state === 'running' && (at || events.length < run.steps))
		return at || events.length ? 'running' : 'waiting';
	const changed = (s: Status) => s === 'changed' || (run.check && s === 'unknown');
	// Without the events, what a check would run is only in the numbers.
	if (run.check && !events.length && end?.ran) return 'changed';
	return end?.changed || events.some((e) => changed(statusOf(e))) ? 'changed' : 'ok';
}

/** What each one is called, for a number of hosts: 2 failed, 3 would change. */
export function endWord(end: End, check = false, n = 1): string {
	const one = n === 1;
	switch (end) {
		case 'failed':
			return one ? t('failed') : t('failed|several');
		case 'stopped':
			return one ? t('stopped') : t('stopped|several');
		case 'running':
			return t('running');
		case 'changed':
			if (check) return one ? t('would change') : t('would change|several');
			return one ? t('changed') : t('changed|several');
		case 'ok':
			if (!check) return 'ok';
			return one ? t('already right') : t('already right|several');
		case 'waiting':
			return t('waiting');
		case 'not_run':
			return one ? t('not run') : t('not run|several');
	}
}

export function tally(all: End[]): Record<End, number> {
	const n = { failed: 0, stopped: 0, running: 0, changed: 0, ok: 0, waiting: 0, not_run: 0 };
	for (const e of all) n[e]++;
	return n;
}

/**
 * The hosts in the order of the page: the ones that failed first. While it is
 * running they stay where they are, so that nothing moves under the finger.
 */
export function inOrder(run: Run): string[] {
	if (run.state === 'running' || !run.summary) return run.hosts;
	const rank = (h: string) => urgent.indexOf(endOf(run, h, []));
	return run.hosts
		.map((h, i) => ({ h, i }))
		.sort((a, b) => rank(a.h) - rank(b.h) || a.i - b.i)
		.map((x) => x.h);
}

/** The result in one line. */
export function verdict(
	run: Run,
	n: Record<End, number>
): { tone: 'ok' | 'busy' | 'bad' | 'changed' | 'off'; text: string } {
	if (run.state === 'running') return { tone: 'busy', text: t('Running') };
	if (run.state === 'missed') return { tone: 'off', text: t('Did not run') };
	if (run.state === 'lost' || !run.summary) return { tone: 'bad', text: t('Stopped halfway') };
	if (n.failed)
		return {
			tone: 'bad',
			text:
				run.hosts.length === 1
					? t('Failed')
					: t('Failed on {n} of {hosts}', {
							n: n.failed,
							hosts: many(run.hosts.length, 'host')
						})
		};
	if (n.stopped) return { tone: 'off', text: t('Stopped before the end') };
	if (run.check)
		return {
			tone: n.changed ? 'changed' : 'ok',
			text: n.changed ? t('Ready to apply') : t('Nothing to change')
		};
	return { tone: 'ok', text: t('Worked') };
}

/**
 * A part of a long text: the end of what failed, where the reason is, and the
 * start of the rest. One or two lines more are not worth a button.
 */
export function fold(text: string, atEnd: boolean, most = 12) {
	const lines = text.replace(/\n+$/, '').split('\n');
	if (lines.length <= most + 2) return { text: lines.join('\n'), hidden: 0 };
	return {
		text: (atEnd ? lines.slice(-most) : lines.slice(0, most)).join('\n'),
		hidden: lines.length - most
	};
}

/** 0:07, 1:02:30. Always the same width while it counts. */
export function counting(ms: number) {
	const s = Math.max(0, Math.floor(ms / 1000));
	const two = (n: number) => String(n).padStart(2, '0');
	const h = Math.floor(s / 3600);
	return h
		? `${h}:${two(Math.floor(s / 60) % 60)}:${two(s % 60)}`
		: `${Math.floor(s / 60)}:${two(s % 60)}`;
}

/** Why it could not even start on a host: then it is all that there is to say. */
export function noStart(run: Run, host: string, events: Event[]): string {
	const end = run.summary?.hosts.find((h) => h.host === host);
	if (end && silent(end) && end.error) return said(end.error);
	return said((events.length === 1 && !events[0].result && events[0].error) || '');
}

/** Whether a host has more to show than its line, which already has a short answer of a command. */
export function hasMore(run: Run, host: string, events: Event[], at?: Began): boolean {
	if (noStart(run, host, events)) return false;
	if (run.task !== 'exec') return events.length > 0 || !!at;
	const out = events[0]?.result?.output?.trim() ?? '';
	const failed = events[0]?.result?.status === 'failed';
	return out.includes('\n') || out.length > 70 || (failed && !!out) || !!events[0]?.trace;
}
