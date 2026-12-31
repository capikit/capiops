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
export const titleOf = (s: Pick<Setting, 'name'>) => titles[s.name] ?? s.name.replaceAll('_', ' ');
