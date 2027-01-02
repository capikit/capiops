import { expect, test } from 'bun:test';
import { stageOf, type Has } from '../src/lib/guide';
import type { Host, Run, Schedule, Task } from '../src/lib/types';

const has = (x: Partial<Has> = {}): Has => ({
	hosts: [],
	tasks: [],
	runs: [],
	schedules: [],
	...x
});
const hosts = [{ name: 'web1', facts: { os: 'debian' } }] as Host[];
const tasks = [{ name: 'other' }, { name: 'hello' }] as Task[];
const run = (id: number, x: object = {}, ends: object = { changed: 1 }) =>
	({
		id,
		task: 'hello',
		state: 'done',
		hosts: ['web1'],
		summary: { hosts: [{ host: 'web1', ...ends }] },
		...x
	}) as unknown as Run;
const is = (x: Partial<Has>) => stageOf(has(x)).is;

test('the first steps go on by what the project has', () => {
	expect(is({})).toBe('host');
	const fresh = [{ name: 'web1' }] as Host[];
	expect(is({ hosts: fresh })).toBe('reach');
	expect(
		is({ hosts: fresh, runs: [run(1, { task: 'exec' }, { failed: true, unmet: true })] })
	).toBe('reach');
	expect(is({ hosts: fresh, runs: [run(1, { task: 'exec' }, {})] })).toBe('write');
	expect(is({ hosts })).toBe('write');
	expect(stageOf(has({ hosts, tasks }))).toEqual({ step: 3, is: 'check', task: 'hello' });
	expect(is({ hosts, tasks, runs: [run(1, { state: 'running' })] })).toBe('running');
	expect(is({ hosts, tasks, runs: [run(1, { check: true })] })).toBe('apply');
	expect(is({ hosts, tasks, runs: [run(2), run(1, { check: true })] })).toBe('schedule');
	expect(is({ hosts, tasks, runs: [run(1, { check: true }, { ok: 2 })] })).toBe('schedule');
	const schedules = [{ name: 'hello', task: 'hello' }] as Schedule[];
	expect(is({ hosts, tasks, runs: [run(2)], schedules })).toBe('end');
});

test('only a task that worked for real ends the third one', () => {
	expect(is({ hosts, tasks, runs: [run(1, { task: 'exec' })] })).toBe('check');
	expect(is({ hosts, tasks, runs: [run(2, {}, { failed: true }), run(1, { check: true })] })).toBe(
		'failed'
	);
	expect(is({ hosts, tasks, runs: [run(3, { check: true }), run(2, {}, { failed: true })] })).toBe(
		'apply'
	);
	expect(is({ hosts, tasks, runs: [run(1, { state: 'missed' })] })).toBe('check');
	expect(is({ hosts, tasks, runs: [run(1, { task: 'gone' })] })).toBe('check');
});
