# Built-in modules

A module is what a step uses to look after one kind of thing, like a package, a file or a user. The ones on this page come with capiops, so there is nothing to install.

| I want to | Module |
|---|---|
| Run a command or a script | [run](#run) |
| Install, update or remove programs | [package](#package) |
| Start, stop or restart a service | [service](#service) |
| Run something at certain times | [cron](#cron) |
| Send a file | [copy](#copy) |
| Write a short file in the task, or remove a file | [file](#file) |
| Create or remove a directory | [directory](#directory) |
| Create a link to another path | [link](#link) |
| Change a few lines of a file | [lines](#lines) |
| Call an address, or download a file | [http](#http) |
| Unpack a `.tar.gz`, a `.zip` and others | [archive](#archive) |
| Bring the code of a repository | [git](#git) |
| Create or remove users, and give them SSH keys | [user](#user) |
| Create or remove groups of users | [group](#group) |
| Add a machine to the hosts of the project | [host](#host) |
| Change the name of the host | [hostname](#hostname) |
| Wait until something is ready | [wait](#wait) |
| Use the steps of another task | [`task`](tasks.md#a-task-inside-another) |

Did you not find what you need? Look at the [official modules](official.md), which you install, or [make your own](modules.md).

Many modules have an option called `state`. It says **how the thing must be**, and not what to do. If the host is already like that, the step changes nothing, so you can run the task as many times as you want.

In most examples, the task has `sudo: true`, because only root can install programs or change the files of the system.

To see the options without leaving the terminal, use `cops module show package`. An [editor](../interfaces/editor.md) can also complete them while you type.

## run

Use it for a command or a script, when no other module does what you need.

```yaml
# tasks/example-run.yaml
- name: example-run
  hosts: all
  steps:
    - name: uptime
      run: uptime

    - name: check the disk
      run: |
        used=$(df --output=pcent / | tail -1 | tr -dc 0-9)
        if [ "$used" -gt 90 ]; then
          echo "disk at $used%"
          exit 1
        fi

    - name: install the app
      run:
        script: /opt/app/install.sh
        creates: /opt/app/README        # does not run if this path already exists

    - name: kernel
      run:   # only looks: --check runs it too
        script: uname -r
        read_only: true
      save_as: kernel                              # ${{ saved.kernel }} in the next steps
```

| Option | What it is |
|---|---|
| `script` | The commands. If you need no other option, write them right after `run:` |
| `creates` | A path on the host. If it already exists, the step does not run |
| `read_only` | `true` says that the script only looks and changes nothing, so `--check` runs it too. It cannot go together with `creates` |

The script runs in bash, or in `sh` if the host has no bash, and stops at the first command that fails.

Inside it, `${{ port }}` is a [variable](tasks.md#variables) of capiops, and `$used` is a variable of the script itself.

## package

Use it to install, update or remove programs with the package manager of the host. It finds out by itself which one that is: apt, dnf, yum, zypper, apk or pacman.

```yaml
# tasks/example-package.yaml
- name: example-package
  hosts: all
  sudo: true
  steps:
    - name: install nginx
      package:
        name: nginx
        state: installed

    - name: keep the tools up to date
      package:
        name: [git, curl, htop]
        state: latest

    - name: remove telnet
      package:
        name: telnet
        state: removed
```

| Option | What it is |
|---|---|
| `name` | One package, or a list. Required |
| `state` | `installed`, `latest` or `removed`. Required |

- `installed` leaves alone a package that is already there, even if it is old. To update it too, use `latest`.
- With `--check`, a step with `latest` always shows up as a change, because capiops cannot know if there is a new version without updating the list of packages.
- If a host with apt is updating itself at that moment, the step waits for up to two minutes.

## service

Use it to start, stop or restart a service, and to choose if it starts together with the host. The host needs systemd.

```yaml
# tasks/example-service.yaml
- name: example-service
  hosts: all
  sudo: true
  steps:
    - name: site
      copy:
        from: site.conf
        to: /etc/nginx/conf.d/site.conf

    - name: start nginx
      service:
        name: nginx
        state: running
        at_boot: true

    - name: stop the printers
      service:
        name: cups
        state: stopped
        at_boot: false

    - name: reload nginx
      service:
        name: nginx
        state: reloaded
      if_changed: site
```

| Option | What it is |
|---|---|
| `name` | The name of the service in systemd. Required |
| `state` | `running`, `stopped`, `restarted` or `reloaded`. Required |
| `at_boot` | `true` starts it with the host, and `false` does not. Without this option, that stays as it is |

`running` and `stopped` only act when they need to. `restarted` and `reloaded` act every time, so they usually go with [`if_changed`](tasks.md#if_changed), as in the last step of the example.

## cron

Use it to run a command at certain times on the host itself, like a backup every night.

```yaml
# tasks/example-cron.yaml
- name: example-cron
  hosts: all
  sudo: true
  steps:
    - name: backup at 3 am
      cron:
        name: backup
        schedule: "0 3 * * *"
        run: /opt/backup.sh
        state: present

    - name: clean the old files
      cron:
        name: clean
        schedule: "@daily"
        run: "find /tmp/app -mtime +7 -delete"
        user: app
        state: present

    - name: stop the old job
      cron:
        name: old
        state: absent
```

| Option | What it is |
|---|---|
| `name` | The name of the job, with letters, numbers, `-` and `_`. Required |
| `state` | `present` or `absent`. Required |
| `schedule` | When it runs: the five fields of cron, which are minute, hour, day, month and day of the week, or a name like `@hourly`, `@daily`, `@weekly`, `@monthly` or `@reboot` |
| `run` | The command, in a single line |
| `user` | Who runs it. Without this option, it is root |

- Each job is a file in `/etc/cron.d`.
- Some hosts do not come with cron. Install it first, with a [package](#package) step: it is `cron` in Debian and Ubuntu, and `cronie` in Rocky and Fedora.
- A variable of capiops inside `run` can only have letters, numbers and `_ . / : @ % + = , -`, because the shell of cron could take anything else as a command. For more than that, send a script with [copy](#copy) and schedule the script.

## copy

Use it to send a file of your project to the hosts. The file goes in the directory `files/`.

```yaml
# tasks/example-copy.yaml
- name: example-copy
  hosts: all
  sudo: true
  vars:
    port: 8080
  steps:
    - name: configuration
      copy:
        from: app.conf
        to: /etc/app.conf
        vars: true
        mode: "0640"
        owner: root
        group: root
```

| Option | What it is |
|---|---|
| `from` | The name of the file in `files/`. Required |
| `to` | The full path on the host. Required |
| `vars` | `true` replaces each `${{ ... }}` that is **inside** the file. It can also have [`for` and `if`](tasks.md#repeat-and-choose-inside-a-file) |
| `mode`, `owner`, `group` | The permissions, the owner and the group. Without them, a file that is already there keeps its own |

- The directories that are missing on the host are created.
- The file is only sent when it is different from the one on the host.
- Each step sends one file, of up to 100 MB. For a whole directory, use [archive](#archive).
- For a short text, you may prefer to write it right in the task, with [file](#file).

## file

Use it to write a short file right in the task, to set the owner and the permissions of a file, or to remove one.

```yaml
# tasks/example-file.yaml
- name: example-file
  hosts: all
  sudo: true
  steps:
    - name: local configuration
      file:
        path: /etc/app-local.conf
        content: |
          host=${{ host.name }}
        state: present
        mode: "0640"

    - name: owner of the configuration
      file:
        path: /etc/app.conf
        state: present
        owner: app

    - name: no welcome message
      file:
        path: /etc/motd
        state: absent
```

| Option | What it is |
|---|---|
| `path` | The full path on the host. Required |
| `state` | `present` or `absent`. Required |
| `content` | **Everything** that the file must have. It can also have [`for` and `if`](tasks.md#repeat-and-choose-inside-a-file) |
| `mode`, `owner`, `group` | The permissions, the owner and the group |

- `content` replaces all that was in the file. To change only a part of it, use [lines](#lines).
- Without `content`, what is in the file stays as it is. If there is no file, an empty one is created.
- A long text is easier to read in a file of its own, sent with [copy](#copy).

## directory

Use it to create a directory, to set its owner and permissions, or to remove it.

```yaml
# tasks/example-directory.yaml
- name: example-directory
  hosts: all
  sudo: true
  steps:
    - name: directory of the site
      directory:
        path: /srv/site
        state: present
        owner: app
        group: app
        mode: "0755"

    - name: remove the old site
      directory:
        path: /srv/old-site
        state: absent
```

| Option | What it is |
|---|---|
| `path` | The full path on the host. Required |
| `state` | `present` or `absent`. Required |
| `mode`, `owner`, `group` | The permissions, the owner and the group |

`absent` removes the directory **with everything inside**, so check the path before you run it. Directories of the system, like `/etc` or `/var/lib`, are refused.

## link

Use it to create a symbolic link, which is a path that leads to another one.

```yaml
# tasks/example-link.yaml
- name: example-link
  hosts: all
  sudo: true
  steps:
    - name: app in the path
      link:
        path: /usr/local/bin/app
        target: /opt/app/app
        state: present
```

| Option | What it is |
|---|---|
| `path` | The full path of the link. Required |
| `state` | `present` or `absent`. `absent` removes only the link, and not what it leads to. Required |
| `target` | Where the link leads to. Required with `present` |

If the link exists and leads somewhere else, the step corrects it. If there is a file or a directory in that path, the step fails and does not touch it.

## lines

Use it to change one or more lines of a file and leave the rest as it is. The file has to exist.

```yaml
# tasks/example-lines.yaml
- name: example-lines
  hosts: all
  sudo: true
  steps:
    - name: add two names
      lines:
        path: /etc/hosts
        content: |
          10.0.0.5 db
          10.0.0.6 cache
        state: present

    - name: no passwords in SSH
      lines:
        path: /etc/ssh/sshd_config
        match: "^#?PasswordAuthentication"
        content: PasswordAuthentication no
        state: present

    - name: remove the old server
      lines:
        path: /etc/hosts
        match: "old-server$"
        state: absent
```

| Option | What it is |
|---|---|
| `path` | The full path of the file. Required |
| `state` | `present` or `absent`. Required |
| `content` | The lines, one or more |
| `match` | A regular expression that finds the line to replace or to remove. With it, `content` has a single line |
| `name` | A name for these lines, so that you can change them later. It cannot go together with `match` |
| `comment` | With `name`, what starts a comment in this file. Without this option, it is `#` |

- With only `content`, each line that is missing goes to the end of the file. The ones that are already there stay where they are.
- With `match`, the last line that matches is replaced by `content`. If no line matches, `content` goes to the end of the file.
- With `state: absent`, the lines of `content` are removed, and so is every line that matches.

**When the lines will change later**, give them a `name`. Capiops then writes a comment before and another after them, so it knows which lines to replace when `content` changes:

```yaml
# tasks/example-lines-name.yaml
- name: example-lines-name
  hosts: all
  sudo: true
  vars:
    machines:
      - { name: db, address: 10.0.0.5 }
      - { name: cache, address: 10.0.0.6 }
  steps:
    - name: names of the machines
      lines:
        path: /etc/hosts
        name: ${{ machine.name }}
        content: ${{ machine.address }} ${{ machine.name }}
        state: present
      for: machine in machines
```

- Without a `name`, changing `10.0.0.5` to `10.0.0.9` would leave both addresses in the file.
- In the same file, each group of lines needs its own `name`.
- If you take an item out of the list, its lines stay in the file. To remove them, use `state: absent` with that `name`.

## http

Use it to see if an address answers, to call an API or to download a file. The host needs nothing installed for this, so it also works on a brand new one.

```yaml
# tasks/example-http.yaml
- name: example-http
  hosts: all
  sudo: true
  steps:
    - name: the site answers
      http: https://example.com/health       # fails if the answer is not 200 to 299

    - name: download the app
      http:
        url: https://example.com/app-1.2
        download_to: /opt/app/app-1.2
        sha256: e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855
        mode: "0755"
```

These options are for any request:

| Option | What it is |
|---|---|
| `url` | The address, with `http://` or `https://`. If you need no other option, write it right after `http:`. Required |
| `query` | What goes after the `?` of the address |
| `headers` | The headers, like `Authorization` |
| `user`, `password` | The user and the password, when the site asks for them this way (basic authentication) |
| `timeout` | How many seconds to wait. Without this option, it is 30, and a download has no limit |
| `verify_certificate` | `false` accepts a certificate that nobody signed. Use it only for an address of yours |

**To download a file**, use these too:

| Option | What it is |
|---|---|
| `download_to` | The full path of the file on the host |
| `sha256` | The SHA-256 that the file must have. If what came is different, it is refused |
| `mode`, `owner`, `group` | The permissions, the owner and the group of the file |

Without `sha256`, a file that is already there is never downloaded again, even if the one of the site changed. That is why it is good to have the version in the name, as in the example.

**To send something or use the answer**, as with an API:

```yaml
# tasks/example-http-send.yaml
- name: example-http-send
  hosts: all
  vars:
    api: https://api.example.com
  steps:
    - name: latest release
      http:
        url: ${{ api }}/releases/latest
      save_as: release                       # everything that it answered

    - name: tell about the deploy
      http:
        url: ${{ api }}/deploys
        headers:
          Authorization: Bearer ${{ vault.api_token }}
        send_json:                           # sends a POST
          host: ${{ host.name }}
          version: ${{ saved.release.tag_name }}     # one field of it
          production: true
```

| Option | What it is |
|---|---|
| `send_json` | Sends this as JSON |
| `send_form` | Sends this as a form |
| `send_text` | Sends any text |
| `method` | `GET`, `POST`, `PUT`, `PATCH`, `DELETE` or `HEAD`. Without this option, it is `POST` when something is sent, and `GET` when nothing is |
| `expect_status` | The status codes that are right, like `[200, 404]`. Without this option, any from 200 to 299 |
| `read_only` | `true` says that the request changes nothing, so `--check` makes it too. `GET` and `HEAD` are already like that |

- Use only one `send_` option in each step. `method`, `expect_status` and `read_only` cannot go together with `download_to`.
- `GET` and `HEAD` show up as **ok**, and `--check` makes them too. The other methods show up as **ran**, and `--check` does not make them.
- In `send_json`, numbers and `true` are sent as you write them. A variable is sent as text, but one that has a list or a group goes with everything inside it, as in `items: ${{ saved.release.assets }}`.
- `save_as` keeps the whole answer, of up to 5 MB. If the answer is JSON, you can use only a part of it: see [values with others inside](tasks.md#values-with-others-inside).
- If the address moved, a `GET` goes to the new one. When that is another site, your headers are not sent to it, so that nobody else gets your key.
- To make the request from your computer, and not from the host, use [`here`](tasks.md#here).

## archive

Use it to unpack a `.tar`, `.tar.gz`, `.tar.bz2`, `.tar.xz`, `.tar.zst` or `.zip`. It is also the way to send a whole directory.

```yaml
# tasks/example-archive.yaml
- name: example-archive
  hosts: all
  sudo: true
  steps:
    - name: open the site
      archive:
        from: site.tar.gz
        to: /srv/site
        owner: app

    - name: open the app
      archive:
        path: /opt/app-1.2.zip
        to: /opt/app
        strip: 1
```

| Option | What it is |
|---|---|
| `from` | An archive in `files/`, which is sent to the host |
| `path` | An archive that is already on the host. Use either `from` or `path` |
| `to` | The directory where it is unpacked. Required |
| `strip` | How many directories to drop from the start of the names. `1` takes out the `app-1.2/` that many archives have |
| `creates` | A path on the host. If it already exists, the step does not even open the archive |
| `owner`, `group` | The owner and the group of what is unpacked |

- Each file is compared with the one on the host, and only the different ones are written. For a big archive this takes a while, and `creates` avoids it.
- Files that are in the directory and not in the archive stay there.
- To open `.tar.xz` and `.tar.zst`, the host needs the program `xz` or `zstd`.

## git

Use it to bring the code of a repository to the host, and to keep it in the version that you choose. The host needs `git`.

```yaml
# tasks/example-git.yaml
- name: example-git
  hosts: all
  sudo: true
  steps:
    - name: code of the app
      git:
        repo: "https://github.com/example/app.git"
        to: /opt/app
        version: v1.2
```

| Option | What it is |
|---|---|
| `repo` | The address of the repository. Required |
| `to` | The directory on the host. Required |
| `version` | A branch, a tag or a commit. Without this option, it is the main branch |

- If somebody changed the files there by hand, the step fails, so that these changes are not lost.
- For a private repository, the host needs its own way of signing in, like an SSH key. Capiops does not send yours.
- With `sudo`, git runs as the owner of the directory, and not as root, because a repository can have settings that run programs. So, if the directory is not of root, it is that user who needs access to the private repository.

## user

Use it to create a user, to let somebody in with an SSH key, or to remove a user.

```yaml
# tasks/example-user.yaml
- name: example-user
  hosts: all
  sudo: true
  steps:
    - name: user of ana
      user:
        name: ana
        state: present
        groups: [sudo]
        ssh_keys: ana.pub

    - name: remove joao
      user:
        name: joao
        state: absent
```

| Option | What it is |
|---|---|
| `name` | The name of the user. Required |
| `state` | `present` or `absent`. Required |
| `groups` | The groups that the user must be in. The user is not taken out of the others |
| `ssh_keys` | The **public** keys that can sign in: files of `files/`, or the text of the keys. Other keys that are already there stay |
| `shell` | The shell of the user. Without this option, a new user gets `/bin/bash` |
| `home` | The home directory. Without this option, the host chooses it, like `/home/ana` |
| `comment` | Usually the full name |
| `system` | `true` creates a user for a program, and not for a person |
| `remove_home` | With `absent`, `true` also deletes the files of the user |

- A new user has no password, and signs in with the SSH key.
- `absent` keeps the files of the user, unless you also use `remove_home: true`.

## group

Use it to create or remove a group of users.

```yaml
# tasks/example-group.yaml
- name: example-group
  hosts: all
  sudo: true
  steps:
    - name: group of the developers
      group:
        name: devs
        state: present
```

| Option | What it is |
|---|---|
| `name` | The name of the group. Required |
| `state` | `present` or `absent`. Required |
| `system` | `true` creates a group for a program, and not for people |

To put somebody in the group, use the option `groups` of [user](#user).

## host

Use it in a task that creates machines, to add each new one to the hosts of the project. The next tasks already see it.

```yaml
# tasks/example-host.yaml
- name: example-host
  hosts: here
  steps:
    - name: web1 is a host of the project
      host:
        name: web1
        address: 192.0.2.10
        user: root
        groups: [web]
        state: present
```

| Option | What it is |
|---|---|
| `name` | The name of the host in the project. Required |
| `state` | `present` or `absent`. Required |
| `address` | The IP or the domain. Without this option, the name is used |
| `access` | The name of the credential of the [vault](../projects/vault.md) to get in with. It cannot go together with `key` |
| `user`, `port`, `key` | How to get in by SSH, as in `hosts.yaml` |
| `groups` | The groups of the host. Passwords and variables go in a group, and not here |
| `trust` | `true` accepts the identity of a machine that was created just now. Read below before you use it |

- The host is written in a file of its own, like `hosts/web1.yaml`, which is one of the [files of hosts](../projects/hosts.md#more-files). `state: absent` deletes that file.
- A host that a person wrote is never changed. If the name is already in another file, the step fails and says which one.
- The step is always done on the computer of capiops, so it does not need `here`. With `--check`, it only says what would change.
- On a server of capiops, only an admin can run a task with this step.

**About `trust`.** The [identity](../projects/hosts.md#the-first-connection) of a host is what proves that you are talking to the right machine. Normally a person looks at it in the first connection, but with `trust: true` nobody does. So use it only for a machine that was created just now, in a network that is yours.

If the identity changes later, the connection is refused. `state: absent` also forgets the identity, so that the next machine can have the same address.

## hostname

Use it to change the name that the host gives to itself.

```yaml
# tasks/example-hostname.yaml
- name: example-hostname
  hosts: all
  sudo: true
  steps:
    - name: name of the host
      hostname: ${{ host.name }}
```

| Option | What it is |
|---|---|
| `name` | The new name. You can write it right after `hostname:`, as in the example. Required |

`${{ host.name }}` is the name that you gave to the host in `hosts.yaml`. There are [other values about the host](tasks.md#about-the-host) that you can use.

## wait

Use it to wait until something is ready before the next step, like a database that takes a while to start.

```yaml
# tasks/example-wait.yaml
- name: example-wait
  hosts: all
  steps:
    - name: wait for the database
      wait:
        port: 5432

    - name: wait for the app
      wait:
        url: "http://localhost:8080/health"
        timeout: 120

    - name: wait for the socket
      wait:
        path: /run/app.sock
```

| Option | What it is |
|---|---|
| `port` | Waits until something answers in this port |
| `address` | With `port`, where the port is. Without this option, it is the host itself |
| `url` | Waits until this address answers without an error |
| `path` | Waits until this path exists on the host |
| `timeout` | How many seconds to wait. Without this option, it is 60 |

Each step waits for only one thing: `port`, `url` or `path`. If the time ends before it is ready, the step fails.

## Links

This is about what happens when a path of a step goes through a symbolic link on the host. It applies to `copy`, `file`, `directory`, `lines`, `http`, `archive` and `git`.

The step follows the link and writes in the place that it leads to. With `sudo`, it only follows links that belong to root, because one made by another user could lead root to change any file. If it finds one of those, the step fails and says which link it is. Then use the real path in the step, or do the step without `sudo`.

## Modules with the same name

In a step, you write a built-in module by its name, as in `file:`. The [modules of your project](modules.md) always have `module.` before the name, as in `module.kubernetes:`. So you can have a module called `file` too, and capiops always knows which one you want.

If you want to make it clear that a module comes with capiops, you can write `core.file:`. It is exactly the same as `file:`.
