import type { Change } from './types';

/** Which changes the page shows. The days are of who looks. It is in its address, so it can be kept and shared. */
export type Which = { project: string; user: string; since: string; until: string };

const names = ['project', 'user', 'since', 'until'] as const;
const isDay = (s: string) => /^\d{4}-\d\d-\d\d$/.test(s) && !isNaN(Date.parse(s));

export function readWhich(q: Pick<URLSearchParams, 'get'>): Which {
	const get = (name: string) => q.get(name)?.trim() ?? '';
	const day = (name: string) => (isDay(get(name)) ? get(name) : '');
	return { project: get('project'), user: get('user'), since: day('since'), until: day('until') };
}

/** Empty when it is all of them. */
export function writeWhich(w: Which) {
	const q = new URLSearchParams();
	for (const name of names) if (w[name]) q.set(name, w[name]);
	return q.toString();
}

/** The same for the API, whose clock can be in another place: a day begins where who looks is. */
export function toAsk(w: Which) {
	const start = (day: string, more: number) => {
		const [y, m, d] = day.split('-').map(Number);
		return new Date(y, m - 1, d + more).toISOString();
	};
	return writeWhich({
		...w,
		since: w.since && start(w.since, 0),
		until: w.until && start(w.until, 1)
	});
}

/** Of a fingerprint, the start is enough to compare. Any other value stays. */
export const cut = (s = '') => (/^[0-9a-f]{64}$/.test(s) ? s.slice(0, 12) : s);

export const whoDid = (c: Change) => (c.by || 'the owner') + (c.agent ? ', with an AI agent' : '');

/** What changed, as in the terminal. */
export function changeText(c: Change) {
	const [before, after] = [cut(c.before), cut(c.after)];
	const values = before && after ? `${before} → ${after}` : before ? `it was ${before}` : after;
	return [values, c.detail].filter(Boolean).join(', ');
}
