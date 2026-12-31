# Tasks

A task has a name, says where it runs and lists its steps. You run it by the name: `cops run site`.

```yaml
# tasks/site.yaml
- name: site
  description: Publishes the site   # shown by `cops task list`
  hosts: web                        # a host, a group, a list, all or here
  sudo: true                        # run as root
  vars: { dir: /srv/site }          # variables of this task only
  steps:
    - name: install nginx
      package:
        name: nginx
        state: installed

    - name: page of the site
      copy:
        from: index.html
        to: "${{ dir }}/index.html"

    - name: start nginx
      service:
        name: nginx
        state: running
        at_boot: true
```

The name of the file does not matter. A file of `tasks/` is a list, with as many tasks as you want, each one starting with `- name:`. You can also split them in directories, as in `tasks/web/nginx.yaml`. No two tasks have the same name.

To keep tasks in other places too, like the ones that several projects use, see [Tasks from other directories](#tasks-from-other-directories).

The steps run **in order**. If one fails, that host stops there and the others go on. Only the steps with [`always`](#always) still run.

A step is written in this order, so that all of them look the same:

1. `name`: what you see while it runs, and what other steps use to point to it.
2. The module, with its options inside.
3. What [decides if it runs](#decide-what-runs), like `if` and `for`, and what is done with it, like `save_as`.

Only the module is needed. Another order works too, and a step without a name shows its command or its path.

Each step uses one module. Most of them say **how something must be**, with `state`: capiops looks at the host and only changes what is different, so a task can run as many times as you want.

See them all, with examples, in [Built-in modules](builtin.md).

The braces are optional. These two are the same, so use the one you prefer:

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

## Decide what runs

| I want | I write |
|---|---|
| Only if a test succeeds | [`if`](#if) |
| Only if another step changed something | [`if_changed`](#if_changed) |
| The same step for each item of a list | [`for`](#for) |
| To use the output of a command later | [`save_as`](#save_as) |
| To do a step on my computer | [`here`](#here) |
| Even when a step before it failed | [`always`](#always) |

They all go below the module, and can be together in one step.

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

It is a shell test, like in a script: the step runs if it ends well. If not, the step shows up as **skipped**, and the task goes on.

A test that could not even be done is a **failure**, and not a "no": a wrong command (`tets -f x`) stops the host there, and an unknown variable is refused before connecting. To ask whether a program exists, use `command -v name`.

### if_changed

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

- It takes the `name` of a step that comes before it, or a list of names: `[config, certificate]`. In a list, one that changed is enough.
- A `run` counts as a change whenever it runs.
- **Nothing is forgotten when something fails.** If `config` changes and `nginx -t` fails, the reload is left pending for that host. In the next run the file is already right, but the reload still happens, with "pending from an earlier run".

What is pending is kept in this project's database, on this computer. Another copy of the project does not know about it.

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

- You choose the name.
- `if` is tested again for each item.
- After `in` goes the name of a variable, without `${{ }}`, or a short list between `[ ]`. Items with fields are easier to read in `vars`.
- It can be of any kind: `sites`, `app.ports`, or what a step saved, `saved.users`. A list goes item by item, and a text line by line.
- It stops at the first item that fails.

### save_as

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

- It works with `run`, [`http`](builtin.md#http), [`task`](#what-goes-in-and-what-comes-out) and a module that [gives something back](modules.md#give-something-back). From `run`, it saves what the command writes, without the error messages.
- It is only for that host and that run.
- The value is not shown on the screen nor kept in the history, because it can be a password. A later `echo` shows it.
- If the step is skipped, the variable is empty.
- With `read_only: true` you promise that the script only looks. Then `--check` runs it too, and can show the steps that need the value. Without it, they show up as "needs kernel, which is only known when applying".
- When the value is JSON, you can go inside it: see [values with others inside](#values-with-others-inside).
- The value does not open secrets of the vault, and cannot choose which file of your computer is sent.

### here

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

The step is done on the computer where capiops is running, and not on the host. The whole step: its `if` too.

- `here: true` does it for each host, with the variables of that host. They can be at the same time.
- `here: once` does it one time only, when the first host gets there, and with the variables of that one. The others wait, and get the same result. If it fails, it fails for all.
- It is for `run`, `http` and `wait`. It never uses sudo, and `run` starts in the directory of the project.
- A secret that is only used in a step like this never goes to the host.

#### The whole task

With `hosts: here`, all of it is done on that computer, and there is no host and no SSH:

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

- Every module works, also the ones of the project, and `sudo: true` too. `run` starts in the directory of the project.
- `all` never has this computer. If the project already has a host or a group with the name `here`, that is the one that is used.
- In the terminal: `cops exec here -- uptime`.
- On a [server](../server/server.md), this computer is the server itself. There it is off, until somebody who looks after it uses `cops config edit run_here true`.

### always

After a failure, the rest of the task does not run. A step with `always: true` does, so what was taken away is put back:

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

- The task still counts as failed, with the reason of the first failure.
- When nothing fails, it is a step like the others. Its place in the order is the same.
- If it needs a value of a step that did not run, it fails and says which one.
- With `for`, an item that fails does not stop the next ones.
- In a task that another one calls, it runs if that task had started.
- It does not run if the connection is lost or if you stop the execution, because then nothing else gets to the host.

## One host before the others

A mistake in a task that goes to all the hosts at the same time is in all of them at the same time. With `batches`, a few go first:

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

If a host fails, the next batches do not start: those hosts stay as they were, and the result says `not run`. The ones of the same batch go on to their end. End the task with a step that proves that it works, like `wait` or `http`: a service can start and still not answer.

| What is written | What it does |
|---|---|
| `batches: [1, all]` | One host, and then all the others |
| `batches: 2` | Two at a time, until the end. The others keep answering meanwhile |
| `batches: [1, 5, 20]` | One, then five, and then twenty at a time |

The hosts go in the order of `hosts:`, and the ones of a group by their name. To choose who is first, write it first: `hosts: [web-test, web]`. With `--check` they all go together, because nothing changes. In a task that [another one calls](#a-task-inside-another), what counts is the one that you run.

## Variables

| What is written | Whose it is |
|---|---|
| `${{ port }}` | Yours: from `vars` or from a `for` |
| `${{ saved.kernel }}` | What a step kept with [`save_as`](#save_as) |
| `${{ host.name }}` | [About the host](#about-the-host) |
| `${{ vault.db_password }}` | From the [vault](../projects/vault.md) |
| `$port`, `${port}`, `$(date)` | Of the shell |

So a name without a dot is yours, and `host`, `saved` and `vault` cannot be used for your own ones. It is the same everywhere, also inside `run` and `if`:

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

- In a script, a value is always one piece, with or without quotes around it, and never becomes a command, whatever it has inside. For many pieces, use `for`.
- In a calculation of the shell, like `$((${{ port }} + 1))`, only a whole number is accepted.
- If you write `$port` and `port` is of capiops, it warns you before connecting, instead of using an empty value.
- In one line, inside `{ }`, put quotes around it: `{ to: "${{ dir }}/x" }`. Without them, YAML gets confused by the braces.
- `$HOME` and `${HOME}` are of the shell, and go as they are. So a script or a `.env` can be written in `content` without changing anything.
- The value of a variable of the task is fixed: it can have a secret, `${{ vault.x }}`, but not another variable. Join them in the step: `${{ dir }}/${{ name }}`.
- Inside go the name of a variable and, if you need, [functions](#change-a-value). For a calculation, use `run`.
- For a plain `${{`, like in a file for GitHub Actions, write `$${{`.

### Change a value

A `|` gives the value to a function, and the result can go to another one. They work in every `${{ }}`, also in `run` and in `if`:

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

- These are all of them. For anything else there is the shell, in `run`, with [`save_as`](#save_as).
- For the ones of a list, a text is a list of its lines, as in `for`.
- A password can only be used as it is, without functions: changed, it could not be hidden in the output.

### Repeat and choose inside a file

In `content` of [file](builtin.md#file), and in a file sent by [copy](builtin.md#copy) with `vars: true`, a part can repeat or be left out:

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
| To know if a list has an item, or a text has another | `"web" in host.groups` |
| To join conditions | `and`, `or`, `not` |
| More than two ways | `${{ else if port > 80 }}` |

- A text to compare goes in quotes: `env == "production"`. Without them, it is the name of a variable.
- A variable alone is a yes, unless it is empty or `false`. A field that an item does not have is empty.
- A `for` or an `if` alone in its line does not leave an empty line in the file.
- It is made by capiops, before the file is sent. The [`if`](#if) of a step is another thing: a test of the shell, on the host.

### About the host

These are always there, in every task:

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

From `os` on, they are read from the host at the start of every run, `--check` too. `cops host show web1` shows the ones of the last time, without connecting.

### Values with others inside

A variable can be a list or a group. What a step saved can be one too, when it is JSON. In both, a dot goes one level in:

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

| I want | Write |
|---|---|
| One field | `${{ saved.release.tag_name }}` |
| One of a list, from 0 | `${{ saved.release.assets.0.name }}` |
| Everything, as JSON | `${{ saved.release.author }}` |

- To take one of a list by what it is, and not by its position, use `for` with `if`, as above.
- It works with the output of any command that writes JSON, like `docker inspect`, `ip -json address` or `lsblk --json`.
- A field that does not exist is an error, and the message says which ones there are.
- A script cannot receive a value of more than 64 KB. Use only the part that it needs.
- A number stays as you write it: `1.10` is not `1.1`.

## A task inside another

Every sequence of steps is a task, and a task can use another one as a step. That is all there is to organize them: no roles, no playbooks.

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

- They can be in the same file or in different ones: only the name counts.
- Any of them also runs alone, like `cops run "install nginx" --on web1`. The quotes are for the space in the name.
- It runs on the host where the one that called it is: its `hosts` is only for when it runs alone. For the same reason, if it needs `sudo: true`, the one that you run must have it too.
- `for`, `if` and `if_changed` work as in any step. With `name`, another step can wait for it: `if_changed: install nginx`.
- On the screen, its steps show up as `install nginx › nginx`.

### What goes in and what comes out

A task does not see the variables of the one that called it. So its first lines say everything that it needs and gives, and it works the same wherever it is used.

| | How |
|---|---|
| In | The step gives values in `vars`, only for the names that the task has in its own `vars` |
| Out | The task says in `returns` what it gives back. The step keeps it with `save_as`, and a dot takes each value: `${{ saved.nginx.version }}` |

- Two things are seen by every task without being given: the variables of the host, from `hosts.yaml`, and the [vault](../projects/vault.md).
- If a value is missing, or a name does not exist, it is an error before connecting.
- What it saves with `save_as` stays in it, unless it is in `returns`. A password cannot be there: use `${{ vault.name }}` where it is needed.
- The task that you run can also ask for a value: with `title:` alone in its `vars`, `cops run` needs `--var title=Capivara`.
- `--var` is for the task that you run. When it has the name of a variable of the host, it is for all of them.

## Look before applying

```bash
cops run site --check
```

It shows what each host would change, without changing it. For scripts it shows the text, because there is no way to guess the result. The `if` tests do run in `--check`, so use only what changes nothing in them.

## Read the result

| You see | It means |
|---|---|
| `✓ ok` | It was already as you asked |
| `● changed` | It was changed now |
| `● ran` | The script ended well. Only it knows if something changed |
| `- skipped` | The condition was not met, or nothing changed in the step it waits for |
| `✗ failed` | Something went wrong. The output is right below |

With some hosts, each one shows up whole when it ends. In a pipe or in a file there is only plain text: no colours, frames or marks. Each line starts with the name of the host, and its result comes next, with `failed` in all that went wrong:

```bash
cops run site | grep failed
cops execution show 12 | grep web1
cops execution list | grep failed
```

To choose the format, like JSON, see [In the terminal](../interfaces/terminal.md).

### Only where it failed

```bash
cops run site --failed
cops execution list site --failed
```

The first one runs the task again only on the hosts where it did not get to the end the last time: where it failed, where somebody stopped it (`stopped`), and where it did not run because of that (`not run`). The second one shows the executions of a task that failed on some host, or that stopped without notice. One that somebody stopped, as with `Ctrl+C`, did not fail. Without the name, it shows those of all tasks.

- The last time is the last execution that has ended, without counting the ones with `--check`. With `--failed --check` you see first what would change there.
- If it got to the end on all of them, nothing runs: it says so, and does not end with an error. With `-o json`, the answer is `null`.
- If a host is not in `hosts.yaml` anymore, or the last execution stopped without notice, nothing runs and it is an error. Say where with `--on`.
- An execution that somebody stopped did not fail. One that ended because capiops itself was closed, as when its server starts again, did.
- The variables of that time are not repeated: give them again with `--var`.
- In the web interface, open the execution and use **Run again where it failed**, or **where it stopped**. It is about that execution, even if the task ran after it: you see the hosts, and can change them, before anything runs.

### See more

| Write | You also see |
|---|---|
| `cops run site -v` | The output of each step |
| `cops run site -vv` | What is behind it: the `ssh` command, how long it took to connect, and each command that ran on the host, with its result |

- `-vv` works with `exec` too, and is the first thing to try when a host does not answer: it shows everything that `ssh` said.
- The secrets of the vault show up as `***`. A script shows the place of each value (`${_capiops_1}`), and not the value.
- What `-vv` shows is not kept in the history.

## Make your own module

When steps are not enough, a [module](modules.md) of yours is a program, in any language. Before that, see if there is an [official one](official.md).

## Start from a template

You do not need to write a common task from zero. See what there is:

```bash
cops template list
```

Then create your task. `shop` is the name that you give to it, and `nginx` is the template:

```bash
cops task create shop --from nginx
```

Your editor opens with a copy of the template. Without `--from`, the task starts almost empty.

- What usually changes is in `vars`, at the start of the file.
- They do not say where they run. Write the `hosts`, or use `--on` when you run it.
- Closing the editor saves the task, even without changing anything. To give up, make the editor end with an error: in Neovim, `:cq`.
- The copy is yours. A new version of capiops does not change it.

| Template | What it does |
|---|---|
| `nginx` | Installs nginx and puts a site on it |
| `docker` | Installs Docker and Docker Compose, from the repository of Docker |
| `user` | Creates a person that signs in with an SSH key |
| `updates` | Updates the packages and says if a reboot is needed |
| `backup` | Keeps a compressed copy of some directories, every night |

### Your own

A template is a normal file of tasks, in `templates/`, and its name is the one of the file. When it is used, only the name of its first task changes. One of yours takes the place of the one of capiops with the same name, so you can start from it:

```bash
cops template show nginx > templates/nginx.yaml
```

A template is **copied**. To use the same task in many projects, and change it in one place, use the directories below.

## Tasks from other directories

In `config.yaml`, `task_dirs` has more places to look for tasks:

```yaml
# config.yaml
task_dirs:
  - ~/shared/tasks       # in your home
  - /srv/team/tasks
  - ../other-project/tasks   # from the directory of this project
```

- They run and are used by the name, like the others. `cops task list` shows where each one is.
- The directories inside them count too. The ones that start with a dot do not.
- If a name is in two places, capiops does not choose: it says where they are, so that you change one.
- `copy: { from: ... }` uses the `files/` that is next to the directory of the task: a task of `~/shared/tasks` takes them from `~/shared/files`.
- The hosts, the vault and the modules are always the ones of this project.
- `cops lint` reads them too, and says when a directory is not there.

Only add directories that you trust: a task can run any command on your hosts and, with `here`, on your computer.
