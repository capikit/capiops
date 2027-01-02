// @ts-nocheck: run with `bun test`, whose types svelte-check does not load.
import { expect, test } from 'bun:test';
import { readFileSync } from 'node:fs';
import path from 'node:path';
import { themes } from '../src/lib/themes';

const css = readFileSync(path.resolve(import.meta.dir, '../src/routes/layout.css'), 'utf8');

/** The colours of the first rule that has this selector. */
function colours(selector: string): Record<string, string> {
	const at = css.indexOf(selector);
	if (at < 0) return {};
	const rule = css.slice(css.indexOf('{', at), css.indexOf('}', at));
	return Object.fromEntries(
		[...rule.matchAll(/--([a-z-]+): (#[0-9a-f]{6});/g)].map((m) => [m[1], m[2]])
	);
}
function light(colour: string) {
	const [r, g, b] = [1, 3, 5]
		.map((i) => parseInt(colour.slice(i, i + 2), 16) / 255)
		.map((v) => (v <= 0.03928 ? v / 12.92 : ((v + 0.055) / 1.055) ** 2.4));
	return 0.2126 * r + 0.7152 * g + 0.0722 * b;
}
function contrast(a: string, b: string) {
	const [x, y] = [light(a), light(b)].sort((m, n) => n - m);
	return (x + 0.05) / (y + 0.05);
}

const all = themes.flatMap(({ id }) => [
	{ name: `${id}, light`, of: colours(`[data-colours='${id}']`) },
	{ name: `${id}, dark`, of: colours(`.dark [data-colours='${id}']`) }
]);

test('every theme has all the colours, light and dark', () => {
	const names = Object.keys(all[0].of).sort();
	expect(names.length).toBeGreaterThan(15);
	for (const { name, of } of all) expect([name, Object.keys(of).sort()]).toEqual([name, names]);
});

test('every theme can be read', () => {
	const grounds = ['background', 'card', 'popover', 'muted', 'accent'];
	const words = ['foreground', 'muted-foreground', 'destructive', 'warning'];
	const low: string[] = [];
	for (const { name, of } of all) {
		const pairs = words.flatMap((w) => grounds.map((g) => [w, g]));
		for (const w of ['primary', 'success', 'changed'])
			pairs.push(...['background', 'card', 'popover'].map((g) => [w, g]));
		pairs.push(['primary-foreground', 'primary'], ['foreground', 'secondary']);
		for (const [w, g] of pairs) {
			const c = contrast(of[w], of[g]);
			if (c < 4.5) low.push(`${name}: ${w} on ${g} ${c.toFixed(2)}`);
		}
	}
	expect(low).toEqual([]);
});
