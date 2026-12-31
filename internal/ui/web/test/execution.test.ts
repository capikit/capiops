import { expect, test } from 'bun:test';
import {
	counting,
	endOf,
	fold,
	hasMore,
	inOrder,
	noStart,
	tally,
	verdict
} from '../src/lib/execution.ts';
import type { Event, HostSummary, Run } from '../src/lib/types.ts';

const none = { ok: 0, changed: 0, ran: 0, skipped: 0, failed: false, took_ns: 1 };
const run = (ends: Record<string, Partial<HostSummary>>, more: Partial<Run> = {}) =>
	({
		id: 1,
		task: 'site',
		state: 'ended',
		check: false,
		steps: 3,
		hosts: Object.keys(ends),
		summary: {
			took_ns: 1,
			hosts: Object.entries(ends).map(([host, end]) => ({ ...none, host, ...end }))
		},
		...more
	}) as Run;
const step = (status: string, more = {}) =>
	({ host: 'web1', result: { status, name: 'a', module: 'run' }, ...more }) as unknown as Event;
const says = (r: Run) => verdict(r, tally(r.hosts.map((h) => endOf(r, h, []))));

test('how an execution ended in each host, with the failures first', () => {
	const r = run({
		web1: { ok: 3 },
		web2: { changed: 1 },
		web3: { not_run: true },
		web4: { failed: true, ok: 1, error: 'exited with code 1' }
	});
	expect(r.hosts.map((h) => endOf(r, h, []))).toEqual(['ok', 'changed', 'not_run', 'failed']);
	expect(inOrder(r)).toEqual(['web4', 'web3', 'web2', 'web1']);
	expect(says(r)).toEqual({ tone: 'bad', text: 'Failed on 1 of 4 hosts' });
});

test('nothing moves while it is running', () => {
	const r = run({ web1: {}, web2: {} }, { state: 'running', summary: undefined });
	expect(inOrder(r)).toEqual(['web1', 'web2']);
	expect(endOf(r, 'web1', [])).toBe('waiting');
	expect(endOf(r, 'web1', [step('ok')])).toBe('running');
	expect(endOf(r, 'web1', [step('failed')])).toBe('failed');
	expect(endOf(r, 'web1', [step('ok'), step('changed'), step('ok')])).toBe('changed');
	expect(says(r).text).toBe('Running');
});

test('what a person stopped did not fail', () => {
	const r = run({ web1: { failed: false, stopped: true, error: 'interrupted' }, web2: { ok: 3 } });
	expect(endOf(r, 'web1', [])).toBe('stopped');
	expect(noStart(r, 'web1', [])).toBe('');
	expect(says(r)).toEqual({ tone: 'off', text: 'Stopped before the end' });
	const both = run({
		web1: { failed: false, stopped: true, error: 'interrupted' },
		web2: { failed: true }
	});
	expect(says(both).text).toBe('Failed on 1 of 2 hosts');
});

test('only what worked is green', () => {
	expect(says(run({ web1: { ok: 3 } }))).toEqual({ tone: 'ok', text: 'Worked' });
	expect(says(run({ web1: { changed: 1 } }, { check: true })).tone).toBe('changed');
	expect(says(run({ web1: { ok: 3 } }, { check: true })).text).toBe('Nothing to change');
	expect(says(run({ web1: {} }, { state: 'lost', summary: undefined })).tone).toBe('bad');
	expect(says(run({ web1: {} }, { state: 'missed', summary: undefined })).tone).toBe('off');
});

test('a host opens only when it has more to show', () => {
	const mute = run({ web1: { failed: true, unmet: true, error: 'no route to host' } });
	expect(noStart(mute, 'web1', [])).toBe('no route to host');
	expect(hasMore(mute, 'web1', [{ host: 'web1', error: 'no route to host' } as Event])).toBe(false);
	const command = run({ web1: { ran: 1 } }, { task: 'exec', steps: 1 });
	const wrote = (output: string) => [
		{ host: 'web1', result: { status: 'ran', output } } as unknown as Event
	];
	expect(hasMore(command, 'web1', wrote('one line\n'))).toBe(false);
	expect(hasMore(command, 'web1', wrote('two\nlines'))).toBe(true);
});

test('a long output keeps its start, or its end when it failed', () => {
	const lines = Array.from({ length: 60 }, (_, i) => `line ${i + 1}`).join('\n') + '\n';
	expect(fold(lines, false).text.split('\n')[0]).toBe('line 1');
	expect(fold(lines, true).text.split('\n').at(-1)).toBe('line 60');
	expect(fold(lines, true).hidden).toBe(48);
	expect(fold('a\nb\n', true)).toEqual({ text: 'a\nb', hidden: 0 });
});

test('the time that is counting', () => {
	expect(counting(-5)).toBe('0:00');
	expect(counting(67_900)).toBe('1:07');
	expect(counting(3_750_000)).toBe('1:02:30');
});
