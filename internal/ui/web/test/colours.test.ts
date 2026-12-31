// @ts-nocheck: run with `bun test`, whose types svelte-check does not load.
import { expect, test } from 'bun:test';
import { Glob } from 'bun';
import { readFileSync } from 'node:fs';
import path from 'node:path';

// A screen has no colour of its own. They are those of layout.css, which has
// them for the light and for the dark theme; a shadow is black.

const src = path.resolve(import.meta.dir, '../src');
const palette = readFileSync(path.join(src, 'routes/layout.css'), 'utf8').toLowerCase();

test('every colour of a screen is one of layout.css', () => {
	const own: string[] = [];
	for (const file of new Glob('**/*.{svelte,ts}').scanSync(src)) {
		if (file.endsWith('.test.ts')) continue;
		const text = readFileSync(path.join(src, file), 'utf8').toLowerCase();
		for (const [colour] of text.matchAll(/#[0-9a-f]{6}\b|\b(?:rgb|hsl)a?\([^)]*\)/g)) {
			if (!palette.includes(colour) && !/^rgba?\(0[ _,]+0[ _,]+0\b/.test(colour))
				own.push(`${file}: ${colour}`);
		}
	}
	expect(own).toEqual([]);
});
