// @ts-nocheck: run with `bun test`, whose types svelte-check does not load.
import { afterEach, beforeEach, describe, expect, mock, test } from 'bun:test';
import { said } from '../src/lib/i18n/said';
import texts from '../src/lib/i18n/said.json';
import { now, type Locale } from '../src/lib/i18n/text';
import { wrongIn } from '../src/lib/signin';

mock.module('$app/state', () => ({ page: { params: {} } }));
const { wrongSecret } = await import('../src/lib/vault');

const speak = (l: Locale) => (now.locale = () => l);
beforeEach(() => void speak('pt-BR'));
afterEach(() => void speak('en'));

describe('what the server says', () => {
	test('is in the language of the person', () => {
		expect(said('wrong username or password')).toBe('usuário ou senha incorretos');
		speak('es');
		expect(said('wrong username or password')).toBe('usuario o contraseña incorrectos');
		speak('en');
		expect(said('wrong username or password')).toBe('wrong username or password');
	});

	test('keeps what the server wrote in it', () => {
		expect(said('there is no task "site" in tasks/a.yaml')).toBe(
			'não existe a tarefa "site" em tasks/a.yaml'
		);
		expect(said('use at least 10 characters')).toBe('use pelo menos 10 caracteres');
		expect(said('unknown variable ${{ port }}')).toBe('variável desconhecida ${{ port }}');
	});

	test('can have another message inside', () => {
		expect(said('not allowed: this needs the role admin, and yours is viewer')).toBe(
			'não permitido: isto exige o papel admin, e o seu é viewer'
		);
		expect(said('the project "shop": not found')).toBe('o projeto "shop": não encontrado');
		expect(said('install nginx: exited with code 1')).toBe(
			'install nginx: terminou com o código 1'
		);
		expect(said('not allowed\nwho asked cannot have the rest')).toBe(
			'não permitido\nquem pediu não pode receber o resto'
		);
	});

	test('of a step is never half translated', () => {
		expect(said('replaced the content, mode 0644 → 0600')).toBe(
			'trocou o conteúdo, permissões 0644 → 0600'
		);
		expect(said('replaced the content, did a new thing')).toBe(
			'replaced the content, did a new thing'
		);
		expect(said('would remove it')).toBe('vai remover isso');
		expect(said('would do a new thing')).toBe('would do a new thing');
	});

	test('of an option has its default', () => {
		expect(said('tcp or udp. Default: "tcp".')).toBe('tcp ou udp. Padrão: "tcp".');
		expect(said('How many hosts at the same time. Default: "50".')).toBe(
			'Quantos hosts ao mesmo tempo. Padrão: "50".'
		);
	});

	test('of a help is translated by its lines', () => {
		expect(said('**state**: Whether it exists. Required.\n\nValues: `present`')).toBe(
			'**state**: Se existe. Obrigatório.\n\nValues: `present`'
		);
	});

	test('does not stop the page when it is the output of a command', () => {
		const long = 'a: b, c: d. '.repeat(20_000);
		expect(said(long)).toBe(long);
		const short = 'a: b, c: d. '.repeat(150);
		expect(said(short)).toBe(short);
	});

	test('stays in English when nobody translated it', () => {
		for (const s of ['the moon is full', 'constructor', '', 'web1: the moon is full'])
			expect(said(s)).toBe(s);
	});
});

test('each text has the blanks of the English one, and both languages', () => {
	const blanks = (s: string) => (s.match(/\{\d\}/g) ?? []).sort().join();
	const wrong = Object.entries(texts).filter(
		([en, row]) => row.length !== 2 || row.some((x) => !x || blanks(x) !== blanks(en))
	);
	expect(wrong).toEqual([]);
});

describe('an error', () => {
	const e = new Error('the password of the key is not right');
	test('is translated where it is shown, and stays in English for the code', () => {
		expect(e.message).toBe('the password of the key is not right');
		expect(wrongIn(e, [])).toEqual({ form: 'A senha da chave não está certa.' });
	});
	test('still goes to its field', () => {
		expect(wrongSecret(e, ['password'])).toEqual({ password: 'A senha da chave não está certa.' });
	});
});
