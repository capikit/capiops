// The texts of the panel in three languages. The key of each one is the text in
// English, so one that nobody translated can still be read. This file has nothing
// of Svelte, and the tests can use it.
import { texts } from './texts/index';

export type Locale = 'en' | 'pt-BR' | 'es';
export const locales: { id: Locale; label: string }[] = [
	{ id: 'en', label: 'English' },
	{ id: 'pt-BR', label: 'Português (Brasil)' },
	{ id: 'es', label: 'Español' }
];

/** Which language it is now. The page changes it (language.svelte.ts). */
export const now: { locale: () => Locale } = { locale: () => 'en' };

export type Vars = Record<string, string | number>;

/** The text of a row. English has none: it is the key. */
export const inRow = (row: readonly [string, string] | undefined) =>
	now.locale() === 'pt-BR' ? row?.[0] : now.locale() === 'es' ? row?.[1] : undefined;

/**
 * A text in the language of the person, with {name} filled in. What comes after
 * "|" in the key is never shown: it tells apart two that are the same only in
 * English, like "Open|a vault that is not closed".
 */
export function t(key: string, vars?: Vars): string {
	const text = inRow(texts[key]) ?? key.split('|')[0];
	return vars ? text.replace(/\{(\w+)\}/g, (all, k) => String(vars[k] ?? all)) : text;
}

/** 1 host, 3 hosts. The two words are texts too. */
export const many = (n: number, one: string, more = one + 's') =>
	`${number(n)} ${t(n === 1 ? one : more)}`;

/** 1,234 or 1.234 */
export const number = (n: number) => n.toLocaleString(now.locale());

/** a, b and c */
export const list = (all: string[]) =>
	new Intl.ListFormat(now.locale(), { type: 'conjunction' }).format(all);
