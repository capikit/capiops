# The protocol of the modules

This page describes everything that capiops and a [module](modules.md) say to each other. With it, anybody can write a module without help, or an SDK that makes it easier in some language. `pkg/sdk`, for Go, is the one that capiops maintains, and the reference for the others.

This is **version 1** of the protocol. The messages do not say this number: the `2.0` in them is the version of [JSON-RPC](https://www.jsonrpc.org/specification).

**MUST** and **MUST NOT** mark what the other side counts on. **SHOULD** marks what is better, unless there is a good reason to do something else. **MAY** marks a free choice.

## How it runs

- A module is one program. capiops starts it on the host, without arguments, once for each step and each host.
- It gets one [request](#the-request) on stdin, which is then closed, and gives one [answer](#the-answer) on stdout. Then it MUST end.
- It runs as the user of the task: the one of SSH, or root with `sudo: true`.
- Nothing is kept from one run to the next. A module MUST look at how the host is now, and MUST answer `changed: false` when there is nothing to do.
- It MUST NOT count on the directory where it starts, on the name of its own file, or on any other file of its directory in the project: only the program goes to the host.
- There is no time limit, unless the step has a [`time_limit`](tasks.md#time_limit). When it ends, the program and all that it started get SIGTERM, and are killed 5 seconds later. When a person stops the task, or the connection is lost, the program and all that it started are killed without notice. So the next run MUST be able to go on with work that was left in the middle.
- It MUST NOT ask anything: there is nobody in front of it.

## The request

One line of JSON, in UTF-8:

```json
{"jsonrpc":"2.0","id":1,"method":"run","params":{"check":false,"part":"page","params":{"name":"index","text":"Hello"}}}
```

| Field | What it is |
|---|---|
| `jsonrpc` | Always `"2.0"` |
| `id` | Always `1` in this version. An SDK MUST repeat the one that came, whatever it is. A small script MAY write `1` |
| `method` | Always `"run"`. An SDK SHOULD answer any other with an [error](#errors) that has its name, and do nothing. A small script MAY not look at it |
| `params.check` | `true` when [nothing can change](#--check). It is always there |
| `params.part` | The [part](#parts) that the step uses. It is not there in a module without parts |
| `params.params` | The [options](#the-options) of the step, by name. It is always there, even when it is empty |

The fields can come in any order, and any letter can be written as an escape, like `\u003c` for `<`. So a module SHOULD read it with a real JSON reader. It MUST ignore the fields that it does not know.

## The options

Every option of `module.yaml` is always in the request, and each value is **always a text**. An option that was not given arrives with its `default` or, if it has none, empty: `""`. For a module, empty and not given are the same.

capiops looks at the `type` before anything runs. This is what arrives in the text:

| `type` | What arrives |
|---|---|
| `text`, or none | What was written. A list or a group that somebody wrote there arrives as JSON |
| `number` | Digits, maybe with `-` before and decimals after a dot: `-3`, `1.50` |
| `bool` | `true` or `false` |
| `size` | A number, maybe with decimals, and its unit, in upper or lower case: `512MB`, `1.5gb`, `4 GiB`, `4G`. The units are `K`, `M`, `G` and `T`, alone or with `B` or `iB`, and 1 KB is always 1024 bytes |
| `list` | A JSON list, like `[80,"443"]`, or the text that was written: only one value, or many with commas, like `80, 443` |
| `map` | A JSON object, like `{"a":1.10}` |

- Inside of a list or a map, a number stays as it was written. An SDK SHOULD give it as the text `1.10`, and not as the number 1.1, and MUST NOT lose digits of a long one.
- `null` there SHOULD be the same as an empty text.
- The values there are simple ones: a text, a number, `true`, `false` or `null`. capiops does not look for another list or group inside, so an SDK SHOULD refuse it with an error.
- If the option has `values`, what arrives is one of them, or nothing. In a list, this is for each item, and a text with commas is refused.
- If an option is wrong for a reason that only the module knows, the answer is an [error](#errors), before anything changes. The error SHOULD have the name of the option, and all the wrong ones at once.

### In the environment

To make scripts easier, the same options are also environment variables, with the same names: `$name`. `$CAPIOPS_PART` is the part. There are also the [variables of the host](../projects/hosts.md#variables) and what is [known about it](tasks.md#about-the-host), with `_` in place of the dot, like `$host_os`. If an option has the same name as one of these, the value is the one of the option.

A variable of the host that has a secret, or more than 64 KB, is not there. An SDK SHOULD read the options from the request, and not from here. The rest of the environment changes from host to host.

## The answer

One line of JSON, in UTF-8:

```json
{"jsonrpc":"2.0","id":1,"result":{"changed":true,"message":"wrote index","data":{"path":"/srv/site/index.html"}}}
```

| Field | What it is |
|---|---|
| `jsonrpc` | MUST be `"2.0"` |
| `id` | MUST be the one of the request |
| `result.changed` | MUST be `true` if it changed something on the host, or `false` |
| `result.message` | A short text next to the step, like what changed. It MAY be empty or not be there |
| `result.data` | What it [gives back](#give-something-back): an object. It MAY not be there |

- There MUST be exactly one answer, with `result` or with `error`, and never both.
- It MUST be on a line of its own, that starts with `{`. What was written before without a line ending would be joined to it, so an SDK SHOULD write a line ending first.
- After it, the program MUST end with the code `0`. With another code, the step fails even with a good answer.

### Errors

```json
{"jsonrpc":"2.0","id":1,"error":{"code":1,"message":"the disk is full"}}
```

- `message` is what the person reads. It MUST NOT be empty, and SHOULD say what to do.
- `code` MUST be a whole number. It is `1` when there is nothing better: capiops does not look at it.
- After an error, the program SHOULD end with the code `1`. The step fails with any code, and an SDK MUST NOT end with `0`.
- If the program ends with another code and without an answer, the step fails too, and the message has only the code. If it ends with `0` and without an answer, the step fails with `the module ended without an answer`.
- An SDK MUST answer with an error when the module says that something went wrong, and also when it cannot read the request, because it is not JSON. It SHOULD do the same, without running the module, with a JSON that has no `method` or no `params`. And also with what nobody expected, like an exception.

### All the other output

Every other line of stdout, and all of stderr, is the output of the step, also when it is JSON without `"jsonrpc":"2.0"`. A module MAY write there freely, but it MUST NOT write lines with `"jsonrpc":"2.0"` that are not in this page.

It MUST NOT leave a program running with its stdout or stderr open.

## Say what it is doing

Before the answer, a module MAY say what it is doing now, as many times as it wants:

```json
{"jsonrpc":"2.0","method":"progress","params":{"message":"downloading","percent":40}}
```

This message has no `id`, and there is no answer to it. `message` is a text of one line. `percent` is optional, and MUST be a whole number from 0 to 100. An SDK MUST send it at once, and not keep it until the end. Only who is watching sees it, so nothing important can be only there.

## `--check`

With `cops run --check`, a person wants to know what would change:

- Without `check: true` in `module.yaml`, the program does not run.
- With it, the request has `check: true`, and the module MUST NOT change anything on the host. It answers as if it had: the same `changed`, and the same `message`.
- Even so, capiops MAY choose not to run it. A module MUST NOT count on a `--check` that came before.

An SDK SHOULD have only one place where things change, and this place looks at `check` by itself, so that who writes a module does not have to.

## Give something back

`data` has what a step keeps with [`save_as`](tasks.md#save_as). It has names, and the value of each one is a text, a number, `true` or `false`, a list or a group. Each name MUST be in `returns`, in `module.yaml`: a step cannot use `save_as` with a module that has no `returns`. A module SHOULD give the same names when nothing changed.

A number arrives in the next steps as it was written. In `--check`, with `changed: true`, `data` is not kept, because it does not exist yet.

## Parts

A module that looks after [more than one thing](modules.md#parts) has `parts` in `module.yaml`, and always gets one of them in `part`. The options of the module and the ones of the part come together, in `params.params`. A part that the program does not know MUST be an error.

## Secrets

- An option can have a password of the vault. It arrives in plain text, as any other, and nothing in the request says that it is a secret.
- A module MUST NOT write it anywhere: not in an answer, an error, a progress or the output, nor in the arguments of another program, that every user of the host can see.
- capiops hides the values of the vault that it finds, but a module MUST NOT count on it. It cannot recognize a password that was changed, or one that the module made.

## module.yaml

It is in the directory of the module, next to the program. A field that is not here is an error.

| Field | What it is |
|---|---|
| `module` | Required. The name of the directory: letters, numbers, `-`, `_` and `.`, with a letter or a number first, and up to 64 |
| `run` | Required. The [program](#the-program), from this directory |
| `description` | What it does |
| `check` | `true` if the program [respects `check`](#--check). Without it, `false` |
| `params` | The options, by name: lowercase letters, numbers and `_`, and not a number first. What goes in each one is in [the guide](modules.md#the-kind-of-each-option) |
| `returns` | What it [gives back](#give-something-back): each name, and what it is |
| `parts` | The [parts](#parts), by name: a lowercase letter, and then up to 40 lowercase letters, numbers, `-` or `_`. Each one has `description`, `params` and `returns`. With parts, `returns` is only in them, and an option cannot be in the module and in the part |
| `version` | Its version, like `1.0.0`. Only an official one needs it |
| `needs` | The oldest capiops that it works with, like `v0.2.0`. capiops only looks at the one of the official modules |

A `default` can be written with any `type`, and wins over `required`. The only `${{ }}` that it can have is a secret of the vault.

## The program

`run` is only one file. It MUST start with `#!`, and end its lines as Linux does, or be a compiled program for Linux (ELF).

A compiled one has a file for each kind of processor. With `run: mine`, they are `mine-amd64` and `mine-arm64`, and capiops sends the one of the host. If there is a file `mine`, that is the one for all of them. A compiled program SHOULD need nothing on the host, not even a library.

It is deleted from the host when it ends. Only a compiled one with a file for each processor stays, in a private directory of capiops, so that it is not sent again. After a week without being used, it can be deleted.

## Limits

| What | How much |
|---|---|
| One option | Less than 128 KB, because Linux takes no more in an environment variable |
| The line of the answer, with its `data` | 1 MB |
| The output of a step | The last 256 KB are kept |
| The progress | One line with 200 letters, and 4 times a second. The rest is not shown |

## What can change

Inside of version 1, only things that nobody has to know about are added:

- An optional field, in the request, in the answer, in the progress or in `module.yaml`.
- An environment variable, whose name starts with `CAPIOPS_` or `host_`.
- A `type` of option, that only arrives to who asks for it.

A new version is needed to take out a field, to give it another meaning or another type, to make one required, to change how an option is written, or to send another `method`.

- **What capiops promises:** a module that was right for version 1 works in every newer capiops, without being built again. If there is a version 2 one day, only a module that asks for it gets it.
- **What a module may count on:** all that is in this page, and nothing else. What it saw once and is not here can change.
- **With an older capiops:** it ignores a field that it does not know in the answer, but refuses a `module.yaml` that has a field like that.

What each side says is written in `pkg/sdk/testdata`, and tested from the two sides. What is there never changes.

## Make an SDK

An SDK has the form that is natural in its language. It is right when a module made with it follows this page, and there is a way to prove it, that does not depend on the language.

1. Make the module `example` with your SDK, as `scripts/conformance/example/module.yaml` describes it.
2. Try it, with [Go](https://go.dev) installed and in a copy of [the repository](https://github.com/capikit/capiops). What comes at the end is how your program starts:

```bash
go run ./scripts/conformance ./my-example
go run ./scripts/conformance python3 my_example.py
```

It runs the program once for each case, says `ok` or `failed` and why, and ends with `0` only when all of them are right. Its directory also has the same module with `pkg/sdk`, in `example/go`, and without any SDK, in `example/example.py`.

### The example

| Part | What it does |
|---|---|
| `file` | Makes the file `path` have exactly `text` or, with `state: absent`, not exist. Its message is `created PATH`, `changed PATH`, `deleted PATH` or, when there was nothing to do, empty. It gives back `path` |
| `options` | Changes nothing and gives back its options, each one in its type: `number` as a number, `flag` as `true` or `false`, `size` in bytes, and `list` and `map` with only texts inside. One that came empty is not in `data` |
| `talk` | Writes `say` to stdout, as it is, without a line ending. Then it says the progress `copying`, with 40 percent, and `almost done`, without one. In the end, it fails with the message `fail`, if it is not empty |

- Every error ends with the code `1`.
- Without `part`, it does the same as `file`. capiops never does that to a module with parts: here it is only to try a request without it.

### The cases

They are in `scripts/conformance/cases.json`, only data, so that the tests of an SDK can read them too. In all the texts, `{dir}` is a new directory, and `{long}` is a text with 100,000 times the letter `x`.

| Field | What it is |
|---|---|
| `name` | What it is about |
| `before` | The files that are in `{dir}` before, and what they have. Without it, none |
| `stdin` | What the program gets: an object goes in one line, and a text goes as it is |
| `after` | All the files that have to be in `{dir}` after it |
| `output` | Lines that have to be in the output |
| `progress` | The `params` of each progress, in order. Without it, none |
| `result` | What the answer has to have. An empty `message` or `data` is the same as none |
| `error` | Texts that the message of the error has to have. It never can be empty |
| `exit` | The code that the program ends with |

The `id` of the answer has to be the one of `stdin`, when it is a request. The program also gets the options in the environment, as capiops does it.
