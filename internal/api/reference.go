package api

import (
	"cmp"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/capikit/capiops/internal/app"
	"github.com/capikit/capiops/internal/company"
	"github.com/capikit/capiops/internal/secret"
	"github.com/capikit/capiops/internal/store"
)

// Endpoint documents one route. Paths are relative to /api/v1.
type Endpoint struct {
	Group  string `json:"group"`
	Method string `json:"method"`
	Path   string `json:"path"`
	// Access is public, anyone with a key, or the least role that is needed: in the
	// project of the path or, without one, in all. vault is an admin, or who looks
	// after the secrets.
	Access  app.Role          `json:"access"`
	Summary string            `json:"summary"`
	Query   map[string]string `json:"query,omitempty"`
	Fields  map[string]string `json:"fields,omitempty"` // of the body
	Body    any               `json:"body,omitempty"`   // an example of it
	// Does is the method of app.API behind it, that says its access. Without one, it
	// is about how to come in, and the access is written here.
	Does string `json:"-"`
}

// Reference is for who only has the address and the token.
type Reference struct {
	Base      string     `json:"base"`
	Intro     string     `json:"intro"`
	Endpoints []Endpoint `json:"endpoints"`
}

const (
	public app.Role = "public"
	anyone          = app.Anyone
)

// What the routes with a password have in common.
const (
	onlyPage = "Only for a page of capiops, with the header X-Requested-With: capiops, over https or in the same computer."
	aName    = "Lowercase letters, numbers and _."
	aNewOne  = "The one that you choose, with at least 10 characters."
)

// inProject starts the routes of one project.
const inProject = "/projects/{project}"

const root = "/api/v1"

var (
	runFields = map[string]string{
		"task":          "The name of a task. Give this or command.",
		"command":       "A single command. Give this or task.",
		"hosts":         "Hosts, groups or all. A task that says where it runs does not need it.",
		"failed":        "With a task, instead of hosts: only where it did not get to the end the last time that it ran: where it failed or was stopped, and where it did not run because of that. If there is none, nothing runs and the error is nothing_to_repeat.",
		"vars":          "Variables, just for this time.",
		"check":         "With a task: only looks at what would change.",
		"trace":         "Also tells what is done behind each step.",
		"sudo":          "Run as root.",
		"sudo_password": "If sudo asks for one that is not in the vault.",
		"agent":         "Whether an AI agent asks for it, for the history to say so.",
		"forks":         "How many hosts at the same time.",
		"ssh_config":    "Another file instead of ~/.ssh/config.",
		"reason":        "Why, for who approves it, when it reaches protected hosts.",
	}
	openFields = map[string]string{
		"file":   "Its name in the project.",
		"text":   "The text, as it is now.",
		"line":   "Where the cursor is, from 1.",
		"column": "Where the cursor is, from 0, in UTF-16 units.",
	}
	scheduleFields = map[string]string{
		"name":   "Lowercase letters, numbers, - and _. It does not change.",
		"task":   "The name of the task that it runs.",
		"when":   "In the time of the server, like: every day at 03:00; every monday, friday at 08:30; every weekday at 07:00; every month on day 1 at 04:00; every 15 minutes; every 2 hours. Or the five fields of cron: 0 3 * * *.",
		"hosts":  "Hosts, groups or all, instead of the ones of the task.",
		"vars":   "Variables of the task, for this schedule. They are not secret: for a password, use the vault.",
		"paused": "It does not run until this is false.",
		"reason": "Why, for who approves it, when it reaches protected hosts.",
	}
	userFields = map[string]string{
		"name":      "The username, to sign in: lowercase letters, numbers and _. It does not change.",
		"full_name": "How the pages call them. Without it, they go by the username.",
		"email":     "To sign in with it too, instead of the username. It can be empty, and is of only one user.",
		"access":    "What they can do, as a list. Each one has a project, or all; a role: viewer, operator or admin; on: where an operator can run, as hosts, groups or all; and tasks: the ones that an operator can run, by their names, or all. Without tasks, an operator has all of them, or the ones that they already had. With vault: true, a viewer or an operator also looks after the secrets, without ever seeing a value. Without vault, it stays as it was.",
	}
	hostFields = map[string]string{
		"name":          "How you call it: letters, numbers, - and _.",
		"address":       "Its name or IP.",
		"user":          "Who gets in, like root. Without it, the one that ssh would use.",
		"port":          "22 if not said.",
		"groups":        "A list of names.",
		"access":        "The name of a credential of the vault to get in with, an ssh_key or a login, instead of password.",
		"password":      "Of the user, if the host takes no SSH key. It is saved in the vault.",
		"sudo_password": "If sudo asks for one. It is saved in the vault.",
		"trust":         "The fingerprint, of /hosts/identity, that a person confirmed.",
	}
	secretFields = map[string]string{
		"kind":        "One of /vault/kinds. text if not said, for a new one. With another kind than the one that it has, nothing of before stays.",
		"value":       "What to keep, for a text or a token. The same as fields with value.",
		"fields":      "The fields of the kind, by name. The ones that are not here stay as they were, and an empty one is taken out.",
		"generate":    "Makes a key, for an ssh_key, or a password, that nobody sees. Of a key, the answer has the public one.",
		"description": "What it is for, in one line. It is not secret.",
		"expires":     "The last day that it is good, like 2030-01-31, or empty for never. A certificate says it by itself.",
		"tasks":       "Of an ssh_key: whether the tasks can use the private key too. Without it they cannot, and another key is closed again. For a key that is already in the vault, only an admin opens it.",
		"new":         "With true, one that exists is not changed: it is an error.",
		"force":       "With true, puts another private key, or another kind, in the place of one that a host names in access, and locks capiops out of those hosts until they know the new one. Without it, the error is used, with the places in uses. The same key again, or another password of a login, does not need it. An AI agent cannot.",
	}
	tryFields = map[string]string{
		"address": hostFields["address"], "port": hostFields["port"], "user": "Instead of the one of the credential.",
		"access": "The name of the credential.", "trust": "The fingerprint, of /hosts/identity, that a person confirmed, if the server is not known. It is not kept.",
	}
	anOpen     = app.Open{File: "tasks/site.yaml", Text: "- name: site\n  steps:\n    - ", Line: 3, Column: 6}
	aPassword  = Password{Password: "MASTER PASSWORD"}
	passFields = map[string]string{"password": "The master password."}
)

