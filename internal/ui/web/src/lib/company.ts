import { api } from './api';
import { pageOf } from './signin';

// Who signs in with a company goes to the page of the company, and comes back to
// /auth/callback. What was open before is remembered in this tab.

const kept = 'capiops-back';

/** Takes the browser to the company. With a password, it is to connect who is in. */
export async function leave(password?: string) {
	const { url } = await (password === undefined
		? api<{ url: string }>('POST', '/auth/company/begin')
		: api<{ url: string }>('POST', '/auth/company/connect', { password }));
	sessionStorage.setItem(kept, location.pathname + location.search);
	location.assign(url);
}

/** Where they were before they left. */
export function before() {
	const text = sessionStorage.getItem(kept);
	sessionStorage.removeItem(kept);
	return pageOf(text);
}
