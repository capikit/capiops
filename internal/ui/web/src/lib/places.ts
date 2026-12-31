import type { Component } from 'svelte';
import Blocks from '@lucide/svelte/icons/blocks';
import CalendarClock from '@lucide/svelte/icons/calendar-clock';
import KeyRound from '@lucide/svelte/icons/key-round';
import LayoutDashboard from '@lucide/svelte/icons/layout-dashboard';
import LayoutGrid from '@lucide/svelte/icons/layout-grid';
import ListChecks from '@lucide/svelte/icons/list-checks';
import Play from '@lucide/svelte/icons/play';
import ScrollText from '@lucide/svelte/icons/scroll-text';
import Server from '@lucide/svelte/icons/server';
import Settings from '@lucide/svelte/icons/settings';
import ShieldCheck from '@lucide/svelte/icons/shield-check';
import Users from '@lucide/svelte/icons/users';
import { linkIn } from './here';

export type Place = {
	path: string;
	label: string;
	/** What it is for, in a few words. */
	help: string;
	icon: Component<{ class?: string }>;
	/** In the bar of the phone, where four fit beside "More". */
	bar?: boolean;
	/** The others have nothing to do there. */
	admin?: boolean;
	/** Only in a server, where there are more people. */
	central?: boolean;
	/** Also of who is an admin of only some projects. */
	audit?: boolean;
};
export type Group = { label: string; places: Place[] };

const inProject: Group[] = [
	{
		label: '',
		places: [
			{
				path: '/',
				label: 'Overview',
				help: 'What needs you, and how the hosts are',
				icon: LayoutDashboard,
				bar: true
			}
		]
	},
	{
		label: 'Every day',
		places: [
			{
				path: '/executions',
				label: 'Executions',
				help: 'What ran, and what is running',
				icon: Play,
				bar: true
			},
			{
				path: '/approvals',
				label: 'Approvals',
				help: 'What waits for another person',
				icon: ShieldCheck,
				central: true
			},
			{
				path: '/schedules',
				label: 'Schedules',
				help: 'What runs by itself, and when',
				icon: CalendarClock,
				central: true
			}
		]
	},
	{
		label: 'This project',
		places: [
			{
				path: '/hosts',
				label: 'Hosts',
				help: 'The servers that it looks after',
				icon: Server,
				bar: true
			},
			{
				path: '/tasks',
				label: 'Tasks',
				help: 'What can be done on them, step by step',
				icon: ListChecks,
				bar: true
			},
			{ path: '/modules', label: 'Modules', help: 'What a step of a task can do', icon: Blocks },
			{
				path: '/vault',
				label: 'Vault',
				help: 'The passwords that the tasks use',
				icon: KeyRound,
				admin: true
			},
			{ path: '/settings', label: 'Settings', help: 'Only of this project', icon: Settings }
		]
	}
];
const ofAll: Group[] = [
	{
		label: '',
		places: [
			{
				path: '/',
				label: 'Projects',
				help: 'Each one with its own servers',
				icon: LayoutGrid,
				bar: true
			},
			{
				path: '/users',
				label: 'Users',
				help: 'Who else can come in',
				icon: Users,
				admin: true,
				central: true,
				bar: true
			},
			{
				path: '/audit',
				label: 'Audit',
				help: 'Who changed what, and when',
				icon: ScrollText,
				audit: true,
				bar: true
			},
			{
				path: '/settings',
				label: 'Settings',
				help: 'The ones of all projects',
				icon: Settings,
				bar: true
			}
		]
	}
];

/** The menu of a project or, without one, of everything. */
export const groupsOf = (project: string) => (project ? inProject : ofAll);

/** The address of a place of the menu. */
export const hrefOf = (project: string, p: Place) => (project ? linkIn(project, p.path) : p.path);

/** The place of the menu that a page is in: the one of a host is in Hosts. */
export function placeOf(project: string, pathname: string): Place | undefined {
	const all = groupsOf(project).flatMap((g) => g.places);
	const inside = (p: Place) => {
		const href = hrefOf(project, p);
		return pathname === href || (p.path !== '/' && pathname.startsWith(href + '/'));
	};
	return all.find(inside);
}
