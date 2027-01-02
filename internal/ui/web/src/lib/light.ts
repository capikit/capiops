import type { Run } from './types';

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

/** The color of its words: what went well is quiet, and what did not stands out. */
export const tint: Record<Light, string> = {
	ok: '',
	changed: 'font-medium',
	missed: 'text-muted-foreground',
	stopped: 'text-muted-foreground',
	failed: 'font-medium text-destructive',
	running: 'font-medium text-warning'
};

/** The same for the tone of a state. */
export const inWords = {
	ok: '',
	changed: 'font-medium',
	off: 'text-muted-foreground',
	bad: 'font-medium text-destructive',
	busy: 'font-medium text-warning'
};
