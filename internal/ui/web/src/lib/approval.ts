import type { Approval, Me } from './types';

export const states: [Approval['state'], string][] = [
	['waiting', 'waiting'],
	['approved', 'approved'],
	['refused', 'refused'],
	['withdrawn', 'taken back'],
	['expired', 'expired'],
	['outdated', 'outdated']
];
export const stateOf = (a: Approval) => states.find(([s]) => s === a.state)?.[1] ?? a.state;

export const askedBy = (a: Approval) =>
	(a.by || 'the owner') + (a.agent ? ', with an AI agent' : '');

export const whatOf = (a: Approval) =>
	a.schedule ? `Schedule ${a.schedule}: ${a.task}` : a.command || a.task;

/** Whether it is theirs, to take back. */
export const isMine = (a: Approval, me?: Me) => !!me && (a.by ?? '') === me.name;

/**
 * Who asked does not approve it, unless it was an AI agent for them, or they are
 * the owner. The API is what decides.
 */
export const canApprove = (a: Approval, me: Me | undefined, admin: boolean) =>
	admin && !!me && (me.owner || !isMine(a, me) || !!a.agent);
