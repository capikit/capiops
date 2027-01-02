import { session } from '#lib/session.svelte.js';

/** The tour of a person's first visit, and again from the menu of the account. */
export const welcome = $state({
	open: false,
	/** Under it is the page that creates the first project. */
	first: false
});

// Each person of this browser sees it once.
const key = () => `capiops.welcomed.${session.me?.name ?? ''}`;

export function welcomeIfNew() {
	if (!localStorage.getItem(key())) welcome.open = true;
}

export function closeWelcome() {
	welcome.open = false;
	localStorage.setItem(key(), '1');
}
