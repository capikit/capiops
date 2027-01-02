<script lang="ts">
	import { tick, untrack, type Snippet } from 'svelte';
	import { toast } from 'svelte-sonner';
	import GitCompare from '@lucide/svelte/icons/git-compare';
	import Hash from '@lucide/svelte/icons/hash';
	import { api, ApiError, get, message, withVault } from '#lib/api.js';
	import { draftOf, dropDraft, keepDraft } from '#lib/drafts.js';
	import { here, project } from '#lib/here.js';
	import { readProject } from '#lib/fleet.svelte.js';
	import { t } from '#lib/i18n/text.js';
	import { said } from '#lib/i18n/said.js';
	import { isAdmin, session } from '#lib/session.svelte.js';
	import type { File, Problem as Found } from '#lib/types.js';
	import * as Alert from '#lib/components/ui/alert/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Skeleton } from '#lib/components/ui/skeleton/index.js';
	import CodeEditor from './CodeEditor.svelte';
	import LeaveGuard from './LeaveGuard.svelte';
	import LoadFailed from './LoadFailed.svelte';
	import Page from './Page.svelte';
	import Problem from './Problem.svelte';

	let {
		name,
		title,
		about,
		back,
		template = '',
		line = 0,
		find,
		tabs,
		instead,
		onsaved,
		extra
	}: {
		name: string;
		title: string;
		about?: string;
		back: string;
		/** The text of a file that does not exist yet. */
		template?: string;
		/** Where to start, when it was opened to fix something. */
		line?: number;
		/** The same, for who does not know the line. */
		find?: RegExp;
		/** Above the text. */
		tabs?: Snippet;
		/** Shown in place of the text, that stays as it is behind it. */
		instead?: Snippet;
		onsaved?: () => void;
		extra?: Snippet<[dirty: boolean]>;
	} = $props();

	let text = $state('');
	let saved = $state('');
	let mark = $state('');
	let loaded = $state(false);
	let unread = $state('');
	let error = $state('');
	let warning = $state('');
	let problems = $state<Found[]>([]);
	/** What somebody else saved while this was being written, to compare. */
	let theirs = $state<string>();
	let busy = $state(false);
	let editor = $state<CodeEditor>();
	let told = $state<HTMLElement>();
	const dirty = $derived(loaded && text !== saved);
	// A new file is as it was given: nobody typed it.
	const typed = $derived(dirty && !(!mark && !saved && text === template));

	const route = $derived(here('/files/' + encodeURIComponent(name)));
	const who = session.me?.name ?? '';
	const where = project();

	/** The file as it is now. One that does not exist yet is empty. */
	async function read(): Promise<File> {
		try {
			return await get<File>(route);
		} catch (e) {
			if (e instanceof ApiError && e.code === 'not_found') return { text: '', mark: '' } as File;
			throw e;
		}
	}

	async function load() {
		unread = '';
		try {
			const f = await read();
			if (!f.mark && !template) throw new Error(t('There is no file {name}.', { name }));
			const draft = draftOf(who, where, name);
			saved = f.text;
			mark = f.mark;
			text = draft?.text ?? (f.mark ? f.text : template);
			theirs = draft && draft.mark !== f.mark ? f.text : undefined;
			if (draft) toast.info(t('What you had not saved is here again.'));
		} catch (e) {
			unread = message(e);
			return;
		}
		loaded = true;
		const at = line || (find ? text.split('\n').findIndex((l) => find.test(l)) + 1 : 0);
		if (at) goTo(at);
	}

	export async function goTo(line: number) {
		await tick();
		editor?.goToLine(line);
	}

	/** Changes the text as if it was typed: it still has to be saved. */
	export function change(with_: (text: string) => { text: string; line: number }) {
		const now = with_(text);
		text = now.text;
		goTo(now.line);
	}
	$effect(() => {
		void name;
		untrack(load);
	});

	// The page can go away by itself, as when the session ends.
	$effect(() => {
		if (!loaded) return;
		if (typed) keepDraft(who, where, name, { text, mark: theirs === undefined ? mark : '' });
		else dropDraft(who, where, name);
	});

	// Part by part, it became the saved one: there is nothing left to choose.
	$effect(() => {
		if (theirs !== undefined && text === saved) theirs = undefined;
	});

	async function save() {
		if (busy || !loaded || !dirty || !isAdmin()) return;
		busy = true;
		error = warning = '';
		const sent = text;
		try {
			const f = await withVault(() => api<File>('PUT', route, { text: sent, mark }));
			if (!f) return; // the vault stayed closed
			mark = f.mark;
			saved = sent;
			theirs = undefined;
			warning = said(f.warning ?? '');
			if (!warning) toast.success(t('Saved'));
			onsaved?.();
			readProject();
		} catch (e) {
			if (e instanceof ApiError && e.code === 'conflict') await compare(e);
			else {
				error = message(e);
				const at = Number(/(?:line|linha|línea) (\d+)/.exec(error)?.[1] ?? 0);
				if (at) editor?.goToLine(at);
				await tick();
				told?.scrollIntoView({ block: 'nearest' });
			}
		} finally {
			busy = false;
		}
	}

	/** Somebody saved it first: what they wrote comes beside what was typed here. */
	async function compare(why: ApiError) {
		try {
			const f = await read();
			saved = f.text;
			mark = f.mark;
			theirs = text === f.text ? undefined : f.text;
			if (theirs === undefined) toast.success(t('Somebody already saved the same text'));
			await tick();
			told?.scrollIntoView({ block: 'nearest' });
		} catch {
			error = message(why);
		}
	}

	function takeTheirs() {
		const mine = text;
		const other = theirs;
		text = saved;
		theirs = undefined;
		toast(t('Your text was changed for the saved one'), {
			duration: 15_000,
			action: { label: t('Undo'), onClick: () => ((text = mine), (theirs = other)) }
		});
	}
