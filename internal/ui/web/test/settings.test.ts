// @ts-nocheck: run with `bun test`, whose types svelte-check does not load.
import { expect, test } from 'bun:test';
import { readFileSync } from 'node:fs';
import path from 'node:path';
import { partOf, titleOf, valueText } from '../src/lib/settings';

test('every setting has a title of its own on the screen', () => {
	const go = readFileSync(path.resolve(import.meta.dir, '../../../config/config.go'), 'utf8');
	const names = [...go.matchAll(/^\s*\w+\s+= "([a-z_]+)"$/gm)].map((m) => m[1]);
	const used = [...go.matchAll(/^\t\{(?:Home|Project), (\w+),/gm)].map((m) => m[1]);
	expect(used.length).toBeGreaterThan(10);
	const titled = names.filter((name) => titleOf({ name }) !== name.replaceAll('_', ' '));
	expect(titled.length).toBe(used.length);
	expect(titleOf({ name: 'new_one' })).toBe('new one');
});

test('the settings of a project are in parts, and a new one is with the executions', () => {
	expect(partOf({ name: 'approval' })).toBe('protection');
	expect(partOf({ name: 'task_dirs' })).toBe('files');
	expect(partOf({ name: 'new_one' })).toBe('runs');
	expect(valueText('true')).toBe('Yes');
	expect(valueText('50')).toBe('50');
});
