import { now, t } from './i18n/text';
import { said } from './i18n/said';
import { exactly } from './people';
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

export const whoDid = (c: Change) => {
	const who = exactly(c.by ?? '') || t('the owner');
	return c.agent ? t('{who}, with an AI agent', { who }) : who;
};

const roles: Record<string, string> = { admin: 'Admin', operator: 'Operator', viewer: 'Viewer' };
const role = (r: string) => t(roles[r]).toLowerCase();

const kinds: Record<string, string> = {
	ssh_key: 'SSH key',
	login: 'Login',
	token: 'Token',
	text: 'Text',
	certificate: 'Certificate',
	fields: 'Fields'
};

/** What the server writes about a change, with its names and addresses inside. */
const shapes: [RegExp, (...m: string[]) => string][] = [
	[
		/^(\S+): (admin|operator|viewer)(?: on (.+?))?(?:, tasks: (.+?))?(, looks after the vault)?$/,
		(project, r, on, tasks, vault) =>
			[
				`${project === 'all' ? t('all the projects|audit') : project}: ${role(r)}`,
				on && t('on {where}|audit', { where: on }),
				tasks && t('tasks: {tasks}|audit', { tasks }),
				vault && t('looks after the vault|audit')
			]
				.filter(Boolean)
				.join(', ')
	],
	[/^(.+), asked by (.+)$/, (what, who) => `${told(what)}, ${t('asked by {who}|audit', { who })}`],
	[
		/^(.+), with the variables (.+)$/,
		(what, names) => `${told(what)}, ${t('with the variables {names}|audit', { names })}`
	],
	[
		/^the schedule (\S+) on (.+)$/,
		(name, where) => t('the schedule {name} on {where}|audit', { name, where })
	],
	[
		/^new, (text|token|login|ssh_key|certificate|fields)$/,
		(kind) => t('new, {kind}|audit', { kind: t(kinds[kind]) })
	],
	[/^changed: (.+)$/, (what) => t('changed: {what}|audit', { what })],
	[/^(.+), read-only$/, (what) => `${told(what)}, ${t('read-only')}`],
	[/^starts with (\S+)$/, (start) => t('starts with {start}|audit', { start })],
	[
		/^it says that it is "(.*)", at (.+?)(, starts with .+)?$/,
		(name, address, more) =>
			t('it says that it is {name}, at {address}|audit', { name, address }) +
			(more ? ', ' + told(more.slice(2)) : '')
	],
	[/^they came in (.+)$/, (how) => t('came in {how}|audit', { how: told(how) })],
	[/^the answer went to (.+)$/, (to) => t('the answer went to {to}|audit', { to })],
	[/^trusted (.+)$/, (mark) => t('trusted {mark}|audit', { mark })],
	[/^by (\S+), to (\S+)$/, (by, to) => t('by {by}, to {to}|audit', { by, to })],
	[/^with (.+)$/, (what) => t('with {what}|audit', { what: told(what) })],
	[/^(\S+), in (\S+)$/, (address, file) => t('{address}, in {file}|audit', { address, file })],
	[/^on (.+)$/, (where) => t('on {where}|audit', { where })],
	[/^for (.+)$/, (what) => t('for {what}|audit', { what })],
	[/^from (.+)$/, (where) => t('from {where}|audit', { where })],
	[/^(\S+) on (.+)$/, (name, where) => t('{name} on {where}|audit', { name, where })]
];

/** The same in the language of the person. What has no translation stays. */
export function told(text: string): string {
	if (now.locale() === 'en' || !text) return text;
	if (text.includes('; ')) return text.split('; ').map(told).join('; ');
	for (const [shape, write] of shapes) {
		const m = shape.exec(text);
		if (m) return write(...m.slice(1));
	}
	return said(text);
}

/** What changed, as in the terminal. */
export function changeText(c: Change) {
	const [before, after] = [told(cut(c.before)), told(cut(c.after))];
	const values =
		before && after
			? `${before} → ${after}`
			: before
				? t('it was {value}', { value: before })
				: after;
	return [values, c.detail && told(c.detail)].filter(Boolean).join(', ');
}
