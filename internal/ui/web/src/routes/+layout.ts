import { start } from '#lib/session.svelte.js';

export const ssr = false;

export const load = () => start();
