// @ts-nocheck: run with `bun test`, whose types svelte-check does not load.
import { expect, mock, test } from 'bun:test';
import { mkdtempSync, readFileSync, statSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import path from 'node:path';

mock.module('$app/state', () => ({ page: { params: {} } }));
const {
	asAccess,
	dayIn,
	ending,
	hostsOf,
	inOrder,
	letIn,
	placesOf,
	refused,
	usage,
	withDefault,
	written,
	wrongSecret
} = await import('../src/lib/vault');

const secret = (more = {}) => ({
	name: 'production',
	kind: 'ssh_key',
	fields: {},
	hidden: ['private_key'],
	updated: '2030-01-01T00:00:00Z',
	refs: ['production.public_key', 'production.fingerprint'],
	uses: [],
	...more
});
const host = (name: string, access?: string) => ({ name, address: name, access, groups: [] });
const use = (kind: string, name?: string, more = {}) => ({ kind, name, as: 'value', ...more });

test('the hosts of a credential are also the ones of the group and of all', () => {
	const s = secret({ uses: [use('defaults', undefined, { file: 'hosts.yaml', as: 'access' })] });
	const hosts = [host('web10', 'production'), host('web2', 'production'), host('db', 'other')];
	expect(hostsOf(s, hosts)).toEqual(['web2', 'web10']);
	expect(usage(s, hosts)).toBe('2 hosts');
	expect(usage(s, [])).toBe('In the file of the hosts');
});

test('each place counts once, in few words', () => {
	const uses = [use('task', 'site'), use('task', 'site'), use('task', 'db'), use('host', 'web1')];
	expect(usage(secret({ uses }), [host('web1', 'production')])).toBe('1 host, 2 tasks');
	expect(usage(secret({ uses: [use('group', 'web')] }), [])).toBe('1 group');
	expect(usage(secret(), [])).toBe('Not used');
});

test('a place leads to where it is', () => {
	const uses = [
		use('host', 'web1'),
		use('task', 'my site', { file: 'tasks/a.yaml' }),
		use('task', 'my site', { file: 'tasks/a.yaml' }),
		use('group', 'web', { file: 'hosts.yaml', line: 4 }),
		use('file', 'files/a.conf', { file: 'files/a.conf' })
	];
	expect(placesOf(secret({ uses }), 'demo')).toEqual([
		{ kind: 'task', label: 'my site', about: 'Task', href: '/p/demo/tasks/my%20site' },
		{
			kind: 'group',
			label: 'web',
			about: 'Group of hosts',
			href: '/p/demo/hosts/edit?file=hosts.yaml&line=4'
		},
		{ kind: 'file', label: 'files/a.conf', about: 'File' }
	]);
});

test('what ended, or is about to, is said', () => {
	const now = Date.parse('2030-01-10T12:00:00Z');
	expect(ending(undefined)).toBeUndefined();
	expect(ending('2030-01-10T02:59:59Z', '-03:00', now)).toEqual({
		state: 'ended',
		text: 'Ended on 2030-01-09'
	});
	expect(ending('2030-01-11T02:59:59Z', '-03:00', now)?.text).toBe('Ends today');
	expect(ending('2030-01-12T02:59:59Z', '-03:00', now)?.text).toBe('Ends in 1 day');
	expect(ending('2030-06-01T02:59:59Z', '-03:00', now)).toEqual({
		state: 'good',
		text: 'Until 2030-05-31'
	});
});

test('the command lets a key in once, and closes the files to the others', async () => {
	const home = mkdtempSync(path.join(tmpdir(), 'let-in-'));
	const file = path.join(home, '.ssh/authorized_keys');
	const run = (key: string) =>
		Bun.spawnSync(['sh', '-c', letIn(key)], { env: { HOME: home, PATH: process.env.PATH } })
			.exitCode;
	expect(run("ssh-ed25519 AAAA it's")).toBe(0);
	writeFileSync(file, 'ssh-ed25519 BBBB without its last line');
	expect([run('ssh-ed25519 CCCC'), run('ssh-ed25519 CCCC')]).toEqual([0, 0]);
	expect(readFileSync(file, 'utf8')).toBe(
		'ssh-ed25519 BBBB without its last line\nssh-ed25519 CCCC\n'
	);
	expect([home + '/.ssh', file].map((f) => (statSync(f).mode & 0o777).toString(8))).toEqual([
		'700',
		'600'
	]);
});

test('only what gets in with a key stops when it is another', () => {
	const s = asAccess(
		secret({ uses: [use('task', 'site'), use('group', 'web', { as: 'access' })] })
	);
	expect(placesOf(s, 'demo').map((p) => p.label)).toEqual(['web']);
	// The list of the hosts can be older than what the vault says.
	const late = asAccess(
		secret({ uses: [use('host', 'late1', { as: 'access' }), use('host', 'db')] })
	);
	expect(hostsOf(late, [])).toEqual(['late1']);
});

test('a day is the one of the clock of capiops', () => {
	expect(dayIn('2030-02-01T02:59:59Z', '-03:00')).toBe('2030-01-31');
	expect(dayIn('2030-01-31T18:29:59Z', '+05:30')).toBe('2030-01-31');
	expect(dayIn('2030-01-31T23:59:59Z')).toBe('2030-01-31');
});

test('the command that lets a key in is one line, whatever the key says', () => {
	expect(letIn('ssh-ed25519 AAAA capiops\n')).toStartWith("k='ssh-ed25519 AAAA capiops'; ");
	expect(letIn("ssh-ed25519 AAAA it's")).toContain(`'ssh-ed25519 AAAA it'\\''s'`);
	expect(letIn('ssh-ed25519 AAAA\n')).not.toContain('\n');
});

test('what is copied is how the files write it', () => {
	expect(written(secret())).toEqual({
		access: 'access: production',
		task: ['${{ vault.production.public_key }}']
	});
	expect(written(secret({ kind: 'token', refs: ['production'] }))).toEqual({
		access: '',
		task: ['${{ vault.production }}']
	});
});

test('the mistake goes beside its field', () => {
	const fields = ['name', 'user', 'private_key', 'password', 'value'];
	const at = (message: string, more = {}) =>
		Object.keys(wrongSecret(Object.assign(new Error(message), more), fields))[0];
	expect(at('the password of the key is not right')).toBe('password');
	expect(at('this key has a password: give it too, in the field password')).toBe('password');
	expect(at('this key has no password, and one was given')).toBe('password');
	expect(at('this is the public key. The private one is in the file')).toBe('private_key');
	expect(at('this RSA key has 1024 bits, which is not safe anymore')).toBe('private_key');
	expect(at('the vault already has a secret called a: choose another name')).toBe('name');
	expect(at('a login needs the field user')).toBe('user');
	expect(at('the value is empty')).toBe('value');
	expect(at('this is too big for the vault')).toBe('form');
	expect(at('the chain: it is damaged')).toBe('form');
	expect(at('anything', { field: 'user' })).toBe('user');
});

test('one credential for all the hosts is one line in the file', () => {
	expect(withDefault('# Mine\nhosts:\n  a:\n', 'main')).toBe(
		'# Mine\ndefaults:\n  access: main\n\nhosts:\n  a:\n'
	);
	expect(withDefault('defaults:\n    user: root\nhosts:\n', 'main')).toBe(
		'defaults:\n    access: main\n    user: root\nhosts:\n'
	);
	expect(withDefault('hosts:\n  a:\ndefaults: # all\n  port: 2222\n', 'main')).toBe(
		'hosts:\n  a:\ndefaults: # all\n  access: main\n  port: 2222\n'
	);
});

test('a file that says another way in, or is written in a rare way, is left alone', () => {
	for (const text of [
		'',
		'{hosts: {a: {}}}\n',
		'defaults: { user: root }\nhosts:\n',
		'defaults:\n  access: other\nhosts:\n',
		'defaults:\n  user: root\n  key: ~/.ssh/a\nhosts:\n',
		'"defaults":\n  user: root\nhosts:\n'
	])
		expect(withDefault(text, 'main')).toBeUndefined();
	// Only the one of defaults counts.
	expect(withDefault('defaults:\n  port: 22\nhosts:\n  a:\n    access: other\n', 'main')).toContain(
		'  access: main\n  port: 22'
	);
});

test('a host that refuses is another thing than one that does not answer', () => {
	expect(refused('the host did not accept your SSH key or password')).toBe(true);
	expect(refused('the host did not answer in time')).toBe(false);
});

test('the kinds come in the order of who uses them, and a new one at the end', () => {
	const all = ['text', 'novel', 'login', 'ssh_key'].map((kind) => ({ kind }));
	expect(inOrder(all).map((k) => k.kind)).toEqual(['ssh_key', 'login', 'text', 'novel']);
});
