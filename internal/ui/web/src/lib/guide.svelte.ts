import { get } from './api';
import { stageOf } from './guide';
import { fleet } from './fleet.svelte';
import { here, project } from './here';
import { isAdmin } from './session.svelte';
import type { Schedule } from './types';

// The first steps are of one project, in this browser: the first one without a
// server. Who ended them, or did not want them, does not see them again.
const KEY = 'capiops.first-steps';
const OVER = '-'; // no project has this name

const guide = $state({
	of: localStorage.getItem(KEY) ?? '',
	schedules: undefined as Schedule[] | undefined
});

function keep(of: string) {
	guide.of = of;
	localStorage.setItem(KEY, of);
}

/** Nobody saw them yet in this browser. */
export const isNew = () => !guide.of;
export const begin = (name = project()) => keep(name);
export const end = () => keep(OVER);

/** Whether the first steps are of this project, and for this person. */
export const guides = () => !!project() && guide.of === project() && isAdmin();

/** Undefined while it is not known. */
export const stage = () =>
	fleet.hosts && fleet.tasks && fleet.runs && guide.schedules
		? stageOf({
				hosts: fleet.hosts,
				tasks: fleet.tasks,
				runs: fleet.runs,
				schedules: guide.schedules
			})
		: undefined;

export async function readSchedules() {
	const name = project();
	const all = await get<Schedule[]>(here('/schedules')).catch(() => undefined);
	if (all && name === project()) guide.schedules = all;
}
