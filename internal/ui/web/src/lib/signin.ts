import { said } from './i18n/said';

/** What the API says before anybody comes in. */
export type SetupState = {
	/** Nobody registered as the administrator yet. */
	needed: boolean;
	/** A password can come to capiops in this connection. */
	secure: boolean;
	/** Somebody can sign in with a passkey. */
	passkeys: boolean;
	/** What the button of the company says, if there is one. */
	company?: string;
	/** The name and the password can be the ones of the company. */
	directory: boolean;
};

/**
 * Whether what is typed here stays private: capiops knows about its connection,
 * and only the page knows about the one of the browser, that can be to a proxy.
 */
export const isPrivate = (secure: boolean, at: { protocol: string; hostname: string }) =>
	secure && (at.protocol === 'https:' || ['localhost', '127.0.0.1', '[::1]'].includes(at.hostname));

/** What was wrong, by the field that it is about. The others go to the end of the form. */
export function wrongIn(e: unknown, fields: string[]): Record<string, string> {
	const { field = '', message = String(e) } = e as { field?: string; message?: string };
	const told = said(message);
	const text = told.slice(0, 1).toUpperCase() + told.slice(1);
	return { [fields.includes(field) ? field : 'form']: /[.?!]$/.test(text) ? text : text + '.' };
}

export const differ = 'The two passwords are different.';

/** Only a page of here: never an address that somebody else wrote. */
export const pageOf = (text: string | null) =>
	text && /^\/(?![/\\])/.test(text) && !text.startsWith('/auth/') ? text : '/';
