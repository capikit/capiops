/** What was typed in a file and is not saved yet. */
export type Draft = {
	text: string;
	/** Of the file that it started from. */
	mark: string;
};

// Only in the memory of this tab: a file can have what is nobody else's
// business. It is there again when the session ended and the same person signs in.
const kept = new Map<string, Draft>();
const key = (who: string, project: string, file: string) => JSON.stringify([who, project, file]);

export const keepDraft = (who: string, project: string, file: string, draft: Draft) =>
	void kept.set(key(who, project, file), draft);
export const draftOf = (who: string, project: string, file: string) =>
	kept.get(key(who, project, file));
export const dropDraft = (who: string, project: string, file: string) =>
	void kept.delete(key(who, project, file));
