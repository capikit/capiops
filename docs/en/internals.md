# Internals

You do not need to read this to use capiops.

## What happens in a `cops run`

1. It reads the YAML files and builds the plan of each host. A mistake in the files shows up here, before connecting.
2. It opens one connection per host with the `ssh` of your computer, up to 50 at the same time, or uses the one that the last command left open.
3. Through it, it starts a small program in Go, the **helper**. Only the first execution, and the first of a new version, sends it: about 3 MB for each host.
4. It sends all the steps at once. The helper runs them, and says when each one begins and how it ended. A step that needs a value from `save_as` is built on your computer when its turn comes, with the same checks as the others.
5. A file goes only to the hosts where it is different, in pieces of 512 KB, straight from the disk of one side to the disk of the other. A large file does not take more memory than a small one.
6. Each answer is saved in the database, and the screen shows it.
7. The helper ends. The connection closes by itself after a minute without use.

If the connection drops, or with `Ctrl+C`, the helper stops the script that was running. The exception is a package installation, which finishes first: stopping it halfway can break the server. Only a [`time_limit`](tasks/tasks.md#time_limit) of its step stops it.

It works on current Linux systems, on amd64 and arm64.

## The helper that stays

The helper is a file, not a service: when capiops is not working, nothing of it runs on the host. The file stays there so that the next execution does not have to send it again.

It is in `/tmp/.capiops-UID`. If programs cannot run in `/tmp`, it goes in `/var/tmp` or in the home directory. It takes about 8 MB for each user that logs in, and some 3 MB for each [official module](tasks/official.md) used in the last 7 days. It is gone when the system cleans that directory, which many do when they start.

Nobody else can put another program in its place:

- Before each use, the host calculates the SHA-256 of the file, and compares it with the one that your computer sent.
- The directory has to belong to the user that runs the helper, be closed to everybody else, and be where nobody can put another one with the same name.
- With `sudo`, root has its own helper, that the user cannot change.

If any of this is not right, the helper is sent again. If the host has no safe place for it, it is used once and deleted.

If you prefer to leave nothing on the hosts, change the [setting](projects/settings.md) `keep_helper` to `false`. The helper is then deleted at the end of each execution, and so is the one that was already there.

## The connection that stays open

Opening an SSH connection takes time, so capiops keeps each one open for a minute after the last command. This is the `ControlMaster` of `ssh`. The setting `ssh_seconds` changes the time, and `0` turns it off.

Only your user can reach that connection. But while it is open, any program that runs as your user can get into that host without the password, as with an `ssh-agent`.

Each project has its own connections, even to the same host, and so does each credential of the vault: after one is replaced, the connection of the old one is not used anymore. If your `~/.ssh/config` has a `ControlPath` for the host, that one is used, but never when the host has `access`. When an open connection does not answer in 10 seconds, capiops makes another. `cops ssh` always opens a new one.

## What is in the directories

In `~/.local/share/capiops` are `projects/`, with the [projects](projects/projects.md) and the links to the ones that are in another place, and `.capiops/`, with the locked key and, in a server, the users (`home.db`), the identities of the servers that you confirmed (`known_hosts`) and the certificate. The settings of all projects are in `~/.config/capiops/config.yaml`.

In the directory of a project:

```
hosts.yaml          hosts, groups and variables
hosts/              more files with hosts, and the ones that a task creates
config.yaml         the settings, if you changed any
tasks/              the tasks, as many as you want in each file
templates/          your own starts for new tasks
files/              files that they send
modules/            your own modules
modules.yaml        the version of each installed module, and which are disabled
.capiops/           the SQLite database (secrets and history), outside Git
```

## The vault

There are three keys, one inside the other:

1. The master password becomes a key, with Argon2id (64 MiB, three passes).
2. That key opens a second one, which is random and is in `home.db`.
3. The second one opens the key of each project, which is also random. This is the key that encrypts each value, with AES-256-GCM.

This is why you can change the master password without touching the projects. The output of the commands is encrypted in the same way. When only one project goes in a backup, its key is encrypted again on the computer where it arrives.

On [a server](projects/vault.md#on-a-server), nobody types a password: in its place there is a random key of that computer (`internal/vault/server.go`), and `params` in `home.db` says so. The copy of `home.db` that goes in a backup is encrypted with the password of the backup.

What is secret is sealed together with its name and with what is known of it. If somebody exchanges two rows of the database, neither opens. The user, the public key, the description and the dates are not secret, and are not encrypted.

### How a credential gets into a host

`ssh` never receives a private key of the vault. For each connection, capiops makes a small agent (`internal/remote/keeper.go`) in a directory that only its user can open:

1. `ssh` gets the public key and the path of a socket, and no other key of the computer.
2. It asks the agent to sign the entrance. The agent takes one connection, only of that `ssh`, and signs nothing but an entrance by SSH.
3. When the connection ends, the socket and the directory are deleted. What a program that died left behind is deleted later, and has nothing secret.

A password goes in the same way: `ssh` asks for it by a socket like this one. No secret is in the arguments or in the environment of a program, and the agent is never forwarded to the host.

## The API

The terminal, the REST API and the AI agents all ask for things through one interface, `app.API`, and who answers is the service behind it: it looks at the role, applies the rules and only then goes to the database. On your computer the terminal talks to the service directly, without opening a port. With a server it uses the same interface over the network, by the REST API. From outside, that API is the one of [a server](server/server.md), and always asks for a [key](server/users.md#keys-for-programs). The address is the [setting](projects/settings.md) `listen`.

On the same port, this computer can use HTTP. Whoever comes from outside is only served over HTTPS.

```bash
curl -H "Authorization: Bearer $CAPIOPS_TOKEN" "https://infra.example.com/api/v1/reference?format=markdown"
```

That one lists all the routes: what each one does and the role that it needs. Without `format=markdown` it is JSON, also with the fields that each route takes and an example of the body. `q=vault` shows only the ones about that. `GET /api/v1` is the same list.

`GET /api/v1/health` says whether capiops is up, without a token. With one, it also tells the version, which comes in the header `X-Capiops-Version` of the other answers too.

An error has a status of 400 or more, and always the same shape: the message is to read, and the code is for programs.

```json
{"error": {"code": "not_found", "message": "tasks/site.yaml: not found"}}
```

A browser does not keep the key: it changes it for a cookie, and every request that changes something also sends the header `X-Requested-With: capiops`, which another site cannot do.

Run a command and follow it, with the `id` that the first one answers:

```bash
curl -H "Authorization: Bearer $CAPIOPS_TOKEN" -d '{"command": "uptime", "hosts": ["all"]}' https://infra.example.com/api/v1/projects/shop/runs
curl -N -H "Authorization: Bearer $CAPIOPS_TOKEN" https://infra.example.com/api/v1/projects/shop/runs/12/events
```

The ones of all projects:

| Route, in `/api/v1` | What it does |
|---|---|
| `GET /reference` | The list of all the routes |
| `GET /health` | Whether it is up |
| `GET /status` | Where the program, the data and the settings are |
| `GET` and `POST /projects` | The projects that you can see, and a new one |
| `POST /backup`, `POST /restore` | All projects in a file, or one with `project`, and back |
| `GET /vault`, `POST /vault`, `POST /vault/open`, `POST /vault/close`, `PUT /vault/password`, `GET /vault/suggestion` | The master password |
| `GET /vault/kinds` | The [kinds](projects/vault.md#what-you-can-save) of secrets, with the fields of each one |
| `GET /auth/me`, `POST /auth/login`, `POST /auth/logout` | Who you are, and the session of a browser |
| `GET` and `POST /setup`, `POST /auth/invitation`, `PUT /auth/password` | In a server, the passwords: registering the administrator, accepting an invitation and changing your own. Only for the page of capiops itself, never with a key |
| `/auth/passkey`, `/auth/passkeys`, `/auth/second-step`, `/auth/company` | The [other ways to sign in](server/sign-in.md), with the same care |
| `GET` and `PUT /sign-in`, `GET`, `PUT` and `DELETE /domain` | For an admin: the login of a company, and the name of the server. No answer has a secret |
| `GET` and `POST /api-keys`, `DELETE /api-keys/{id}` | Your [keys](server/users.md#keys-for-programs) |
| `GET /users`, `POST /users`, `PUT` and `DELETE /users/{name}`, `POST /users/{name}/invitation` | The [users](server/users.md) |
| `GET /settings`, `PUT /settings/{name}` | The settings of all projects |
| `GET /audit` | The [audit](server/audit.md): who changed what |

The ones of a project, in `/api/v1/projects/{project}`:

| Route | What it does |
|---|---|
| `GET /hosts`, `/tasks`, `/modules` | What the project has |
| `POST /modules`, `/modules/update`, `/modules/file`, `PUT` and `DELETE /modules/{name}` | Installs, updates, disables and deletes [modules](tasks/official.md). `GET /modules?available=true` also has the official ones that are not here |
| `POST /hosts/identity`, `POST /hosts` | Who a server is, and a new host in `hosts.yaml` |
| `GET` and `PUT /hosts/{host}/identity` | Who a host of `hosts.yaml` is, and that a person trusts it |
| `GET /templates`, `/templates/{name}?as=NEW` | The starts for new tasks |
| `GET /files/{name}`, `PUT /files/{name}` | Reads and writes `hosts.yaml`, `config.yaml` and the tasks |
| `GET /lint` | The mistakes in the files of the project |
| `POST /editor/problems`, `/editor/complete`, `/editor/help` | The mistakes, suggestions and help for a text that was not saved yet |
| `POST /plan` | Checks a request without connecting to anything |
| `POST /runs` | Runs `{"task": "site"}` or `{"command": "uptime", "hosts": ["web"]}` |
| `GET /runs`, `/runs/{id}` | The executions |
| `GET /runs/{id}/events` | The steps, live (server-sent events) |
| `POST /runs/{id}/cancel` | Stops it |
| `GET /approvals`, `/approvals/{id}`, `POST /approvals/{id}/check`, `/approve`, `/refuse` | What waits for [another person](server/approvals.md). To run it, `POST /runs` answers 409 with the code `waits_for_approval` and the number, in `approval` |
| `GET /secrets`, `GET`, `PUT` and `DELETE /secrets/{name}` | The secrets, without the values: what is known of each one and where it is used. `DELETE` answers with the error `used` when something needs it, unless it has `?force=true`. So does `PUT`, without `force` in the body, when it would put another private key in the place of one that opens hosts |
| `POST /hosts/try` | Tries a credential in an address that is not a host yet. Only for an admin |
| `GET /settings`, `PUT /settings/{name}` | The settings of the project |

Since everything is read from the same database, an execution shows up live everywhere, wherever it comes from.

## The code

| Directory | Role |
|---|---|
| `cmd` | The start of each program, and nothing more: `cmd/cops`, and `cmd/helper`, that capiops sends to the hosts |
| `internal/app/{api,rules,service}.go` | The meeting point: the interface `API`, who can use each method of it, and the service that answers |
| `internal/api` | The REST API: the routes, their list in `reference.go`, and `remote.go`, the same interface for a server on the network |
| `internal/cli` | The terminal: reads options, calls `app.API` and shows the answer. Every new command goes inside one of the parts in `tree.go` |
| `internal/cli/server.go`, `internal/service` | The [server](server/server.md): how it is installed, and the service of systemd |
| `internal/cli/{contexts,dial,login}.go` | A server, used from another computer: the saved logins, the certificate that a person confirmed, and the sign-in by the browser (`internal/api/terminal.go`) |
| `internal/api/signin.go`, `internal/app/{signin,passwords}.go` | How people come in to a server: the code of the administrator, the invitations, the passwords, the limits for who tries many, and in which connections a password is taken. `internal/store/{codes,sessions}.go` keeps only hashes. A session is of a user, and not of a password, so there can be other ways to sign in: `internal/app/{passkeys,second,company,oidc}.go` |
| `internal/company` | How to ask a company who somebody is, with OpenID Connect or LDAP. `internal/companytest` is a pretend one, for the tests |
| `internal/dnscert`, `internal/app/https.go` | The name of a server: the certificate that comes by DNS, and when to renew it |
| `internal/app/setup.go` | `setup.yaml`, and how a new server begins |
| `internal/steps` | A work that takes a while: what it does now, a bar when the size is known, and a line of what ended. Every command that makes a person wait uses it, and in a pipe it is plain text |
| `internal/cli/{style,ask,live}.go` | The colours, the questions and the live view, with the libraries of [Charm](https://charm.land): Lip Gloss, Huh and Bubble Tea. Only for a person in front of a terminal |
| `internal/ui` | The web interface in Svelte, embedded in the program. It only uses the API |
| `internal/official`, `internal/app/modules.go` | The signed list of the official modules and their files: how they are downloaded, checked and opened. `internal/project/installed.go` has `modules.yaml` |
| `modules` | The code of the [official modules](tasks/official.md#make-an-official-one). It is not in the program |
| `pkg/sdk` | What a module in Go imports, also in another repository. Only what others may import is in `pkg` |
| `tools/conformance` | The cases that show that an SDK, in any language, follows [the protocol of the modules](tasks/module-spec.md) |
| `tools/release` | Makes the key, signs what is published, and brings signed files for the image. Most of it is in [capikit/release](https://github.com/capikit/release) |
| `tools/modules` | Builds, compares and publishes the official modules |
| `tools/private` | Looks for private data in what a change adds |
| `internal/app` | The home with all projects, an open project and its executions |
| `internal/app/schedules.go`, `internal/when` | What a server runs by itself, and the sentences that say the time. `internal/store/schedules.go` keeps them in the database of the project |
| `internal/app/approvals.go` | What waits for another person. Everything that runs goes through `begin` in `runs.go`, that looks there. `internal/store/approvals.go` keeps the requests in the database of the project |
| `internal/app/audit.go` | The audit. What changes something goes through `changing` or `changed`, and a test tries every route. `internal/store/audit.go` keeps it in the database of the home |
| `internal/config` | `config.yaml` and who tells when it changes |
| `internal/files` | The lock and the writing of files |
| `internal/lan` | The port: HTTP for this computer, HTTPS for the network |
| `internal/helper/facts.go`, `internal/project/host.go` | What is read from each host, and the name and help of each value |
| `internal/project` | Reads the YAML files and builds the plan |
| `internal/project/problems.go`, `quality.go` | The mistakes in a file, for `lint`, the editors, the web interface and the agents. The rules with a name are in `quality.go` |
| `internal/lang`, `internal/lsp` | The help for editors. The options come from the same types that read the files |
| `internal/api/agents.go`, `internal/app/agents.go` | How an agent comes in to a server through the browser (OAuth 2.1 with PKCE), its keys, and `/api/v1/mcp` |
| `internal/mcp`, `internal/cli/mcp.go` | The tools for an [AI agent](interfaces/ai.md), made of calls to `app.API`, and the command that it starts. One home stays open between the calls, so that what runs goes on |
| `internal/core` | The only place that runs things on the hosts |
| `internal/remote` | The SSH connection and the sending of the helper. `keeper.go` gives a credential to `ssh` without the disk |
| `internal/helper`, `cmd/helper` | What runs on the host |
| `internal/proto` | What the two sides say to each other, in JSON-RPC |
| `internal/store` | The database, with a file for each table. The schema is in `migrations/` |
| `internal/update`, `internal/cli/update.go` | `cops update`: finds a release, checks who signed it and puts it in place |
| `internal/vault` | The vault: the keys, and how each secret is sealed |
| `internal/secret` | The kinds of secrets, their fields, and what makes one good. It knows nothing about files or hosts |
| `internal/app/secrets.go`, `internal/project/uses.go` | The rules of the vault, and where each secret is used, which is always read from the files |

The colors of the web interface are at the start of `internal/ui/web/src/routes/layout.css`. No screen has a color of its own, and `test/colours.test.ts` looks. The menu is in `src/lib/places.ts`, and what the Overview and the page of an execution say is in `src/lib/overview.ts` and `src/lib/execution.ts`, apart from the screen, with tests. To see your changes to it live, leave a `cops server run` open and run `bun --bun run dev` in `internal/ui/web`.

`make check` runs the tests, vet, the formatting check and the types of the web interface. The YAML examples in these guides are tested too.

## Releases

A release is a pull request that only changes the file `VERSION`, like `0.1.0`. After the merge, GitHub builds the programs and publishes a pre-release, that the installer does not take yet. Its owner then runs, on their own computer:

```bash
make sign-release VERSION=v0.1.0
```

It asks for the password of the key and does the rest by itself. It builds the same files, compares them with the published ones, signs their sums and marks the release as the latest. If one file is different, nothing is signed. GitHub then publishes the [Docker image](interfaces/docker.md) with those same programs.

It needs `git` and `gh`, already signed in to GitHub. To sign without typing, have the password in `CAPIKIT_RELEASE_PASSWORD`.

### The key

The key is a file that proves who made a release. It is made only once, and is the same for the whole family:

```bash
make new-key
```

It asks for a new password, of at least 16 characters, and leaves two halves:

- **The private one** is the file `~/.config/capikit/release.key`, closed with that password. It never goes to GitHub. `CAPIKIT_RELEASE_KEY` can name another file.
- **The public one** goes in the installer and in the program, which check the releases with it. It is not a secret: commit both files.

Then keep a copy of the private file and its password outside of this computer, for example in a password manager. To sign on another computer, put the copy in the same place there.

Without the file or without its password, nothing more can be signed, and nobody can get them back. What is installed goes on working, but only takes releases of the key that it knows. In that case, move the old file away, run `make new-key` again, put the public half of the lost key in `former`, in `tools/modules/main.go`, publish a release and tell people to install capiops once more with the line of the README.

## Publishing the modules

They have nothing to do with the version of capiops. When a change in `modules/` gets to `main`, GitHub builds the new versions and puts their files in a release named `modules-1`, `modules-2` and so on, that is never the latest one. A file there is never replaced. Nobody sees it yet: `cops` only takes what is in the signed list. Its owner then runs:

```bash
make sign-modules
```

It builds the same files, compares them, shows what changes in the list, asks for the password of the key and publishes the list and `capiops-modules.tar.gz` in the release `modules`. The key is the one of the releases, but what is signed says what it is for and when: a list never works as a release, nor an old list in the place of a new one.
