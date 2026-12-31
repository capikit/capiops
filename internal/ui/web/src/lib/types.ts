// The answers of the API (internal/api).
export type Status = 'ok' | 'changed' | 'ran' | 'skipped' | 'failed' | 'unknown';

export type Host = {
	name: string;
	address: string;
	user?: string;
	port?: number;
	groups: string[];
	facts?: Record<string, string>;
	read?: string;
};
export type Task = {
	/** Empty when the file does not say it. */
	name: string;
	file: string;
	line: number;
	description?: string;
	hosts?: string[];
	sudo?: boolean;
	vars?: Record<string, string>;
	needs?: string[];
	steps?: Step[];
	error?: string;
	/** They were given only other tasks. */
	not_given?: boolean;
};
export type Template = { name: string; description: string; mine: boolean; error?: string };
export type Problem = {
	file: string;
	line: number;
	message: string;
	warning?: boolean;
	rule?: string;
};
/** A step of a task in a few words. */
export type Step = {
	name?: string;
	module: string;
	about?: string;
	state?: string;
	if?: string;
	if_changed?: string[];
	for?: string;
	save_as?: string;
	here?: boolean;
	once?: boolean;
	always?: boolean;
	line: number;
};
export type Option = { name: string; help: string; values?: string[]; required?: boolean };
export type Module = {
	name: string;
	built_in: boolean;
	help: string;
	options?: Option[];
	/** built in, official, not official (it came in a file) or yours. */
	source: string;
	version?: string;
	disabled?: boolean;
	changed?: boolean;
	/** Only in modules.yaml: its files are not here. */
	missing?: boolean;
	defect?: string;
	used_by?: string[];
	/** An official one that is not installed. */
	available?: boolean;
	newer?: string;
	problem?: string;
};
export type ModuleChange = { name: string; from?: string; to?: string; kept?: string };
/** What a file of modules has: one that nobody signed, or the official ones. */
export type ModuleFile = {
	name?: string;
	version?: string;
	description?: string;
	files?: { name: string; size: number; program?: boolean }[];
	sha256?: string;
	official?: (Omit<Module, 'built_in' | 'help'> & { description: string })[];
	changes?: ModuleChange[];
};
export type File = { text: string; mark: string; warning?: string };
export type Result = {
	id: number;
	name: string;
	module: string;
	status: Status;
	detail?: string;
	output?: string;
	took_ns: number;
};
export type Event = {
	id: number;
	host: string;
	result?: Result;
	error?: string;
	no_output?: boolean;
	/** The output that is not here is kept in the vault. */
	sealed?: boolean;
	/** What was done behind the step, when it was asked for. */
	trace?: string[];
	/** How the connection went. */
	way?: string[];
};
/** The step that a host is at. */
export type Began = {
	host: string;
	name: string;
	module: string;
	/** How many steps it ended before this one. */
	before: number;
	for_ns: number;
};
export type HostSummary = {
	host: string;
	ok: number;
	changed: number;
	ran: number;
	skipped: number;
	failed: boolean;
	/** A host of an earlier batch failed, so this one was left as it was. */
	not_run?: boolean;
	error?: string;
	took_ns: number;
};
export type Run = {
	id: number;
	task: string;
	/** How it starts, when it is a command. */
	command?: string;
	/** The user, or nobody when it was the owner. */
	by?: string;
	agent?: boolean;
	/** The one that started it, or that should have. */
	schedule?: string;
	/** Of a time that was missed: why nothing ran. */
	note?: string;
	check: boolean;
	state: 'running' | 'ended' | 'lost' | 'missed';
	started: string;
	hosts: string[];
	steps: number;
	/** The tasks and modules that it was made of, with the fingerprint of each one. */
	files?: { file: string; mark: string }[];
	summary?: { took_ns: number; hosts: HostSummary[] };
};
/** One line of the audit. */
export type Change = {
	id: number;
	at: string;
	/** The user, or nobody when it was the owner. */
	by: string;
	agent?: boolean;
	address?: string;
	/** Empty when it is of all of them. */
	project?: string;
	/** As in the terminal: user create. */
	action: string;
	target?: string;
	/** Values, or the fingerprints of a file. */
	before?: string;
	after?: string;
	detail?: string;
};
/** What makes a task run by itself, in a server. */
export type Schedule = {
	name: string;
	task: string;
	hosts?: string[];
	vars?: Record<string, string>;
	/** In the clock of the server: every day at 03:00. */
	when: string;
	paused: boolean;
	next?: string;
	/** The last execution, or the time that was missed. */
	last?: Run;
};
export type RunRequest = {
	task?: string;
	command?: string;
	hosts?: string[];
	vars?: Record<string, string>;
	check?: boolean;
	trace?: boolean;
	sudo?: boolean;
	sudo_password?: string;
};
export type Role = 'viewer' | 'operator' | 'admin';
/** What somebody can do in a project, or in all of them. */
export type Access = { project: string; role: Role; on?: string[]; tasks?: string[] };
/** Who the token is. The owner has no name, and does everything. */
export type Me = {
	name: string;
	owner: boolean;
	access: Access[];
	read_only: boolean;
	central: boolean;
	/** Of the clock of capiops, like -03:00. */
	zone: string;
};
export type Project = {
	name: string;
	role: Role;
	hosts: number;
	tasks: number;
	/** Where it is, only for an admin of all projects. */
	dir?: string;
	/** Its files have a mistake. */
	error?: string;
	last?: Run;
};
/** Where things are in the computer of capiops. */
export type Places = {
	program: string;
	data: string;
	settings: string;
	settings_written: boolean;
	/** The public one of a server, for the hosts. */
	ssh_key?: string;
};
/** Who a server says it is. */
export type Identity = {
	known: boolean;
	changed: boolean;
	forget?: string[];
	type: string;
	fingerprint: string;
};
export type NewHost = {
	name: string;
	address: string;
	user?: string;
	port?: number;
	groups?: string[];
	password?: string;
	sudo_password?: string;
	trust?: string;
};
export type Key = {
	id: number;
	name: string;
	prefix: string;
	read_only: boolean;
	/** Of an AI agent that came in through the browser. */
	agent?: boolean;
	created: string;
	used?: string;
};
export type User = { name: string; access: Access[]; created: string; used?: string };
export type Secret = { name: string; updated: string };
/** One that is alone is of a server, and has no master password. */
export type Vault = { exists: boolean; open: boolean; alone: boolean };
export type Setting = {
	name: string;
	value: string;
	default: string;
	help: string;
	values?: string[];
	env?: string;
};
