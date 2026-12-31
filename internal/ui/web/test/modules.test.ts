import { test, expect } from 'bun:test';
import { grouped, short, situation, size, told } from '../src/lib/modules.ts';
import type { Module } from '../src/lib/types.ts';

const module = (more: Partial<Module>) =>
	({ name: 'module.x', built_in: false, help: '', source: 'official', ...more }) as Module;

test('what is said of a module', () => {
	const said = (m: Partial<Module>) => situation(module(m)).map((s) => s.text);
	expect(said({})).toEqual([]);
	expect(said({ available: true })).toEqual([]);
	expect(said({ available: true, problem: 'x' })).toEqual(['needs a newer capiops']);
	expect(said({ disabled: true, changed: true, newer: '1.1.0' })).toEqual([
		'disabled',
		'changed here',
		'there is 1.1.0'
	]);
	expect(said({ defect: 'x', missing: true })).toEqual(['has a defect', 'missing']);
});

test('the groups, without the empty ones', () => {
	const all = [module({ name: 'file', built_in: true }), module({}), module({ available: true })];
	expect(grouped(all).map((g) => g.title)).toEqual([
		'In this project',
		'Official, to install',
		'Built in'
	]);
	expect(grouped(all.slice(0, 1)).map((g) => g.title)).toEqual(['Built in']);
	expect(short(all[1])).toBe('x');
});

test('what was done', () => {
	const out = told([
		{ name: 'a', to: '1.0.0' },
		{ name: 'b', from: '1.0.0', to: '1.1.0' },
		{ name: 'c', from: '1.0.0', to: '1.0.0' },
		{ name: 'd', from: '1.0.0', to: '1.0.0', kept: 'it was changed' }
	]);
	expect(out).toEqual({ done: 'a 1.0.0, b: 1.0.0 → 1.1.0', kept: 'd: it was changed' });
	expect([size(10), size(2048), size(3_305_596)]).toEqual(['10 B', '2 KB', '3.2 MB']);
});
