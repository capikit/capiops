import { afterEach, expect, test } from 'bun:test';
import { Glob } from 'bun';
import { parse } from 'svelte/compiler';
import { many, now, t } from '../src/lib/i18n/text';
import { parts, texts } from '../src/lib/i18n/texts';

// Run it with FILES=Keys,hosts to see only some files.
const only = process.env.FILES?.split(',');
const files = [...new Glob('src/**/*.{svelte,ts}').scanSync('.')].filter(
	(f) =>
		!f.includes('/components/ui/') &&
		!f.includes('/i18n/') &&
		(!only || only.some((o) => f.includes(o)))
);
const source = await Promise.all(files.map((f) => Bun.file(f).text()));

afterEach(() => void (now.locale = () => 'en'));

test('a text is in the language of the person', () => {
	now.locale = () => 'pt-BR';
	expect(t('Save')).toBe('Salvar');
	expect(t('{n} of nothing', { n: 2 })).toBe('2 of nothing');
	expect(t('Not translated|a note')).toBe('Not translated');
	expect(many(1, 'host') + many(2, 'step')).toBe('1 host2 passos');
	now.locale = () => 'es';
	expect(t('Save')).toBe('Guardar');
});

test('all the languages have the same blanks', () => {
	const blanks = (s: string) => [...new Set(s.match(/\{\w+\}/g))].sort().join();
	const wrong = Object.entries(texts).filter(
		([en, row]) => row.length !== 2 || row.some((x) => !x || blanks(x) !== blanks(en))
	);
	expect(wrong).toEqual([]);
});

test('a text is only in one file', () => {
	const all = Object.values(parts).flatMap(Object.keys);
	expect(all.filter((k, i) => all.indexOf(k) !== i)).toEqual([]);
});

// What is asked for has to be written straight, as in t('Save'), or be in a list
// marked with "texts:" in a comment.
const literal = /'((?:[^'\\\n]|\\.)*)'|"((?:[^"\\\n]|\\.)*)"/g;
const unquote = (s: string) => s.replace(/\\(.)/g, '$1');
test('what the panel says is translated', () => {
	const missing = source.flatMap((s, i) =>
		[
			...s.matchAll(
				/(?<![\w.])(?:t|many)\(\s*(?:[^,()'"]+(?:\([^()]*\))?[^,()'"]*,\s*)?(?:'((?:[^'\\\n]|\\.)*)'|"((?:[^"\\\n]|\\.)*)")/g
			),
			...s.matchAll(/<Rich\s+text=\{(?:'((?:[^'\\\n]|\\.)*)'|"((?:[^"\\\n]|\\.)*)")\}/g)
		]
			.map((m) => unquote(m[1] ?? m[2]))
			.filter((k) => !(k in texts))
			.map((k) => `${files[i]}: ${k}`)
	);
	expect(missing).toEqual([]);
});

// The names of other things are the same in all the languages.
const same =
	/^(capiops|cops( [\w ]+)?|SSH|YAML|JSON|MCP|OpenID Connect|LDAP|DuckDNS|Ctrl K|Esc|KB|MB|GB|OK|ok)$/;
// Examples of what somebody can type, and names that are theirs.
const example =
	/^(web1|web production|production|infra|site|maria|nightly-backup|my-servers|~\/work\/servers|(my-home\.)?duckdns\.org|capiflow|[·] capiops|SHA-256|ABCD-EFGH-JKMN-PQRS|-----BEGIN [\w .…-]+|Ctrl\+\/|df -h \/|test -f \/etc\/debian_version)$/;
const shown = ['title', 'label', 'placeholder', 'aria-label', 'about', 'alt', 'text', 'help'];
type Node = { type: string; [k: string]: unknown };
test('nothing is written only in English', () => {
	const found: string[] = [];
	source.forEach((s, i) => {
		if (!files[i].endsWith('.svelte')) return;
		const says = (data: string, at: number) => {
			const text = data.trim().replace(/\s+/g, ' ');
			if (/\p{L}{2}/u.test(text) && !same.test(text) && !example.test(text))
				found.push(`${files[i]}:${s.slice(0, at).split('\n').length}: ${text}`);
		};
		// In the value of an attribute, only what is shown by a snippet or a tag.
		const inValue = (v: Node, inside: string) =>
			v?.type !== 'ExpressionTag' && v?.type !== 'Text' && walk(v, inside);
		const walk = (n: unknown, inside = '') => {
			if (Array.isArray(n)) return n.forEach((x) => walk(x, inside));
			if (!n || typeof n !== 'object') return;
			const x = n as Node;
			if (x.type === 'Text') return says(x.data as string, x.start as number);
			if (x.type === 'RegularElement' && ['code', 'pre', 'style'].includes(x.name as string))
				return;
			if (x.type === 'Attribute') {
				const words = shown.includes(x.name as string) && inside !== 'Rich';
				const value = [x.value].flat() as Node[];
				for (const v of value) {
					if (v?.type === 'Text') words && says(v.data as string, v.start as number);
					else if (words && v?.type === 'ExpressionTag') strings(v.expression, says);
					else if (inside !== 'Rich' || x.name !== 'text') inValue(v, inside);
				}
				return;
			}
			if (x.type === 'ExpressionTag') return strings(x.expression, says);
			for (const [k, v] of Object.entries(x))
				if (k !== 'instance' && k !== 'module' && k !== 'css' && k !== 'comments')
					walk(v, (x.type === 'Component' ? (x.name as string) : '') || inside);
		};
		walk(parse(s, { modern: true }).fragment);
	});
	expect(found).toEqual([]);
});

/** The words in an expression that is shown: a ? 'yes' : 'no', or `${n} more`. */
function strings(n: unknown, says: (s: string, at: number) => void) {
	const x = n as Node | null;
	if (!x) return;
	if (x.type === 'Literal' && typeof x.value === 'string') {
		if (/[A-Z ]/.test(x.value) || /^[a-z]{3,}$/.test(x.value)) says(x.value, x.start as number);
	} else if (x.type === 'TemplateLiteral') {
		for (const q of x.quasis as { value: { raw: string }; start: number }[])
			says(q.value.raw, q.start);
		(x.expressions as Node[]).forEach((e) => strings(e, says));
	} else if (x.type === 'ConditionalExpression') {
		strings(x.consequent, says);
		strings(x.alternate, says);
	} else if (
		x.type === 'LogicalExpression' ||
		(x.type === 'BinaryExpression' && x.operator === '+')
	) {
		if (x.operator !== '&&') strings(x.left, says);
		strings(x.right, says);
	}
}

test('no text is left from before', () => {
	if (only) return;
	const all = new Set(
		source.flatMap((s) => [...s.matchAll(literal)].map((m) => unquote(m[1] ?? m[2])))
	);
	expect(
		Object.keys(texts).filter(
			(k) => !k.endsWith('|audit') && !all.has(k) && !all.has(k.replace(/s$/, ''))
		)
	).toEqual([]);
});
