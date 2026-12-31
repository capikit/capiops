import { expect, test } from 'bun:test';
import { habits, names, troubles, until } from '../src/lib/overview.ts';
import type { Host, HostSummary, Run, Task } from '../src/lib/types.ts';

const now = Date.parse('2026-01-15T12:00:00Z');
const host = (name: string, facts?: Record<string, string>) =>
	({ name, groups: [], facts }) as Host;
const ok = { ok: 1 };
const mute = { failed: true, unmet: true, error: 'no route to host' };
const bad = { failed: true, ok: 1, error: 'copy: exited with code 1' };
const stopped = { failed: false, stopped: true, error: 'interrupted' };
const run = (id: number, ends: Record<string, Partial<HostSummary>>, more: Partial<Run> = {}) =>
	({
		id,
		task: 'site',
		state: 'ended',
		check: false,
		started: '2026-01-15T11:00:00Z',
		hosts: Object.keys(ends),
		summary: { took_ns: 1, hosts: Object.entries(ends).map(([h, end]) => ({ host: h, ...end })) },
		...more
	}) as Run;
const titles = (hosts: Host[], runs: Run[]) => troubles(hosts, runs, now).map((t) => t.title);
const [web1, web2, web3] = ['web1', 'web2', 'web3'].map((n) => host(n));

test('nothing is wrong when all ran well, or when nothing ran', () => {
	expect(titles([web1, web2], [])).toEqual([]);
	expect(titles([web1, web2], [run(1, { web1: ok, web2: ok })])).toEqual([]);
});

test('hosts with the same cause are one line', () => {
	expect(titles([web1, web2, web3], [run(1, { web1: mute, web2: mute, web3: ok })])).toEqual([
		'Could not connect to web1 and web2'
	]);
});

test('a task that failed stays until it runs well there', () => {
	const failed = run(1, { web1: ok, web2: bad });
	const other = run(2, { web2: ok }, { task: 'disk' });
	expect(titles([web1, web2], [other, failed])).toEqual(['site failed on web2']);
	expect(titles([web1, web2], [run(3, { web2: ok }), other, failed])).toEqual([]);
	expect(titles([web1, web2], [run(3, { web2: ok }, { check: true }), failed])).toEqual([
		'site failed on web2'
	]);
	expect(titles([web2], [run(1, { web2: bad }, { started: '2026-01-02T11:00:00Z' })])).toEqual([]);
});

test('what a person stopped is not a problem, and hides none', () => {
	const halt = run(2, { web1: stopped });
	expect(titles([web1], [halt])).toEqual([]);
	expect(titles([web1], [halt, run(1, { web1: bad })])).toEqual(['site failed on web1']);
	expect(titles([web1], [halt, run(1, { web1: mute })])).toEqual(['Could not connect to web1']);
});

test('a disk that is almost full', () => {
	const full = host('db1', { disk_mb: '1000', disk_free_mb: '50' });
	expect(titles([full], [])).toEqual(['The disk of db1 is 95% full']);
});

test('names in a sentence', () => {
	expect(names(['a'])).toBe('a');
	expect(names(['a', 'b', 'c'])).toBe('a, b and c');
	expect(names(['a', 'b', 'c', 'd', 'e'])).toBe('a, b and 3 more');
});

test('the tasks that run most come first', () => {
	const tasks = ['disk', 'site', 'new'].map((name) => ({ name }) as Task);
	const runs = [run(3, {}, { task: 'site' }), run(2, {}), run(1, {}, { task: 'disk' })];
	expect(habits(tasks, runs).map((h) => [h.task.name, h.times])).toEqual([
		['site', 2],
		['disk', 1],
		['new', 0]
	]);
});

test('when the next one is', () => {
	const at = (s: number) => until(new Date(now + s * 1000).toISOString(), now);
	expect([at(20), at(300), at(7200), at(86400), at(3 * 86400)]).toEqual([
		'in a moment',
		'in 5 min.',
		'in 2 hr.',
		'in 1 day',
		'in 3 days'
	]);
});

test('a first step that fails is not a host without connection', () => {
	const first = { failed: true, error: 'ready: exited with code 1' };
	expect(titles([web1], [run(1, { web1: first })])).toEqual(['site failed on web1']);
});
