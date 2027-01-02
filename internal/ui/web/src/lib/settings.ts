import { t } from './i18n/text';
import type { Setting } from './types';

/** What each one is called on the screen. The name of the file is beside it. */
const titles: Record<string, string> = {
	agents: 'What AI agents can do',
	approval: 'Protected hosts',
	audit_days: 'Audit',
	forks: 'Speed',
	host_dirs: 'More directories with hosts',
	keep_helper: 'Helper in the hosts',
	keep_runs: 'History',
	lint_ignore: 'Ignored by lint',
	listen: 'Address of this page',
	log_level: 'Log',
	module_dirs: 'More directories with modules',
	ssh_config: 'SSH settings',
	run_here: 'Tasks on the server itself',
	ssh_seconds: 'Open connections',
	task_dirs: 'More directories with tasks',
	vault_minutes: 'Open vault'
};

/** One that is new and has no title yet shows its name. */
export const titleOf = (s: Pick<Setting, 'name'>) =>
	s.name in titles ? t(titles[s.name]) : s.name.replaceAll('_', ' ');

/** The parts of the settings of a project. One that is new is of how it runs. */
export type PartOfSettings = 'runs' | 'protection' | 'files';
const parts: Record<string, PartOfSettings> = {
	approval: 'protection',
	lint_ignore: 'files',
	task_dirs: 'files',
	host_dirs: 'files',
	module_dirs: 'files'
};
export const partOf = (s: Pick<Setting, 'name'>): PartOfSettings => parts[s.name] ?? 'runs';

/** How a value is shown where it is chosen. */
export const valueText = (v: string) => (v === 'true' ? t('Yes') : v === 'false' ? t('No') : v);
