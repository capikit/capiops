<script lang="ts">
	import { beforeNavigate, goto } from '$app/navigation';
	import { tick, untrack, type Snippet } from 'svelte';
	import { toast } from 'svelte-sonner';
	import Hash from '@lucide/svelte/icons/hash';
	import { api, ApiError, get, message } from '#lib/api.js';
	import { here } from '#lib/here.js';
	import { readProject } from '#lib/fleet.svelte.js';
	import { isAdmin } from '#lib/session.svelte.js';
	import type { File, Problem as Found } from '#lib/types.js';
	import * as AlertDialog from '#lib/components/ui/alert-dialog/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import CodeEditor from './CodeEditor.svelte';
	import Page from './Page.svelte';
	import Problem from './Problem.svelte';

	let {
		name,
		title,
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
	let error = $state('');
	let warning = $state('');
	let problems = $state<Found[]>([]);
	let conflict = $state(false);
	let busy = $state(false);
	let leaving = $state<URL | null>(null);
	let sure = false;
	let editor = $state<CodeEditor>();
	const dirty = $derived(loaded && text !== saved);

	async function load() {
		error = '';
		conflict = false;
		try {
			const f = await get<File>(here('/files/' + encodeURIComponent(name)));
			text = saved = f.text;
			mark = f.mark;
		} catch (e) {
			if (!(e instanceof ApiError && e.code === 'not_found' && template)) {
				error = message(e);
				return;
			}
			text = template;
			saved = mark = '';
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

	async function save() {
		if (busy || !isAdmin()) return;
		busy = true;
		error = warning = '';
		const sent = text;
		try {
			const f = await api<File>('PUT', here('/files/' + encodeURIComponent(name)), {
				text: sent,
				mark
			});
			mark = f.mark;
			saved = sent;
			conflict = false;
			warning = f.warning ?? '';
			if (!warning) toast.success('Saved');
			onsaved?.();
			readProject();
		} catch (e) {
			error = message(e);
			conflict = e instanceof ApiError && e.code === 'conflict';
			editor?.goToLine(Number(/line (\d+)/.exec(error)?.[1] ?? 0));
		} finally {
			busy = false;
		}
	}

	async function leave() {
		if (!leaving) return;
		sure = true;
		await goto(leaving);
		sure = false;
	}

	beforeNavigate((n) => {
		if (!dirty || sure) return;
		n.cancel(); // closing the tab: the browser asks by itself
		if (n.type !== 'leave' && n.to) leaving = n.to.url;
	});
</script>

<Page {title} about={name} {back}>
	<div class="space-y-3">
		<Problem text={error} />
		<Problem text={warning && 'Saved, but it does not run yet: ' + warning} warning />
		{#if conflict}
			<Button variant="outline" onclick={load}>Discard mine and open the new one</Button>
		{/if}
		{@render tabs?.()}
		{@render instead?.()}
		{#if loaded}
			<div class="space-y-3 {instead ? 'hidden' : ''}">
				<CodeEditor
					bind:this={editor}
					bind:value={text}
					label={name}
					readonly={!isAdmin()}
					onsave={save}
					onproblems={(p) => (problems = p)}
				/>
				<ul aria-label="Problems" class="space-y-1">
					{#each problems as p, i (i)}
						<li>
							<button
								type="button"
								class="flex min-h-11 w-full gap-3 rounded-md px-3 py-2 text-left text-sm hover:bg-accent md:min-h-0"
								onclick={() => editor?.goToLine(p.line)}
							>
								<span class="shrink-0 {p.warning ? 'text-warning' : 'text-destructive'}">
									line {p.line}
								</span>
								<span class="min-w-0 wrap-anywhere">
									{p.message}{#if p.rule}<span class="text-muted-foreground">
											&nbsp;[{p.rule}]
										</span>{/if}
								</span>
							</button>
						</li>
					{/each}
				</ul>
			</div>
		{/if}
	</div>
	{#snippet bar()}
		{#if !instead && isAdmin()}
			<!-- Without taking the focus, so that the selection and the keyboard of the phone stay. -->
			<Button
				variant="outline"
				size="icon"
				class="flex-none!"
				disabled={!loaded}
				title="Comment or uncomment (Ctrl+/)"
				aria-label="Comment or uncomment the selected lines"
				onpointerdown={(e) => e.preventDefault()}
				onmousedown={(e) => e.preventDefault()}
				onclick={() => editor?.comment()}
			>
				<Hash />
			</Button>
		{/if}
		{@render extra?.(dirty)}
		{#if isAdmin() && (!instead || dirty)}
			<Button
				onclick={save}
				disabled={busy || !loaded || !dirty}
				variant={extra && !dirty ? 'outline' : 'default'}
			>
				{dirty ? 'Save' : 'Saved'}
			</Button>
		{/if}
	{/snippet}
</Page>

<AlertDialog.Root bind:open={() => leaving !== null, (o) => !o && (leaving = null)}>
	<AlertDialog.Content>
		<AlertDialog.Header>
			<AlertDialog.Title>Leave without saving?</AlertDialog.Title>
			<AlertDialog.Description>Your changes to {name} will be lost.</AlertDialog.Description>
		</AlertDialog.Header>
		<AlertDialog.Footer>
			<AlertDialog.Cancel>Keep editing</AlertDialog.Cancel>
			<AlertDialog.Action variant="destructive" onclick={leave}>
				Leave without saving
			</AlertDialog.Action>
		</AlertDialog.Footer>
	</AlertDialog.Content>
</AlertDialog.Root>
