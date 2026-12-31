# Hosts

The easy way is **Add a host**, in the [web interface](../interfaces/web.md), or here:

```bash
cops host create web1 192.0.2.10 --user root --group web
```

It shows the identity of the server, for you to confirm, writes it in `hosts.yaml`, in the directory of the project, and tests the connection. The test leaves the host ready, so the next commands are already fast. To not be asked, add `--yes`: it trusts the identity that the server shows, without anybody comparing it, so keep it for a server that you have just made or a network that you trust. If you know the identity already, `--trust FINGERPRINT` compares it for you. If the server is off now, add `--no-check`. If you get in with a password, add `--ask-password`: it goes encrypted to the [vault](vault.md). You can also write the file yourself, and then confirm each one with `cops host trust NAME`:

```yaml
# hosts.yaml
hosts:
  web1:
    address: 192.0.2.10
    user: root
```

You choose the name (`web1`), and that is what shows up on the screen.

## If you already use ~/.ssh/config

Write only the name. The address, the user and the key come from there:

```yaml
# hosts.yaml
hosts:
  vps:
  db:
```

## Options of a host

| Option | What for |
|---|---|
| `address` | IP or domain. Without it, the name is used |
| `user` | SSH user |
| `port` | Port, if it is not 22 |
| `key` | Key file, relative to the project, or `~/.ssh/my_key` |
| `groups` | Groups that it belongs to |
| `vars` | Variables of this host only |
| `password`, `key_password`, `sudo_password` | Passwords, always [from the vault](vault.md) |

## Groups

They let you command several hosts at once and avoid repeating options:

```yaml
# hosts.yaml
defaults:                    # for every host
  user: admin

groups:
  web:
    port: 2222               # for the ones in the group
    vars: { port: 80 }

hosts:
  web1: { address: 192.0.2.10, groups: [web] }
  web2: { address: 192.0.2.11, groups: [web] }
  db: { address: 192.0.2.20, user: root }
```

Wherever a host is asked for, a group, a list or `all` works too:

```bash
cops exec web -- uptime
cops exec web1,db -- uptime
cops exec all -- uptime
```

The answer goes below the name of the host, with the result and the time at the end. With more than one host, an answer of one line goes beside the name, for you to compare them. In a pipe or in a file, every line starts with the name: `cops exec all -- cat /etc/os-release | grep web1`.

A host can be in many groups, and a group does not have to be written before: put a name in `groups` and it exists. So they also work as **tags**, like `production`, `brazil` or `customer-a`:

```yaml
# hosts.yaml
hosts:
  web1: { address: 192.0.2.10, groups: [web, production] }
  web2: { address: 192.0.2.11, groups: [web, test] }
  db1: { address: 192.0.2.20, groups: [db, production] }
```

With a comma, it is who is in **any** of them. With `+`, only who is in **all** of them:

```bash
cops exec web,production -- uptime   # web1, web2 and db1
cops exec web+production -- uptime   # only web1
cops run site --on web+production
```

The `hosts:` of a task takes the `+` too.

## More files

One `hosts.yaml` is enough for most projects. When it gets long, there can also be a directory `hosts/`, with as many files as you want:

```
hosts.yaml            # what you write: defaults, groups and hosts
hosts/
  customers.yaml      # more hosts, if you want to separate them
  k3s-01.yaml         # one that a task created
```

- Each one is written as `hosts.yaml`, but only with `hosts:`. What is for many hosts, like `defaults`, `vars` and `groups`, is only in `hosts.yaml`, so you always know where to look.
- capiops joins them all. A host in two files is an error, and it says which ones: none wins in silence.
- `cops host show NAME` says in which file a host is, and `cops host edit NAME` opens it.
- The step [`host`](../tasks/builtin.md#host) of a task writes here the hosts that it creates, each in its file.

For the same hosts in many projects, `host_dirs` has more directories, as `task_dirs` does for the tasks:

```yaml
# config.yaml
host_dirs:
  - ~/shared/hosts
```

The `key` of a host of theirs is looked for next to the directory: here, in `~/shared`. If one of the directories is not there, nothing runs, because `all` would be fewer hosts than you think.

## Variables

```yaml
# hosts.yaml
vars: { domain: example.com }      # of every host

groups:
  web:
    vars: { port: 80 }             # of the group

hosts:
  web1:
    address: 192.0.2.10
    groups: [web]
    vars: { port: 8080 }           # of this one only
```

If the same variable is in more than one place, the most specific one wins, in this order:

`everyone` → `group` → `host` → `task` → `--var port=9090`

- The name uses lowercase letters, numbers and `_`.
- `host`, `saved` and `vault` cannot be names of yours: they are the first word of [what comes from other places](../tasks/tasks.md#variables).
- To see what a host has, with what the last run read from it: `cops host show web1`.
- How to use a variable is in [Tasks](../tasks/tasks.md#variables).

## Get into a host

```bash
cops ssh web1
```

It uses the address, the user, the key and the password that the project already has. There is nothing to write in `~/.ssh/config`. If it needs the [vault](vault.md), it asks for the master password, and then remembers it for 15 minutes since the last use.

It only gets in. To run a command, use `cops exec web1 -- df -h`.

What comes after `--` goes to `ssh` as it is, like opening a port of the host here or starting a program that needs the terminal:

```bash
cops ssh db -- -L 5432:localhost:5432
cops ssh web1 -- -t htop
```

Outside of the directory of the project, say which one it is: `cops ssh web1 --project shop`.

In the [browser](../interfaces/web.md#a-terminal-in-the-browser), it is the button **Open terminal**, in the page of the host.

## The first connection

`run` and `exec` only connect to hosts that your computer already knows: the ones of your `ssh`, and the ones that you confirmed when you added them. For one that you wrote in the file, get in once and confirm its identity:

```bash
cops ssh web1
```

After that, they connect by themselves.
