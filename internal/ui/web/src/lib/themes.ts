/** The themes: the colours of each one are in layout.css, light and dark. The first is the default. */
export const themes = [
	{ id: 'obsidian', label: 'Obsidian' },
	{ id: 'graphite', label: 'Graphite' },
	{ id: 'navy', label: 'Navy' },
	{ id: 'copper', label: 'Copper' }
] as const;

export type Theme = (typeof themes)[number]['id'];
