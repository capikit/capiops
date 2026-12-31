import { expect, test } from 'bun:test';
import { isPrivate, wrongIn } from '../src/lib/signin';

test('a password is only typed where nobody else reads it', () => {
	const at = (protocol: string, hostname: string) => ({ protocol, hostname });
	expect(isPrivate(true, at('https:', 'ops.example.com'))).toBe(true);
	expect(isPrivate(true, at('http:', '127.0.0.1'))).toBe(true);
	expect(isPrivate(true, at('http:', 'localhost'))).toBe(true);
	expect(isPrivate(true, at('http:', 'ops.example.com'))).toBe(false);
	expect(isPrivate(false, at('https:', 'ops.example.com'))).toBe(false);
});

test('what is wrong goes beside its field', () => {
	const wrong = Object.assign(new Error('use at least 10 characters'), { field: 'password' });
	expect(wrongIn(wrong, ['password'])).toEqual({ password: 'Use at least 10 characters.' });
	expect(wrongIn(wrong, ['code'])).toEqual({ form: 'Use at least 10 characters.' });
	expect(wrongIn(new Error('Wait.'), ['code'])).toEqual({ form: 'Wait.' });
});
