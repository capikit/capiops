// The answers of the API (internal/api).
/** The name of the server on its network, and how its certificate is. */
export type Https = {
	enabled: boolean;
	provider?: 'duckdns' | 'desec';
	domain?: string;
	url?: string;
	ip?: string;
	auto_ip?: boolean;
	state: 'off' | 'pending' | 'issued' | 'error';
	error?: string;
	next_try?: string;
	not_after?: string;
	issuer?: string;
	resolves?: boolean;
	places: { ip: string; network: string; usual?: boolean }[];
};
export type Status = 'ok' | 'changed' | 'ran' | 'skipped' | 'failed' | 'unknown';

export type Host = {
	name: string;
	address: string;
	user?: string;
	port?: number;
	/** The credential of the vault that gets in, also when it is of the group or of all. */
	access?: string;
	groups: string[];
	/** Where it is written: hosts.yaml, or one more. */
	file?: string;
	facts?: Record<string, string>;
	read?: string;
	/** What runs on it waits for another person. */
	protected?: boolean;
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
	time_limit?: string;
	line: number;
};
export type Option = { name: string; help: string; values?: string[]; required?: boolean };
export type Given = { name: string; help: string };
export type Part = { name: string; help: string; options?: Option[]; returns?: Given[] };
export type Module = {
	name: string;
	built_in: boolean;
	help: string;
	options?: Option[];
	/** What save_as keeps. */
	returns?: Given[];
	/** When it has them, a step uses one of these and not the module. */
	parts?: Part[];
	/** built in, official, not official (it came in a file) or yours. */
	source: string;
	version?: string;
	disabled?: boolean;
	changed?: boolean;
	/** Where it is, when other projects can be using it too. */
	dir?: string;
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
	/** A person stopped it: this is not a step. */
	stopped?: boolean;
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
	/** What a module says in the middle of the step. */
	doing?: string;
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
	/** It failed before the first step, as when it cannot connect. */
	unmet?: boolean;
	/** A person stopped it before the end there: neither the host nor the task is to blame. */
	stopped?: boolean;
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
	/** The names of what it used of the vault. */
	secrets?: string[];
	summary?: { took_ns: number; hosts: HostSummary[]; unsaved?: number };
	/** The request that it waited for, and who said yes: nobody when it was the owner. */
	approval?: number;
	approved_by?: string;
};
/** What was asked to run on protected hosts. */
export type Approval = {
	id: number;
	state: 'waiting' | 'approved' | 'refused' | 'withdrawn' | 'expired' | 'outdated';
	asked: string;
	until: string;
	/** The user, or nobody when it was the owner. */
	by?: string;
	agent?: boolean;
	reason?: string;
	task: string;
	command?: string;
	/** The one that runs it by itself, when the request is about one. */
	schedule?: string;
	hosts: string[];
	protected: string[];
	/** Only the names. */
	vars?: string[];
	sudo?: boolean;
	files: { file: string; mark: string }[];
	decided?: string;
	decided_by?: string;
	note?: string;
	run?: number;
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
	/** The last request to let it run on protected hosts. */
	approval?: Approval;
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
	/** How many hosts at the same time, instead of the setting. */
	forks?: number;
	/** For who approves it, on protected hosts. */
	reason?: string;
};
export type Role = 'viewer' | 'operator' | 'admin';
/** What somebody can do in a project, or in all of them. */
export type Access = {
	project: string;
	role: Role;
	on?: string[];
	tasks?: string[];
	/** Not an admin, but looks after the secrets, without ever seeing a value. */
	vault?: boolean;
};
/** Who signed in. The owner does everything. */
export type Me = {
	/** The username, that never changes. */
	name: string;
	full_name?: string;
	email?: string;
	owner: boolean;
	access: Access[];
	/** Of the clock of capiops, like -03:00. */
	zone: string;
	/** False for who comes in only with the login of the company. */
	has_password: boolean;
	/** They can come in with the login of the company. */
	connected: boolean;
};
/** What the people of a group of the company can do. */
export type CompanyGroup = {
	group: string;
	role: Role;
	projects?: string[];
	hosts?: string[];
	tasks?: string[];
	vault?: boolean;
};
/** How the people of a company sign in. The secrets never come. */
export type Company = {
	oidc?: { title: string; issuer: string; client: string; groups_claim?: string; ca?: string };
	ldap?: { address: string; account: string; base: string; login?: string; ca?: string };
	groups?: CompanyGroup[];
};
export type Project = {
	name: string;
	role: Role;
	hosts: number;
	tasks: number;
	/** Where it is, only for an admin of all projects. */
	dir?: string;
	/** Its files are only in the data of capiops, so it stays in the list. */
	kept?: boolean;
	/** Its files have a mistake. */
	error?: string;
	/** How many requests have no answer yet. */
	waiting?: number;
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
	access?: string;
	password?: string;
	sudo_password?: string;
	trust?: string;
};
/** A code of an app in the phone, after the password. */
export type SecondStep = { on: boolean; since?: string; codes: number };
/** It opens the door with a device, only in the address of its domain. */
export type Passkey = {
	id: string;
	name: string;
	domain: string;
	created: string;
	used?: string;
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
export type User = {
	/** The username, that never changes. */
	name: string;
	full_name?: string;
	email?: string;
	access: Access[];
	created: string;
	used?: string;
	/** The administrator who registered first, and can do everything. */
	owner?: boolean;
	/** They already chose one. */
	has_password: boolean;
	/** They come in with the login of the company. */
	company?: boolean;
	/** Until when their invitation is good, if there is one. */
	invited?: string;
};
export type SecretKind = 'text' | 'token' | 'login' | 'ssh_key' | 'certificate' | 'fields';
/** A place that needs a secret. */
export type SecretUse = {
	/** host, group, defaults, hosts, vars, task, module, file or schedule. */
	kind: string;
	name?: string;
	file?: string;
	line?: number;
	/** To get into the hosts, or to have its value. */
	as: 'access' | 'value';
};
/** What can be known of one. What is secret in it never comes. */
export type Secret = {
	name: string;
	kind: SecretKind;
	description?: string;
	/** The ones that are not secret, with what they say. */
	fields: Record<string, string>;
	/** The names of the secret fields. */
	hidden: string[];
	/** The tasks can use the private key of this SSH key. */
	tasks?: boolean;
	created?: string;
	created_by?: string;
	updated: string;
	updated_by?: string;
	/** The last time, more or less. */
	used?: string;
	expires?: string;
	/** It expired, or is going to in some days. */
	warning?: string;
	/** How a task writes it, without the `vault.` of the start. */
	refs: string[];
	uses: SecretUse[];
};
/** What a kind of secret has, to make a form from it. */
export type KindInfo = {
	kind: SecretKind;
	help: string;
	fields: {
		name: string;
		help: string;
		secret: boolean;
		required?: boolean;
		/** By capiops: nobody gives it. */
		made?: boolean;
		lines?: boolean;
	}[];
	/** The fields have the names that the person gives. */
	free?: boolean;
	/** The field that capiops can make. */
	generates?: string;
	/** A host can be entered with it. */
	access?: boolean;
};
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
