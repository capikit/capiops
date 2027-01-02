import { expect, test } from 'bun:test';
import { lastTimes, names, troubles, until } from '../src/lib/overview.ts';
import type { Approval, Host, HostSummary, Run, Task } from '../src/lib/types.ts';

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

test('a check that failed like its task is not said twice', () => {
	const failed = run(1, { web1: bad });
	const check = run(2, { web1: bad }, { check: true });
	expect(titles([web1], [check, failed])).toEqual(['site failed on web1']);
	expect(titles([web1], [check])).toEqual(['site failed on web1']);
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

const in_ = (name: string, ...groups: string[]) => ({ name, groups }) as Host;
const task = (name: string, ...hosts: string[]) => ({ name, hosts, file: '', line: 1 }) as Task;
const states = (...x: Parameters<typeof lastTimes>) =>
	lastTimes(...x).rows.map((r) => [r.task, ...r.cells.map((c) => c.state)].join(' '));

test('each task has its last time in each group', () => {
	const hosts = [in_('web1', 'web'), in_('web2', 'web'), in_('db1', 'db'), in_('old')];
	const tasks = [task('disk', 'all'), task('site', 'web'), task('copy', 'db')];
	const runs = [
		run(4, { web1: bad, web2: ok }),
		run(3, { web1: ok, web2: ok }, { check: true }),
		run(2, { web1: ok, db1: mute, old: ok }, { task: 'disk' })
	];
	expect(lastTimes(tasks, hosts, runs).columns).toEqual(['db', 'web', 'Without a group']);
	expect(states(tasks, hosts, runs)).toEqual([
		'site none failed none',
		'disk failed ok ok',
		'copy never none none'
	]);
	const cells = lastTimes(tasks, hosts, runs).rows;
	expect(cells[0].cells[1]).toMatchObject({ n: 1, of: 2, mute: false });
	expect(cells[1].cells[0]).toMatchObject({ n: 1, of: 1, mute: true });
});

test('the last time is of each host, and what did not get there says nothing', () => {
	const hosts = [in_('web1', 'web'), in_('web2', 'web')];
	const first = run(1, { web1: bad, web2: ok });
	expect(states([task('site', 'web')], hosts, [run(2, { web2: ok }), first])).toEqual([
		'site failed'
	]);
	expect(states([task('site', 'web')], hosts, [run(2, { web1: ok }), first])).toEqual(['site ok']);
	const halt = run(2, { web1: { not_run: true }, web2: stopped });
	expect(states([task('site', 'web')], hosts, [halt, first])).toEqual(['site failed']);
});

test('what runs now, and what waits for approval', () => {
	const hosts = [in_('web1')];
	const waits = [{ id: 7, task: 'site', hosts: ['web1'] } as Approval];
	const site = [task('site', 'all')];
	expect(states(site, hosts, [], waits)).toEqual(['site waiting']);
	const going = { ...run(1, { web1: ok }), state: 'running', summary: undefined } as Run;
	expect(states(site, hosts, [going], waits)).toEqual(['site running']);
	expect(lastTimes([task('backup', 'here')], hosts, []).columns).toEqual([
		'All hosts',
		'The server of capiops'
	]);
});
