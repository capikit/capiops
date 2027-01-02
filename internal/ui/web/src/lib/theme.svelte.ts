import { themes, type Theme } from './themes';

const KEY = 'capiops.colours';
const kept = localStorage.getItem(KEY);
const theme = $state({ now: themes.find((t) => t.id === kept)?.id ?? themes[0].id });

/** The colours that the person chose in this browser. app.html puts them before the first drawing. */
export const themeNow = () => theme.now;

export function setTheme(id: Theme) {
	theme.now = id;
	localStorage.setItem(KEY, id);
	document.documentElement.dataset.colours = id;
}
