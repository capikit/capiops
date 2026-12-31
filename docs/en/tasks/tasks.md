# Tasks

A task is a list of steps that capiops does on your servers, like installing a program, sending a file or starting a service. You write it once in a file, and run it by its name as many times as you want.

## Your first task

You need a [project](../projects/projects.md) with at least one server. This task installs nginx and publishes a page. Save it in `tasks/site.yaml`:

```yaml
# tasks/site.yaml
- name: site
  hosts: web
  sudo: true
  steps:
    - name: install nginx
      package:
        name: nginx
        state: installed

    - name: page
      copy:
        from: index.html
        to: /var/www/html/index.html

    - name: start nginx
      service:
        name: nginx
        state: running
```

It runs on the hosts of the group `web`. If you do not have that group, write the name of one of your hosts in its place, or `all`.

Put any page in `files/index.html`, because `copy` takes the files from the `files/` directory of the project. Then see what would change, without changing anything:

```bash
cops run site --check
```

If that is what you want, apply it:

```bash
cops run site
```

With two servers in the group, the result is this one. In your terminal, it also has colours and marks:

```
web2           changed  package    install nginx (installed nginx) 7.1s
web2           changed  copy       page (created it)
web2           changed  service    start nginx (started it)
web1           changed  package    install nginx (installed nginx) 8.0s
web1           changed  copy       page (created it)
web1           changed  service    start nginx (started it)

HOST  OK  CHANGED  RAN  SKIPPED  RESULT  TIME
web1  0   3        0    0        ok      8.3s
web2  0   3        0    0        ok      7.3s
```

If you run it again, everything shows up as `ok`, because there is nothing left to change.

