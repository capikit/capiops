import { expect, test } from 'bun:test';
import { howItEnded } from '../src/lib/shell';

test('how a terminal ended', () => {
	expect(howItEnded({ type: 'exit', code: 0 })).toBe('You left the host.');
	expect(howItEnded({ type: 'exit', code: 130 })).toBe('You left the host.');
	expect(howItEnded({ type: 'exit', code: 255 })).toBe(
		'It could not connect, or the connection fell: the reason is above.'
	);
	expect(howItEnded({ type: 'error', code: 'denied', message: 'web1 is protected' })).toBe(
		'Web1 is protected.'
	);
	expect(howItEnded({ type: 'error', code: 'internal' })).toBe('It was closed.');
});
