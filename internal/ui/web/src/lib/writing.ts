// What the editor does with the text, without the editor.

/** The text of a suggestion, and where the cursor goes in it. */
export function unfold(insert: string, indent: string) {
	let text = '';
	let cursor = -1;
	for (let i = 0; i < insert.length; i++) {
		if (insert[i] === '\\' && i + 1 < insert.length) text += insert[++i];
		else if (insert.startsWith('$0', i)) {
			cursor = text.length;
			i++;
		} else if (insert[i] === '\n') text += '\n' + indent;
		else text += insert[i];
	}
	return { text, cursor: cursor < 0 ? text.length : cursor };
}

/**
 * Where a "-" goes when it is the first thing of a line: under the ones of the
 * list that is being written, and not under the options of the last step. -1
 * leaves it where it is, as in the text of a file or of a script.
 */
export function dash(lines: string[], indent: number) {
	const wide = (l: string) => /^ */.exec(l)![0].length;
	const above = lines.filter((l) => l.trim());
	const last = above.at(-1);
	if (!last || /:\s*$/.test(last)) return -1;
	let edge = Math.max(indent, wide(last)) + 1;
	let found = -1;
	for (const line of above.reverse()) {
		if (wide(line) >= edge) continue;
		edge = wide(line);
		if (/[|>][+-]?\d?\s*(#.*)?$/.test(line)) return -1;
		if (found < 0 && edge <= indent && /^ *- /.test(line)) found = edge;
	}
	return found === indent ? -1 : found;
}

/** A value as YAML writes it, with quotes only where they are needed. */
function scalar(v: string, indent: string): string {
	const text = v.replace(/\s+$/, '');
	if (text.includes('\n')) {
		const lines = text.split('\n').map((l) => (l.trim() ? indent + '  ' + l : ''));
		// A first line with spaces would be taken for the indentation.
		return `|${/^\s/.test(text) ? '2' : ''}\n${lines.join('\n')}`;
	}
	const list = /^\[.*\]$/.test(text);
	const plain = !/^[\s\-?:,[\]{}#&*!|>'"%@`]|: |\s#|:$|^(null|~|yes|no|on|off)$/i.test(text);
	return list || plain ? text : JSON.stringify(text);
}

/** The lines of a step, without the indentation of the list: name, module, and the rest. */
export function stepText(
	module: string,
	values: Record<string, string>,
	more: { name?: string; if?: string } = {}
): string[] {
	const given = Object.entries(values).filter(([, v]) => v.trim());
	const out: string[] = [];
	if (more.name?.trim()) out.push(`name: ${scalar(more.name.trim(), '')}`);
	if (module === 'run' && given.length === 1 && given[0][0] === 'script') {
		out.push(`run: ${scalar(given[0][1], '')}`);
	} else {
		out.push(`${module}:`, ...given.map(([k, v]) => `  ${k}: ${scalar(v, '  ')}`));
	}
	if (more.if?.trim()) out.push(`if: ${scalar(more.if.trim(), '')}`);
	return out
		.join('\n')
		.split('\n')
		.map((l, i) => (i === 0 ? '- ' : l ? '  ' : '') + l);
}

/** Puts a step at the end of a task. The line is where it is now, from 1. */
export function addStep(text: string, task: string, step: string[]) {
	const lines = text.replace(/\n*$/, '').split('\n');
	const wide = (l: string) => /^ */.exec(l)![0].length;
	const named = (l: string) => /^- name:\s*(["']?)(.*?)\1\s*(#.*)?$/.exec(l)?.[2] === task;
	const start = Math.max(lines.findIndex(named), 0);
	let end = lines.findIndex((l, i) => i > start && /^- /.test(l));
	if (end < 0) end = lines.length;
	let at = lines.findIndex((l, i) => i > start && i < end && /^ +steps:/.test(l));
	if (at < 0) {
		at = end;
		while (at > start + 1 && !lines[at - 1].trim()) at--;
		lines.splice(at, 0, '  steps:');
		end++;
	}
	lines[at] = lines[at].replace(/steps:\s*\[\s*\]/, 'steps:');
	const first = lines.findIndex((l, i) => i > at && i < end && /^ *- /.test(l));
	const indent = first < 0 ? wide(lines[at]) + 2 : wide(lines[first]);
	let last = at;
	let spaced = false;
	for (let i = at + 1; i < end; i++) {
		if (!lines[i].trim()) continue;
		if (wide(lines[i]) < indent || (wide(lines[i]) === indent && !/^ *(- |#)/.test(lines[i])))
			break;
		if (i > last + 1 && last > at) spaced = true;
		last = i;
	}
	const added = step.map((l) => (l ? ' '.repeat(indent) + l : ''));
	lines.splice(last + 1, 0, ...(spaced ? [''] : []), ...added);
	return { text: lines.join('\n') + '\n', line: last + 2 + (spaced ? 1 : 0) };
}
