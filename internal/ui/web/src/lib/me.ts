import { get } from './api';
import { session } from './session.svelte';
import type { Me } from './types';

/** Reads who is in, and how to call the others. */
export async function readMe() {
	session.me = await get<Me>('/auth/me');
	// Without the names, the usernames are still there.
	session.names = await get<Record<string, string>>('/users/names').catch(() => session.names);
}
