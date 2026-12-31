# Your own modules

A module is what a step uses to do something, like `file` or `package`. When none of the ones that exist does what you need, you can write your own, in any language.

First see if there is a shorter way:

- To repeat the same steps in several tasks, [use a task inside another](tasks.md#a-task-inside-another).
- To do something common, look at the [built-in modules](builtin.md) and at the [official ones](official.md), which you install when you need them.

A module of your own is worth it when something has to be checked or decided on the host before it is changed.

## Your first module

This module makes sure that a file has a certain line. A module is a directory in `modules/`, with two files.

**1. Describe the module** in `module.yaml`: its name, its options and which program to run.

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

**2. Write the program.** This one is a shell script. Each option arrives as a variable, like `$file` and `$line`:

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

First it looks: if the line is already there, it answers that nothing changed, and ends. If not, it writes the line and answers that it changed something. With `--check`, it gives the same answer without writing.

**3. Use it in a task**, with `module.` and the name of the directory:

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

Then see what it would do, with `cops run example-setting --check`.

In `module.yaml` goes only the name, without `module.`. It can even be the same as a built-in one, because `module.file:` is yours and `file:` is the one of capiops.

The program runs **on the host**, and not on your computer. It is deleted from there when it ends. A [compiled one](module-spec.md#the-program) can stay for some time, so that it does not have to be sent again.

This guide has what most modules need. For every detail, or to make an SDK for another language, see [the protocol](module-spec.md).

## What it gets

The program gets its options in two ways. Use the one that is easier in your language.

**As environment variables**, which is the easiest way in a script. Besides the options, there are the [variables of the host](../projects/hosts.md#variables) and what is [known about it](tasks.md#about-the-host), with `_` in place of the dot: `$host_name`, `$host_os`.

**As JSON**, in one line on stdin. The format is [JSON-RPC](https://www.jsonrpc.org/specification), a simple standard for requests and answers:

```json
{"jsonrpc":"2.0","id":1,"method":"run","params":{"check":false,"params":{"file":"/etc/hosts","line":"10.0.0.5 db"}}}
```

In both, the value of an option is always a text. A list or a group arrives as JSON.

The module does not see what is of the task, like its `vars` or what a step kept with `save_as`. Give it in an option: `file: ${{ path }}`.

## What it answers

When it ends, the program writes one line on stdout. `changed` says whether it changed something, and `message` shows up next to the step:

```json
{"jsonrpc":"2.0","id":1,"result":{"changed":true,"message":"new line"}}
```

If something went wrong, it answers with an error:

```json
{"jsonrpc":"2.0","id":1,"error":{"code":1,"message":"the file does not exist"}}
```

The step also fails if the program ends with an exit code other than zero.

You can use `echo` and `print` freely, because everything that is not a message like these becomes the output of the step.

## `--check`

With `cops run --check`, nothing can change on the host. So capiops only runs your program if you write `check: true` in `module.yaml`.

Write it only if the program looks at the `check` that arrives in the request and, when it is `true`, **changes nothing**. If you write it and the program does not look, a `--check` will change your servers.

## The kind of each option

In `params`, you can say more about each option. capiops then refuses a wrong value before anything runs, and the editor and the web interface offer the option to who writes a task.

| In the option | What it does |
|---|---|
| `description` | Says what it is for |
| `required: true` | Whoever uses the module must give it |
| `default` | The value when none is given |
| `type` | The kind of value: `text`, if you write nothing, `number`, `bool` (`true` or `false`), `size` (like `4GB`), `list` or `map` |
| `values` | The only values that it takes, like `[present, absent]` |

The type is only for checking. The program still gets a text: `4GB` arrives as `4GB`.

## Give something back

A module can give values to the next steps, like the path of a file that it created. In `module.yaml`, put in `returns` the name of each value and what it is. In the answer, the values go in `data`:

```json
{"jsonrpc":"2.0","id":1,"result":{"changed":true,"message":"wrote index","data":{"path":"/srv/site/index.html"}}}
```

The task keeps them with [`save_as`](tasks.md#save_as). With `save_as: page`, the next steps use `${{ saved.page.path }}`. A value can also be a number, a list or a group. If a task uses a name that is not in `returns`, `cops lint` and the editor show the error, and nothing runs. When a value may not come, use `default`, as in `${{ saved.page.path | default('') }}`.

With `--check`, if the module would change something, the values do not exist yet. The steps that need them say so.

## Say what it is doing

If the module takes a while, it can say where it is. Write a line like this before the answer, as many times as you want:

```json
{"jsonrpc":"2.0","method":"progress","params":{"message":"downloading","percent":40}}
```

Who is watching sees it next to the step, but it is not kept in the history. `percent` is optional.

## In Python

```python
#!/usr/bin/env python3
import json, sys

request = json.load(sys.stdin)
params = request["params"]["params"]

print("this shows up in the output of the step")
print(json.dumps({"jsonrpc": "2.0", "id": 1, "result": {"changed": False, "message": "all good"}}))
```

The host must have Python, and many do not. Check with `cops exec all -- python3 --version`.

## In Go, Rust and other compiled languages

A compiled program needs nothing installed on the host. Make one file for each kind of processor. With `run: mine`, they are `mine-amd64` and `mine-arm64`. In Go:

```bash
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o modules/x/mine-amd64 .
```

## Parts

Most modules do one thing and do not need this. But one module can look after several things that go together, like the folder and the pages of a site. Each one is a **part**, and the program is the same for all.

The parts go in `parts`, each one with its own options. The `params` outside of the parts are for all of them:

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

The program knows which part was asked for by `$CAPIOPS_PART`. In the JSON, it is in `part`, next to `check`:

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

In the task, write `module.`, the module and the part:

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

- There is only one level: nothing can come after `module.site.page:`.
- The parts are installed, updated and disabled together, because they are one module.
- `cops module show site` lists the parts, and `cops module show site.page` shows the options of one.

## From other directories

To use the same module in several projects without copying it, keep it in one directory and add this directory to `module_dirs`:

```yaml
# config.yaml
module_dirs:
  - ~/shared/modules
```

The steps use these modules by the name, like the ones in `modules/`. If two have the same name, you get an error that says where they are.

`cops module disable` turns off a module only in this project. `cops module delete` does not delete the ones of these directories, because another project can be using them.
