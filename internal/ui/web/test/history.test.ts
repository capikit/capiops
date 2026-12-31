import { test, expect } from 'bun:test';
import { noneOf, readFilter, stillThere, unfinished, writeFilter } from '../src/lib/history.ts';
import type { Host, Run } from '../src/lib/types.ts';

const host = (name: string, ...groups: string[]) => ({ name, groups }) as Host;
const run = (
	ends: Record<string, 'ok' | 'failed' | 'stopped' | 'not_run'>,
	more: Partial<Run> = {}
) =>
	({
		task: 'site',
		state: 'ended',
		check: false,
		hosts: Object.keys(ends),
		summary: {
			took_ns: 1,
			hosts: Object.entries(ends).map(([host, end]) => ({
				host,
				failed: end === 'failed',
				stopped: end === 'stopped',
				not_run: end === 'not_run'
			}))
		},
		...more
	}) as Run;

test('where an execution can be repeated', () => {
	const some = { web1: 'ok', web2: 'failed', web3: 'not_run' } as const;
	expect(unfinished(run(some))).toEqual(['web2', 'web3']);
	expect(unfinished(run({ web1: 'ok', web2: 'stopped' }))).toEqual(['web2']);
	expect(unfinished(run({ web1: 'ok', web2: 'ok' }))).toEqual([]);
	expect(unfinished(run({ web1: 'failed', web2: 'not_run' }))).toEqual([]);
	expect(unfinished(run({ web1: 'failed' }))).toEqual([]);
	expect(unfinished(run(some, { check: true }))).toEqual([]);
	expect(unfinished(run(some, { task: 'exec' }))).toEqual([]);
	for (const state of ['running', 'lost', 'missed'] as const)
		expect(unfinished(run(some, { state }))).toEqual([]);
	expect(unfinished(run(some, { summary: undefined }))).toEqual([]);
	expect(unfinished(undefined)).toEqual([]);
});

test('a host that is gone never becomes the group with its name', () => {
	const web1 = host('web1', 'old');
	const db = host('db');
	expect(stillThere(['web1', 'old', 'db'], [web1, db], [web1])).toEqual({
		can: ['web1'],
		gone: ['old'],
		refused: ['db']
	});
	expect(stillThere(['old'], [web1, db], [web1, db]).can).toEqual([]);
	// The computer of capiops is not in hosts.yaml, unless a host has that name.
	expect(stillThere(['here'], [web1], [web1])).toEqual({ can: ['here'], gone: [], refused: [] });
	expect(stillThere(['here'], [host('here')], []).refused).toEqual(['here']);
});

test('the filter in the address', () => {
	const back = (q: string) => writeFilter(readFilter(new URLSearchParams(q)));
	for (const q of ['', 'task=site', 'failed=true', 'task=site&failed=true'])
		expect(back(q)).toBe(q);
	expect(back('failed=false&other=1')).toBe('');
	const odd = { task: 'a&failed=true #ç', failed: false };
	expect(readFilter(new URLSearchParams(writeFilter(odd)))).toEqual(odd);
});

test('what an empty list says', () => {
	expect(noneOf({ task: '', failed: true })).toBe('No execution failed.');
	expect(noneOf({ task: 'site', failed: true })).toBe('No execution of site failed.');
	expect(noneOf({ task: 'site', failed: false })).toBe('No execution of site in the history.');
	expect(noneOf({ task: 'exec', failed: true })).toBe('No command failed.');
	expect(noneOf({ task: '', failed: false })).toBe('No execution like this.');
});
