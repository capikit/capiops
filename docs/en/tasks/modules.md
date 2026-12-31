# Your own modules

To use the same steps in several tasks, you do not need a module: [a task can use another one](tasks.md#a-task-inside-another).

A module of yours is a program, in any language. It is for when something has to be thought about before changing the host, and the [ones that come ready](builtin.md) are not enough. It is a directory in `modules/`, with a `module.yaml` and the program. This one makes sure that a file has a line:

```yaml
# modules/setting/module.yaml
module: setting
description: Makes sure that a file has a setting
params:
  file: { required: true }
  line: { required: true }
run: setting.sh
check: true
```

```bash
#!/bin/bash
# modules/setting/setting.sh
answer() { echo "{\"jsonrpc\":\"2.0\",\"id\":1,\"result\":{\"changed\":$1,\"message\":\"$2\"}}"; }

if grep -qxF -- "$line" "$file" 2>/dev/null; then
  answer false "already there"
  exit
fi
if ! grep -q '"check":true'; then
  echo "$line" >> "$file" || exit
fi
answer true "new line"
```

```yaml
# tasks/example-setting.yaml
- name: example-setting
  hosts: web
  sudo: true
  steps:
    - name: name of the database
      module.setting:
        file: /etc/hosts
        line: "10.0.0.5 db"
```

A step uses it as `module.` and the name of its directory: `module.setting:`. In `module.yaml` goes only the name, without `module.`. It can even be the name of a [built-in one](builtin.md): `module.file:` is yours, and `file:` is the one of capiops.

The program runs **on the host**. It is gone from there when it ends, or some time later when it is [compiled](module-spec.md#the-program).

This guide has what most modules need. [The protocol](module-spec.md) has every detail, and how to make an SDK for another language.

### What it gets

- Each parameter, as an environment variable (`$file`). The [variables of the host](../projects/hosts.md#variables) too, and what is [known about it](tasks.md#about-the-host), with `_` in place of the dot: `$host_name`, `$host_os`. What is of the task, like its `vars` and a `save_as`, has to be given in a parameter: `file: ${{ path }}`.
- One line on stdin, in [JSON-RPC](https://www.jsonrpc.org/specification):

```json
{"jsonrpc":"2.0","id":1,"method":"run","params":{"check":false,"params":{"file":"/etc/hosts","line":"10.0.0.5 db"}}}
```

The values of the parameters are text. A list or a group arrives as JSON.

### What it answers

One line on stdout. `changed` says whether it changed something; `message` is shown next to the step:

```json
{"jsonrpc":"2.0","id":1,"result":{"changed":true,"message":"new line"}}
```

If it went wrong:

```json
{"jsonrpc":"2.0","id":1,"error":{"code":1,"message":"the file does not exist"}}
```

Everything that is not a message like these becomes the output of the step, so use `echo` and `print` freely. An exit code other than zero is also a failure.

### `--check`

Without `check: true` in `module.yaml`, the program does not even run in `--check`. Only write `check: true` if it looks at the `check` that it gets and, when that is `true`, **changes nothing**.

### The kind of each option

In `params`, each option can say more, and capiops refuses what is wrong before anything runs. The editor and the web interface offer it too.

| In the option | What it does |
|---|---|
| `description` | What it is for |
| `required: true` | Whoever uses the module must give it |
| `default` | The value when none is given |
| `type` | `text`, which is the normal, `number`, `bool` (`true` or `false`), `size` (like `4GB`), `list` or `map` |
| `values` | The only ones that it takes, like `[present, absent]` |

The program still gets text: `4GB` arrives as `4GB`.

### Give something back

A module can give values to the next steps, with [`save_as`](tasks.md#save_as). In `module.yaml`, `returns` has the name of each one and what it is. In the answer, they go in `data`:

```json
{"jsonrpc":"2.0","id":1,"result":{"changed":true,"message":"wrote index","data":{"path":"/srv/site/index.html"}}}
```

With `save_as: page`, the next steps have `${{ saved.page.path }}`. A value can also be a number, a list or a group. In `--check`, what the module would change is not known yet, and the steps that need it say so.

### Say what it is doing

For something that takes a while, write a line like this before the answer, as many times as you want. Who is watching sees it next to the step, and it is not kept. `percent` is optional:

```json
{"jsonrpc":"2.0","method":"progress","params":{"message":"downloading","percent":40}}
```

### Parts

A module can look after more than one thing, with one program. Each thing is a part, in `parts`, and a step uses it as `module.`, the module and the part: `module.site.page:`. The `params` outside of the parts are of all of them. This one is for a site of plain files:

```yaml
# modules/site/module.yaml
module: site
description: Looks after a site of plain files
params:
  root: { default: /srv/site, description: Where the site is }
parts:
  folder:
    description: The folder of the site
    params:
      state: { values: [present, absent], default: present }
  page:
    description: One page
    params:
      name: { required: true }
      text: { required: true }
    returns:
      path: The file of the page
run: site.sh
check: true
```

```bash
#!/bin/bash
# modules/site/site.sh
answer() { echo "{\"jsonrpc\":\"2.0\",\"id\":1,\"result\":{\"changed\":$1,\"message\":\"$2\",\"data\":{\"path\":\"$3\"}}}"; }
change() { [ -n "$check" ] || "$@"; }
check=$(grep -o '"check":true')

case "$CAPIOPS_PART" in
folder)
  now=absent; [ -d "$root" ] && now=present
  [ "$now" = "$state" ] && { answer false "" "$root"; exit; }
  if [ "$state" = present ]; then change mkdir -p "$root" || exit; else change rmdir "$root" || exit; fi
  answer true "the folder is $state" "$root"
  ;;
page)
  file="$root/$name.html"
  [ "$(cat "$file" 2>/dev/null)" = "$text" ] && { answer false "" "$file"; exit; }
  write() { echo "$text" > "$file"; }
  change write || exit
  answer true "wrote $name" "$file"
  ;;
esac
```

```yaml
# tasks/example-site.yaml
- name: example-site
  hosts: web
  sudo: true
  steps:
    - name: the folder
      module.site.folder:
        state: present
    - name: first page
      module.site.page:
        name: index
        text: Hello
      save_as: page
    - name: where it is
      run: ls -l ${{ saved.page.path }}
```

- The part arrives in `$CAPIOPS_PART` and, in the request, in `part`, next to `check`.
- There is only one level: `module.site.page:`, and nothing after it.
- They are installed, updated and disabled together, because they are one module. `cops module show site` lists them, and `cops module show site.page` has the options of one.
- Most modules do not need parts. Without `parts`, nothing changes.

### In Python

```python
#!/usr/bin/env python3
import json, sys

request = json.load(sys.stdin)
params = request["params"]["params"]

print("this shows up in the output of the step")
print(json.dumps({"jsonrpc": "2.0", "id": 1, "result": {"changed": False, "message": "all good"}}))
```

The host must have Python. Many do not: check with `cops exec all -- python3 --version`.

### In Go, Rust and other compiled languages

They need nothing on the host. With `run: mine`, put a file for each kind of processor: `mine-amd64` and `mine-arm64`. In Go:

```bash
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o modules/x/mine-amd64 .
```

### From other directories

To use the same module in many projects, without copying it, `module_dirs` has more directories, besides `modules/`:

```yaml
# config.yaml
module_dirs:
  - ~/shared/modules
```

A step uses them by the name, like the others. If a name is in two places, it is an error and capiops says where they are. `cops module disable` is only for this project, and `cops module delete` does not delete them, because another project can be using them.
