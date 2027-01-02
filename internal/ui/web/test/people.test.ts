import { expect, test } from 'bun:test';
import { called, exactly, initials, people, usernameOf } from '../src/lib/people.ts';

test('a user goes by the full name, when there is one', () => {
	const before = people.names;
	people.names = () => ({ ana: 'Ana Souza' });
	expect([called('ana'), called('rui')]).toEqual(['Ana Souza', 'rui']);
	expect([exactly('ana'), exactly('rui')]).toEqual(['Ana Souza (ana)', 'rui']);
	people.names = before;
});

test('a username has only what the server takes', () => {
	const all = ['José da Silva', ' Ana ', 'Ana Ana', "Maria D'Ávila", '3 Porquinhos', '李雷', ''];
	expect(all.map(usernameOf)).toEqual([
		'jose_silva',
		'ana',
		'ana',
		'maria_davila',
		'_3_porquinhos',
		'',
		''
	]);
});

test('the initials are of the first and the last name', () => {
	expect(['José da Silva', 'ana', 'ana_souza', ''].map(initials)).toEqual(['JS', 'AN', 'AS', '']);
});
