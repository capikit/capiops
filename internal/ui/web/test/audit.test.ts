import { test, expect } from 'bun:test';
import { changeText, readWhich, toAsk, whoDid, writeWhich } from '../src/lib/audit.ts';
import { now } from '../src/lib/i18n/text.ts';
import type { Change } from '../src/lib/types.ts';

const change = (more: Partial<Change>) =>
	({ id: 1, at: '', by: '', action: 'file edit', ...more }) as Change;

test('the filter of the audit in the address', () => {
	const back = (q: string) => writeWhich(readWhich(new URLSearchParams(q)));
	for (const q of ['', 'project=shop', 'project=shop&user=ana&since=2026-12-01&until=2026-12-02'])
		expect(back(q)).toBe(q);
	expect(back('since=yesterday&until=2026-13-45&other=1')).toBe('');
});

test('a day begins where who looks is, and the last one counts whole', () => {
	const q = new URLSearchParams(
		toAsk({ project: '', user: 'ana', since: '2026-12-01', until: '2026-12-31' })
	);
	expect(q.get('since')).toBe(new Date(2026, 11, 1).toISOString());
	expect(q.get('until')).toBe(new Date(2027, 0, 1).toISOString());
	expect(q.get('user')).toBe('ana');
	expect(q.has('project')).toBe(false);
});

test('what a change says', () => {
	const [a, b] = ['a'.repeat(64), 'b'.repeat(64)];
	expect(changeText(change({ before: a, after: b }))).toBe('aaaaaaaaaaaa → bbbbbbbbbbbb');
	expect(changeText(change({ before: '7', after: '8' }))).toBe('7 → 8');
	expect(changeText(change({ before: 'p: admin' }))).toBe('it was p: admin');
	expect(changeText(change({ after: b, detail: 'x' }))).toBe('bbbbbbbbbbbb, x');
	expect(changeText(change({}))).toBe('');
	expect(whoDid(change({}))).toBe('the owner');
	expect(whoDid(change({ by: 'ana', agent: true }))).toBe('ana, with an AI agent');
});

test('what the server writes of a change is in the language of the person', () => {
	const before = now.locale;
	now.locale = () => 'pt-BR';
	try {
		for (const [en, pt] of [
			['a code for another password', 'um código para trocar a senha'],
			['hello on web1, web2, asked by ana', 'hello em web1, web2, pedido por ana'],
			['the schedule night on web', 'o agendamento night em web'],
			['10.0.0.4, in hosts.yaml', '10.0.0.4, em hosts.yaml'],
			['new, ssh_key', 'nova, Chave SSH'],
			['starts with cops_ab, read-only', 'começa com cops_ab, só leitura'],
			[
				'shop: operator on web, tasks: hello, looks after the vault; all: admin',
				'shop: operador, em web, tarefas: hello, cuida do cofre; todos os projetos: admin'
			],
			['they came in with LDAP', 'entrou com LDAP'],
			['something new that it says', 'something new that it says']
		])
			expect(changeText(change({ detail: en }))).toBe(pt);
	} finally {
		now.locale = before;
	}
});
