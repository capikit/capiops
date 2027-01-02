import { locales, now, type Locale } from './text';

const KEY = 'capiops.locale';

/** What the person chose in this browser or, before that, what the browser speaks. */
function first(): Locale {
	const kept = localStorage.getItem(KEY);
	if (locales.some((l) => l.id === kept)) return kept as Locale;
	const speaks = navigator.language.toLowerCase();
	return speaks.startsWith('pt') ? 'pt-BR' : speaks.startsWith('es') ? 'es' : 'en';
}

const language = $state({ now: first() });
document.documentElement.lang = language.now;
now.locale = () => language.now;

export function setLocale(l: Locale) {
	language.now = l;
	localStorage.setItem(KEY, l);
	document.documentElement.lang = l;
}
