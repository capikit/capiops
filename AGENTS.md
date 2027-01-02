# AGENTS.md

For everyone who changes the code of **capiops**, people and AI agents. Read this first, then [docs/en/internals.md](docs/en/internals.md), which says where each thing is. A change that alters a rule, a command or where something is corrects this file too.

## What capiops is

One program that looks after many Linux servers over SSH, with nothing installed on them. The same things can be done in the terminal, in YAML files, in the web interface and in the REST API.

It is one of a family. Each works alone, and each completes the others:

- **capiops** looks after many servers, from your own computer or from a server for everybody.
- **capibox** runs the containers of one server.
- **capiflow** runs workflows.

The one inside never knows about the one outside. They talk only through their APIs, with a key that a person gives.

## The stack is the one of the family

`cobra` for the commands, `viper` for the settings, `chi` for the routes, `bun` with SQLite for the database, `log/slog` for the log, and SvelteKit with shadcn-svelte for the web interface. Do not take another one for the same job, and do not leave one out because the project is small.

The code is divided by layer, as in capibox. Each program starts in `cmd/NAME/main.go`, which only calls `internal`: the commands of `cobra` are in `internal/cli`, where no other project can import them. Only what other people may import goes in `pkg`, as `pkg/sdk`; everything else stays in `internal`. Three doors ask, one interface is between them, and one service answers:

```
terminal (internal/cli) ──┐
REST     (internal/api) ──┼── app.API ── service ── internal/store
AI agent (internal/mcp) ──┘
```

| Layer | Does | Does not |
|---|---|---|
| `internal/cli`, `internal/api`, `internal/mcp` | Read what was asked, call `app.API`, answer | Decide anything, or open the database |
| `internal/app` | `api.go` is the interface, `rules.go` says who can use each method, and the service has the rules and the executions | Know about HTTP, or about who is at the door |
| `internal/store` | Reads and writes the database, one file for each table | Have rules |

## Rules

