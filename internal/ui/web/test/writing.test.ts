import { test, expect } from 'bun:test';
import { addStep, dash, stepText, unfold } from '../src/lib/writing.ts';
const L = (s: string) => s.split('\n');
test('dash', () => {
	expect(dash(L('- name: x\n  steps:\n    - file:\n        path: /x'), 8)).toBe(4);
	expect(dash(L('- name: x\n  steps:\n    - run: ls'), 6)).toBe(4);
	expect(dash(L('- name: x\n  steps:\n    - run: ls'), 4)).toBe(-1);
	expect(dash(L('- name: x\n  steps:'), 4)).toBe(-1);
	expect(dash(L('- name: x\n  steps:\n    - package:\n        name:\n          - a'), 12)).toBe(10);
	expect(dash(L('- name: x\n  steps:\n    - file:\n        content: |\n          hi'), 10)).toBe(
		-1
	);
	expect(
		dash(
			L('- name: x\n  steps:\n    - file:\n        content: |\n          hi\n        path: /x'),
			8
		)
	).toBe(4);
	expect(unfold('a: $0\n b\\$\\}', '  ')).toEqual({ text: 'a: \n   b$}', cursor: 3 });
});

test('stepText', () => {
	expect(stepText('run', { script: 'uptime' })).toEqual(['- run: uptime']);
	expect(stepText('run', { script: 'uptime' }, { name: 'x', if: 'test -f a' })).toEqual([
		'- name: x',
		'  run: uptime',
		'  if: test -f a'
	]);
	expect(stepText('run', { script: 'a\n  b\n' }, { name: 'x: y' })).toEqual([
		'- name: "x: y"',
		'  run: |',
		'    a',
		'      b'
	]);
	expect(
		stepText('file', { path: '${{ root }}/x', content: 'a\n\nb', mode: '0644', state: '' })
	).toEqual([
		'- file:',
		'    path: ${{ root }}/x',
		'    content: |',
		'      a',
		'',
		'      b',
		'    mode: 0644'
	]);
	expect(stepText('package', { name: '[curl, vim]' })[1]).toBe('    name: [curl, vim]');
	expect(stepText('cron', { when: '* * * * *' })[1]).toBe('    when: "* * * * *"');
});

test('addStep', () => {
	const two = '- name: a\n  steps:\n    - run: x\n\n- name: b\n  steps: []\n';
	expect(addStep(two, 'a', ['- run: y'])).toEqual({
		text: '- name: a\n  steps:\n    - run: x\n    - run: y\n\n- name: b\n  steps: []\n',
		line: 4
	});
	expect(addStep(two, 'b', ['- run: y']).text).toEndWith('- name: b\n  steps:\n    - run: y\n');
	const apart = '- name: a\n  steps:\n    - run: x\n\n    - run: y\n  returns:\n    v: x\n';
	expect(addStep(apart, 'a', ['- run: z'])).toEqual({
		text: '- name: a\n  steps:\n    - run: x\n\n    - run: y\n\n    - run: z\n  returns:\n    v: x\n',
		line: 7
	});
	expect(addStep('- name: a\n', 'a', ['- run: z']).text).toBe(
		'- name: a\n  steps:\n    - run: z\n'
	);
});