// endpoints are all of them, in the order that somebody would need them. One that
// is not here cannot be registered.
var endpoints = []Endpoint{
	{Group: "System", Method: "GET", Path: "", Access: anyone, Summary: "The same as /reference."},
	{Group: "System", Method: "GET", Path: "/reference", Access: anyone, Summary: "This list.",
		Query: map[string]string{"q": "Only the ones with this text.", "format": "markdown, to read."}},
	{Group: "System", Method: "GET", Path: "/health", Access: public, Summary: "Whether capiops is up. With a token, also its version."},
	{Group: "System", Method: "GET", Path: "/status", Does: "Status", Summary: "Where things are in the computer of capiops: the program, the data and the settings. In a server, also the public SSH key that it gets in the hosts with."},

	{Group: "Projects", Method: "GET", Path: "/projects", Does: "Projects", Summary: "The projects that you can see, with what you can do in each one."},
	{Group: "Projects", Method: "POST", Path: "/projects", Does: "CreateProject", Summary: "Creates a project, empty.",
		Fields: map[string]string{"name": "Lowercase letters, numbers, - and _.", "dir": "Another directory for it, with the whole path. If there is a project there, it comes in as it is. Without this, it stays with the others."}, Body: NewProject{Name: "web-shop"}},
	{Group: "Projects", Method: "DELETE", Path: inProject, Does: "DeleteProject", Summary: "Takes a project out of the list. Its directory stays as it is, and dir says where, if it is still there. One without a directory of its own, as all in a server, is refused: its files are only here."},
	{Group: "Projects", Method: "POST", Path: "/backup", Does: "Backup", Summary: "All the projects in one encrypted file: files, history, users and vault.",
		Fields: map[string]string{"password": "The master password. In a server, or without a vault, any with at least 10 characters. It is the one that opens the file.", "project": "Only this one, without the users."}, Body: NewBackup{Password: "MASTER PASSWORD"}},
	{Group: "Projects", Method: "POST", Path: "/restore", Does: "Restore", Summary: "Brings the projects of a backup, as a form (multipart/form-data) with the file at the end. It never replaces a project that exists. In a capiops that nobody used yet, the users and the master password come too.",
		Fields: map[string]string{"password": "The one that opens the file.", "project": "Only this one.", "file": "The backup."}},

	{Group: "Executions", Method: "POST", Path: inProject + "/runs", Does: "Start", Summary: "Runs a task or a command, and answers with the id of the execution at once. When it reaches protected hosts, nothing runs: the error is waits_for_approval, with the number of the request in approval.",
		Fields: runFields, Body: app.RunRequest{Command: "uptime", Hosts: []string{"all"}}},
	{Group: "Executions", Method: "GET", Path: inProject + "/runs/{id}/events", Does: "Follow", Summary: "Follows an execution (server-sent events): began when a host starts a step, step for each result, and end with the summary.",
		Query: map[string]string{"after": "Only the events after this id."}},
	{Group: "Executions", Method: "GET", Path: inProject + "/runs/{id}", Does: "Run", Summary: "An execution, with its summary when it has ended."},
	{Group: "Executions", Method: "GET", Path: inProject + "/runs", Does: "Runs", Summary: "The last executions, the newest first.",
		Query: map[string]string{"limit": "How many, up to 500. 20 if not said.", "task": "Only of this task, or exec for the commands.", "failed": "With true, only the ones that failed on some host, or stopped without notice. One that somebody stopped did not fail."}},
	{Group: "Executions", Method: "POST", Path: inProject + "/runs/{id}/cancel", Does: "Cancel", Summary: "Stops an execution. An operator stops only their own."},
	{Group: "Executions", Method: "POST", Path: inProject + "/plan", Does: "Plan", Summary: "Checks a request to run and says which hosts it would reach, without connecting to them. In waits, the protected ones, that make it wait for approval.",
		Fields: runFields, Body: app.RunRequest{Task: "site", Hosts: []string{"web1"}}},

	{Group: "Schedules", Method: "GET", Path: inProject + "/schedules", Does: "Schedules", Summary: "The schedules, with the next time and the last execution of each one. Only in a server, as the other routes of this group."},
	{Group: "Schedules", Method: "POST", Path: inProject + "/schedules", Does: "SaveSchedule", Summary: "Makes a schedule, that runs a task by itself. On protected hosts it answers with approval, the number of the request, and does not run before somebody approves it. The same when it changes.",
		Fields: scheduleFields, Body: Schedule{Name: "nightly-backup", Task: "backup", When: "every day at 03:00"}},
	{Group: "Schedules", Method: "PUT", Path: inProject + "/schedules/{name}", Does: "SaveSchedule", Summary: "Changes a schedule. What is not said is taken out.",
		Fields: scheduleFields, Body: Schedule{Task: "backup", When: "every day at 03:00", Paused: true}},
	{Group: "Schedules", Method: "DELETE", Path: inProject + "/schedules/{name}", Does: "DeleteSchedule", Summary: "Deletes a schedule. What it ran stays in the history."},

	{Group: "Approvals", Method: "GET", Path: inProject + "/approvals", Does: "Approvals", Summary: "What was asked to run on protected hosts, the newest first. Only in a server, as the other routes of this group.",
		Query: map[string]string{"limit": "How many, up to 500. 20 if not said.", "state": "Only waiting, approved, refused, withdrawn, expired or outdated."}},
	{Group: "Approvals", Method: "GET", Path: inProject + "/approvals/{id}", Does: "Approval", Summary: "A request: who asked, what, where, and its answer. Of the variables, only the names."},
	{Group: "Approvals", Method: "POST", Path: inProject + "/approvals/{id}/check", Does: "CheckApproval", Summary: "Looks at what a request would change, with the id of an execution that changes nothing."},
	{Group: "Approvals", Method: "POST", Path: inProject + "/approvals/{id}/approve", Does: "Approve", Summary: "Approves a request, which runs now, once, and answers with the id of the execution. Who asked cannot, and an AI agent never can. If something changed after it was asked, nothing runs and the error is outdated."},
	{Group: "Approvals", Method: "POST", Path: inProject + "/approvals/{id}/refuse", Does: "Refuse", Summary: "Refuses a request, or takes back your own.",
		Fields: map[string]string{"reason": "Why, for who asked."}, Body: Reason{Reason: "Not on a Friday."}},

	{Group: "Project", Method: "GET", Path: inProject + "/hosts", Does: "Hosts", Summary: "The hosts, with what the last execution read from each one."},
	{Group: "Project", Method: "POST", Path: inProject + "/hosts", Does: "AddHost", Summary: "Adds a host to hosts.yaml. Its passwords go to the vault.",
		Fields: hostFields, Body: app.NewHost{Name: "web1", Address: "192.0.2.10", User: "root"}},
	{Group: "Project", Method: "POST", Path: inProject + "/hosts/identity", Does: "Identity", Summary: "Asks a server for its identity, for a person to confirm before the first connection.",
		Fields: map[string]string{"address": hostFields["address"], "port": hostFields["port"]}, Body: Server{Address: "192.0.2.10"}},
	{Group: "Project", Method: "GET", Path: inProject + "/hosts/{host}/identity", Does: "HostIdentity", Summary: "Asks a host of the project for its identity, and says whether it is known."},
	{Group: "Project", Method: "PUT", Path: inProject + "/hosts/{host}/identity", Does: "TrustHost", Summary: "Trusts the identity of a host, after a person confirmed it. It is asked again, and has to be the same.",
		Fields: map[string]string{"trust": hostFields["trust"]}, Body: Trust{Trust: "SHA256:..."}},
	{Group: "Project", Method: "GET", Path: inProject + "/hosts/{host}/terminal", Does: "Shell", Summary: "Opens a host in a terminal, by WebSocket, and writes it in the audit. Not in a protected host, nor with a key that is read-only. The first message is the size, as {\"rows\": 24, \"cols\": 80}, and another one like it follows the window. What is typed goes in binary messages, and what the host writes comes in them. It ends with {\"type\": \"exit\", \"code\": 0} or {\"type\": \"error\", \"code\", \"message\"}."},
	{Group: "Project", Method: "GET", Path: inProject + "/tasks", Does: "Tasks", Summary: "The tasks, with their variables and steps. With not_given, you cannot run it: an admin gave you only others."},
	{Group: "Project", Method: "GET", Path: inProject + "/modules", Does: "Modules", Summary: "What a step can do: the modules, with their options and, for the ones of modules/, where they came from, the version, whether they are disabled, changed, missing or have a defect, and which tasks use them.",
		Query: map[string]string{"available": "With true, also the official ones that can be installed, and the newer versions. Capiops asks GitHub, and without it the error is modules_offline."}},
	{Group: "Project", Method: "POST", Path: inProject + "/modules", Does: "OfficialModules", Summary: "Installs official modules, from GitHub. Only what is signed with the key of capiops.",
		Fields: map[string]string{"names": "Like firewall or, for one version, firewall@1.0.0. Empty, exactly the ones of modules.yaml that are not here."}, Body: ModuleNames{Names: []string{"firewall"}}},
	{Group: "Project", Method: "POST", Path: inProject + "/modules/update", Does: "OfficialModules", Summary: "Updates official modules. One whose files were changed in the project is left as it is, and kept says why.",
		Fields: map[string]string{"names": "Only these. Empty, all the ones that are installed."}, Body: ModuleNames{Names: []string{"firewall"}}},
	{Group: "Project", Method: "POST", Path: inProject + "/modules/file", Does: "ModuleFrom", Summary: "Installs from a file, as a form (multipart/form-data) with the file at the end. Of capiops-modules.tar.gz, the official modules of names. Any other module (.tar.gz or .zip) is only shown, and is installed when trust has the sha256 of that answer: nobody signed it, and it runs on the hosts.",
		Fields: map[string]string{"names": "Of the official ones, with commas.", "install": "With true and without names, the official ones of modules.yaml that are not here.", "update": "With true, updates the official ones: the ones of names or, without them, all that are installed.", "trust": "The sha256 that a person confirmed, after seeing what is inside.", "file": "The file."}},
	{Group: "Project", Method: "PUT", Path: inProject + "/modules/{name}", Does: "DisableModule", Summary: "Disables a module of modules/ in this project, or enables it again. No task can use one that is disabled.",
		Fields: map[string]string{"disabled": "Whether it is off."}, Body: ModuleUse{Disabled: true}},
	{Group: "Project", Method: "DELETE", Path: inProject + "/modules/{name}", Does: "DeleteModule", Summary: "Deletes a module of modules/, for good. The tasks that use it, in used_by of the list, stop working."},
	{Group: "Project", Method: "GET", Path: inProject + "/templates", Does: "Templates", Summary: "The starts for new tasks."},
	{Group: "Project", Method: "GET", Path: inProject + "/templates/{name}", Does: "Template", Summary: "The text of a new task that starts from a template.",
		Query: map[string]string{"as": "The name of the new task."}},
	{Group: "Project", Method: "GET", Path: inProject + "/lint", Does: "Lint", Summary: "The mistakes in the files of the project.",
		Query: map[string]string{"file": "Only this one, like tasks/site.yaml. It can be repeated."}},

	{Group: "Project", Method: "GET", Path: inProject + "/files/*", Does: "File", Summary: "Reads hosts.yaml, config.yaml or a file of tasks, like /files/tasks/site.yaml."},
	{Group: "Project", Method: "PUT", Path: inProject + "/files/*", Does: "SaveFile", Summary: "Writes one of them.",
		Fields: map[string]string{"text": "The whole text.", "mark": "The one that came when you read it, so that nobody's change is lost. Empty for a new file."},
		Body:   app.File{Text: "- name: site\n  steps:\n    - name: how long it is on\n      run: uptime\n"}},
	{Group: "Editor", Method: "POST", Path: inProject + "/editor/problems", Does: "Problems", Summary: "The mistakes of a text that was not saved yet.", Fields: openFields, Body: app.Open{File: anOpen.File, Text: anOpen.Text}},
	{Group: "Editor", Method: "POST", Path: inProject + "/editor/complete", Does: "Complete", Summary: "Suggestions for where the cursor is.", Fields: openFields, Body: anOpen},
	{Group: "Editor", Method: "POST", Path: inProject + "/editor/help", Does: "Help", Summary: "What is under the cursor.", Fields: openFields, Body: app.Open{File: anOpen.File, Text: anOpen.Text, Line: 1, Column: 3}},

	{Group: "System", Method: "GET", Path: "/modules", Does: "CommonModules", Summary: "The modules that are the same in every project: the built-in ones, with their options.",
		Query: map[string]string{"available": "With true, also the official ones that can be installed in a project. Capiops asks GitHub, and without it the error is modules_offline."}},
	{Group: "System", Method: "GET", Path: "/templates", Does: "CommonTemplates", Summary: "The starts for new tasks that come with capiops."},
	{Group: "System", Method: "GET", Path: "/templates/{name}", Does: "CommonTemplates", Summary: "The text of one of them."},
	{Group: "Vault", Method: "GET", Path: "/vault", Does: "VaultStatus", Summary: "Whether the vault exists and is open, and whether it opens alone, as in a server. There is one, for all projects."},
	{Group: "Vault", Method: "GET", Path: "/vault/suggestion", Does: "SuggestPassword", Summary: "A good master password, that is not kept anywhere: six words."},
	{Group: "Vault", Method: "POST", Path: "/vault", Does: "CreateVault", Summary: "Creates the vault.", Fields: passFields, Body: aPassword},
	{Group: "Vault", Method: "POST", Path: "/vault/open", Does: "OpenVault", Summary: "Opens the vault, until capiops closes, or for the time in the settings.", Fields: passFields, Body: aPassword},
	{Group: "Vault", Method: "POST", Path: "/vault/close", Does: "CloseVault", Summary: "Closes the vault now, here and for the terminals of this computer, until somebody gives the master password again. The one of a server is always open."},
	{Group: "Vault", Method: "PUT", Path: "/vault/password", Does: "ChangePassword", Summary: "Changes the master password of the open vault. A server has none.", Fields: map[string]string{"password": "The new one."}, Body: aPassword},
	{Group: "Vault", Method: "GET", Path: "/vault/kinds", Access: anyone, Summary: "The kinds of secrets, with the fields of each one: which are secret, required, or made by capiops."},
	{Group: "Vault", Method: "GET", Path: inProject + "/secrets", Does: "Secrets", Summary: "The secrets, with all that is not secret: kind, fields, who changed them and when, when they expire and what uses them. hidden has the names of the secret fields. No route gives one of these back, to anybody."},
	{Group: "Vault", Method: "GET", Path: inProject + "/secrets/{name}", Does: "Secret", Summary: "One of them. In uses, each place that needs it: hosts, groups, defaults, tasks, schedules."},
	{Group: "Vault", Method: "PUT", Path: inProject + "/secrets/{name}", Does: "SaveSecret", Summary: "Saves a secret, or changes one, and answers with what can be seen of it.", Fields: secretFields, Body: app.SecretEdit{Kind: secret.SSHKey, Generate: true, Fields: map[string]string{"user": "deploy"}}},
	{Group: "Vault", Method: "DELETE", Path: inProject + "/secrets/{name}", Does: "DeleteSecret", Summary: "Deletes a secret, for good. When something uses it, it stays, and the error is used, with the places in uses.",
		Query: map[string]string{"force": "With true, deletes it even so."}},
	{Group: "Vault", Method: "POST", Path: inProject + "/hosts/try", Does: "TryAccess", Summary: "Tries a credential in an address, that does not have to be of a host yet: gets in and out. The identity of the server comes first, as in /hosts/identity. With ok false, message says why.",
		Fields: tryFields, Body: app.Try{Address: "192.0.2.10", Access: "production", Trust: "SHA256:..."}},

	{Group: "Access", Method: "GET", Path: "/setup", Access: public, Summary: "Whether the server still has no administrator (needed), whether a password can come in this connection (secure), whether anybody has a passkey (passkeys), the title of the login of the company (company), and whether its names and passwords are good here (directory)."},
	{Group: "Access", Method: "POST", Path: "/setup", Access: public, Summary: "Registers the administrator of a new server, only once, and signs them in. The code is the one of cops server setup, in the terminal of the server. " + onlyPage,
		Fields: map[string]string{"code": "Good for one hour, and only once.", "name": aName, "full_name": "How the pages call you.", "email": "To sign in with it too. It can be empty.", "password": aNewOne}, Body: Setup{Code: "ABCD-EFGH-JKMN-PQRS", Name: "ana", FullName: "Ana Souza", Email: "ana@example.com", Password: "A LONG PASSWORD"}},
	{Group: "Access", Method: "GET", Path: "/auth/me", Does: "Me", Summary: "Who you are, what you can do, and the time zone of the clock of capiops."},
	{Group: "Access", Method: "POST", Path: "/auth/login", Access: public, Summary: "Signs in, and answers with the cookie of a browser. " + onlyPage + " Programs use a key.",
		Fields: map[string]string{"name": "Your username or your e-mail.", "password": "Yours.", "code": "Only for who has a second step: the one of their phone, or a reserve one. Without it the error is second_step."}, Body: SignIn{Name: "ana", Password: "YOUR PASSWORD"}},
	{Group: "Access", Method: "POST", Path: "/auth/passkey/begin", Access: public, Summary: "What the browser asks the device of somebody, to sign in with a passkey. It is good once, for 5 minutes, and only in an address with a name. " + onlyPage},
	{Group: "Access", Method: "POST", Path: "/auth/passkey", Access: public, Summary: "Signs in with what the device answered, and answers with the cookie of a browser. " + onlyPage,
		Fields: map[string]string{"answer": "The PublicKeyCredential of the browser, in JSON."}, Body: PasskeyAnswer{Answer: json.RawMessage("{}")}},
	{Group: "Access", Method: "POST", Path: "/auth/invitation", Access: public, Summary: "Chooses the password of who has a code: an invitation or, for the owner, the one of cops server setup. Signs them in. " + onlyPage,
		Fields: map[string]string{"name": "The username that the admin gave you, or your e-mail.", "code": "Good only once.", "password": aNewOne}, Body: Accept{Name: "maria", Code: "ABCD-EFGH-JKMN-PQRS", Password: "A LONG PASSWORD"}},
	{Group: "Access", Method: "PUT", Path: "/auth/password", Access: anyone, Summary: "Changes your password, and ends your other browsers. " + onlyPage + " No key does it.",
		Fields: map[string]string{"current": "The current one.", "password": aNewOne}, Body: NewPassword{Current: "YOUR PASSWORD", Password: "A LONG PASSWORD"}},
	{Group: "Access", Method: "GET", Path: "/auth/passkeys", Access: anyone, Summary: "Your passkeys: the name, in which address each one works, and when it was last used."},
	{Group: "Access", Method: "POST", Path: "/auth/passkeys/begin", Access: anyone, Summary: "What the browser asks your device, to make a passkey. It is good once, for 5 minutes, and only in an address with a name. " + onlyPage + " No key does it.",
		Fields: map[string]string{"password": "The one that you sign in with."}, Body: aPassword},
	{Group: "Access", Method: "POST", Path: "/auth/passkeys", Access: anyone, Summary: "Keeps the passkey that your device made. " + onlyPage + " No key does it.",
		Fields: map[string]string{"name": "To know it later, like the device.", "answer": "The PublicKeyCredential of the browser, in JSON."}, Body: NewPasskey{Name: "My phone", Answer: json.RawMessage("{}")}},
	{Group: "Access", Method: "DELETE", Path: "/auth/passkeys/{id}", Access: anyone, Summary: "Deletes one of your passkeys. " + onlyPage + " No key does it."},
	{Group: "Access", Method: "GET", Path: "/auth/second-step", Access: anyone, Summary: "Whether you type a code of your phone after the password (on), since when, and how many reserve codes you still have."},
	{Group: "Access", Method: "POST", Path: "/auth/second-step/begin", Access: anyone, Summary: "What goes in the app of your phone, in text and in a QR code. Nothing changes until you send a code back, in 5 minutes. " + onlyPage + " No key does it.",
		Fields: map[string]string{"password": "The one that you sign in with."}, Body: aPassword},
	{Group: "Access", Method: "POST", Path: "/auth/second-step", Access: anyone, Summary: "Turns the second step on, and answers with the reserve codes, only this time. " + onlyPage + " No key does it.",
		Fields: map[string]string{"code": "The one that the app shows now."}, Body: SecondCode{Code: "123456"}},
	{Group: "Access", Method: "POST", Path: "/auth/second-step/codes", Access: anyone, Summary: "Gives other reserve codes, and ends the ones of before. " + onlyPage + " No key does it.",
		Fields: map[string]string{"password": "The one that you sign in with."}, Body: aPassword},
	{Group: "Access", Method: "POST", Path: "/auth/second-step/off", Access: anyone, Summary: "Turns the second step off. " + onlyPage + " No key does it.",
		Fields: map[string]string{"password": "The one that you sign in with."}, Body: aPassword},
	{Group: "Access", Method: "POST", Path: "/auth/company/begin", Access: public, Summary: "The address of the company where the browser goes to sign in. " + onlyPage},
	{Group: "Access", Method: "POST", Path: "/auth/company", Access: public, Summary: "Signs in, or connects who is signed in, with what the browser brought back from the company. " + onlyPage,
		Fields: map[string]string{"state": "As it came in the address.", "code": "As it came in the address."}, Body: Back{State: "...", Code: "..."}},
	{Group: "Access", Method: "POST", Path: "/auth/company/connect", Access: anyone, Summary: "The same address, to connect your account of the company with your user here. " + onlyPage + " No key does it.",
		Fields: map[string]string{"password": "The one that you sign in with."}, Body: aPassword},
	{Group: "Access", Method: "DELETE", Path: "/auth/company", Access: anyone, Summary: "Disconnects your account of the company. " + onlyPage + " No key does it."},
	{Group: "Access", Method: "POST", Path: "/auth/logout", Access: public, Summary: "Ends the session of the browser. Only for a page, with the header X-Requested-With: capiops."},
	{Group: "Access", Method: "POST", Path: "/cli-auth", Access: public, Summary: "Starts to sign in a terminal: answers with a code, for a person to allow it in the web interface, and a secret, for /cli-auth/poll.",
		Fields: map[string]string{"name": "Of the computer where the terminal is."}, Body: TerminalName{Name: "laptop"}},
	{Group: "Access", Method: "POST", Path: "/cli-auth/poll", Access: public, Summary: "Whether somebody has answered: pending, denied or approved, with the key, only once.",
		Fields: map[string]string{"code": "The one of the start.", "secret": "The one of the start."}, Body: TerminalPoll{Code: "ABCD-EFGH", Secret: "..."}},
	{Group: "Access", Method: "GET", Path: "/cli-auth/{code}", Access: anyone, Summary: "A terminal that waits for an answer: its computer and its address."},
	{Group: "Access", Method: "POST", Path: "/cli-auth/{code}", Access: anyone, Summary: "Answers it. If you approve, it gets a key of yours, that does what you do.",
		Fields: map[string]string{"approve": "Whether it can come in."}, Body: TerminalAnswer{Approve: true}},
	{Group: "Access", Method: "GET", Path: "/oauth/requests/{id}", Access: anyone, Summary: "An AI agent that waits for an answer: the name that it says, and where the answer goes."},
	{Group: "Access", Method: "POST", Path: "/oauth/requests/{id}", Access: anyone, Summary: "Answers it, and says where the browser goes next. If you approve, the agent gets a key of yours, that opens only /api/v1/mcp and goes no further than the setting agents.",
		Fields: map[string]string{"approve": "Whether it can come in.", "read_only": "It sees what you see, and changes nothing."}, Body: AgentAnswer{Approve: true, ReadOnly: true}},
	{Group: "Access", Method: "GET", Path: "/api-keys", Does: "Keys", Summary: "Your keys, without what opens the door."},
	{Group: "Access", Method: "POST", Path: "/api-keys", Does: "AddKey", Summary: "Creates one more key of yours, for a program or another device, and answers with it. It is never shown again.",
		Fields: map[string]string{"name": "Lowercase letters, numbers and _.", "read_only": "It sees what you see, and changes nothing."}, Body: NewKey{Name: "capiflow", ReadOnly: true}},
	{Group: "Access", Method: "DELETE", Path: "/api-keys/{id}", Does: "DeleteKey", Summary: "Deletes a key of yours, which stops working at once."},
	{Group: "Users", Method: "GET", Path: "/users", Does: "Users", Summary: "Who can come in: what they can do, when they last did, and whether they already chose a password."},
	{Group: "Users", Method: "POST", Path: "/users", Does: "AddUser", Summary: "Creates a user, and answers with the code of their invitation, good once and for 3 days. It is never shown again. They choose their password in the web interface, with their username and this code.",
		Fields: userFields, Body: User{Name: "maria", FullName: "Maria Silva", Email: "maria@example.com", Access: []store.Access{{Project: "web-shop", Role: "operator", On: []string{"web"}, Tasks: []string{"restart-nginx", "check-disk"}}}}},
	{Group: "Users", Method: "PUT", Path: "/users/{name}", Does: "EditUser", Summary: "Changes what a user can do, all of it.", Fields: map[string]string{"access": userFields["access"]}, Body: UserAccess{Access: []store.Access{{Project: "all", Role: "viewer"}}}},
	{Group: "Users", Method: "GET", Path: "/users/names", Does: "Names", Summary: "The full names of the users of your projects, by their usernames, which are the ones in the executions."},
	{Group: "Users", Method: "PUT", Path: "/users/{name}/profile", Does: "EditProfile", Summary: "Changes the full name and the e-mail of a user: your own, or the one of another if you are an admin of all projects. What is not said stays.",
		Fields: map[string]string{"full_name": userFields["full_name"], "email": userFields["email"]}, Body: store.Profile{FullName: new("Maria Silva"), Email: new("maria@example.com")}},
	{Group: "Users", Method: "POST", Path: "/users/{name}/invitation", Does: "Invite", Summary: "Another invitation, for who lost their password or the code. If they had a password, it stops working now, with their browsers and keys. Not for yourself or the owner."},
	{Group: "Users", Method: "DELETE", Path: "/users/{name}", Does: "DeleteUser", Summary: "Deletes a user, whose keys stop working. Their executions stay in the history."},

	{Group: "Audit", Method: "GET", Path: "/audit", Does: "Changes", Summary: "Who changed what, when and from where, the newest first. By who has the role admin in all projects, everything. By an admin of some, only what is of them. Nobody else sees it, and no route changes it.",
		Query: map[string]string{"limit": "How many, up to 500. 20 if not said.", "project": "Only of this one.", "user": "Only by this one. owner is the owner, also in the terminal of the server.", "since": "Only from this day on, like 2026-12-01, or from a time, like 2026-12-01T14:00:00Z.", "until": "Only until the end of this day, or before a time, written in the same way."}},

	{Group: "Project", Method: "GET", Path: inProject + "/settings", Does: "Settings", Summary: "The settings of the project, with what each one is for."},
	{Group: "Project", Method: "PUT", Path: inProject + "/settings/{name}", Does: "SetSetting", Summary: "Changes a setting of the project.", Fields: map[string]string{"value": "The new value."}, Body: Value{Value: "50"}},
	{Group: "System", Method: "GET", Path: "/settings", Does: "HomeSettings", Summary: "The settings that are for all projects."},
	{Group: "System", Method: "PUT", Path: "/settings/{name}", Does: "SetHomeSetting", Summary: "Changes one of them.", Fields: map[string]string{"value": "The new value."}, Body: Value{Value: "info"}},
	{Group: "System", Method: "GET", Path: "/domain", Does: "HTTPS", Summary: "The name of the server on its private network, and how its certificate is: state is off, pending, issued or error. resolves is false when the DNS of the server does not give the address of the name, as with a router that hides private ones."},
	{Group: "System", Method: "PUT", Path: "/domain", Does: "SetHTTPS", Summary: "Gives the server a name of a DNS service, points it to the server, and asks a public authority for its certificate, which takes a minute or two. Nothing has to be reachable from the internet. It accepts the terms of Let's Encrypt.",
		Fields: map[string]string{"domain": "The whole name there, like my-home.duckdns.org.", "token": "The one of the account in that service. Without it, the one that is there stays.", "ip": "Where the name leads. Without it, to the server, also when its address changes."}, Body: app.NewHTTPS{Domain: "my-home.duckdns.org", Token: "..."}},
	{Group: "System", Method: "DELETE", Path: "/domain", Does: "DeleteHTTPS", Summary: "Forgets the name, the token and the certificate. The server goes on with its address."},
	{Group: "System", Method: "GET", Path: "/sign-in", Does: "Company", Summary: "How the people of a company sign in here: with OpenID Connect (oidc), with a directory (ldap), and what each group can do. Never the secrets."},
	{Group: "System", Method: "PUT", Path: "/sign-in", Does: "SetCompany", Summary: "Changes all of it, after trying it. The address that the provider sends the browser back to is the one of this server, with /auth/callback. Without oidc and ldap, nobody signs in this way.",
		Fields: map[string]string{
			"oidc": "issuer, client, title, groups_claim and ca.", "ldap": "address, account, base, login and ca.",
			"groups":      "What the people of each one can do: group, role, projects, hosts, tasks and vault. Of two about the same project, the first counts.",
			"oidc_secret": "Of the client. Empty keeps the one that is there, for the same issuer and client.", "ldap_password": "Of the account. Empty keeps the one that is there, for the same address and account.",
		},
		Body: app.NewCompany{Company: app.Company{OIDC: &company.OIDC{Issuer: "https://keycloak.example.com/realms/company", Client: "capiops"}, Groups: []app.CompanyGroup{{Group: "infra", Role: "admin"}}}, OIDCSecret: "..."}},
}

