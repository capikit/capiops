/** The full names by username. session.svelte.ts says where they come from. */
export const people = { names: (): Record<string, string> => ({}) };

/** How to call a user: by the full name, when they have one that can be seen here. */
export const called = (user: string) => people.names()[user] || user;

/** With the username too, where it matters exactly who it was. */
export const exactly = (user: string) => {
	const full = people.names()[user];
	return full ? `${full} (${user})` : user;
};

/** One or two letters in the place of a picture. */
export function initials(name: string) {
	const words = name.split(/[\s_]+/).filter(Boolean);
	const letters =
		words.length > 1 ? [words[0], words[words.length - 1]].map((w) => [...w][0]) : [...name];
	return letters.slice(0, 2).join('').toUpperCase();
}

/** A username that goes with a full name: jose_silva for José da Silva. */
export function usernameOf(full: string) {
	const words = full
		.normalize('NFD')
		.toLowerCase()
		.split(/\s+/)
		.map((w) => w.replace(/[^a-z0-9]/g, ''))
		.filter(Boolean);
	const name = [...new Set([words[0], words[words.length - 1]])].filter(Boolean).join('_');
	return (/^\d/.test(name) ? '_' + name : name).slice(0, 40);
}
