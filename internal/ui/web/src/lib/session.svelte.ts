import { project } from './here';
import type { Access, Me, RunRequest, Task } from './types';

/** What this tab knows. What opens the door is in a cookie, that no script reads. */
export const session = $state({
	/** Undefined while nobody has asked the API yet. */
	open: undefined as boolean | undefined,
	/** Whose session it is, once the API has said so. */
	me: undefined as Me | undefined,
	/** Somebody waits for the vault to open; call it with whether it did. */
	unlock: null as null | ((opened: boolean) => void),
	/** What the window to run something was opened for. */
	asking: {} as Asked,
	isAsking: false,
	searching: false,
	/** The host that is open in a terminal, on top of the page. */
	terminal: '',
	/** They have already seen the projects, so they are not taken into the only one. */
	arrived: false
});

export type Asked = {
	task?: Task;
	hosts?: string[];
	command?: string;
	/** The hosts are the ones of an old execution: only names of hosts, and some can be gone. */
	old?: boolean;
	/** What to say at the top, instead of the usual. */
	about?: string;
};

/** Opens the window to run a task, or a command when there is none. */
export function ask(what: Asked) {
	session.asking = what;
	session.isAsking = true;
}

/** What they can do in a project: what was said of it, or of all. */
function access(where: string): Access | undefined {
	const me = session.me;
	if (!me) return;
	if (me.owner) return { project: where, role: 'admin' };
	return me.access.find((a) => a.project === where) ?? me.access.find((a) => a.project === 'all');
}

/**
 * Whether they can change this project or, outside of any, what is of all. The
 * API is what decides: this only hides what would be refused.
 */
export const isAdmin = (where = project() || 'all') => access(where)?.role === 'admin';

/** Whether there is something for them in the audit. */
export const seesAudit = (where = '') =>
	!!session.me?.owner ||
	(where ? access(where)?.role === 'admin' : !!session.me?.access.some((a) => a.role === 'admin'));

/** They run some tasks of this project, on some hosts. */
export const isOperator = () => access(project())?.role === 'operator';

/** The hosts and groups where an operator can run. */
export const places = () => access(project())?.on ?? [];

/** Changes the token of `cops ui` for the cookie, and says what went wrong when it did. */
export async function signIn(token: string): Promise<string> {
	const res = await fetch('/api/v1/auth/login', {
		method: 'POST',
		headers: { 'Content-Type': 'application/json', 'X-Requested-With': 'capiops' },
		body: JSON.stringify({ token: token.trim() })
	}).catch(() => null);
	session.me = undefined;
	session.open = !!res?.ok;
	if (!res) return 'No answer from capiops.';
	return res.ok ? '' : 'This token is not valid. Run `cops ui` again for another one.';
}

/** They signed in, and this is who they are. */
export function cameIn(me: Me) {
	session.me = me;
	session.open = true;
}

/** The API does not know this browser anymore. */
export function signedOut() {
	session.open = false;
	session.me = undefined;
}

/** Takes the token of the link that the terminal shows. The layout hides it. */
export async function start() {
	const given = new URLSearchParams(location.hash.slice(1)).get('token');
	if (!given) {
		session.open ??= true; // the first answer of the API says if it is
		return;
	}
	await signIn(given);
	session.open = true; // it can be an old link, in a browser that is already in
}

/**
 * What was asked for in each check, to apply the very same thing after it.
 * Only in memory, because it can have the password of sudo.
 */
export const checks = new Map<number, RunRequest>();

/** The whole text of the commands of this tab: the history keeps only the start. */
export const commands = new Map<number, string>();
