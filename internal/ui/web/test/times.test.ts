import { test, expect } from 'bun:test';
import { nameFor, read, usual, write, zoneOf } from '../src/lib/times.ts';

test('a sentence goes to the form and comes back', () => {
	for (const [text, kind] of [
		['every day at 03:00', 'day'],
		['every weekday at 07:00', 'weekday'],
		['every monday, friday at 08:30', 'week'],
		['every sunday at 23:59', 'week'],
		['every month on day 31 at 04:00', 'month'],
		['every 15 minutes', 'often'],
		['every minute', 'often'],
		['every hour', 'often'],
		['every 2 hours', 'often'],
		['0 3 * * *', 'hand'],
		['*/20 9-17 * * mon-fri', 'hand']
	]) {
		expect(read(text).kind).toBe(kind as never);
		expect(write(read(text))).toBe(text);
	}
	expect(write(read('every day at 3:00'))).toBe('every day at 03:00');
	expect(write(read('every 1 hour'))).toBe('every hour');
	expect(write({ ...usual(), kind: 'week', days: ['friday', 'monday'] })).toBe(
		'every monday, friday at 03:00'
	);
});

test('nameFor', () => {
	expect(nameFor('Nightly Backup!', [])).toBe('nightly-backup');
	expect(nameFor('site', ['site', 'site-2'])).toBe('site-3');
	expect(nameFor('é', [])).toBe('');
});

test('zoneOf', () => {
	const at = (min: number) => zoneOf({ getTimezoneOffset: () => min } as Date);
	expect(at(180)).toBe('-03:00');
	expect(at(0)).toBe('+00:00');
	expect(at(-330)).toBe('+05:30');
	expect(at(210)).toBe('-03:30');
});
