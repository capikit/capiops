# Vault

The vault keeps the SSH keys, passwords and tokens that your hosts and tasks need. Your files have only their names. What you save is encrypted, and no command shows it again.

The commands of this page are the same on your own computer and on [a server](#on-a-server).

## Get into the hosts with an SSH key

One key is enough for all the hosts of a project. You do this once.

**1. Make the key.** Choose a name for it, and say which user gets in with it. This user has to exist on the hosts:

```bash
cops vault set production --kind ssh_key --user deploy --generate
```

On your own computer, the first time, capiops creates the vault and asks you to choose the [master password](projects.md#the-master-password). **Keep it in a password manager.** If you lose it, nobody can recover what is in the vault.

**2. Let the key in on the host.** The answer of the first step has a command that starts with `k='ssh-ed25519`. Get into the host as that user, the way you already do, paste the command there and press Enter. It writes the public part of the key in the right file, and it does no harm to run it twice.

The private part never leaves the vault. The public one is not secret: `cops vault show production` shows it whenever you want. If you are going to create the host in the panel of a provider, paste it there, where the panel asks for an SSH key.

**3. Say in `hosts.yaml` that all the hosts use it.** It is one line, also for a thousand hosts:

```yaml
# hosts.yaml
defaults:
  access: production
```

**4. Add the host and use it:**

```bash
cops host create web1 192.0.2.10
cops exec web1 -- uptime
```

If one of the hosts needs another key, write `access` in that host. [Hosts](hosts.md#how-capiops-gets-in) explains which one counts.

## What you can save

| Kind | What it is for | To save one |
|---|---|---|
| `text` | One secret, like the password of a database, or a whole file. It is the kind when you do not choose one | `cops vault set db_password` |
| `token` | The key of an API | `cops vault set github --kind token` |
| `login` | A user and a password, for a host or for a program | `cops vault set registry --kind login --user robot` |
| `ssh_key` | A private SSH key, to get into the hosts | `cops vault set production --kind ssh_key --generate` |
| `certificate` | A certificate for HTTPS, with its private key | `cops vault set site --kind certificate --certificate site.crt --file site.key` |
| `fields` | Several secrets under one name, with the names that you choose | `cops vault set storage --kind fields --field access_key,secret_key` |

In a name, use lowercase letters, numbers and `_`. With `--description "..."`, you say what it is for. The description is not secret.

## Use one in a task

Write `${{ vault.NAME }}` where the value goes. When a secret has more than one part, say which one, as in `${{ vault.NAME.field }}`:

```yaml
# tasks/example-vault.yaml
- name: example-vault
  hosts: all
  steps:
    - name: configuration
      file:
        path: /etc/app.conf
        content: |
          password=${{ vault.db_password }}
          registry_user=${{ vault.registry.user }}
          registry_password=${{ vault.registry.password }}
        mode: "0600"
        state: present

    - name: check the token
      run: test -n "${{ vault.github }}" && echo "the token is here"
```

| Kind | How a task writes it |
|---|---|
| `text`, `token` | `${{ vault.github }}` |
| `login` | `${{ vault.registry.user }}` and `${{ vault.registry.password }}` |
| `certificate` | `${{ vault.site.certificate }}`, `${{ vault.site.private_key }}` and, if you saved it, `${{ vault.site.chain }}` |
| `fields` | `${{ vault.storage.access_key }}`, with the names that you chose |
| `ssh_key` | `${{ vault.production.public_key }}`, `${{ vault.production.fingerprint }}` and, if you saved it, `${{ vault.production.user }}`. The private key is [closed to the tasks](#the-private-key-and-the-tasks) |

You do not need to know this by heart. `cops vault show NAME` shows what to write, [your editor](../interfaces/editor.md) suggests it, and `cops lint` finds a name or a field that does not exist.

In a `run`, the value goes in a variable of the shell and is not written in the script. But if your script gives it to a program as an argument, the other users of that host can see it in the list of programs that are running.

## Save one that you already have

capiops asks for the value, and does not show what you type or paste. An SSH key comes from its file:

```bash
cops vault set db_password
cops vault set registry --kind login --user robot
cops vault set production --kind ssh_key --user deploy --file ~/keys/production
```

- **If the key has a password,** capiops asks for it and saves it too. In a script, use `--password-file FILE`.
- **The key has to be ed25519, ecdsa, or RSA with at least 2048 bits.** Give the private one, which is the file without `.pub`.
- **For a file in the vault,** like a licence, use `--file`: `cops vault set app_license --file license.txt`.
- **In a script,** send the value by stdin: `cops vault set db_password < password.txt`. For the kind `fields`, send one `name: value` in each line.
- **For a password that nobody has to know,** use `--generate`. It works for `text`, `token` and `login`.

No option takes the value itself, because it would stay in the history of your shell.

## Replace one

Save it again with the same name. What you do not say stays as it was, like the user:

```bash
cops vault set registry
```

The new value counts from the next command. But a file that a task has already written in a host still has the old one, until you run that task again.

### Replace the SSH key of the hosts

Make another key beside the old one, and change at the end. The hosts only know the old one, so with a new one in its place capiops would be locked out of all of them at once. That is why capiops stops when you try: in a terminal it shows where the key is used and asks, and in a script it refuses, unless you add `--force`. An old key that capiops generated cannot be recovered.

**1. Make the new key,** with another name:

```bash
cops vault set production_2 --kind ssh_key --user deploy --generate
```

**2. Put it on the hosts,** with a task. It gets in with the old key, that still works:

```yaml
# tasks/new-key.yaml
- name: new-key
  hosts: all
  steps:
    - name: the new key gets in too
      run: |
        key="${{ vault.production_2.public_key }}"
        grep -qxF "$key" ~/.ssh/authorized_keys || echo "$key" >> ~/.ssh/authorized_keys
```

**3. Change the name in `hosts.yaml`,** to `access: production_2`, and see if all of them answer, with `cops exec all -- uptime`.

**4. Delete the old one,** with `cops vault delete production`. Take its line out of the `authorized_keys` of the hosts too: until then, whoever has a copy of that key still gets in.

If the old key was stolen, do the same, without waiting.

## Know before it expires

Say the last day that a password or a token is good. An empty day takes it out:

```bash
cops vault edit github --expires 2030-01-31
cops vault edit github --expires ""
```

From 30 days before, `cops vault list`, `cops vault show` and `cops status` warn you. It is only a warning: capiops goes on using a secret that has expired. For a certificate you do not say anything, because the day is written in it.

## See where one is used, and delete it

```bash
cops vault show registry
```

```
name       registry
kind       login
user       robot
secret     password (never shown)
expires    never
created    2026-12-31 16:54, by the owner
updated    2026-12-31 16:56, by the owner
last used  2026-12-31 16:54
in a host  `access: registry`
in a task  `${{ vault.registry.user }}`, `${{ vault.registry.password }}`

Used by
  task example-vault (tasks/example-vault.yaml)
```

`cops vault list` shows all of them, with how many places use each one.

To delete one, use `cops vault delete registry`. If something uses it, capiops shows where and asks if you are sure. In a script nobody can answer, so it is not deleted, unless you add `--force`. **It cannot be undone**, and what uses it stops working: take it out of those places first.

## Passwords to get into the hosts

An SSH key is better, but some hosts only take a password. If several of them have the same user and password, save it once as a `login`, and use its name in `access`, as with a key. For only one host, capiops can ask for the password when you add it:

```bash
cops host create web1 192.0.2.10 --user admin --ask-password
```

The password goes to the vault, and only its name goes to `hosts.yaml`. You can also write it yourself, and the one of `sudo` too:

```yaml
# hosts.yaml
hosts:
  web1:
    address: 192.0.2.10
    user: admin
    password: ${{ vault.ssh_web1 }}           # to get in
    sudo_password: ${{ vault.sudo_web1 }}     # if sudo asks for a password
```

A password written directly in the file is refused. If the `sudo` password is in a `login`, use the field: `${{ vault.admin.password }}`. To type it only once, without saving it, add `--ask-sudo` to `cops run` or `cops exec`.

## Who can look after it

On your own computer, only you. On a server, the admins of the project, and [who you choose with the mark `vault`](../server/users.md#look-after-the-vault), who does not need to be an admin. All of them can create, replace and delete, and none can see a value.

An operator uses the secrets through the tasks that they run, and does not see the page of the vault.

## How long it stays open

This is only about your own computer. capiops asks for the master password when it needs it. After that, the vault stays open in all your terminals, until 15 minutes pass without anybody using it. You can change this time, or open and close the vault yourself:

```bash
cops config edit vault_minutes 60     # one hour; 0 always asks
cops vault open                       # for the next commands, and for an AI agent
cops vault close                      # forget it now
```

While the vault is open, any program that runs with your user can use what is in it. So choose a time that makes sense for your computer.

capiops does not keep your master password during this time. It keeps a key, only in the memory of Linux, which disappears when the time ends or the computer restarts. On other systems, it asks every time.

A script cannot answer the question, so for scripts [use a variable](projects.md#without-typing-it). To change the master password, use `cops vault password`.

## On a server

A capiops server has to work when nobody is there, also after it restarts. So its vault has no master password: it opens by itself, with a random key that the server creates the first time.

Where this key is depends on how you installed the server:

| Installed with | Where the key is |
|---|---|
| `cops server install` | In `/etc/credstore.encrypted/capiops.server_key`, encrypted by systemd. It only works on that computer |
| Docker, or a computer where systemd cannot do this | In `.capiops/server.key`, beside the data. Only the server can read it |

What this means for you:

- **Who is root on the server can read what is in the vault.** With Docker, so can anybody who copies the whole volume. Protect both as you protect your most important passwords.
- **If the key is lost, the vault is lost.** Copying the directory of the data to another server does not take the key with it. To move to another server, use a [backup](backup.md#of-a-server): you choose a password for it, and with it the vault comes back.
- **The key is not in the backup**, so the backup is only as safe as the password that you choose for it.

If the data came from a computer that had a master password, the server asks for that password once. After that, it opens the vault by itself.

## What happens behind

- **No value ever comes back.** No command, page, tool or route of the API shows one, not even to the owner. You can only use it, replace it or delete it.
- **The private key of an `ssh_key` is never written to the disk as it is.** In the database it is encrypted, and when it is needed it stays only in the memory of capiops. The program `ssh` does not get it either: it asks capiops to sign the entrance, and the host only sees the signature.
- **With `access`, no other key is tried.** The keys that you have in `~/.ssh` are not offered to that host.
- **A replaced or deleted credential stops at once.** The connections that capiops left open with the old one are not used anymore.
- **On the screen and in the history, a value appears as `***`.** This does not work if your script transforms it, for example into base64, so avoid printing it. The history also says which secrets each execution used, by name.
- **Each project has its own secrets.** A task of one project cannot use the ones of another.
- **They do not go to Git.** The vault is in `.capiops/`, which stays outside of it, so who clones the project does not get them. To have a copy, [make a backup](backup.md).

### The private key and the tasks

A task cannot use the private key of an `ssh_key`, nor its password. Whoever can write a task could print the key, and then get into the hosts without capiops. The public key is always free.

If a task really needs the private one, for example to put it in a program that signs in to another place, an admin can allow it:

```bash
cops vault edit production --allow-tasks
```

It is better to make a key only for that, and not to open the one of the hosts. When you replace a key, the new one is closed again. To close it yourself, use `--allow-tasks=false`.