// route is how it is registered.
func (e Endpoint) route() string { return e.Method + " " + e.Path }

// access is what the list says of it, from the rule of what it does.
func (e Endpoint) access() app.Role {
	if e.Does != "" {
		return app.RuleOf(e.Does).Least
	}
	return e.Access
}

// reference is the list, in JSON or with ?format=markdown. ?q= filters it.
func (s *server) reference(w http.ResponseWriter, r *http.Request) {
	out := Reference{Base: root, Intro: intro(r), Endpoints: []Endpoint{}}
	q := strings.ToLower(strings.TrimSpace(r.FormValue("q")))
	for _, e := range endpoints {
		if !strings.Contains(strings.ToLower(e.Group+" "+e.Method+" "+e.Path+" "+e.Summary), q) {
			continue
		}
		e.Access = e.access()
		e.Path = strings.Replace(e.Path, "*", "{name}", 1)
		out.Endpoints = append(out.Endpoints, e)
	}
	w.Header().Set("Cache-Control", "no-store")
	if r.FormValue("format") == "markdown" {
		w.Header().Set("Content-Type", "text/markdown; charset=utf-8")
		_, _ = io.WriteString(w, out.markdown())
		return
	}
	// To be read by a person too, so it has lines.
	w.Header().Set("Content-Type", "application/json")
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	enc.SetEscapeHTML(false)
	_ = enc.Encode(out)
}

