import { expect, test } from 'bun:test';
import {
	askedBy,
	canApprove,
	filesSince,
	isMine,
	lastTime,
	taskFiles,
	whatOf
} from '../src/lib/approval';
import type { Approval, Me, Run } from '../src/lib/types';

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
