# Hosts

A host is a server that capiops looks after. Each project keeps its hosts in a file called `hosts.yaml`, and you can add them from the terminal, in the browser or by hand.

## Add a host

In the directory of the project, choose a name for the server and say its address:

```bash
cops host create web1 192.0.2.10 --access production --group web
```

The name (`web1`) is what you will see on the screen and use in the other commands. The group is optional, and it helps when you have [several servers](#groups).

`production` is an SSH key of the [vault](vault.md#get-into-the-hosts-with-an-ssh-key), that you make once for all the hosts. If you do not have one yet and your `ssh` already gets into this server, leave `--access` out and say the user, with `--user root`. The other ways are in [How capiops gets in](#how-capiops-gets-in).

The first time, capiops shows the identity of the server and asks if it is yours. The identity is a code that belongs only to that server, so it tells you that no other machine is answering in its place. To compare it, open the console of the server, in the panel of your provider, and run `ssh-keygen -lf /etc/ssh/ssh_host_ed25519_key.pub`.

After you confirm, capiops writes the host in `hosts.yaml` and tests the connection. The test also leaves the host ready, so the next commands there are faster. If the test fails, the host stays in the file, and you can try again with `cops exec web1 -- uptime`.

If you prefer to click, use **Add a host** in the [web interface](../interfaces/web.md).

Some servers need one more option in the command:

| When | Add |
|---|---|
| You get in with a password, and not with an SSH key | `--ask-password`. capiops asks for it and keeps it encrypted in the [vault](vault.md) |
| `sudo` asks for a password there | `--ask-sudo-password`. This one goes to the vault too |
| SSH is not on port 22 | `--port 2222` |
| The server is off now | `--no-check`. The host is added without a test, and you [confirm its identity](#the-first-connection) later |
| You already know the identity | `--trust FINGERPRINT`. capiops compares it for you |
| You do not want to be asked | `--yes` |

**Be careful with `--yes`:** it trusts the identity that the server shows, and nobody compares it. Use it only for a server that you have just made, or in a network that you trust.

## How capiops gets in

Write `access` with the name of a credential of the [vault](vault.md), which is an SSH key (`ssh_key`) or a user with a password (`login`). In `defaults`, one line is enough for all the hosts:

```yaml
# hosts.yaml
defaults:
  access: production

hosts:
  web1: { address: 192.0.2.10 }
  web2: { address: 192.0.2.11 }
  db: { address: 192.0.2.20, access: database }
```

Here, `web1` and `web2` use `production`, and only `db` uses `database`. To add a host that uses the one of `defaults`, you do not need `--access`.

There are other ways, which are still good in some cases:

| You write | capiops gets in with | When it is good |
|---|---|---|
| `access: production` | A credential of the vault | Almost always. It works the same on your computer and on a server, and it goes in the [backup](backup.md) |
| Nothing | On your computer, the keys that your `ssh` already uses. On [a server](../server/server.md), a key of the server itself, that `cops status` shows | To start quickly with servers where you already get in |
| `key: ~/.ssh/my_key` | A file with a private key, in the computer where capiops is. If it has a password, write it in `key_password` | When the key has to stay in that file |
| `password: ${{ vault.ssh_web1 }}` | A password that is only of this host. `--ask-password` writes this line for you | A single host that takes no key |

### When more than one place says it

- **The nearest one wins:** first the host, then its groups, in the order in which you wrote them, and then `defaults`.
- **It wins as a whole.** If `defaults` has `access` and a host has `key`, that host uses only its `key`. The two are never mixed.
- **In the same place, choose one.** `access` together with `key`, `password` or `key_password` is a mistake, and `cops lint` shows it.
- **`user` is apart.** The nearest `user` in `hosts.yaml` counts. The one of the credential is used only when nobody wrote any. So, if `defaults` has `user: admin`, a host with an `access` of its own also gets in as `admin`.
- **`sudo_password` is apart too,** and can go together with any of them.
- **With `access`, no other key is tried,** not even the ones of `~/.ssh/config`. The address and the port still come from there.

## Write the file yourself

You can also open `hosts.yaml` and write the host there:

```yaml
# hosts.yaml
hosts:
  web1:
    address: 192.0.2.10
    user: root
```

### The first connection

The commands `run` and `exec` only connect to servers that your computer already knows: the ones that you have used with `ssh`, and the ones that you confirmed when you added them. So, for a host that you wrote in the file, confirm the identity once:

```bash
cops host trust web1
```

After that, the commands connect without asking. Getting in with `cops ssh web1` and confirming there works too.

### If you already use ~/.ssh/config

Write only the name that the server has there. The address, the user and the key come from that file:

```yaml
# hosts.yaml
hosts:
  vps:
  db:
```

### Options of a host

| Option | What it is |
|---|---|
| `address` | IP or domain. Without it, capiops uses the name |
| `access` | The name of the credential of the vault [to get in with](#how-capiops-gets-in) |
| `user` | SSH user |
| `port` | SSH port, if it is not 22 |
| `key` | File of the SSH key: a path inside the project, or one like `~/.ssh/my_key` |
| `groups` | Groups that the host is in |
| `vars` | [Variables](#variables) of this host only |
| `password`, `key_password`, `sudo_password` | Passwords, which always [come from the vault](vault.md#passwords-to-get-into-the-hosts) |

## Get into a host

```bash
cops ssh web1
```

This opens a terminal on the server, with the address, the user, the key and the password that the project already has. You do not need to write anything in `~/.ssh/config`. If the password is in the [vault](vault.md), capiops may ask for the master password first, and then remembers it for 15 minutes after the last use.

To run a command without getting in, use `cops exec web1 -- df -h`.

You can also give options to `ssh` itself, after `--`. The first example opens the port of a database on your computer, and the second one starts a program that needs a terminal:

```bash
cops ssh db -- -L 5432:localhost:5432
cops ssh web1 -- -t htop
```

If you are outside of the directory of the project, say its name: `cops ssh web1 --project shop`. In the [browser](../interfaces/web.md#a-terminal-in-the-browser), use the button **Open terminal**, on the page of the host.

## Groups

With a group, you can run something on several servers at once, and write only one time the options that they share:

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

Where a command asks for a host, you can give a group, a list or `all`:

```bash
cops exec web -- uptime
cops exec web1,db -- uptime
cops exec all -- uptime
```

Each answer appears under the name of its host, with the result and the time at the end. When there are several hosts and the answer has only one line, it appears beside the name, which makes it easy to compare them.

When you send the output to another program or to a file, every line starts with the name of the host. So you can filter it: `cops exec all -- cat /etc/os-release | grep web1`.

### Groups as tags

A host can be in many groups, and you do not need to create a group first: write its name in `groups`, and it exists. So groups also work as tags, like `production`, `brazil` or `customer-a`:

```yaml
# hosts.yaml
hosts:
  web1: { address: 192.0.2.10, groups: [web, production] }
  web2: { address: 192.0.2.11, groups: [web, test] }
  db1: { address: 192.0.2.20, groups: [db, production] }
```

Use a comma for the hosts that are in **any** of the groups, and `+` for the ones that are in **all** of them:

```bash
cops exec web,production -- uptime   # web1, web2 and db1
cops exec web+production -- uptime   # only web1
cops run site --on web+production
```

The `+` also works in the `hosts:` of a task.

## Variables

A variable keeps a value that changes from one server to another, like a port or a domain, so that the same task works on all of them. You can write it for every host, for a group or for one host:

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

To use one in a task, see [Tasks](../tasks/tasks.md#variables). To see the variables of a host, and what the last execution read from it, use `cops host show web1`.

If the same variable is in more than one place, the most specific value is used. In this order, each one replaces the one before it:

`everyone` → `group` → `host` → `task` → `--var port=9090`

In the name of a variable, use lowercase letters, numbers and `_`. The names `host`, `saved` and `vault` are taken, because capiops uses them for [values that come from other places](../tasks/tasks.md#variables).

## More files

One `hosts.yaml` is enough for most projects. If yours gets too long, create a directory `hosts/` beside it and separate the hosts in as many files as you want:

```
hosts.yaml            # what you write: defaults, groups and hosts
hosts/
  customers.yaml      # more hosts, if you want to separate them
  k3s-01.yaml         # one that a task created
```

capiops reads all of them together. These files are written like `hosts.yaml`, with two rules:

- They only have `hosts:`. What is for many hosts (`defaults`, `vars` and `groups`) stays in `hosts.yaml`, so you always know where to look.
- Each host is in only one file. If it is in two, capiops stops and says which ones, and you take it out of one of them.

To know in which file a host is, use `cops host show NAME`. To open that file in your editor, use `cops host edit NAME`.

A task can also create hosts, with the step [`host`](../tasks/builtin.md#host). It writes each one in its own file, in `hosts/`.

### The same hosts in many projects

Put the files in a directory outside of the projects, and say where it is in the `config.yaml` of each project:

```yaml
# config.yaml
host_dirs:
  - ~/shared/hosts
```

If these hosts have a `key`, its path starts at the directory above: in this example, `~/shared`.

If one of the directories does not exist, no task or command runs. Otherwise, `all` would leave servers out, and you might not notice.
