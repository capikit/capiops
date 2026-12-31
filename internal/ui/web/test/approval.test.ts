import { expect, test } from 'bun:test';
import { askedBy, canApprove, isMine, whatOf } from '../src/lib/approval';
import type { Approval, Me } from '../src/lib/types';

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
