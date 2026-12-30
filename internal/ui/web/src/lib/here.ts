import { page } from '$app/state';

/** The project of this page. Empty outside of any. */
export const project = () => page.params.project ?? '';

/** A page of this project: link('/hosts'). */
export const link = (path: string) => linkIn(project(), path);
export const linkIn = (name: string, path = '/') =>
	`/p/${encodeURIComponent(name)}${path === '/' ? '' : path}`;

/** A route of the API in this project: here('/hosts'). */
export const here = (path: string) => hereIn(project(), path);
export const hereIn = (name: string, path: string) =>
	`/projects/${encodeURIComponent(name)}${path}`;
