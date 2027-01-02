import { isAdmin, session, signedOut } from './session.svelte';
import { here } from './here';
import { t } from './i18n/text';
import { said } from './i18n/said';
import type { Began, Event, Run } from './types';

export class ApiError extends Error {
	constructor(
		message: string,
		readonly code: string,
		/** The request that was made, when nothing ran because it waits. */
		readonly approval?: number,
		/** What was wrong, of what was filled in. */
		readonly field?: string
	) {
		super(message);
	}
}

/** What went wrong, for a person. The code compares e.message, that is always in English. */
export const message = (e: unknown) => said(e instanceof Error ? e.message : String(e));

/** The number of the request, when nothing ran because it waits for somebody. */
export const waitsAs = (e: unknown) => (e instanceof ApiError ? e.approval : undefined);

async function send(method: string, path: string, body?: unknown, signal?: AbortSignal) {
	let res: Response;
	try {
		res = await fetch('/api/v1' + path, {
			method,
			signal,
			headers: {
				'X-Requested-With': 'capiops',
				...(body === undefined || body instanceof FormData
					? {}
					: { 'Content-Type': 'application/json' })
			},
			body: body === undefined || body instanceof FormData ? body : JSON.stringify(body)
		});
	} catch (e) {
		if (signal?.aborted) throw e;
		throw new ApiError(
			t('No answer from the server. Is it on, and are you on its network?'),
			'offline'
		);
	}
	if (res.ok) return res;
	if (res.status === 401) signedOut();
	const { error } = await res.json().catch(() => ({}));
	throw new ApiError(
		error?.message ?? t('The API answered {status}', { status: res.status }),
		error?.code ?? '',
		error?.approval,
		error?.field
	);
}

export async function api<T = unknown>(method: string, path: string, body?: unknown): Promise<T> {
	return (await send(method, path, body)).json();
}

/** Asks for a file and gives it to the browser to save. */
export async function download(path: string, body: unknown) {
	const res = await send('POST', path, body);
	const name = /filename="?([^";]+)/.exec(res.headers.get('Content-Disposition') ?? '')?.[1];
	const link = document.createElement('a');
	link.href = URL.createObjectURL(await res.blob());
	link.download = name ?? 'backup';
	link.click();
	setTimeout(() => URL.revokeObjectURL(link.href), 60_000);
}

export async function signOut() {
	await api('POST', '/auth/logout');
	signedOut();
}

export const get = <T>(path: string) => api<T>('GET', path);

/** Does something and, when it needs the vault, asks for the master password. */
export async function withVault<T>(what: () => Promise<T>): Promise<T | undefined> {
	try {
		return await what();
	} catch (e) {
		if (!(e instanceof ApiError) || e.code !== 'vault_locked') throw e;
		if (!isAdmin('all'))
			throw new ApiError(
				t('This needs the vault, which is closed. Ask an admin of all projects to open it.'),
				e.code
			);
	}
	const opened = await new Promise<boolean>((done) => (session.unlock = done));
	return opened ? what() : undefined;
}

/** Calls on for each event of a run until it ends, and connects again if needed. */
export async function follow(
	id: number,
	on: (e: Event) => void,
	signal: AbortSignal,
	began: (b: Began) => void = () => {}
): Promise<Run> {
	let after = 0;
	for (;;) {
		try {
			const res = await send('GET', here(`/runs/${id}/events?after=${after}`), undefined, signal);
			const reader = res.body!.pipeThrough(new TextDecoderStream()).getReader();
			let text = '';
			for (;;) {
				const { value, done } = await reader.read();
				if (done) break;
				const parts = (text + value).split('\n\n');
				text = parts.pop()!;
				for (const part of parts) {
					const kind = /^event: (.*)$/m.exec(part)?.[1];
					const data = JSON.parse(/^data: (.*)$/m.exec(part)?.[1] ?? 'null');
					if (kind === 'end') return data;
					if (kind === 'error') throw new ApiError(data.error.message, data.error.code);
					if (kind === 'began') {
						began(data);
						continue;
					}
					after = data.id;
					on(data);
				}
			}
		} catch (e) {
			// A phone that slept drops the connection; everything else is a real error.
			if (signal.aborted || (e instanceof ApiError && e.code !== 'offline')) throw e;
		}
		await new Promise((r) => setTimeout(r, 1000));
		signal.throwIfAborted();
	}
}
