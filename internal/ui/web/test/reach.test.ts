import { test, expect } from 'bun:test';
import { reach } from '../src/lib/format.ts';
import type { Host } from '../src/lib/types.ts';

const host = (name: string, ...groups: string[]) => ({ name, groups }) as Host;

// The same as Select, in Go.
test('who a choice reaches', () => {
	const hosts = [
		host('web1', 'web', 'production'),
		host('web2', 'web'),
		host('db', 'production'),
		host('old', 'a+b')
	];
	const names = (...targets: string[]) => reach(hosts, targets).map((h) => h.name);
	expect(names('web')).toEqual(['web1', 'web2']);
	expect(names('web+production')).toEqual(['web1']);
	expect(names('web + production', 'db')).toEqual(['web1', 'db']);
	expect(names('a+b')).toEqual(['old']);
	expect(names('web+')).toEqual([]);
	expect(names('all')).toHaveLength(4);
});
