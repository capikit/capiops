# Audit

The audit is the record of who changed what in capiops, when and from where. It writes itself, in the same way for the terminal, the browser, the [API](../internals.md) and an [AI agent](../interfaces/ai.md).

```bash
cops audit list
```

In the browser, it is the page **Audit**. It also works on your own computer, where everything is yours.

| I want to | Command |
|---|---|
| Only one project | `cops audit list --project shop` |
| Only one person | `--user maria`, or `--user owner` |
| Only from a time on | `--since 7d`, `--since 12h` or `--since 2026-12-01` |
| Only until a time | `--until 2026-12-31`. The day counts whole |
| More lines than the last 20 | `--limit 200`, up to 500 |
| The data, for another program | `-o json` |

## What is in it

- **People:** users, what each one can do, before and after, new tokens and keys, and each terminal or AI agent that somebody let in.
- **Passwords:** the vault, the master password and the names of what is saved there. Never a value, a key or a token.
- **Projects:** new ones, hosts and the identities that were trusted, schedules, and an execution that was stopped.
- **Approvals:** what was [asked, approved, refused and taken back](approvals.md), and when the protected hosts change. One that nobody answered in time is only in `cops approval list`.
- **Files:** the name, and the fingerprint of the version before and after. Not the text.
- **Modules:** each one installed, updated, disabled, enabled or deleted, with its version.
- **Settings:** the value before and after.
- **Backups:** each one that was made or restored.

What only reads is not there, nor signing in with a browser. What ran on the hosts is in the history: `cops execution list`.

## Which version ran

Each execution keeps the fingerprint of the files that it was made of: the tasks, and [your own modules](../tasks/modules.md). It is the same one of the audit, so you find who wrote that version:

```bash
cops execution show 12
cops audit list --project shop
sha256sum tasks/site.yaml
```

The first two show only its start, and `-o json` shows it whole. `hosts.yaml`, the variables and the files that the task sends are not in it.

## Who sees it

The owner and the admins of all projects see everything. An admin of one project sees only what is of that project. The others see nothing.

Nobody can change or delete a line, not even the owner. The old ones go away by themselves after one year. To keep them for longer, or for less, from 30 days on:

```bash
cops config edit audit_days 730
```

## Where it came from

The address is the one of the connection. Behind a proxy, it is the address of the proxy: what the proxy says about the person could be invented by anybody. An AI agent is marked when it uses the MCP of capiops.

## When it cannot be written

- **Users, keys and the master password:** nothing changes. A backup is not given, and an AI agent does not come in.
- **The rest,** like a file or a setting: the change was already made, and it stays. The answer is an error that says so, `not_recorded`, and the line goes to the log of capiops.

## What it does not prove

- A file that somebody edits **directly on the server** is not in the audit. Only the fingerprint of the next execution changes.
- Who is root on the server can change the database. So can an admin, if the server is also one of the hosts of a project.

For a proof, send the log to another computer, where these people have no access. Each change is also a line there, `msg=change`, with any `log_level`:

```bash
sudo cops server logs
```

What you do in the terminal of the server itself, like `sudo cops server link`, is in the audit but not in this log.

## In a backup

The [backup](../projects/backup.md) of everything has the audit. It comes back only where capiops was not used yet, with the users that it is about. A backup of one project does not have it.
