import { expect, test } from 'bun:test';
import { pageOf } from '../src/lib/signin';

test('only comes back to a page of here', () => {
	expect(pageOf('/p/shop?tab=1')).toBe('/p/shop?tab=1');
	for (const no of [
		null,
		'',
		'//evil.example.com',
		'/\\evil.example.com',
		'https://evil.example.com',
		'/auth/callback?code=1'
	])
		expect(pageOf(no)).toBe('/');
});
