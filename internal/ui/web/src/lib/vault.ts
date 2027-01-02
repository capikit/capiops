import { many } from './format';
import { linkIn } from './here';
import { t } from './i18n/text';
import { wrongIn } from './signin';
import type { Host, KindInfo, Secret, SecretKind, SecretUse } from './types';

/** The kinds in the words of a person: what each one is, and what it is for. kindOf translates them. */
export const kinds: Record<SecretKind, { label: string; about: string }> = {
	ssh_key: { label: 'SSH key', about: 'To get into the hosts, without a password' },
	login: { label: 'Login', about: 'A user and a password, for a host or a program' },
	token: { label: 'Token', about: 'The key of an API' },
	text: { label: 'Text', about: 'One secret, like the password of a database, or a whole file' },
	certificate: { label: 'Certificate', about: 'For HTTPS, together with its private key' },
	fields: { label: 'Fields', about: 'Several secrets under one name' }
};
const order = Object.keys(kinds);
/** One that this page does not know yet still has a name. */
export const kindOf = (k: string) => {
	const one = kinds[k as SecretKind];
	return one ? { label: t(one.label), about: t(one.about) } : { label: capital(k), about: '' };
};
export const inOrder = (all: KindInfo[]) =>
	[...all].sort((a, b) => place(a.kind) - place(b.kind) || 0);
const place = (k: string) => (order.includes(k) ? order.indexOf(k) : order.length);

const capital = (s: string) => (s[0] ?? '').toUpperCase() + s.slice(1).replaceAll('_', ' ');
const fields: Record<string, string> = {
	user: 'User',
	password: 'Password',
	private_key: 'Private key',
	certificate: 'Certificate',
	value: 'Value'
};
/** The name of a field, to read. */
export const fieldName = (kind: string, field: string) =>
	kind === 'ssh_key' && field === 'password'
		? t('Password of the key')
		: field === 'chain'
			? t('Chain of certificates')
			: t(fields[field] ?? capital(field));

/** The hosts that get in with it, or that have its value in hosts.yaml. */
export function hostsOf(s: Secret, hosts: Host[]): string[] {
	const names = hosts.filter((h) => h.access === s.name).map((h) => h.name);
	for (const u of s.uses) if (u.kind === 'host' && u.name) names.push(u.name);
	return [...new Set(names)].sort((a, b) => a.localeCompare(b, undefined, { numeric: true }));
}

export type UsedIn = { kind: string; label: string; about: string; href?: string };
const others: Record<string, string> = {
	defaults: 'All the hosts that choose nothing else',
	vars: 'The variables of all the hosts',
	hosts: 'The file of the hosts'
};
/** The places that need it and are not a host, each one once. */
export function placesOf(s: Secret, project: string): UsedIn[] {
	const out = new Map<string, UsedIn>();
	for (const u of s.uses) {
		if (u.kind === 'host') continue;
		const one = { kind: u.kind, ...placeOf(u, project) };
		out.set(one.about + ' ' + one.label, one);
	}
	return [...out.values()];
}
function placeOf(u: SecretUse, project: string): Omit<UsedIn, 'kind'> {
	const name = encodeURIComponent(u.name ?? '');
	const file = encodeURIComponent(u.file ?? '');
	switch (u.kind) {
		case 'task':
			return {
				label: u.name || u.file || '',
				about: t('Task'),
				href: u.name ? linkIn(project, `/tasks/${name}`) : undefined
			};
		case 'schedule':
			return { label: u.name ?? '', about: t('Schedule'), href: linkIn(project, '/schedules') };
		case 'module':
			return { label: u.name ?? '', about: t('Module'), href: linkIn(project, '/modules') };
		case 'file':
			return { label: u.file ?? '', about: t('File') };
	}
	const href = linkIn(project, `/hosts/edit?file=${file}&line=${u.line ?? 0}`);
	return u.kind === 'group'
		? { label: u.name ?? '', about: t('Group of hosts'), href }
		: { label: t(others[u.kind] ?? u.kind), about: u.file ?? '', href };
}

/** Where it is used, in a few words: 12 hosts, 2 tasks. */
export function usage(s: Secret, hosts: Host[]): string {
	const n = (kind: string) =>
		new Set(s.uses.filter((u) => u.kind === kind).map((u) => u.name)).size;
	const said = [
		[hostsOf(s, hosts).length, 'host'],
		[n('task'), 'task'],
		[n('schedule'), 'schedule'],
		[n('module'), 'module'],
		[n('file'), 'file']
	] as const;
	const out = said.filter(([x]) => x).map(([x, word]) => many(x, word));
	if (out.length) return out.join(', ');
	const groups = n('group');
	if (groups) return many(groups, 'group');
	return s.uses.length ? t('In the file of the hosts') : t('Not used');
}

