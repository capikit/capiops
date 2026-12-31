# Settings

The options live in two files called `config.yaml`, and capiops knows which one each option goes to:

- **In `~/.config/capiops`, for all projects:** where the [web interface](../interfaces/web.md) opens, the log, and how long the vault stays open.
- **In the directory of a project, only for it:** how many hosts at the same time, how much history stays, which hosts wait for an [approval](../server/approvals.md), the SSH settings, what [stays in the hosts](../internals.md#the-helper-that-stays), and more places with tasks.

Every option is in them, explained and commented out: while they are like that, the defaults are used. The first one is created when you change something.

To change one:

```bash
cops config edit forks 20
```

| Command | What it does |
|---|---|
| `cops config list` | Lists the settings in use |
| `cops config edit NAME VALUE` | Changes one option. The rest of the file and the comments stay as they are |
| `cops config edit` | Opens the file of the project in your editor and only saves it if it is right |
| `cops config reset NAME` | Goes back to the default |

You can also change them in **Settings**, in the web interface (the one of a project is in its menu), or by editing the file directly. What is open uses the new value **right away**, even when the address changes. If the file has a mistake, it warns you and keeps the previous settings.

The terminal and the web interface can change the file at the same time: one waits for the other, and nobody reads half a file.

## A list

Three options are lists of directories to share between projects, besides the ones of the project: `task_dirs`, with [tasks](../tasks/tasks.md#tasks-from-other-directories), `host_dirs`, with [hosts](hosts.md#more-files), and `module_dirs`, with [modules](../tasks/modules.md#from-other-directories). In the command and in the environment variable, separate them with commas:

```bash
cops config edit task_dirs "~/shared/tasks, /srv/team/tasks"
```

## The log

The web interface tells in its terminal, and [a server](../server/server.md) in its log, the executions that start and what goes wrong. With `log_level` you choose how much: `debug` also shows each request, and `warn` and `error` show less. No token or password goes there. Each change of the [audit](../server/audit.md) is there with any level.

```bash
cops config edit log_level debug
```

## What wins

From the strongest to the weakest:

1. The option of the command, like `--listen` or `--forks`.
2. The environment variable, like `CAPIOPS_FORKS`.
3. `config.yaml`.
4. The default.

The logins to [servers](../server/server.md) are not here: they are in `ctl.yaml`, in `~/.config/capiops`.

Passwords do not go in `config.yaml`. Their place is the [vault](vault.md).
