// What the server answers comes in English. said.json has the messages that people
// meet in the panel, by their English text: {1} stands for what the server writes
// there, and a Go test (internal/api/said_test.go) keeps the two in step. One that
// nobody translated shows in English.
import { inRow, now } from './text';
import saidTexts from './said.json';

const texts = saidTexts as unknown as Record<string, [ptBR: string, es: string]>;
const blank = /\{\d\}/;
const patterns = Object.entries(texts)
	.filter(([en]) => blank.test(en))
	// The one with more words wins: "{1} is too long" is also the end of others.
	.sort(([a], [b]) => b.length - a.length)
	.map(([en, row]) => ({
		re: new RegExp(
			'^' +
				en
					.split(/\{\d\}/)
					.map((s) => s.replace(/[.*+?^${}()|[\]\\]/g, '\\$&'))
					.join('(.+?)')
					// A role is one word: "this needs the role admin, and yours is viewer".
					.replaceAll('role (.+?)', 'role ([^ ,]+)') +
				'$',
			's'
		),
		row,
		/** Of a step: half of "would do a new thing" would be in two languages. */
		all: en === 'would {1}'
	}));

/** An output can be very long, and is not a message. */
const LONG = 2000;

/** The translation of a message as it is in said.json. */
function whole(text: string): string | undefined {
	// Only own keys: a text can be "constructor".
	if (Object.hasOwn(texts, text)) return inRow(texts[text]);
	if (text.length > LONG) return;
	for (const { re, row, all } of patterns) {
		const m = re.exec(text);
		// What goes in a blank can be a message too, like the reason at the end.
		if (m && !(all && whole(m[1]) === undefined))
			return inRow(row)!.replace(/\{(\d)\}/g, (_, k) => said(m[k]));
	}
}

/** The translation, or nothing when there is none for any part of it. */
function found(text: string): string | undefined {
	const one = whole(text);
	if (one !== undefined) return one;
	// More than one message together, each in its line.
	const lines = text.split('\n');
	if (lines.length > 1) return some(lines.map((l) => [l, found(l)]))?.join('\n');
	if (text.length > LONG) return;
	// An option of a module says its default after what it is, and if it is needed.
	const option = /^(.*?) ?Default: (".*"\.)$/.exec(text);
	if (option) {
		const word = now.locale() === 'es' ? 'Por defecto' : 'Padrão';
		return `${said(option[1])} ${word}: ${option[2]}`.trim();
	}
	const must = /^(.+) Required\.$/.exec(text);
	const what = must && found(must[1]);
	if (what) return `${what} ${now.locale() === 'es' ? 'Obligatorio' : 'Obrigatório'}.`;
	// A sentence of its own here, and not there.
	const bare = text.endsWith('.') && whole(text.slice(0, -1));
	if (bare) return bare + '.';
	// "install nginx: exited with code 1", "not allowed: this needs ..."
	const at = text.indexOf(': ');
	if (at >= 0) {
		const [head, tail] = [text.slice(0, at), text.slice(at + 2)];
		const both = some([
			[head, whole(head)],
			[tail, found(tail)]
		]);
		if (both) return both.join(': ');
	}
	// What a step did: "replaced the content, changed the owner". Half of it would
	// be in two languages.
	const did = text.split(', ').map(whole);
	if (did.length > 1 && did.every((x) => x !== undefined)) return did.join(', ');
}

/** All the parts, when at least one has a translation. */
const some = (all: [en: string, other: string | undefined][]) =>
	all.some(([, x]) => x !== undefined) ? all.map(([en, x]) => x ?? en) : undefined;

/** What the server says, in the language of the person. */
export const said = (text: string): string =>
	now.locale() === 'en' || !text ? text : (found(text) ?? text);
