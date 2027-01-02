import { here } from './here';
import { said } from './i18n/said';
import {
	autocompletion,
	completionStatus,
	startCompletion,
	type Completion,
	type CompletionContext,
	type CompletionResult
} from '@codemirror/autocomplete';
import { linter, type Diagnostic } from '@codemirror/lint';
import type { EditorState, Extension } from '@codemirror/state';
import { EditorView, hoverTooltip } from '@codemirror/view';
import { api } from './api';
import type { Problem } from './types';
import { dash, unfold } from './writing';

// The same errors, suggestions and help that `cops lsp` gives to the
// editor of the computer. It is the API that knows; here it only shows up.

type Suggestion = {
	label: string;
	filter?: string;
	detail?: string;
	kind: string;
	/** Of a module: built in, or of this project. */
	source?: string;
	insert: string;
	from: number;
	to: number;
};

const place = (state: EditorState, pos: number) => {
	const line = state.doc.lineAt(pos);
	return { text: state.doc.toString(), line: line.number, column: pos - line.from };
};

function apply(s: Suggestion) {
	return (view: EditorView, _: Completion, from: number, to: number) => {
		const line = view.state.doc.lineAt(from);
		// The braces that were after the cursor go away with it.
		const end = Math.min(Math.max(to, line.from + s.to), line.to);
		const start = line.from + s.from;
		const { text, cursor } = unfold(s.insert, /^ */.exec(line.text)![0]);
		view.dispatch({
			changes: { from: start, to: end, insert: text },
			selection: { anchor: start + cursor },
			scrollIntoView: true,
			userEvent: 'input.complete'
		});
		// After an option comes its value.
		if (/[:\s]$/.test(text.slice(0, cursor))) startCompletion(view);
	};
}

function source(file: () => string) {
	return async (c: CompletionContext): Promise<CompletionResult | null> => {
		const found = await api<Suggestion[]>('POST', here('/editor/complete'), {
			file: file(),
			...place(c.state, c.pos)
		}).catch(() => []);
		if (!found.length || c.aborted) return null;
		return {
			from: c.state.doc.lineAt(c.pos).from + found[0].from,
			options: found.map((s, i) => ({
				label: s.filter || s.label,
				displayLabel: s.label,
				detail: s.source && said(s.source),
				info: (s.detail && said(s.detail)) || undefined,
				type: s.kind,
				boost: -i / 100, // the order of the API, among equals
				apply: apply(s)
			}))
		};
	};
}

/** Only what the help uses of Markdown: **name**, `code` and lists. */
function help(text: string) {
	const box = document.createElement('div');
	box.className = 'cm-help';
	for (const line of text.split('\n')) {
		const p = box.appendChild(document.createElement('p'));
		for (const part of line.split(/(\*\*[^*]+\*\*|`[^`]+`)/)) {
			const mark = /^(\*\*|`)(.+)\1$/.exec(part);
			if (!mark) p.append(part.replace(/^- /, ''));
			else p.appendChild(document.createElement(mark[1] === '`' ? 'code' : 'b')).append(mark[2]);
		}
	}
	return box;
}

const dashes = EditorView.inputHandler.of((view, from, to, text) => {
	if (!/^-( [^\n]*)?$/.test(text)) return false;
	const line = view.state.doc.lineAt(from);
	if (line.text.trim() || from !== to) return false;
	const above = view.state.doc.sliceString(0, line.from).split('\n').slice(0, -1);
	const at = dash(above, from - line.from);
	if (at < 0) return false;
	view.dispatch({
		changes: { from: line.from, to: line.to, insert: ' '.repeat(at) + text },
		selection: { anchor: line.from + at + text.length },
		userEvent: 'input.type'
	});
	return true;
});

export function assistance(file: () => string, onproblems: (p: Problem[]) => void): Extension {
	return [
		dashes,
		linter(
			async (view): Promise<Diagnostic[]> => {
				const { doc } = view.state;
				let found: Problem[];
				try {
					found = await api('POST', here('/editor/problems'), {
						file: file(),
						text: doc.toString()
					});
				} catch {
					return []; // saving says what went wrong
				}
				onproblems(found);
				return found.map((p) => {
					const line = doc.line(Math.min(Math.max(p.line, 1), doc.lines));
					return {
						from: line.from + /^ */.exec(line.text)![0].length,
						to: line.to,
						severity: p.warning ? 'warning' : 'error',
						message: said(p.message)
					};
				});
			},
			{ delay: 400 }
		),
		autocompletion({
			override: [source(file)],
			icons: false,
			activateOnTypingDelay: 60,
			// On a narrow screen the help beside the list would cover it.
			addToOptions: [
				{
					position: 90,
					render: (c) => {
						const about = document.createElement('div');
						about.className = 'cm-about';
						about.textContent = typeof c.info === 'string' ? c.info : '';
						return about;
					}
				}
			]
		}),
		hoverTooltip(async (view, pos) => {
			const h = await api<{ text: string; from: number; to: number }>(
				'POST',
				here('/editor/help'),
				{
					file: file(),
					...place(view.state, pos)
				}
			).catch(() => null);
			if (!h?.text) return null;
			const { from } = view.state.doc.lineAt(pos);
			return {
				pos: from + h.from,
				end: from + h.to,
				above: true,
				create: () => ({ dom: help(said(h.text)) })
			};
		}),
		// A new line or a space can be where something goes, and not only a letter.
		EditorView.updateListener.of((u) => {
			if (!u.docChanged || !u.transactions.some((t) => t.isUserEvent('input.type'))) return;
			const pos = u.state.selection.main.head;
			const before = u.state.doc.lineAt(pos).text.slice(0, pos - u.state.doc.lineAt(pos).from);
			if (/(: |- |\{\{ ?|\.)$/.test(before) && !completionStatus(u.state)) {
				setTimeout(() => startCompletion(u.view));
			}
		})
	];
}
