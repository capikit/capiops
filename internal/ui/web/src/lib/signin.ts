/** What the API says before anybody comes in. */
export type SetupState = {
	/** A server, where people have a name and a password. */
	central: boolean;
	/** Nobody registered as the administrator yet. */
	needed: boolean;
	/** A password can come to capiops in this connection. */
	secure: boolean;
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
	const text = message.slice(0, 1).toUpperCase() + message.slice(1);
	return { [fields.includes(field) ? field : 'form']: /[.?!]$/.test(text) ? text : text + '.' };
}

export const differ = 'The two passwords are different.';
