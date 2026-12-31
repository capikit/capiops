# Editor

capiops can help your editor while you write the files of a project: `hosts.yaml`, `config.yaml`, the tasks and the modules. The editor completes names, explains options and shows mistakes before you run anything.

## Set up Neovim with LazyVim

Run this once, and open Neovim again:

```bash
cops lsp nvim > ~/.config/nvim/lua/plugins/capiops.lua
```

Then open any file of a project:

| I want to | How |
|---|---|
| See the mistakes | They show up in the line while you type |
| Complete a name | The list opens by itself, or with `Ctrl+Space` |
| Know what an option, a variable or a host is | Press `K` with the cursor on it |
| Go to a module, a file or a host | Press `gd` with the cursor on it |

If nothing happens, check that you are inside a project. Neovim recognizes one by the directory `.capiops`, or by having `hosts.yaml` and `config.yaml` together.

<details>
<summary><b>What this changes in Neovim</b></summary>

Inside a capiops project, it turns off the general YAML server, which takes the tasks for files of another tool, and the ready YAML snippets, which are not for these files. In all other places, nothing changes.

</details>

## Set up another editor

Any editor that supports LSP (Language Server Protocol) will do. Set `cops lsp` as the command for YAML files. The editor starts it by itself.

## What it completes and checks

It knows your hosts, groups, modules and variables, the files in `files/` and the names of the secrets. The values in the vault are never shown.

To see only some of the modules, type the start of the name: `core.` shows the ones that come with capiops, and `module.` shows the ones of your project.

A module that is disabled is marked as a mistake, and so is an [official one](../tasks/official.md) that is not installed. The message has the command that solves it. The editor never goes to the internet for this: it uses the last list that `cops module` got.

The answers come from the same program that runs the tasks, so they are always right for the version that you have installed.

## Open a file from the terminal

```bash
cops task edit site
```

This opens a copy of the file in the editor of the variable `EDITOR`. The real file only changes when you save and close. `cops task create`, `cops host edit` and `cops config edit` work in the same way.

## Look for mistakes without an editor

```bash
cops lint
```

It reads all the files of the project, without connecting to any host, and shows the same mistakes that the editor would. If it finds one, it ends with an error, so it is also useful in a script.

| I want to | Command |
|---|---|
| Check only one file | `cops lint tasks/site.yaml` |
| Fail on warnings too, for example before a commit | `cops lint --strict` |

### The rules

Most mistakes would stop the task. The rules below find something else: a task that would run, but with a result that you may not expect. The name of the rule is at the end of the message, in the terminal, in the editor and in the web interface.

| Rule | What it finds |
|---|---|
| `script` | A `run` that the shell cannot read, like an `if` without its `fi`. This one is an error, and the others are warnings |
| `pipe` | A program before a `\|` that could fail without anybody noticing, as in `pg_dump app \| gzip > app.gz`. Put `set -o pipefail` in the first line of the script, and the step fails too. Scripts with `read_only` or `save_as` are not checked |
| `secret-file` | A file with a password of the vault that every user of the host can read |
| `writable` | A file or directory that every user of the host can change, like `mode: "0777"` |
| `unused` | A variable of the task that the task never uses |

If one of them does not make sense in your project, turn it off in `config.yaml`:

```yaml
lint_ignore: [pipe, unused]
```
