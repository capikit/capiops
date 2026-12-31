# Audit

The audit shows who changed what in capiops, when and from where. Use it when something is different and you want to know who changed it. There is nothing to turn on: every change is recorded, from the terminal, the browser, the [API](../internals.md) or an [AI agent](../interfaces/ai.md).

```bash
cops audit list
```

The newest changes come first:

```
WHEN              WHO        FROM        PROJECT  WHAT               CHANGE
2026-12-30 14:10  ana        192.0.2.50  shop     config edit forks  7 → 8
2026-12-30 14:02  ana        192.0.2.50           user create maria  shop: viewer
```

In the browser, it is the page **Audit**. It also works on your own computer, where every change is yours.

The audit is about capiops itself. To see what ran on the hosts, use the history: `cops execution list`.

## Find a change

You can use more than one of these options together:

| I want to see | Option |
|---|---|
| Only one project | `--project shop` |
| Only one person | `--user maria`, or `--user owner` |
| Only from a time on | `--since 7d`, `--since 12h` or `--since 2026-12-01` |
| Only until a time | `--until 2026-12-31`. The whole day counts |
| More than the last 20 lines | `--limit 200`, up to 500 |
| The data, for another program | `-o json` |

## What is recorded

| About | What you find |
|---|---|
| People | Who registered the server, new users, what each one could do before and after, invitations, changes of password, new keys, and each terminal or AI agent that somebody let in |
| Sign-ins | Who signed in with a browser, and who tried with a wrong password or code. Many tries in a row are written only in part |
| The vault | What was created, changed or deleted, by its name, and which parts changed. Also when a private key was opened or closed to the tasks, when a credential was tried, and changes of the master password. Never a value, a password, a code or a key |
| Projects | New projects and hosts, the identities of hosts that somebody trusted, schedules, and executions that somebody stopped |
| Approvals | What was [asked, approved, refused and taken back](approvals.md), and changes in the protected hosts. A request that nobody answered in time is only in `cops approval list` |
| Files | The name, and the fingerprint of the file before and after, but not the text |
| Modules | Each one installed, updated, disabled, enabled or deleted, with its version |
| Settings | The value before and after |
| Backups | Each one that was made or restored |

What only reads is not recorded.

A change in the [vault](../projects/vault.md) looks like this:

```
WHAT                    CHANGE
vault set production    new, ssh_key
vault set production    changed: private_key (generated)
vault allow production  the tasks cannot use the private key → the tasks can use the private key
```

Who **used** a secret is not here, but in the history: `cops execution show 12` says the names of the ones that the execution used.

## Who can see it

The owner and the admins of all projects see everything. An admin of one project sees only what is of that project, and the other people see nothing.

Nobody can change or delete a line in capiops, not even the owner. The lines are deleted by themselves after one year. To choose another time, from 30 days on:

```bash
cops config edit audit_days 730
```

## Find who wrote the version that ran

A fingerprint is a short code that changes when the text of a file changes. Each execution keeps the fingerprints of its tasks and of [your own modules](../tasks/modules.md), and the audit has the same ones. So you can compare them:

```bash
cops execution show 12
cops audit list --project shop
sha256sum tasks/site.yaml
```

The first command shows what ran, the second shows who saved that version, and the third gives the fingerprint of a file that you have. The first two show only the start of the code, and `-o json` shows all of it.

The fingerprints do not cover `hosts.yaml`, the variables and the files that the task sends.

## How far you can trust it

The audit is enough to understand what happened, but it is not a proof against somebody who controls the server:

- **A file edited directly on the server** is not in the audit. You only see that the fingerprint of the next execution is another one.
- **Whoever is root on the server** can change the database. So can an admin, if the server is also one of the hosts of a project.
- **The address is the one of the connection.** If there is a proxy in front of the server, you see the address of the proxy, because what it says about the person could be made up.
- **An AI agent is marked as one** only when it uses the MCP of capiops, and not when it uses the terminal of a person.

If you need a proof, send the log to another computer, where these people have no access. Each change is also a line there, with `msg=change`, whatever the `log_level` is:

```bash
sudo cops server logs
```

What you do in the terminal of the server itself, like `sudo cops server setup`, is in the audit but not in this log.

## If a change cannot be recorded

This can happen, for example, with a full disk. What capiops does depends on the change:

- **Users, keys and the master password** are not changed. A backup is not given, and an AI agent does not come in.
- **The rest**, like a file or a setting, was already changed and stays that way. The answer is the error `not_recorded`, which says so, and the line goes to the log of capiops.

## In a backup

The [backup](../projects/backup.md) of everything has the audit, and the one of a single project does not. When you restore it, the audit comes back only if capiops was not used there yet, together with the users.