</script>

{#snippet tools()}
	{@render extra?.(dirty)}
	{#if isAdmin() && (!instead || dirty)}
		<Button
			onclick={save}
			disabled={busy || !loaded || !dirty}
			variant={extra && !dirty ? 'outline' : 'default'}
		>
			{theirs === undefined ? t('Save') : t('Save this text')}
		</Button>
	{/if}
{/snippet}

<Page {title} {about} {back} {tools} thumb>
	<LoadFailed text={unread} retry={load} />
	{#if error || warning || theirs !== undefined}<div
			bind:this={told}
			class="mb-4 scroll-mt-20 space-y-3"
		>
			<Problem text={error} />
			<Problem
				text={warning && t('Saved, but it does not run yet: {why}', { why: warning })}
				warning
			/>
			{#if theirs !== undefined}
				<Alert.Root>
					<GitCompare />
					<Alert.Title>{t('Somebody else saved this file while you were writing')}</Alert.Title>
					<Alert.Description>
						<p>
							{t(
								'Your text is below, as you left it. In red is what the saved file has in its place. Choose in each part, then save.'
							)}
						</p>
						<Button class="mt-2" size="sm" variant="outline" onclick={takeTheirs}>
							{t('Use all of the saved one')}
						</Button>
					</Alert.Description>
				</Alert.Root>
			{/if}
		</div>{/if}
	{@render tabs?.()}
	{@render instead?.()}
	{#if loaded}
		<div class={['space-y-3', instead && 'hidden']}>
			<div class="rounded-xl bg-card">
				<div
					class="sticky top-14 z-10 flex min-h-11 items-center gap-3 rounded-t-xl border-b bg-card py-1 pr-1.5 pl-4 md:top-16"
				>
					<span class="min-w-0 truncate font-mono text-xs text-muted-foreground">{name}</span>
					<span class="shrink-0 text-xs font-medium" role="status">
						{!isAdmin() ? t('Only to read') : typed ? t('Not saved') : ''}
					</span>
					{#if isAdmin()}
						<!-- Without taking the focus, so that the selection and the keyboard of the phone stay. -->
						<Button
							variant="ghost"
							size="sm"
							class="ml-auto"
							title="Ctrl+/"
							aria-label={t('Comment or uncomment the selected lines')}
							onpointerdown={(e) => e.preventDefault()}
							onmousedown={(e) => e.preventDefault()}
							onclick={() => editor?.comment()}
						>
							<Hash data-icon="inline-start" />
							{t('Comment lines')}
						</Button>
					{/if}
				</div>
				<CodeEditor
					bind:this={editor}
					bind:value={text}
					label={name}
					other={theirs}
					readonly={!isAdmin()}
					onsave={save}
					onproblems={(p) => (problems = p)}
				/>
			</div>
			{#if problems.length}
				<ul aria-label={t('Problems')} class="divide-y overflow-hidden rounded-xl bg-card">
					{#each problems as p, i (i)}
						<li>
							<button
								type="button"
								class="flex min-h-11 w-full items-baseline gap-3 px-4 py-2.5 text-left text-sm hover:bg-muted/60"
								onclick={() => editor?.goToLine(p.line)}
							>
								<span class={['shrink-0 text-xs', p.warning ? 'text-warning' : 'text-destructive']}>
									{t('Line {n}', { n: p.line })}
								</span>
								<span class="min-w-0 wrap-anywhere">
									{said(p.message)}{#if p.rule}<span class="text-muted-foreground">
											&nbsp;({p.rule})
										</span>{/if}
								</span>
							</button>
						</li>
					{/each}
				</ul>
			{/if}
		</div>
	{:else if !unread && !instead}
		<Skeleton class="h-96 rounded-xl" aria-hidden="true" />
		<p class="sr-only" role="status">{t('Loading')}</p>
	{/if}
</Page>

<LeaveGuard
	dirty={typed}
	about={t('Your changes to {name} will be lost.', { name })}
	onleave={() => ((loaded = false), dropDraft(who, where, name))}
/>