You can also [start from a template](#start-from-a-template), or copy one of the [recipes](recipes.md).

## How a task is written

At the top go the name of the task and where it runs. Only `name` and `steps` are always there:

| Field | What it is for |
|---|---|
| `name` | The name that you use to run it. Two tasks cannot have the same one |
| `description` | What it does. `cops task list` shows it |
| `hosts` | Where it runs: a host, a group, a list like `[web1, db1]`, `all`, or [`here`](#the-whole-task), which is your own computer. Without it, say where with `--on` |
| `sudo: true` | Runs the task as root |
| `vars` | [Variables](#variables) of this task only |
| `batches` | How many hosts [go first](#try-it-on-one-host-first) |
| `returns` | What it gives back when [another task uses it](#a-task-inside-another) |
| `steps` | The steps, in order |

Each step uses one **module**, which is what knows how to do something: `package` looks after packages, `copy` sends files, `run` runs a command. See all of them, with examples, in [Built-in modules](builtin.md).

Most modules ask how something must **be**, and not what to do. With `state: installed`, capiops looks at the host and installs the package only if it is missing. This is why you can run the same task again without fear.

The steps run in order. If one fails, that host stops there and the others go on. Only the steps with [`always`](#always) still run on it.

### The order inside a step

Write every step in this order, so that all of them look the same:

1. `name`: what you see while it runs. Other steps also use this name to point to it.
2. The module, with its options.
3. The rest, like `if` and `for`, which [decide if the step runs](#decide-what-runs), and `save_as`, which keeps its result.

Only the module is required. Another order works too, and a step without a name shows its command or its path.

The options can go in several lines or in only one, inside `{ }`. These two steps are the same:

```yaml
# tasks/example-forms.yaml
- name: example-forms
  hosts: web
  sudo: true
  steps:
    - name: in some lines
      service:
        name: nginx
        state: running

    - name: in a single line
      service: { name: nginx, state: running }
```

### The files of `tasks/`

A file can have as many tasks as you want, each one starting with `- name:`. The name of the file does not matter, and you can split the files in directories, as in `tasks/web/nginx.yaml`.

If several projects use the same tasks, you can keep them [in another directory](#tasks-from-other-directories).

## Look before applying

```bash
cops run site --check
```

It shows what would change on each host, without changing it. For a script it shows only the text, because there is no way to guess what a script will do.

The tests of [`if`](#if) do run with `--check`, so never put in them a command that changes something.

## Read the result

| You see | It means |
|---|---|
| `✓ ok` | It was already as you asked |
| `● changed` | It was changed now |
| `● ran` | The script ended well. Only the script knows if something changed |
| `- skipped` | The condition was not met, or the step that it waits for changed nothing |
| `✗ failed` | Something went wrong. The output is right below |

With several hosts, each one shows up whole when it ends.

In a pipe or in a file, the result is plain text, without colours, frames or marks. Each line starts with the name of the host, followed by the result, so it is easy to search:

```bash
cops run site | grep failed
cops execution show 12 | grep web1
cops execution list | grep failed
```

To get JSON or another format, see [In the terminal](../interfaces/terminal.md).

### See more

| Write | You also see |
|---|---|
| `cops run site -v` | The output of each step |
| `cops run site -vv` | What happens behind it: the `ssh` command, how long it took to connect, and each command that ran on the host, with its result |

When a host does not answer, try `-vv` first, because it shows everything that `ssh` said. It works with `cops exec` too.

What `-vv` shows is not kept in the history. The passwords of the vault show up as `***`, and in a script you see the place of each value (`${_capiops_1}`) instead of the value.

### Only where it failed

After you fix the problem, run the task again only on the hosts where it did not get to the end:

```bash
cops run site --failed
```

These are the hosts where it failed, the ones where somebody stopped it (`stopped`), and the ones that it did not reach because of that (`not run`).

- If you used `--var` that time, give the variables again, because they are not repeated.
- To see first what would change on those hosts, use `--failed --check`.
- What counts is the last execution that ended, without the ones with `--check`.
- If it got to the end on all the hosts, nothing runs. capiops says so, and this is not an error. With `-o json`, the answer is `null`.
- If one of the hosts is no longer in `hosts.yaml`, or if the last execution stopped without notice, nothing runs and you get an error. Say where to run with `--on`.

In the web interface, open the execution and click **Run again where it failed** or **where it stopped**. It uses the execution that you opened, even if the task ran again after it. You see the list of hosts, and can change it, before anything runs.

To find the executions that failed, use this command. Without the name of the task, it shows the ones of all tasks:

```bash
cops execution list site --failed
```

It has the ones that failed on some host and the ones that stopped without notice, as when the capiops server restarts in the middle. One that a person stopped, with `Ctrl+C` for example, does not count as failed.

## Start from a template

For common tasks, you do not need to start from zero. See the templates:

```bash
cops template list
```

Then create your task. Here, `shop` is the name of the new task and `nginx` is the template:

```bash
cops task create shop --from nginx
```

Your editor opens with a copy of the template. What you will usually change is in `vars`, at the start of the file. The templates do not say where they run, so write the `hosts` too, or use `--on` when you run the task.

When you close the editor, the task is saved, even if you changed nothing. To give up, make the editor end with an error: in Neovim, `:cq`.

| Template | What it does |
|---|---|
| `nginx` | Installs nginx and puts a site on it |
| `docker` | Installs Docker and Docker Compose, from the repository of Docker |
| `user` | Creates a person that signs in with an SSH key |
| `updates` | Updates the packages and says if a reboot is needed |
| `backup` | Keeps a compressed copy of some directories, every night |

The copy is yours, and a new version of capiops does not change it. Without `--from`, the task starts almost empty.

### Your own

Any file of tasks in `templates/` is a template, and the name of the file is the name of the template. When you use it, only the name of its first task changes.

If your template has the same name as one of capiops, yours is the one that is used. So you can start from the one that exists and change it:

```bash
cops template show nginx > templates/nginx.yaml
```

A template is **copied** to each project. To keep a task in one place and use it in many projects, see [Tasks from other directories](#tasks-from-other-directories).

## Variables

A variable is a name for a value that repeats or that may change. Write the value in `vars`, and use it with `${{ }}`:

```yaml
# tasks/example-variables.yaml
- name: example-variables
  hosts: all
  vars:
    folder: /var/log
  steps:
    - name: size of the logs
      run: |
        used=$(du -sm ${{ folder }} | cut -f1)
        echo "${{ folder }} has $used MB on ${{ host.name }}"
```

It works in the same way everywhere, also inside `run` and `if`. What comes before the dot says where the value comes from:

| You write | Where it comes from |
|---|---|
| `${{ port }}` | From you: the `vars` of the task, a [`for`](#for), or the [variables of the host](../projects/hosts.md#variables) |
| `${{ host.name }}` | From the server: see [About the host](#about-the-host) |
| `${{ vault.db_password }}` | From the [vault](#use-a-password) |
| `${{ saved.kernel }}` | From another step, that kept it with [`save_as`](#save_as) |
| `$port`, `${port}`, `$(date)` | From the shell. capiops does not touch these |

So you cannot use `host`, `saved` or `vault` as the name of a variable of yours.

To change a value only this time, use `--var`, as in `cops run example-variables --var folder=/srv`.

A few rules avoid surprises:

- Inside `{ }`, put quotes around the variable: `{ to: "${{ dir }}/x" }`. Without them, YAML gets confused by the braces.
- In a script, a value is always one single piece, with or without quotes around it, and it never becomes a command, whatever it has inside. To use many pieces, use `for`.
- If you write `$port` in a script and `port` is a variable of capiops, capiops refuses it before connecting and says what to write, instead of using an empty value.
- `$HOME` and `${HOME}` are left as they are. So you can paste a script or a `.env` in `content` without changing it.
- A value in `vars` cannot use another variable, only a password of the vault. Join them in the step: `${{ dir }}/${{ name }}`.
- capiops does no calculations: do them in `run`. In one like `$((${{ port }} + 1))`, only a whole number is accepted.
- To write a plain `${{`, as in a file for GitHub Actions, use `$${{`.

### About the host

These variables are ready to use in every task:

| Variable | Example |
|---|---|
| `${{ host.name }}` | `web1`, the name in `hosts.yaml` |
| `${{ host.address }}` | `192.0.2.10` |
| `${{ host.groups }}` | `["web"]` |
| `${{ host.os }}` | `ubuntu`, `debian`, `rocky` |
| `${{ host.os_version }}` | `24.04` |
| `${{ host.kernel }}` | `6.8.0-45-generic` |
| `${{ host.arch }}` | `amd64` or `arm64` |
| `${{ host.cpus }}` | `4` |
| `${{ host.memory_mb }}` | `7840` |
| `${{ host.disk_mb }}`, `${{ host.disk_free_mb }}` | `51200`, of the disk of `/` |

```yaml
# tasks/example-host.yaml
- name: example-host
  hosts: all
  sudo: true
  steps:
    - name: automatic updates
      package: { name: unattended-upgrades, state: installed }
      if: test ${{ host.os }} = ubuntu

    - name: warn about the memory
      run: echo "${{ host.name }} has little memory"
      if: test ${{ host.memory_mb }} -lt 1024
```

From `os` on, the values are read from the host at the start of every run, also with `--check`. To see the ones of the last time without connecting, use `cops host show web1`.

### Use a password

Never write a password in the task. Keep it in the [vault](../projects/vault.md), which is encrypted:

```bash
cops vault set db_password
```

Then use its name:

```yaml
# tasks/example-password.yaml
- name: example-password
  hosts: web
  sudo: true
  steps:
    - name: settings of the app
      file:
        path: /etc/app.conf
        content: "password=${{ vault.db_password }}\n"
        mode: "0600"
        state: present
```

A password has to be used as it is, without the [functions](#change-a-value) that change a value. If it was changed, capiops could not recognize it to hide it in the output.

## Decide what runs

| I want to | I write |
|---|---|
| Run a step only if a test succeeds | [`if`](#if) |
| Run it only if another step changed something | [`if_changed`](#if_changed) |
| Repeat it for each item of a list | [`for`](#for) |
| Use the output of a command later | [`save_as`](#save_as) |
| Do a step on my own computer | [`here`](#here) |
| Run it even if a step before it failed | [`always`](#always) |
| Stop it if it takes too long | [`time_limit`](#time_limit) |

They all go below the module, and a step can have more than one.

### if

```yaml
# tasks/example-if.yaml
- name: example-if
  hosts: all
  vars: { env: test }
  steps:
    - name: list the containers
      run: docker ps
      if: command -v docker

    - name: warn about production
      run: echo "careful"
      if: test ${{ env }} = production
```

`if` is a test of the shell, as in a script. If the command ends well, the step runs. If not, the step shows up as **skipped** and the task goes on.

To ask whether a program exists, use `command -v name`.

A test with a mistake does not count as a "no". If the command does not exist (`tets -f x`), the step fails and that host stops there. If the variable does not exist, capiops refuses the task before connecting.

### if_changed

Use it for what has to happen only after a change, like reloading a service when its configuration is new:

```yaml
# tasks/example-if-changed.yaml
- name: example-if-changed
  hosts: web
  sudo: true
  steps:
    - name: config
      copy:
        from: site.conf
        to: /etc/nginx/conf.d/site.conf

    - name: check the config
      run: nginx -t

    - name: reload nginx
      service:
        name: nginx
        state: reloaded
      if_changed: config
```

Write the `name` of a step that comes before it. It can also be a list, like `[config, certificate]`: then it is enough that one of them changed. A `run` step counts as a change whenever it runs.

**If something fails in the middle, the reload is not lost.** Imagine that `config` changes and `nginx -t` fails. You fix the file and run again. Even if `config` has nothing to change this time, the reload happens, with the message "pending from an earlier run".

capiops keeps what is pending in the database of the project, on this computer. Another copy of the project does not know about it.

### for

```yaml
# tasks/example-for.yaml
- name: example-for
  hosts: all
  sudo: true
  vars:
    people:
      - name: ana
        shell: /bin/bash
      - name: bia
        shell: /bin/sh
  steps:
    - name: directories of the site
      directory:
        path: "/srv/${{ folder }}"
        state: present
      for: folder in [logs, cache]

    - name: people of the team
      user:
        name: "${{ person.name }}"
        shell: "${{ person.shell }}"
        state: present
      for: person in people
```

Before `in` goes a name that you choose, and after it the list. The list can be:

- A short one, written right there between `[ ]`.
- The name of a variable, without `${{ }}`, like `people` or `app.ports`. If the items have fields, this is easier to read.
- What a step saved, like `saved.users`.

If the value is a text and not a list, it goes line by line. The `if` of the step is tested again for each item, and the step stops at the first item that fails.

### save_as

It keeps the output of a step, so that the next ones can use it with `saved.` and the name that you gave:

```yaml
# tasks/example-save-as.yaml
- name: example-save-as
  hosts: all
  steps:
    - name: version of the kernel
      run:
        script: uname -r
        read_only: true
      save_as: kernel

    - name: show the version
      run: echo "this host runs ${{ saved.kernel }}"

    - name: keep the version in a file
      file:
        path: /tmp/kernel.txt
        content: "kernel ${{ saved.kernel }}"
        state: present
```

With `read_only: true`, you promise that the script only looks and changes nothing. Then `--check` runs it too, and can show the steps that need the value. Without it, those steps show up as "needs kernel, which is only known when applying".

- It works with `run`, with [`http`](builtin.md#http), with [`task`](#what-goes-in-and-what-comes-out) and with a module that [gives something back](modules.md#give-something-back). From `run`, it keeps what the command writes, without the error messages.
- The value is only for that host and that run. If the step is skipped, the value is empty.
- It is not shown on the screen nor kept in the history, because it can be a password. But if you use `echo` with it later, it shows up.
- If the value is JSON, you can [take only a part of it](#use-a-part-of-a-value).
- For security, a `${{ vault.x }}` that comes inside the value does not open the vault, and the value cannot choose which file of your computer is sent.

### here

It does the step on the computer where capiops is running, and not on the host. Use it to build a program before sending it, to test an address from outside, or to tell your team:

```yaml
# tasks/example-here.yaml
- name: example-here
  hosts: web
  vars:
    chat: https://chat.example.com/hook
  steps:
    - name: build
      run: make app
      here: once                        # on my computer, one time only

    - name: app
      copy:
        from: app                       # files/app, that was just made
        to: /opt/app/app
        mode: "0755"

    - name: wait for the app
      wait:
        url: http://${{ host.name }}.example.com/health  # does it open from my computer?
      here: true                        # on my computer, for each host

    - name: tell the team
      http:
        url: ${{ chat }}
        send_json:
          text: ${{ host.name }} has the new version
      if_changed: app
      here: true
```

| You write | What it does |
|---|---|
| `here: true` | Does the step for each host, with the variables of that host. They can run at the same time |
| `here: once` | Does it one time only, when the first host gets there, with the variables of that host. The others wait and get the same result. If it fails, it fails for all |

- The `if` of the step is tested on your computer too.
- It works with `run`, `http` and `wait`. It never uses sudo, and `run` starts in the directory of the project.
- A password that is used only in a step like this never goes to the host.

#### The whole task

With `hosts: here`, the whole task is done on that computer, without any server and without SSH:

```yaml
# tasks/get-ready.yaml
- name: get-ready
  hosts: here
  sudo: true
  steps:
    - name: directory for the reports
      directory:
        path: /srv/reports
        state: present
```

Here every module works, also the ones of the project, and so does `sudo: true`. `run` starts in the directory of the project. For a single command, use `cops exec here -- uptime`.

- `all` never includes this computer.
- If the project already has a host or a group called `here`, that one is used.
- On a [capiops server](../server/server.md), "this computer" is the server itself. There this is turned off, until who looks after the server uses `cops config edit run_here true`.

### always

When a step fails, the rest of the task does not run. A step with `always: true` runs even so, which is good to put back something that was taken away:

```yaml
# tasks/update-site.yaml
- name: update-site
  hosts: web
  sudo: true
  steps:
    - name: close the site
      file: { path: /var/www/closed, state: present, content: "back soon" }

    - name: update
      run: /opt/site/update.sh          # even if this one fails...

    - name: open the site
      file: { path: /var/www/closed, state: absent }
      always: true                      # ...the site opens again
```

The task still counts as failed, with the reason of the first failure. When nothing fails, this step is like any other and runs in its place in the order.

- It does not run if the connection is lost or if you stop the execution, because then nothing else gets to the host.
- If it needs a value of a step that did not run, it fails and says which one.
- With `for`, an item that fails does not stop the next ones.
- In a task that another one calls, it runs only if that task had started.

### time_limit

A command that gets stuck would leave the task waiting forever. With `time_limit`, you say how long the step can take:

```yaml
# tasks/example-time-limit.yaml
- name: example-time-limit
  hosts: web
  steps:
    - name: update the database
      run: /opt/app/migrate.sh
      time_limit: 10m
```

Write a number and its unit: `30s`, `10m`, `2h`, or together, like `1h30m`. Without this option, the step has no limit.

When the time ends, capiops asks everything that the step started to stop, and 5 seconds later it kills what is still there. The step fails on that host, with this message, and the rest is as in any other failure: only the steps with [`always`](#always) still run.

```
it did not end in 10m, the time_limit of this step, and was stopped
```

The time is for everything that the step does:

| In a step with | The time is for |
|---|---|
| `if` | The test and the step |
| `for` | All the items together. The ones that are left do not run |
| `task` | All the steps of that task together. The ones with `always` still run, and they have the same time once more |

- It works with every module, also with `here` and with `--check`.
- Do not confuse it with the `timeout` of [`http`](builtin.md#http) and [`wait`](builtin.md#wait), which is an option of those modules, in seconds.
- With `package`, give it plenty of time. Stopping an installation halfway can leave the packages of the host broken.
- What the step only asked another program to do is not stopped, like a service that systemd is starting or a container of Docker.

## Try it on one host first

If a task has a mistake and goes to all the servers together, all of them break together. With `batches`, a few hosts go first:

```yaml
# tasks/release.yaml
- name: release
  hosts: web
  batches: [1, all]     # one, and then the others
  steps:
    - name: configuration
      copy: { from: app.conf, to: /etc/app.conf }

    - name: restart the app
      service: { name: app, state: restarted, at_boot: true }

    - name: wait until it answers
      wait: { port: 8080 }
```

If a host fails, the next batches do not start. Those hosts stay as they were, and the result shows `not run`. The hosts of the same batch go on to the end.

End the task with a step that proves that everything works, like `wait` or `http`, because a service can start and still not answer.

| You write | What it does |
|---|---|
| `batches: [1, all]` | One host, and then all the others |
| `batches: 2` | Two at a time, until the end. Meanwhile, the others keep answering |
| `batches: [1, 5, 20]` | One, then five, and then twenty at a time |

The hosts follow the order of `hosts:`, and the ones of a group go by their name. To choose which one is first, write it first: `hosts: [web-test, web]`.

With `--check`, all the hosts go together, because nothing changes. If the task [calls another one](#a-task-inside-another), only the `batches` of the one that you run counts.

## A task inside another

When you repeat the same steps in several tasks, put them in a task of their own and use it as a step, with `task`:

```yaml
# tasks/example-site.yaml
- name: example-site
  description: Puts a site on the web servers
  hosts: web
  sudo: true
  vars:
    title: Capivara
  steps:
    - name: nginx
      task: install nginx
      save_as: nginx

    - name: first page
      task:
        name: page
        vars:
          title: ${{ title }}

    - name: page about us
      task:
        name: page
        vars:
          title: About us
          file: about.html

    - name: show the version
      run: echo "nginx ${{ saved.nginx.version }} is ready"

- name: install nginx
  returns:
    version: ${{ saved.version }}
  steps:
    - name: install
      package:
        name: nginx
        state: installed

    - name: start
      service:
        name: nginx
        state: running

    - name: read the version
      run:
        script: nginx -v 2>&1 | cut -d/ -f2
        read_only: true
      save_as: version

- name: page
  vars:
    title:                 # without a value: who uses it has to give one
    file: index.html       # with a value: it is used when nothing is given
  steps:
    - name: file of the page
      file:
        path: /var/www/html/${{ file }}
        content: <h1>${{ title }}</h1>
        state: present
```

The tasks can be in the same file or in different ones, because capiops finds them by the name. On the screen, the steps of the inner task show up after the name of the step that uses it: `nginx › install`.

- `for`, `if` and `if_changed` work as in any other step. Another step can also wait for it, by its name: `if_changed: nginx`.
- It runs on the host where the task that called it is running. Its own `hosts` counts only when you run it alone.
- If it needs `sudo: true`, the task that you run must have it too.
- You can run it alone, as in `cops run "install nginx" --on web1`. The quotes are because of the space in the name.

### What goes in and what comes out

A task does not see the variables of the one that called it. So its first lines show everything that it needs, and it works in the same way wherever you use it.

| | How |
|---|---|
| In | The step gives the values in `vars`. It can only give names that the task has in its own `vars` |
| Out | The task says in `returns` what it gives back. The step keeps it with `save_as`, and you take each value with a dot: `${{ saved.nginx.version }}` |

If a value is missing, or if a name does not exist, you get an error before capiops connects to any host.

- Two things do not need to be given, because every task sees them: the variables of the host, from `hosts.yaml`, and the [vault](../projects/vault.md).
- What the task keeps with `save_as` is only seen inside of it, unless it is in `returns`. A password cannot be there: use `${{ vault.name }}` where you need it.
- The task that you run can also ask for a value. With `title:` empty in its `vars`, you have to use `cops run` with `--var title=Capivara`.
- `--var` is for the task that you run, and not for the ones that it calls. But if it has the name of a variable of the host, it is for all of them.

## Do more with a value

### Change a value

To change a value before using it, write `|` and a function. You can put one after another, and they work in every `${{ }}`, also in `run` and in `if`:

```yaml
# tasks/example-functions.yaml
- name: example-functions
  hosts: all
  vars:
    ports: [443, 80]
    domains: "example.com, www.example.com"
  steps:
    - name: show the ports
      run: echo "ports ${{ ports | sort | join(" and ") }}"

    - name: show each domain
      run: echo "${{ domain | trim | upper }}"
      for: domain in domains | split(",")
```

| Function | What comes out |
|---|---|
| `default("x")` | Another value, when it is empty |
| `upper`, `lower` | Capital or small letters |
| `trim` | Without the spaces and empty lines around it |
| `replace("a", "b")` | One text in the place of another |
| `split(",")` | A list, from a text |
| `join(", ")` | A text, from a list |
| `first`, `last` | One item of a list |
| `count` | How many items it has |
| `sort`, `unique` | The list in order, or without the repeated ones |

If a function works with a list and you give it a text, each line is an item, as in `for`.

These are all the functions. For anything else, use a command in `run` and keep the result with [`save_as`](#save_as).

<a name="values-with-others-inside"></a>

### Use a part of a value

A variable can be a list, or a group of fields. What a step saved can be one too, if it is JSON. To take what is inside, use a dot for each level:

```yaml
# tasks/example-values.yaml
- name: example-values
  hosts: all
  sudo: true
  vars:
    app:
      name: caddy
      ports: [80, 443]
  steps:
    - name: latest release
      http: https://api.github.com/repos/caddyserver/caddy/releases/latest
      save_as: release

    - name: version
      file:
        path: /etc/app-version
        content: |
          ${{ app.name }} ${{ saved.release.tag_name }}
          by ${{ saved.release.author.login }}
          first file: ${{ saved.release.assets.0.name }}
        state: present

    - name: file
      http:
        url: ${{ asset.browser_download_url }}
        download_to: /opt/${{ asset.name }}
      for: asset in saved.release.assets
      if: |
        tag=${{ saved.release.tag_name }}
        test ${{ asset.name }} = "caddy_${tag#v}_linux_amd64.tar.gz"

    - name: show the ports
      run: echo "port ${{ port }}"
      for: port in app.ports
```

| I want | I write |
|---|---|
| One field | `${{ saved.release.tag_name }}` |
| One item of a list, by its position, from 0 | `${{ saved.release.assets.0.name }}` |
| Everything, as JSON | `${{ saved.release.author }}` |

You can use the output of any command that writes JSON, like `docker inspect`, `ip -json address` or `lsblk --json`.

- To choose an item by what it has, and not by its position, use `for` with `if`, as in the example.
- If the field does not exist, you get an error, and the message says which ones there are.
- A script cannot get a value of more than 64 KB. Give it only the part that it needs.
- A number stays as you wrote it: `1.10` does not become `1.1`.

### Repeat and choose inside a file

You can also use `for` and `if` in the text of a file, to repeat a part or leave it out. It works in the `content` of [file](builtin.md#file), and in a file sent by [copy](builtin.md#copy) with `vars: true`:

```yaml
# tasks/example-text.yaml
- name: example-text
  hosts: web
  sudo: true
  vars:
    env: production
    servers:
      - { address: 10.0.0.11, port: 8080, active: true }
      - { address: 10.0.0.12, port: 8080, active: false }
  steps:
    - name: config
      file:
        path: /etc/nginx/conf.d/backend.conf
        state: present
        content: |
          upstream backend {
          ${{ for s in servers }}
            ${{ if s.active }}
            server ${{ s.address }}:${{ s.port }};
            ${{ end }}
          ${{ end }}
          }
          ${{ if env == "production" }}
          access_log off;
          ${{ else }}
          access_log /var/log/nginx/backend.log;
          ${{ end }}

    - name: test it
      run: nginx -t

    - name: reload
      service: { name: nginx, state: reloaded }
      if_changed: config
```

| I want | I write |
|---|---|
| To compare | `==`, `!=`, `<`, `>`, `<=`, `>=` |
| To know if a list has an item, or if a text has another inside | `"web" in host.groups` |
| To join conditions | `and`, `or`, `not` |
| More than two ways | `${{ else if port > 80 }}` |

- Put quotes around a text that you compare: `env == "production"`. Without them, it is the name of a variable.
- A variable alone counts as "yes", unless it is empty or `false`. If an item does not have the field, it is empty.
- A `for` or an `if` alone in its line does not leave an empty line in the file.

Do not confuse this `if` with the [`if`](#if) of a step, which is a test of the shell on the host. This one is solved by capiops, before it sends the file.

## Tasks from other directories

To use the same tasks in several projects, keep them in one directory and add it to `task_dirs`, in `config.yaml`:

```yaml
# config.yaml
task_dirs:
  - ~/shared/tasks       # in your home
  - /srv/team/tasks
  - ../other-project/tasks   # from the directory of this project
```

Only add directories that you trust, because a task can run any command on your hosts and, with `here`, on your computer.

You run and use these tasks by the name, like the others. `cops task list` shows where each one is, and `cops lint` checks them too, and says when a directory does not exist.

- The directories inside them count too, except the ones that start with a dot.
- If two tasks have the same name, capiops does not choose one. It says where they are, so that you can change one of the names.
- The files that `copy` sends come from the `files/` that is next to the directory of the task. For a task of `~/shared/tasks`, that is `~/shared/files`.
- The hosts, the vault and the modules are always the ones of this project.

## Make your own module

If no module does what you need, see first if there is an [official one](official.md) to install. If there is none, you can [write your own](modules.md), in any language.
