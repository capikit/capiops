import { expect, test } from 'bun:test';
import { draftOf, dropDraft, keepDraft } from '../src/lib/drafts.ts';

test('what was typed comes back only for who typed it, in that file', () => {
	keepDraft('ana', 'shop', 'hosts.yaml', { text: 'hosts:', mark: '1' });
	expect(draftOf('ana', 'shop', 'hosts.yaml')).toEqual({ text: 'hosts:', mark: '1' });
	expect(draftOf('bia', 'shop', 'hosts.yaml')).toBeUndefined();
	expect(draftOf('ana', 'blog', 'hosts.yaml')).toBeUndefined();
	expect(draftOf('ana', 'shop', 'tasks/site.yaml')).toBeUndefined();
	dropDraft('ana', 'shop', 'hosts.yaml');
	expect(draftOf('ana', 'shop', 'hosts.yaml')).toBeUndefined();
});
