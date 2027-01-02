import { project } from './here';
import { people } from './people';
import type { Access, Me, RunRequest, Task } from './types';

/** What this tab knows. What opens the door is in a cookie, that no script reads. */
export const session = $state({
	/** Whether they are in. The first answer of the API says when they are not. */
	open: true,
	/** Whose session it is, once the API has said so. */
	me: undefined as Me | undefined,
	/** The full names of who they work with, by username. */
	names: {} as Record<string, string>,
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

people.names = () => session.names;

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

/** Whether they look after the secrets of this project, as an admin always does. */
export const keepsVault = () => isAdmin() || !!access(project())?.vault;

/** Whether there is something for them in the audit. */
export const seesAudit = (where = '') =>
	!!session.me?.owner ||
	(where ? access(where)?.role === 'admin' : !!session.me?.access.some((a) => a.role === 'admin'));

/** They run some tasks of this project, on some hosts. */
export const isOperator = () => access(project())?.role === 'operator';

/** The hosts and groups where an operator can run. */
export const places = () => access(project())?.on ?? [];

/** They signed in, and this is who they are. */
export function cameIn(me: Me) {
	session.me = me;
	session.open = true;
}

/** The API does not know this browser anymore. */
export function signedOut() {
	session.open = false;
	session.me = undefined;
	session.names = {};
}

/**
 * What was asked for in each check, to apply the very same thing after it.
 * Only in memory, because it can have the password of sudo.
 */
export const checks = new Map<number, RunRequest>();

/** The whole text of the commands of this tab: the history keeps only the start. */
export const commands = new Map<number, string>();