func (ref Reference) markdown() string {
	var b strings.Builder
	fmt.Fprintf(&b, "# The REST API of capiops\n\nThe paths are under `%s`. %s\n", ref.Base, ref.Intro)
	group := ""
	for _, e := range ref.Endpoints {
		if e.Group != group {
			group = e.Group
			fmt.Fprintf(&b, "\n## %s\n\n| Method | Path | Access | What it does |\n|---|---|---|---|\n", group)
		}
		fmt.Fprintf(&b, "| %s | `%s` | %s | %s |\n", e.Method, cmp.Or(e.Path, "/"), e.Access, strings.ReplaceAll(e.Summary, "|", "\\|"))
	}
	return b.String()
}

func intro(r *http.Request) string {
	at, options := "https://127.0.0.1:7070", ""
	switch {
	case r.TLS != nil:
		at, options = "https://"+r.Host, "--cacert capiops.crt "
	case r.Host != "":
		at = "http://" + r.Host
	}
	return fmt.Sprintf("Bodies and answers are JSON. To use it: curl %s-H 'Authorization: Bearer KEY' -X METHOD -d 'BODY' %s%sPATH, without -d when there is no body. "+
		`An error comes with a status of 400 or more, as {"error": {"code", "message"}}: the message is to read, and the code, like vault_locked or not_found, for programs.`, options, at, root)
}
