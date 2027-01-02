import { api } from './api';
import { t } from './i18n/text';

// A passkey stays in the device, that asks for the finger, the face or its PIN.
// The browser gives and takes bytes, and the API sends them as base64url.

type Options = { publicKey: Record<string, unknown> };

const bytes = (text: string) =>
	Uint8Array.from(atob(text.replace(/-/g, '+').replace(/_/g, '/')), (c) => c.charCodeAt(0));

const text = (b: ArrayBuffer | null) =>
	b
		? btoa(String.fromCharCode(...new Uint8Array(b)))
				.replace(/\+/g, '-')
				.replace(/\//g, '_')
				.replace(/=+$/, '')
		: undefined;

/** The browsers want https and a name: an address of numbers has no passkeys. */
export const hasPasskeys = () =>
	location.protocol === 'https:' &&
	!!window.PublicKeyCredential &&
	!/^[\d.]+$|^\[/.test(location.hostname);

/** What a list of passkeys of the API has of each one. */
const known = (list: unknown) =>
	((list ?? []) as { id: string; type: 'public-key' }[]).map((c) => ({ ...c, id: bytes(c.id) }));

const answer = (c: PublicKeyCredential, response: Record<string, unknown>) => ({
	id: c.id,
	rawId: text(c.rawId),
	type: c.type,
	clientExtensionResults: c.getClientExtensionResults(),
	response: { clientDataJSON: text(c.response.clientDataJSON), ...response }
});

/** Makes one in this device, for who knows their password. */
export async function makePasskey(password: string) {
	const { publicKey: o } = await api<Options>('POST', '/auth/passkeys/begin', { password });
	const user = o.user as { id: string; name: string; displayName: string };
	const made = (await navigator.credentials.create({
		publicKey: {
			...o,
			challenge: bytes(o.challenge as string),
			user: { ...user, id: bytes(user.id) },
			excludeCredentials: known(o.excludeCredentials)
		} as unknown as PublicKeyCredentialCreationOptions
	})) as PublicKeyCredential;
	const r = made.response as AuthenticatorAttestationResponse;
	return answer(made, {
		attestationObject: text(r.attestationObject),
		transports: r.getTransports?.() ?? []
	});
}

/** Signs in with one. */
export async function usePasskey<T>() {
	const { publicKey: o } = await api<Options>('POST', '/auth/passkey/begin');
	const used = (await navigator.credentials.get({
		publicKey: {
			...o,
			challenge: bytes(o.challenge as string),
			allowCredentials: known(o.allowCredentials)
		} as unknown as PublicKeyCredentialRequestOptions
	})) as PublicKeyCredential;
	const r = used.response as AuthenticatorAssertionResponse;
	return api<T>('POST', '/auth/passkey', {
		answer: answer(used, {
			authenticatorData: text(r.authenticatorData),
			signature: text(r.signature),
			userHandle: text(r.userHandle)
		})
	});
}

/** What the browser says when a person gives up, or has none here. */
export function deviceSaid(e: unknown) {
	const name = e instanceof DOMException ? e.name : '';
	if (name === 'InvalidStateError') return t('This device has a passkey of yours already.');
	if (name === 'NotAllowedError' || name === 'AbortError')
		return t('Nothing was done: it was cancelled, or there was no passkey to use.');
	if (name) return t('This device could not do it. Try another one, or use your password.');
	return '';
}

/** A first name for a new one: the kind of device. */
export function deviceName() {
	const a = navigator.userAgent;
	const where = (
		[
			[/iPhone/, 'iPhone'],
			[/iPad/, 'iPad'],
			[/Android/, t('Android phone')],
			[/Windows/, t('Windows computer')],
			[/Mac OS/, 'Mac'],
			[/Linux/, t('Linux computer')]
		] as [RegExp, string][]
	).find(([is]) => is.test(a));
	return where?.[1] ?? t('My device');
}
