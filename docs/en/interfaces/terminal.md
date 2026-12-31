# In the terminal

Everything in capiops can be done with the command `cops`. This page has the list of commands, and shows how to get their answers in a format that a script or another program can read.

## All the commands

You do not need to remember the names. If you leave one out, as in `cops run`, a list opens for you to choose from. Every command also explains itself with `--help`.

### Run something on the hosts

| I want to | Command |
|---|---|
| Run a command now | `cops exec web -- df -h` |
| Get into a host | `cops ssh web1` |
| See what a task would change | `cops run site --check` |
| Apply a task | `cops run site` |
| Apply it only on some hosts | `cops run site --on web1,web2` |
| Run it again only where it failed | `cops run site --failed` |
| See the output of each step | `cops run site -v` |
| See what is done behind each step | `cops run site -vv` |
| See what has run, or is running | `cops execution list` |
| Follow or review an execution | `cops execution show 12` (without a number, the last one) |
| Stop an execution | `Ctrl+C`, or `cops execution stop 12` from another terminal |

### Change the project

| I want to | Command |
|---|---|
| List the hosts and the tasks | `cops host list` and `cops task list` |
| Add a host | `cops host create web1 192.0.2.10 --user root` |
| Start a task in my editor | `cops task create site` |
| Start it from a ready one | `cops template list` and `cops task create shop --from nginx` |
| Change a task, or the hosts | `cops task edit site` and `cops host edit` |
| See the options of a module | `cops module show copy` |
| Look for mistakes in the files | `cops lint` |
| Save a password | `cops vault set db_password` |
| Open the vault for a while | `cops vault open` |

### Look after everything else

| I want to | Command |
|---|---|
| See where everything is | `cops status` |
| Create a project, or see all of them | `cops init shop` and `cops project list` |
| Change to another project | Go into its directory, or add `--project shop` to any command |
| Save all projects in one file | `cops backup` |
| Change a setting | `cops config edit forks 20` |
| Give an answer to another program | `cops host list -o json` |
| Use the browser | `cops ui` |
| Connect an AI agent | `cops mcp`, which [the agent starts](ai.md) |
| Use the capiops of [a server](../server/server.md) | `cops login 192.0.2.10:7070` |

### How they are named

Most commands say **the part of the project and what to do with it**, like `cops task list`. The verbs are always the same: `list`, `show`, `create`, `edit` and `delete`. A command about the whole project has only one word, like `run` or `lint`.

The plural and `ls` work too, so `hosts ls` is the same as `cops host list`.

## Choose the format of the answer

In a terminal, the answer comes with colors and frames, to be read by a person. When you send it to a file or to another program, it becomes plain text. To choose another format, use `-o`:

```bash
cops host list -o json
cops exec all -o text -- uptime
cops run site -o yaml > result.yaml
```

| Format | What it is |
|---|---|
| `pretty` | Colors, frames and a summary. It is the usual one in a terminal |
| `text` | Plain columns, with one line for each thing. It is the usual one in a pipe or in a file |
| `json` | All the data, for another program |
| `yaml` | The same data as `json`, easier to read |
| `jsonpath='...'` | Only the part that you ask for, with one value in each line |

In `cops exec`, write `-o` before the `--`, because everything after it is part of the command that goes to the host.

## Filter with grep and awk

In a pipe the text is already plain, so you do not need any option. Each line starts with the name, and everything that went wrong has the word `failed`:

```bash
cops run site | grep failed
cops host list | awk 'NR>1 {print $1}'
```

Only the answer goes through the pipe. The errors and warnings of `cops`, its progress and the questions for a password go to the error output (stderr), so they do not get mixed with it.

## Take only one part of the data

With `jsonpath` you take only the values that you want, without installing another program. Texts come without quotes:

```bash
cops host list -o jsonpath='$[*].name'
cops exec all -o jsonpath='$.results[*].result.output' -- hostname
cops execution list -o jsonpath='$[?@.state=="running"].id'
```

| Part | What it means |
|---|---|
| `$` | All the data |
| `[*]` | Each item of a list |
| `[?...]` | Only the items that match a condition |

To find the names of the fields, run the same command with `-o json`. They are the same as in the [API](../internals.md). The form with braces and without the `$` works too, as in `jsonpath='{[*].name}'`.

## Use it in a script

`cops run` and `cops exec` end with an error when a host fails, whatever the format, so the script can stop there. In a script, `cops` does not open lists to choose from.

With `json`, `yaml` and `jsonpath`, the whole answer comes at once, when the command ends.

Commands that change something also answer with data. It always has `kind`, `name` and `result`, and the result is one or two words, like `created`, `deleted` or `unchanged`:

```bash
cops host create web1 192.0.2.10 --yes -o json
cops vault set db_password -o jsonpath='$.result' < password.txt
```

In the first example, `--yes` trusts the server without anybody comparing its identity. Use it only for a server that you have just created, or in a network that you trust.

**Be careful where you save these answers.** The values of the vault and your access keys are never in them, but what a command wrote on the host is, and that can have something private.

<details>
<summary><b>The commands that do not take <code>-o</code></b></summary>

- The ones that stay open or talk to another program: `cops ui`, `cops ssh`, `cops mcp`, `cops lsp` and `cops completion`.
- The ones used in the computer of the server itself: `cops server`.
- The ones that show a new key or code: `cops key create`, `cops user create` and `cops user invite`.
- `cops approval approve`, because only a person can approve.

</details>
