import { expect, test } from 'bun:test';
import {
	askedBy,
	canApprove,
	filesSince,
	isMine,
	lastTime,
	taskFiles,
	whatOf,
	wouldDo,
	wouldDoAll
} from '../src/lib/approval';
import type { Approval, HostSummary, Me, Run } from '../src/lib/types';

const a = (x: Partial<Approval>) => ({ task: 'site', hosts: ['web1'], ...x }) as Approval;
const me = (name: string) => ({ name, owner: !name }) as Me;

test('who asked does not approve it', () => {
	expect(canApprove(a({ by: 'joao' }), me('joao'), true)).toBe(false);
	expect(canApprove(a({ by: 'joao' }), me('maria'), true)).toBe(true);
	expect(canApprove(a({ by: 'joao' }), me('maria'), false)).toBe(false);
	expect(canApprove(a({ by: 'joao' }), undefined, true)).toBe(false);
});

test('the owner, and the person of an agent, do', () => {
	expect(canApprove(a({}), me(''), true)).toBe(true);
	expect(canApprove(a({ by: 'joao', agent: true }), me('joao'), true)).toBe(true);
	expect(canApprove(a({ by: 'joao', agent: true }), me('joao'), false)).toBe(false);
});

test('whose it is, and what', () => {
	expect(isMine(a({}), me(''))).toBe(true);
	expect(isMine(a({ by: 'joao' }), me(''))).toBe(false);
	expect(askedBy(a({ agent: true }))).toBe('the owner, with an AI agent');
	expect(whatOf(a({ schedule: 'nightly' }))).toBe('Schedule nightly: site');
	expect(whatOf(a({ task: 'exec', command: 'uptime' }))).toBe('uptime');
});

test('what is not as the last time', () => {
	const files = [
		{ file: 'hosts.yaml (web1)', mark: 'h' },
		{ file: 'modules/x/run.sh', mark: 'm2' },
		{ file: 'tasks/site.yaml', mark: 't' }
	];
	const run = (x: Partial<Run>) =>
		({ id: 1, task: 'site', state: 'ended', check: false, ...x }) as Run;
	const runs = [
		run({ id: 4, check: true }),
		run({ id: 3, task: 'other' }),
		run({ id: 2 }),
		run({})
	];
	expect(lastTime(a({ files }), runs)?.id).toBe(2);
	expect(lastTime(a({ files, command: 'uptime' }), runs)).toBeUndefined();
	const before = run({
		files: [
			{ file: 'tasks/site.yaml', mark: 't' },
			{ file: 'modules/x/run.sh', mark: 'm1' }
		]
	});
	expect(filesSince(a({ files }), before)).toEqual(['modules/x/run.sh']);
	expect(taskFiles(a({ files })).map((f) => f.file)).toEqual(['tasks/site.yaml']);
});

test('a command is never told as nothing to change', () => {
	const h = (x: Partial<HostSummary>) =>
		({ host: 'db1', ok: 0, changed: 0, ran: 0, skipped: 0, failed: false, ...x }) as HostSummary;
	expect(wouldDo(h({ ran: 1 }))).toBe('would run 1 step');
	expect(wouldDo(h({ changed: 2, ran: 1 }))).toBe('would change 2 steps and run 1');
	expect(wouldDo(h({ ok: 3 }))).toBe('already right');
	expect(wouldDoAll([h({ ran: 1 })])).toStartWith('It would run commands on this host,');
	expect(wouldDoAll([h({ changed: 1 }), h({ ok: 1 })])).toBe('It would change 1 of 2.');
	expect(wouldDoAll([h({ ok: 1 })])).toBe('There is nothing to change now.');
	expect(wouldDoAll([h({ failed: true })])).toBe('The check did not end well on all of them.');
});
