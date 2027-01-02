<script lang="ts">
	import { defaultKeymap, history, historyKeymap, indentWithTab } from '@codemirror/commands';
	import { yaml } from '@codemirror/lang-yaml';
	import { HighlightStyle, indentUnit, syntaxHighlighting } from '@codemirror/language';
	import { unifiedMergeView } from '@codemirror/merge';
	import { Compartment, EditorState } from '@codemirror/state';
	import { completionKeymap } from '@codemirror/autocomplete';
	import { EditorView, keymap, lineNumbers, tooltips } from '@codemirror/view';
	import { tags } from '@lezer/highlight';
	import { onMount } from 'svelte';
	import { assistance } from '#lib/editor.js';
	import { t } from '#lib/i18n/text.js';
	import type { Problem } from '#lib/types.js';

	let {
		value = $bindable(),
		label,
		other,
		readonly = false,
		onsave,
		onproblems = () => {}
	}: {
		value: string;
		/** The file, like tasks/site.yaml. */
		label: string;
		/** Another text of the same file: what is different from it is marked. */
		other?: string;
		readonly?: boolean;
		onsave: () => void;
		onproblems?: (p: Problem[]) => void;
	} = $props();

	let box: HTMLDivElement;
	let view = $state.raw<EditorView>();
	const comparing = new Compartment();

	const theme = EditorView.theme({
		'&': { backgroundColor: 'transparent', color: 'var(--foreground)', fontSize: '14px' },
		'&.cm-focused': { outline: 'none' },
		'.cm-scroller': { fontFamily: 'var(--font-mono)', lineHeight: '1.6', minHeight: '50dvh' },
		'.cm-gutters': {
			backgroundColor: 'transparent',
			color: 'var(--muted-foreground)',
			border: 'none'
		},
		'.cm-content': { caretColor: 'var(--foreground)' },
		'.cm-cursor': { borderLeftColor: 'var(--foreground)' },
		'&.cm-focused .cm-selectionBackground, .cm-selectionBackground, .cm-content ::selection': {
			backgroundColor: 'color-mix(in oklch, var(--primary) 25%, transparent) !important'
		},
		'.cm-tooltip': {
			backgroundColor: 'var(--popover)',
			color: 'var(--foreground)',
			border: '1px solid var(--border)',
			borderRadius: 'var(--radius)',
			maxWidth: 'min(30rem, 92vw)'
		},
		'.cm-tooltip.cm-tooltip-autocomplete > ul': {
			fontFamily: 'var(--font-mono)',
			maxHeight: '14rem',
			minWidth: 'min(14rem, 80vw)'
		},
		'.cm-tooltip.cm-tooltip-autocomplete > ul > li': { padding: '5px 10px' },
		'.cm-tooltip.cm-tooltip-autocomplete > ul > li[aria-selected]': {
			backgroundColor: 'var(--accent)',
			color: 'var(--foreground)'
		},
		'.cm-completionDetail': {
			fontFamily: 'var(--font-sans)',
			fontSize: '12px',
			fontStyle: 'normal',
			color: 'var(--muted-foreground)'
		},
		'.cm-completionMatchedText': { textDecoration: 'none', color: 'var(--changed)' },
		'.cm-tooltip.cm-completionInfo, .cm-help': {
			fontFamily: 'var(--font-sans)',
			fontSize: '13px',
			padding: '8px 12px'
		},
		'.cm-tooltip.cm-completionInfo': { whiteSpace: 'pre-wrap', width: 'max-content' },
		'.cm-help': { maxHeight: '16rem', overflowY: 'auto' },
		'.cm-help code': { fontFamily: 'var(--font-mono)', color: 'var(--changed)' },
		'.cm-diagnostic': { fontFamily: 'var(--font-sans)', fontSize: '13px', padding: '6px 10px' },
		'.cm-diagnostic-error': { borderLeft: '3px solid var(--destructive)' },
		'.cm-diagnostic-warning': { borderLeft: '3px solid var(--warning)' },
		'.cm-lintRange-error, .cm-lintRange-warning': {
			backgroundImage: 'none',
			textDecoration: 'underline wavy var(--destructive) 1px',
			textUnderlineOffset: '4px'
		},
		'.cm-lintRange-warning': { textDecorationColor: 'var(--warning)' },
		'& .cm-changedLine, & .cm-inlineChangedLine': {
			backgroundColor: 'color-mix(in oklch, var(--changed) 9%, transparent) !important'
		},
		'& .cm-changedText': {
			background: 'color-mix(in oklch, var(--changed) 20%, transparent) !important'
		},
		'& .cm-deletedChunk': {
			backgroundColor: 'color-mix(in oklch, var(--destructive) 9%, transparent) !important',
			paddingLeft: '6px'
		},
		'& .cm-deletedChunk .cm-deletedText': {
			background: 'color-mix(in oklch, var(--destructive) 22%, transparent) !important'
		},
		'& .cm-deletedLine, & .cm-deletedLine del, & .cm-insertedLine': { textDecoration: 'none' },
		'& .cm-changedLineGutter': { background: 'var(--changed) !important' },
		'& .cm-deletedLineGutter': { background: 'var(--destructive) !important' },
		'& .cm-deletedChunk .cm-chunkButtons': {
			insetInlineEnd: '6px',
			top: '2px',
			display: 'flex',
			gap: '6px'
		},
		'& .cm-chunkButtons button': {
			font: '500 12px var(--font-sans)',
			color: 'var(--foreground)',
			background: 'var(--popover)',
			border: '1px solid var(--border)',
			borderRadius: 'var(--radius)',
			padding: '3px 8px',
			margin: '0'
		},
		'.cm-about': { display: 'none' },
		'@media (max-width: 640px)': {
			'.cm-tooltip.cm-completionInfo': { display: 'none' },
			// The buttons go over the text only where there is room beside it.
			'& .cm-deletedChunk': { paddingTop: '44px' },
			'.cm-about': {
				display: 'block',
				overflow: 'hidden',
				textOverflow: 'ellipsis',
				fontFamily: 'var(--font-sans)',
				fontSize: '12px',
				color: 'var(--muted-foreground)'
			}
		},
		'@media (pointer: coarse)': {
			'.cm-tooltip.cm-tooltip-autocomplete > ul > li': { padding: '11px 12px' },
			'& .cm-chunkButtons button': { padding: '9px 12px' }
		}
	});
	const colors = HighlightStyle.define([
		{ tag: [tags.propertyName, tags.definition(tags.propertyName)], color: 'var(--changed)' },
		{ tag: tags.comment, color: 'var(--muted-foreground)', fontStyle: 'italic' }
	]);

	onMount(() => {
		view = new EditorView({
			parent: box,
			state: EditorState.create({
				doc: value,
				extensions: [
					lineNumbers(),
					history(),
					indentUnit.of('  '),
					EditorView.lineWrapping,
					EditorView.contentAttributes.of({ 'aria-label': label, autocapitalize: 'off' }),
					yaml(),
					tooltips({ position: 'fixed' }),
					readonly
						? [EditorState.readOnly.of(true), EditorView.editable.of(false)]
						: assistance(
								() => label,
								(p) => onproblems(p)
							),
					comparing.of([]),
					theme,
					syntaxHighlighting(colors),
					keymap.of([
						{ key: 'Mod-/', run: () => (comment(), true) },
						{ key: 'Mod-s', run: () => (onsave(), true) },
						...completionKeymap,
						...defaultKeymap,
						...historyKeymap,
						indentWithTab
					]),
					EditorView.updateListener.of((u) => {
						if (u.docChanged) value = u.state.doc.toString();
					})
				]
			})
		});
		return () => view?.destroy();
	});

	// A text that came from outside, like the file read again.
	$effect(() => {
		if (view && value !== view.state.doc.toString()) {
			view.dispatch({ changes: { from: 0, to: view.state.doc.length, insert: value } });
		}
	});

	$effect(() => {
		const against =
			other === undefined
				? []
				: unifiedMergeView({
						original: other,
						mergeControls: (type, action) => {
							const b = document.createElement('button');
							b.type = 'button';
							b.textContent = type === 'accept' ? t('Keep mine') : t('Use the saved one');
							b.onmousedown = action;
							b.onclick = (e) => e.detail || action(e); // from the keyboard
							return b;
						}
					});
		view?.dispatch({ effects: comparing.reconfigure(against) });
	});

	/**
	 * Puts or takes the "# " of the selected lines, or of the one with the cursor.
	 * The ones with "##" are explanations, and stay as they are.
	 */
	export function comment() {
		if (!view) return;
		const { doc, selection } = view.state;
		const lines = [];
		const { from, to } = selection.main;
		for (let n = doc.lineAt(from).number; n <= doc.lineAt(to).number; n++) {
			const line = doc.line(n);
			if (line.text.trim() && !line.text.startsWith('##')) lines.push(line);
		}
		const open = lines.every((l) => l.text.startsWith('#'));
		view.dispatch({
			changes: lines.map((l) =>
				open
					? { from: l.from, to: l.from + (l.text.startsWith('# ') ? 2 : 1) }
					: { from: l.from, insert: '# ' }
			)
		});
	}

	export function goToLine(n: number) {
		if (!view || n < 1 || n > view.state.doc.lines) return;
		const line = view.state.doc.line(n);
		view.dispatch({ selection: { anchor: line.from, head: line.to }, scrollIntoView: true });
		view.focus();
	}
</script>

<div bind:this={box} class="overflow-hidden rounded-b-xl py-2"></div>
