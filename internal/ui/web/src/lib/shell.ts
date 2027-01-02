import { t } from './i18n/text';
import { said } from './i18n/said';

/** The last message of a terminal. */
export type ShellEnd = { type: 'exit' | 'error'; code: number | string; message?: string };

const sentence = (s: string) =>
	s.charAt(0).toUpperCase() + s.slice(1) + (/[.!?]$/.test(s) ? '' : '.');

/** How it ended, for who was typing there. */
export function howItEnded(e: ShellEnd) {
	if (e.type === 'error') return e.message ? sentence(said(e.message)) : t('It was closed.');
	// 255 is of ssh itself: it could not get in, or the connection fell.
	if (e.code === 255)
		return t('It could not connect, or the connection fell: the reason is above.');
	return t('You left the host.');
}
