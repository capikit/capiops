import { t } from './i18n/text';
import { toast } from 'svelte-sonner';

/** Puts a text on the clipboard, or throws. Browsers give navigator.clipboard
 *  only to pages on HTTPS or on this same machine; one opened by its address
 *  on plain HTTP copies the way pages did before it. */
export async function toClipboard(text: string) {
	if (navigator.clipboard) {
		try {
			return await navigator.clipboard.writeText(text);
		} catch {
			// Refused: the other way may still do.
		}
	}
	if (!copied(text)) throw new Error(t('the browser did not copy'));
}

// A selection of its own, so no field loses the focus nor a dialog has to let
// go of it, and the text as it is, whatever ends up selected.
function copied(text: string): boolean {
	const chosen = document.getSelection();
	const before = chosen?.rangeCount ? chosen.getRangeAt(0) : undefined;
	const span = document.createElement('span');
	span.textContent = text || ' ';
	span.style.cssText =
		'position:fixed;top:0;clip-path:inset(50%);white-space:pre;user-select:text;-webkit-user-select:text';
	const put = (e: ClipboardEvent) => {
		e.preventDefault();
		e.stopImmediatePropagation();
		e.clipboardData?.setData('text/plain', text);
	};
	document.body.append(span);
	document.addEventListener('copy', put, true);
	try {
		chosen?.selectAllChildren(span);
		return document.execCommand('copy');
	} finally {
		document.removeEventListener('copy', put, true);
		span.remove();
		chosen?.removeAllRanges();
		if (before) chosen?.addRange(before);
	}
}

/** Copies a text and says so. */
export async function copyText(text: string) {
	try {
		await toClipboard(text);
		toast.success(t('Copied'));
	} catch {
		toast.error(t('The browser did not let it copy. Select the text instead.'));
	}
}
