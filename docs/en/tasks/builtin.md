# Built-in modules

| I want to take care of | Modules |
|---|---|
| Commands | [run](#run) |
| Programs | [package](#package), [service](#service), [cron](#cron) |
| Files | [copy](#copy), [file](#file), [directory](#directory), [link](#link), [lines](#lines) |
| Things from outside | [http](#http), [archive](#archive), [git](#git) |
| People | [user](#user), [group](#group) |
| The host | [host](#host), [hostname](#hostname), [wait](#wait) |
| The steps of another task | [`task`](tasks.md#a-task-inside-another) |

What can be in more than one way needs a `state`, which says **how it must be** and not what to do. If it is already like that, nothing happens.

`cops module show package` shows the options of one of them in the terminal, and the [editor](../interfaces/editor.md) completes them. If you need something else, look at the [official modules](official.md), or [make your own](modules.md).

A step writes them by their name, as in `file:`. `core.file:` is exactly the same, for who wants to make it clear that it comes with capiops. The [modules of your project](modules.md) always have `module.` before the name, as in `module.kubernetes:`, so the two are never mistaken, even with the same name.

## run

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

It is real shell (bash, if there is one) and it stops at the first command that fails. What is `${{ port }}` is a [variable](tasks.md#variables) of capiops, and what is `$used` is of the script.

## package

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

- `installed` does not update what is already there. `latest` does.
- It finds out by itself whether it is apt, dnf, yum, zypper, apk or pacman.
- If the host is updating itself, with apt, it waits for up to two minutes.
- In `--check`, `latest` cannot know if there is a new version, so it always shows up as a change.

## service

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

- `running` and `stopped` only act if needed. `restarted` and `reloaded` always act, so they usually go with [`if_changed`](tasks.md#if_changed).
- Without `at_boot`, whether it starts with the host stays as it is.
- It needs a host with systemd.

## cron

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

The five fields are minute, hour, day, month and day of the week. Each job is a file in `/etc/cron.d`. Some hosts need the package `cron` (Debian, Ubuntu) or `cronie` (Rocky, Fedora).

A variable in `run` can only have letters, numbers and `_ . / : @ % + = , -`, because the shell of cron would take the rest as a command. For more than that, send a script with [`copy`](#copy) and schedule the script.

## copy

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

- `from` looks in `files/`. To write the text right in the task, use [file](#file).
- `vars: true` replaces each `${{ ... }}` **inside** the file that is sent, which can also have [`for` and `if`](tasks.md#repeat-and-choose-inside-a-file).
- Missing directories are created. The file only travels if it is different.
- It sends one file at a time, up to 100 MB. For a directory, use [archive](#archive).

### Links

`copy`, `file`, `directory`, `lines`, `http`, `archive` and `git` write through a link. With `sudo`, only through one that belongs to root: a link made by another user of the host could send root to any file, so the step fails and says which one it is.

## file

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

- `content` is **everything** that the file has: what was there before is replaced. For only a part of it, use [lines](#lines).
- Without `content`, it only sets the owner and the permissions, and creates an empty file if there is none.
- A part of it can repeat or be left out, with [`for` and `if`](tasks.md#repeat-and-choose-inside-a-file).
- A long text reads better in a file of its own, sent with [copy](#copy).

## directory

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

`absent` removes it **with everything inside**. Directories of the system, like `/etc` or `/var/lib`, are refused.

## link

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

It changes a link that leads somewhere else, but never replaces a file.

## lines

For a part of a file that has other things: one line or many.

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

- Each line that is missing goes to the end of the file. The ones that are there stay where they are.
- With `match`, the last line that matches becomes `content`. If none does, it goes to the end.
- With `absent`, it removes the lines of `content`, and every one that matches.

If the lines will change later, give them a `name`. Two comments mark where they start and end, so a new `content` takes the place of the old one:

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

- Without a `name`, changing `10.0.0.5` to `10.0.0.9` would leave both in the file.
- In the same file, each one needs its own `name`.
- If `#` does not start a comment in that file, say what does with `comment`.
- An item that leaves the list does not leave the file: for that, use `state: absent` with its `name`.

## http

Makes a request, or downloads a file with `download_to`. The host needs nothing installed, so it also works in one that is brand new.

```yaml
# tasks/example-http.yaml
- name: example-http
  hosts: all
  sudo: true
  vars:
    api: https://api.example.com
  steps:
    - name: the site answers
      http: https://example.com/health       # fails if the answer is not 200 to 299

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

    - name: download the app
      http:
        url: https://example.com/app-1.2
        download_to: /opt/app/app-1.2
        sha256: e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855
        mode: "0755"
```

| To send | Write |
|---|---|
| JSON | `send_json:` |
| A form | `send_form:` |
| Any text | `send_text:` |
| Something after the `?` | `query:` |
| User and password | `user:` and `password:` |

- `GET` and `HEAD` only look: they show up as **ok** and also run in `--check`. The others show up as **ran** and wait for the real run. To change that, use `read_only`.
- `expect_status: [200, 404]` says which status codes are right.
- In `send_json`, numbers and `true` stay as you write them. A variable is a text, but one with a list or a group goes with everything inside it: `items: ${{ saved.release.assets }}`.
- With `save_as`, all of the answer is kept, up to 5 MB. When it is JSON, use the parts you need: [values with others inside](tasks.md#values-with-others-inside).
- It gives up after 30 seconds, or what you say in `timeout`.
- A `GET` follows the address when it moved. If it moved to another site, your headers do not go along, so a key stays where it belongs.
- For an address of yours with a certificate that nobody signed, use `verify_certificate: false`.

To download:

- With `sha256`, a file that is not exactly the expected one is refused.
- Without it, what is already there is never downloaded again: put the version in the name.

To make the request from your computer and not from the host, use [`here`](tasks.md#here).

## archive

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

- `from` is in `files/`. `path` is already on the host.
- `strip: 1` drops the first directory of the names, like `app-1.2/`.
- It opens `.tar`, `.tar.gz`, `.tar.bz2`, `.tar.xz`, `.tar.zst` and `.zip`. For `xz` and `zst`, the host needs that program.
- It compares each file and only writes the different ones. It does not remove what the archive does not have.
- With `creates`, it does not even look if that path already exists. It is good for big archives.

## git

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

- `version` is a branch, a tag or a commit. Without it, the main branch.
- If somebody changed files there by hand, it stops instead of losing them.
- The host needs `git` and, for a private repository, its own way of signing in.
- With `sudo`, git runs as the owner of the directory when it is not root, because a repository can have settings that run programs. So it is that user who signs in to a private repository.

## user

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

- `ssh_keys` takes files from `files/` or the text of the **public** keys. Other keys that are already there stay.
- `groups` only adds: it is not taken out of the others.
- `absent` keeps the files of the person, unless there is `remove_home: true`.
- A new user has no password. It signs in with the key.

## group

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

## host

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

Puts a host in the project, for a task that creates machines. The next tasks already see it. It is written in `hosts/web1.yaml`, one of the [files of hosts](../projects/hosts.md#more-files), and `state: absent` deletes that file.

- The options are the ones of `hosts.yaml`: `address`, `user`, `port`, `key` and `groups`. Passwords and variables go in a group.
- It is always done on the computer of capiops, so it does not need `here`. With `--check`, it only says what would change.
- It never changes a host that a person wrote. If the name is in another file, the step fails and says where.
- `trust: true` accepts the [identity](../projects/hosts.md#the-first-connection) that the host shows the first time, with nobody looking at it. Use it only for a machine that was created just now, in a network that is yours. If the identity changes later, it is an error. `state: absent` also forgets it, for the next machine with the same address.
- On a server, only an admin can run a task with this step.

## hostname

```yaml
# tasks/example-hostname.yaml
- name: example-hostname
  hosts: all
  sudo: true
  steps:
    - name: name of the host
      hostname: ${{ host.name }}
```

`${{ host.name }}` is the name that you gave in `hosts.yaml`. There is [more about the host](tasks.md#about-the-host).

## wait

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

It tries until it works or until the time ends, which is a failure. Without `timeout`, it waits for 60 seconds. The port is the one of the host itself, unless there is an `address`.
