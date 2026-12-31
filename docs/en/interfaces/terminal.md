# In the terminal

Every command writes its answer in the format that you choose, with `-o`:

```bash
cops host list -o json
cops exec all -o text -- uptime
cops run site -o yaml > result.yaml
```

| Format | What it is |
|---|---|
| `pretty` | Colours, frames and a summary, for you to read. The usual one in a terminal |
| `text` | Plain columns, one line for each thing. The usual one in a pipe or in a file |
| `json` | All the data, for another program |
| `yaml` | The same data as `json`, easier to read |
| `jsonpath='...'` | Only the part that you ask for, one in each line |

In `cops exec`, `-o` comes before the `--`: what is after it goes to the host.

What changes something answers too, always with `kind`, `name` and `result`, which is one or two words, like `created`, `deleted` or `unchanged`:

```bash
cops host create web1 192.0.2.10 --yes -o json
cops vault set db_password -o jsonpath='$.result' < password.txt
```

Only a few do not take `-o`: the ones that stay open, like `cops ui` and `cops ssh`, the ones of the computer of a server (`cops server`), the ones that show a new key, and `cops approval approve`, which is only for a person.

## With grep and awk

You do not have to choose anything: in a pipe the text is already plain. Each line starts with the name, and all that went wrong says `failed`:

```bash
cops run site | grep failed
cops host list | awk 'NR>1 {print $1}'
```

Errors of `cops` itself, its warnings, what it is doing and the questions for a password, are not in this text: they go to the error output.

## Only a part

`jsonpath` takes out only what you want, without another program. Texts come without quotes:

```bash
cops host list -o jsonpath='$[*].name'
cops exec all -o jsonpath='$.results[*].result.output' -- hostname
cops execution list -o jsonpath='$[?@.state=="running"].id'
```

`$` is all the data, `[*]` is each one of a list, and `[?...]` chooses some. To find the names, look at the same command with `-o json`: they are the ones of the [API](../internals.md). It also takes the way of `kubectl`, like `jsonpath='{[*].name}'`.

## In a script

`cops run` and `cops exec` end with an error when a host fails, in any format. With `json`, `yaml` and `jsonpath`, everything comes at once, when it ends. The values of the vault, and your keys, are never in the data. What a command answered is, so take care with where you keep it.
