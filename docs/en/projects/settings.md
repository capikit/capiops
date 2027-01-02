# Settings

capiops works without any configuration. When you want something different, like more hosts at the same time or another port for the web interface, you change a setting.

## Change a setting

In the terminal, say the name of the setting and the new value:

```bash
cops config edit forks 20
```

In the browser, use **Settings**. The settings of a project are in the menu of the project. The new value counts **right away**, also in a web interface that is already open, and even when you change its address.

These are the commands:

| Command | What it does |
|---|---|
| `cops config list` | Shows the settings and the values in use |
| `cops config edit NAME VALUE` | Changes one setting. The rest of the file and its comments stay as they are |
| `cops config edit domain NAME` | In a server, [its name](../server/server.md#a-name-without-the-warning) |
| `cops config edit sign_in` | In a server, [the login of a company](../server/sign-in.md#the-login-of-a-company) |
| `cops config edit` | Opens the file of the project in your editor, and saves it only if it has no mistakes |
| `cops config reset NAME` | Puts a setting back to its default |

## Where the settings are

There are two files called `config.yaml`. The command knows in which one each setting goes, so you only need this if you want to edit them yourself.

**For all projects**, in `~/.config/capiops`. This file is created the first time that you change one of its settings:

| Setting | What it controls |
|---|---|
| `listen` | Where the [web interface](../interfaces/web.md) opens |
| `log_level` | How much appears in [the log](#the-log) |
| `vault_minutes` | How long the [vault](vault.md#how-long-it-stays-open) stays open |
| `audit_days` | How many days the [audit](../server/audit.md) keeps, at least 30 |
| `agents` | In a server, the most that an AI agent can do |
| `run_here` | In a server, whether a task can run on the server itself, with `hosts: here` |

**For one project**, in its directory:

| Setting | What it controls |
|---|---|
| `forks` | How many hosts work at the same time |
| `keep_runs` | How many executions stay in the history |
| `approval` | Which hosts wait for an [approval](../server/approvals.md) before something runs on them |
| `ssh_config` | Another file to use instead of `~/.ssh/config` |
| `ssh_seconds` | How long a connection stays open for the next command |
| `keep_helper` | Whether the [small program of capiops](../internals.md#the-helper-that-stays) stays in the hosts, to make the next execution faster |
| `lint_ignore` | Which warnings `cops lint` does not show |
| `task_dirs`, `host_dirs`, `module_dirs` | [Directories shared](#share-directories-between-projects) with other projects |

Each file has all of its settings, with an explanation and the default value. They start as comments, with `#` in front, and a setting that is a comment uses its default.

If you save a file with a mistake, capiops warns you and keeps using the previous settings. You can also use the terminal and the browser at the same time, because one waits for the other to finish writing.

## Share directories between projects

Three settings add directories to the ones that a project already has:

| Setting | What the directories have |
|---|---|
| `task_dirs` | [Tasks](../tasks/tasks.md#tasks-from-other-directories) |
| `host_dirs` | [Hosts](hosts.md#more-files) |
| `module_dirs` | [Modules](../tasks/modules.md#from-other-directories) |

If there is more than one directory, separate them with commas:

```bash
cops config edit task_dirs "~/shared/tasks, /srv/team/tasks"
```

## The log

The log shows the executions that start and what goes wrong. The web interface writes it in the terminal where you opened it, and [a server](../server/server.md) writes it in its own log.

If you are looking for a problem, `debug` also shows each request:

```bash
cops config edit log_level debug
```

The default is `info`. To see less, use `warn` or `error`. The changes that go to the audit appear at any level, and passwords, codes and keys never appear.

## When a setting is in more than one place

capiops uses the first value that it finds, in this order:

1. The option of the command, like `--listen` or `--forks`.
2. The environment variable, which is the name of the setting in capital letters after `CAPIOPS_`, like `CAPIOPS_FORKS`. In a list, separate the values with commas.
3. The file `config.yaml`.
4. The default.

## What is not in these files

Passwords do not go in `config.yaml`: keep them in the [vault](vault.md). The logins that you made to [servers](../server/server.md) of capiops are in another file, `~/.config/capiops/ctl.yaml`.