/** The day of a time, in the clock of capiops, like -03:00. */
export function dayIn(iso: string, zone = '+00:00') {
	const [, sign, h, m] = /^([+-])(\d\d):(\d\d)$/.exec(zone) ?? ['', '+', '0', '0'];
	const ahead = (Number(h) * 60 + Number(m)) * (sign === '-' ? -1 : 1);
	return new Date(Date.parse(iso) + ahead * 60_000).toISOString().slice(0, 10);
}

const SOON = 30;
/** Until when it is good, and whether somebody has to look at it. */
export function ending(expires: string | undefined, zone?: string, now = Date.now()) {
	if (!expires) return;
	const day = dayIn(expires, zone);
	const left = (Date.parse(expires) - now) / 86_400_000;
	if (left <= 0) return { state: 'ended' as const, text: t('Ended on {day}', { day }) };
	if (left > SOON) return { state: 'good' as const, text: t('Until {day}', { day }) };
	const days = Math.floor(left);
	return {
		state: 'soon' as const,
		text: days ? t('Ends in {days}', { days: many(days, 'day') }) : t('Ends today')
	};
}

/** The same secret, as far as it gets into hosts: without who only has its value. */
export const asAccess = (s: Secret): Secret => ({
	...s,
	uses: s.uses.filter((u) => u.as === 'access')
});

/**
 * What lets an SSH key into a host, in one command. It does not repeat a line
 * that is there, and never writes at the end of another one.
 */
export function letIn(publicKey: string) {
	const key = publicKey.trim().replaceAll("'", `'\\''`);
	const file = '~/.ssh/authorized_keys';
	return `k='${key}'; mkdir -p ~/.ssh && chmod 700 ~/.ssh && { grep -qsxF "$k" ${file} || printf '\\n%s\\n' "$k" >> ${file}; } && chmod 600 ${file}`;
}

/** How a file writes it: to get into a host, and in a task. */
export function written(s: Secret) {
	const opens = s.kind === 'ssh_key' || s.kind === 'login';
	return {
		access: opens ? `access: ${s.name}` : '',
		task: s.refs.filter((r) => !r.endsWith('.fingerprint')).map((r) => `\${{ vault.${r} }}`)
	};
}

/** The host answered, but did not take the key or the password. */
export const refused = (text: string) =>
	/permission denied|did not accept|too many authentication/i.test(text);

// What the API says of a value does not come with its field, so the words say it.
const words: [RegExp, string][] = [
	[/variable name|already has a secret called/i, 'name'],
	[/\bdescription\b/i, 'description'],
	[/is not a day|in the past|when it expires/i, 'expires'],
	[/^the user\b/i, 'user'],
	[/^the password of the key|key has a password: give|key has no password/i, 'password'],
	[/^the chain\b/i, 'chain'],
	[/private key|this key|this is an? (dsa|\.ppk)|rsa key|public key|type of key/i, 'private_key'],
	[/^the certificate\b/i, 'certificate'],
	[/^the value\b/i, 'value']
];
/** What was wrong, beside the field that it is about. */
export function wrongSecret(e: unknown, fields: string[]): Record<string, string> {
	const { field, message = '' } = e as { field?: string; message?: string };
	if (field) return wrongIn(e, fields);
	const said = /(?:needs the field|the field) "?([a-z0-9_]+)"?/.exec(message)?.[1];
	const about = said ?? words.find(([w]) => w.test(message))?.[1];
	return wrongIn({ message, field: about }, fields);
}

const HOW = /^\s+(access|key|password|key_password)\s*:/;
/**
 * The text of hosts.yaml with a credential for every host that does not choose
 * another. Nothing when the file is not written in the usual way.
 */
export function withDefault(text: string, name: string): string | undefined {
	const lines = text.split('\n');
	const first = lines.findIndex((l) => /^[a-z_]+:\s*(#.*)?$/.test(l));
	const other = lines.findIndex((l) => l.trim() && !/^\s*#/.test(l));
	if (first < 0 || first !== other) return;
	const at = lines.findIndex((l) => /^["']?defaults["']?\s*:/.test(l));
	if (at < 0) {
		lines.splice(first, 0, 'defaults:', `  access: ${name}`, '');
		return lines.join('\n');
	}
	if (!/^defaults:\s*(#.*)?$/.test(lines[at])) return;
	let indent = '';
	for (const l of lines.slice(at + 1)) {
		if (/^\S/.test(l) && !l.startsWith('#')) break;
		if (HOW.test(l)) return; // it says already how to get in
		if (!indent && !/^\s*(#|$)/.test(l)) indent = /^ */.exec(l)![0];
	}
	lines.splice(at + 1, 0, `${indent || '  '}access: ${name}`);
	return lines.join('\n');
}

/** What the name of a secret, or of one of its fields, can have. */
export const NAME = '[a-z_][a-z0-9_]*';
