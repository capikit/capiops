# Editor

capiops helps your editor to write the files of the project: `hosts.yaml`, `config.yaml`, the tasks and the modules.

The answers come from the program itself, with the same code that runs the tasks. So the editor always knows exactly the version that you have installed.

## Neovim with LazyVim

Run this once and open Neovim again:

```bash
cops lsp nvim > ~/.config/nvim/lua/plugins/capiops.lua
```

| I want to | How |
|---|---|
| See the errors | They show up in the line while you type |
| Complete | It shows up by itself, or with `Ctrl+Space` |
| Know what an option, a variable or a host is | `K` with the cursor on it |
| Go to the module, the file or the host | `gd` |

Typing `core.` shows only the built-in modules, and `module.` only the ones of your project. One that is disabled, or an [official one](../tasks/official.md) that is not installed, is marked as a mistake, with the command that solves it. For that the editor uses the last list that `cops module` saw, and never the internet.

It knows your project: hosts, groups, modules, files in `files/`, variables and the names of the secrets. The values in the vault are never shown.

Inside a capiops project, this setup turns off the general YAML server, which takes these tasks for Ansible ones, and the ready snippets for Kubernetes. Outside of it, nothing changes.

Neovim recognizes a project by the directory `.capiops`, or by the pair `hosts.yaml` and `config.yaml`.

## Other editors

Any editor that speaks LSP will do. Set the command `cops lsp` for YAML files.

## Open it from the terminal

```bash
cops task edit site
```

It opens a copy in the editor of the variable `EDITOR`, and only replaces the file when you save and close. `task create`, `host edit` and `config edit` work the same way.

## Without an editor

The same mistakes, in the terminal:

```bash
cops lint
```

It reads every file of the project, or only the ones that you say, as in `cops lint tasks/site.yaml`, without connecting to anything, and ends with an error if it finds a problem. It is also good to run before a commit: with `--strict`, a warning counts as an error too.

### The rules

Most mistakes would stop the task, and have no name. The ones below would run and still be a surprise. The name comes at the end of the message, and the editor and the web interface show the same:

| Rule | What it finds |
|---|---|
| `script` | A `run` that the shell cannot read, like an `if` without its `fi`. It is an error, and the others are warnings |
| `pipe` | A program before a `\|` whose failure nobody would see, as in `pg_dump app \| gzip > app.gz`. With `set -o pipefail` in the first line of the script, the step fails too. A script with `read_only` or `save_as` is left out |
| `secret-file` | A file with a password of the vault that every user of the host can read |
| `writable` | A file or directory that every user of the host can change, like `mode: "0777"` |
| `unused` | A variable of the task that nothing in it uses |

A project that does not want one of them says so in its `config.yaml`:

```yaml
lint_ignore: [pipe, unused]
```