- **Plain, short English** in code, comments, messages, docs and commits. Talk to the person you work with in their own language.
- **Everything goes to the terminal, the YAML and the web interface together.** One of them is never behind. The web interface is only of a server.
- **Everything of a person is in the usual places of Linux**: `~/.local/share/capiops` for the data and `~/.config/capiops` for the settings (`internal/app/home.go`), never loose in the home folder. A project is a directory where a person wants, and the commands are about the one where they are: never guess another. One master password opens all; on a server there is none, and the vault opens by itself with a key of that computer, that never leaves it. A user sees only the projects that they were given, and another one answers as if it did not exist.
- **One way in: `app.API`.** The terminal, the REST API and the AI agents only use this interface, so that one of them can change without the others. `app.Service` is the one of this computer, and `api.Client` the same one for a server on the network: the terminal does not know which it has. A new thing is a method of the interface, with its role in `internal/app/rules.go`. The service looks at the role, never the door. A route has its entry in `internal/api/reference.go` and says in `Does` which method it calls, or the program does not start. The web interface uses the routes.
- **Two ways of use, that never mix.** On the computer of a person there are only the commands: no login, no users, no service and no web interface. On a server (`cops server install`) there are, and everything stays there. The commands are the same, and the docs of the first never ask for the second.
- **The directory decides**: in the one of a project, the commands are about it. Outside, they are about the server where the person signed in. `--context` (a server, or `local`) and `--project` say it for one command, and `use` chooses the project of the server, as in capibox and capiflow. A command that works here works there too, or says why not (`o.here`, `o.there`), and no key or password of the server comes to this computer.
- **An API like the others of the family**: `/api/v1`, with what is of a project in `/api/v1/projects/{project}`, `Authorization: Bearer`, lists as plain arrays, `/reference`, `/health`, and errors as `{"error": {"code", "message"}}`.
- **Keys start with `cops_`**, are kept only as a hash and are shown once. A browser has a cookie that scripts cannot read.
- **An AI agent can do what a person can.** The tools of `internal/mcp` go through the same `app.API`, and a new feature gets its tool too. On the computer of a person the agent has all the power of that person; on a server, the one of the role that the admin gave. What it runs is marked in the history. No tool gives the value of a secret or takes the master password. The same tools serve stdin (`cops mcp`) and a server.
- **What changes something is in the audit** (`internal/app/audit.go`): who, when and from where, with the name of a secret and never its value. A test calls every route that changes something: a new one is recorded, or is in its list of exceptions with the reason.
- **A change in the database is a new file** in `internal/store/migrations`, that keeps the data of who already uses capiops. A file that was released never changes.
- **A task never edits a file of the project that a person wrote.** The host that a task creates is a file of its own in `hosts/`, by the step `host`, that changes and deletes only what it made. The step knows nothing about what created the machine.
- **The places of a project are always the same**, and the settings `task_dirs`, `host_dirs` and `module_dirs` only add others. The same name in two places is an error, and never one that wins.
- **Passwords never go in YAML**, in a log or in an answer. No route, command or tool gives the value of a secret back, to anybody: it is only used, replaced or deleted. No option of a command takes one, because it would stay in the history of the shell.
- **A credential gets in the hosts by its name**: `access`, in a host, a group or `defaults`. The nearest one wins as a whole, and is never mixed with `key` and the passwords.
- **A private key of the vault never touches the disk as it is**, nor the arguments or the environment of a program. `ssh` only asks for signatures, by a socket (`internal/remote/keeper.go`), and a connection of a credential that was replaced is not used again.
- **A private SSH key is closed to the tasks**, unless an admin opens it, or whoever saves a key of their own does. Another key in its place is closed again, and an AI agent never sends nor opens one.
- **A new kind of secret goes in `internal/secret`**, with its fields and which of them are secret: the forms, the lists and the checks come from there. No kind has the name of a product.
- **Who looks after the vault is not an admin**: the mark `vault` of a user creates, replaces and deletes secrets, and nothing that it can do shows a value. A new route of the vault says whether it is for them (`Keeper`) or only for an admin.
- **A server speaks only HTTPS**, also by its number: it makes its own certificate, and one that browsers know when an admin gives it a name (`domain`). That, and the login of a company, are the only services that it talks to by itself, and only after an admin turned them on.
- **A person is who the provider says, and never who has the same name.** A user of a company is kept by the number that never changes there (`internal/store/company.go`). Nobody gets an existing user because of a name or an e-mail, and a directory that does not show that number is refused. Who has no password here depends on the company: the browser ends in 12 hours, and the keys stop after 7 days without coming in. `internal/company` only speaks the protocols, and the rules are in `internal/app/company.go`. There is no login with social networks.
- **What who is outside can ask for has a limit of its own**, that does not take the place of who is in (`Home.devices`, `strangers` and `trips`), and stops before the directory of a company closes the account of somebody.
- **What the vault of a server closed is closed again when a backup brings another vault** (`sealedFor`). A new sealed value outside of the projects goes there.
- **A server is entered with a name and a password, or with a passkey or the login of a company; a computer of one person with neither**, and it opens no port. No address of a server has a token. The first password of each user, also of the owner, comes from a code that is good once and for a short time: the one of the owner is shown only in the server itself (`cops server setup`). A code or a password is never in a log, in the audit, in `-o`, in an option of a command or in a tool of the MCP, and no key changes a password (`internal/api/signin.go`).
- **A step is written in one order**: `name`, the module, and then `if`, `for` and the others. The guides, the templates and what the editor and the web interface write follow it, and a test looks. Whoever writes another way is not refused.
- **A module has one name inside of the program.** `core.file` is `file`, and one of the project is always `module.NAME`, or `module.NAME.PART` when it looks after more than one thing. There is no other level. `ModuleName` (`internal/project/names.go`) settles it when a step is read, so whoever compares names never sees the other form. Who reads the text itself, like the editor, has to call it.
- **Only the built-in modules are in the program.** The official ones are in `modules/`, always in Go and small, made with `pkg/sdk` and the standard library, and are downloaded when somebody asks. A test looks at the form of each one: its version, what it says of itself and of each option, `--check`, its tests, and its part in `docs/en/tasks/official.md`. No compiled file goes in Git.
- **The core is one thing and a module is another.** All that they say to each other is the JSON of [docs/en/tasks/module-spec.md](docs/en/tasks/module-spec.md), and what is new goes there first, so that a module in any language can do it. That page also says what can be added without a new version of the protocol. What is new gets its cases in `tools/conformance`, which are only data, and `pkg/sdk` passes all of them. `pkg/sdk` is a shorter way of writing it in Go: who makes a module may use it, and an official one has to. The core has no rule, word or package about any module, and `modules/modules_test.go` looks.
- **What changes the program of an official module needs a new version of it**, also when the change was in `pkg/sdk` or in the version of Go. `make check-modules` says which, and `make raise-modules` raises them. A version that was published never changes: one with a serious defect goes in `modules/defects.yaml`, with the reason.
- **`pkg/sdk` is a promise.** A module made with an old one works in every newer capiops: `pkg/sdk/testdata` has what they say to each other, and what is there only grows. A name that is public there is not taken away.
- **Nothing goes to the internet by itself.** Besides what an admin turned on, only `cops module list`, `install` and `update` look at the official modules, and the page of the web interface. The editor, `lint` and a run use the last signed list that was kept.
- **`${{ }}` is not a language.** It has the names of variables, the short list of functions in `internal/data/functions.go` and, only in the text of files, `for` and `if`. No calculations, no functions of the user, no parentheses. A new function has to be needed often and be hard to do in the shell.
- **Every change has tests.** A fix has one that fails without it. What talks to servers is tried on real containers too.
- **Every change is looked at for security**: who can call it, what somebody could put in it, and what it can read on this computer.
- **Every screen that a change touches is used at 1280 px and at 390 px**, in the light and in the dark theme. Its components are the ones of shadcn-svelte (`.claude/skills/shadcn-svelte` says how), its colors are only in `layout.css`, green is only for what worked or is well, and nothing opens from the right side.
- **Every text of the web interface is in English, Portuguese and Spanish**, by `t()` (`internal/ui/web/src/lib/i18n`). The key is the English one, and what the server answers is in `said.json`. `test/i18n.test.ts` finds what nobody translated.
- **The docs move with the code**: `README.md`, `docs/` and the help of the commands. The YAML of the guides is tested. `README.md` and the guides (`docs/en`, `docs/ptbr`, `docs/es`) have three languages: change the three together. The guides have the same files, headings, links and code in all of them, and `docs/docs_test.go` checks it. The commands, the logs and the API are only in English. It names no other product but the ones of the family, and its pictures (`docs/images`, dark theme, 1280 × 720) come from a project with made-up servers.
- **The guides are written for a person in the middle of a task**: first what to do and an example, and later the exceptions and what happens behind. One idea in each paragraph, in full sentences, as one explains to a colleague. Several options together are a table or a list. Each language is written in that language, and not translated word by word.
- **The mascot is the one of the family**, and is never drawn again: [brand/README.md](brand/README.md).
- **The repository is public**: no real name of a server, address, e-mail, home folder or password in code, tests, docs or commit messages. `main` only takes pull requests that pass the checks.
- **On a host, root never trusts a path that another user can change**: go through `internal/helper/place.go`.
- **The helper that stays in a host is only run after its SHA-256 is checked**, from a directory that nobody else can change (`bootstrap` in `internal/remote`). An open connection is never shared between projects.
- **Conventional Commits**: `fix(api): keep the order of the hosts`.
- **The merge that changes `VERSION` is the release.** GitHub builds it and publishes a pre-release. Its owner builds the same files, compares and signs them, with `make sign-release`; the installer (`deploy/setup.sh`) takes only what is signed.
- **The image is published by the signature.** When a signed version stops being a pre-release, `.github/workflows/image.yml` checks who signed it and publishes `ghcr.io/capikit/capiops`, for amd64 and arm64, with those same programs: it compiles nothing.
- **The official modules are published apart.** After a merge, GitHub builds the new versions into a pre-release `modules-N`, never the latest one, and never replaces a file. The owner builds the same, compares and signs one list of all of them.
- **Nobody waits in front of a still terminal.** What takes a while shows it with `internal/steps` (Bubble Tea), and leaves a line of what ended. In a pipe or in a log there is only plain text. Every command has to be useful there, for `grep` and `awk`: no marks or frames, the name first, and `failed` in all that went wrong.
- **All the commands talk with one voice**: `internal/cli/say.go`, for what ended well, a warning, what can be typed next and all the rest. No command writes a text by itself. What is not the answer goes to stderr (`aside`).
- **Every command takes `-o`**, also the ones that change something, which answer with `kind`, `name` and `result`. The few that do not are in `noFormats` (`internal/cli/output.go`) with the reason. With it, stdout has only the data, and never a key or a password. A name that is in the data is not taken away.
- **A change in the commands looks at the output of all of them**, not only of the one that changed: in a terminal, dark and light, in a pipe, and with `-o json`. When the look changes, `deploy/setup.sh` changes too, because it has the same one written by hand.
- **Look for a proven library before writing one**, with a permissive licence.
- **One binary that needs nothing else**: `CGO_ENABLED=0`.
- **`make` is all that a person types** to work on this repository. What is more than a few lines is a Go program in `tools/`, with tests, and not a script. Only `deploy/setup.sh` and `deploy/docker.sh` are shell, because they run where nothing is installed.
- Only [Bun](https://bun.sh), never node, npm or npx. No command that deletes files in the Makefile.

## Commands

| To | Run |
|---|---|
| build everything | `make build` |
| run the tests, quickly | `make test-quick` |
| run the tests, looking for races too | `make test` |
| run the tests that need root, in a container | `make test-root` |
| run all the checks | `make check` |
| build the files of a release | `make release VERSION=v1.2.3` |
| make the key that signs, once, for the owner | `make new-key` |
| sign a release, for the owner | `make sign-release VERSION=v1.2.3` |
| try the official modules of this source, before they are published | `make try-modules` |
| see which official modules need a new version, and raise them | `make check-modules` and `make raise-modules` |
| try an SDK of any language | `make conformance PROGRAM=./my-example` |
| build the official modules | `make modules` |
| sign the list of the official modules, for the owner | `make sign-modules` |
| look for private data in the commits since `main`, or in all of them | `make check-private` and `make check-private BASE=all` |
| format | `make fmt` |
