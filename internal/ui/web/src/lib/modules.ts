import type { Module, ModuleChange } from './types';

/** The name in modules/, without what a step writes before it. */
export const short = (m: Pick<Module, 'name'>) => m.name.replace(/^module\./, '');

/** What a step can use: each part of a module takes its place. */
export const usable = (all: Module[]): Module[] =>
	all.flatMap((m) =>
		m.parts?.length ? m.parts.map((p) => ({ ...m, parts: undefined, ...p })) : [m]
	);

/** What is worth saying of a module, in a few words each. */
export function situation(m: Module): { text: string; bad?: boolean }[] {
	if (m.available) return m.problem ? [{ text: 'needs a newer capiops', bad: true }] : [];
	const out = [];
	if (m.defect) out.push({ text: 'has a defect', bad: true });
	if (m.missing) out.push({ text: 'missing', bad: true });
	if (m.disabled) out.push({ text: 'disabled', bad: true });
	if (m.changed) out.push({ text: 'changed here' });
	if (m.newer) out.push({ text: `there is ${m.newer}` });
	return out;
}

/** The groups of the page. Empty ones are left out. */
export function grouped(all: Module[]) {
	return [
		{ title: 'In this project', modules: all.filter((m) => !m.built_in && !m.available) },
		{ title: 'Official, to install', modules: all.filter((m) => m.available) },
		{ title: 'Built in', modules: all.filter((m) => m.built_in) }
	].filter((g) => g.modules.length);
}

/** What was done, and what was left as it is and why. */
export function told(changes: ModuleChange[]) {
	const done = changes.filter((c) => !c.kept && c.from !== c.to);
	return {
		done: done
			.map((c) => (c.from ? `${c.name}: ${c.from} → ${c.to}` : `${c.name} ${c.to ?? ''}`.trim()))
			.join(', '),
		kept: changes
			.filter((c) => c.kept)
			.map((c) => `${c.name}: ${c.kept}`)
			.join('\n')
	};
}

export const size = (bytes: number) =>
	bytes < 1024
		? `${bytes} B`
		: bytes < 1024 * 1024
			? `${Math.round(bytes / 1024)} KB`
			: `${(bytes / 1024 / 1024).toFixed(1)} MB`;
