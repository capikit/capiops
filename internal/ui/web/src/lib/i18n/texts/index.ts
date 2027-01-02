// The key is the text in English. The others are in Portuguese (Brazil) and Spanish.
import { actions } from './actions';
import { common } from './common';
import { execution } from './execution';
import { guide } from './guide';
import { hosts } from './hosts';
import { admin } from './admin';
import { signin } from './signin';

export type Texts = Record<string, [ptBR: string, es: string]>;

/** Each file is a part of the panel. A text is only in one of them. */
export const parts: Record<string, Texts> = {
	actions,
	common,
	execution,
	guide,
	hosts,
	admin,
	signin
};
export const texts: Texts = Object.assign({}, ...Object.values(parts));
