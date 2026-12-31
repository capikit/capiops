# Vault

It keeps passwords encrypted, each one in its project. One [**master password**](projects.md#the-master-password) opens the ones of all projects.

On [a server](../server/server.md) there is no master password: [the server opens it alone](#on-a-server).

## Use it

**1. Save a password.** The first time, the vault is created, and you choose the master password:

```bash
cops vault set db_password
```

**2. Use its name** in the files:

```yaml
# tasks/example-vault.yaml
- name: example-vault
  hosts: all
  vars: { password: "${{ vault.db_password }}" }
  steps:
    - name: configuration
      file:
        path: /etc/app.conf
        content: "password=${{ vault.db_password }}\n"
        mode: "0600"
        state: present

    - name: check the password
      run: test -n "${{ password }}" && echo "the password is here"
```

It works inside `run` too. The password is never written in the script: it goes in a variable of the shell, so it does not show up in the list of programs of the host, unless the script gives it to a program as an argument.

## How long it stays open

The master password is asked when it is needed. Then the vault stays open for 15 minutes since the last use, in every terminal of yours.

```bash
cops config edit vault_minutes 60     # one hour; 0 always asks
cops vault open                       # for the next commands, and for an AI agent
cops vault close                      # forget it now
```

What it remembers is a key, and not your password. It is only in the memory of Linux, and goes away when the time ends or the computer restarts. While it is open, any program of your user can use the passwords, so choose a time that makes sense for your computer. On other systems, it asks every time.

In a script, where nobody can answer, [use a variable](projects.md#without-typing-it).

## On a server

A server works when nobody is there, also after it starts again. So its vault opens by itself, with a random key that the server makes the first time. You type nothing and have nothing to keep.

| Where the server is | Where the key is |
|---|---|
| `cops server install` | Encrypted by systemd, in `/etc/credstore.encrypted/capiops.server_key`. It works only in that computer |
| Docker, or a computer where systemd cannot do it | In `.capiops/server.key`, beside the data, that only the server can read |

- **Who is root on the server can read the passwords.** With Docker, also who copies its whole volume. Look after both as the most important ones.
- **The key does not go in a backup.** You choose a password for each [backup](backup.md#of-a-server), and with it the passwords come back in another server.
- **If the key is lost, the passwords are lost.** Copying the directory of the data to another server does not take the key: use a backup.
- If the data came from a computer that had a master password, the server asks for it once, and from then on opens alone.

## Passwords to get into the hosts

```yaml
# hosts.yaml
hosts:
  web1:
    address: 192.0.2.10
    user: admin
    password: ${{ vault.ssh_web1 }}           # if it does not take a key
    key_password: ${{ vault.my_key }}         # if your SSH key has a password
    sudo_password: ${{ vault.sudo_web1 }}     # if sudo asks for a password
```

The form of **Add a host**, and `cops host create web1 192.0.2.10 --ask-password`, do both things for you: the password goes to the vault, and only its name to the file.

If several hosts have the same password, put it in `defaults:` or in the group. capiops refuses a password written directly in the file.

Just this once, without saving anything? Use `--ask-sudo`.

## Other commands

| I want to | Command |
|---|---|
| See the saved names | `cops vault list` |
| Save a file, like a certificate | `cops vault set certificate < cert.pem` |
| Change the value | `cops vault set db_password`, again |
| Delete it | `cops vault delete db_password` |
| Open it for a while | `cops vault open` |
| Close it now | `cops vault close` |
| Change the master password, of all projects | `cops vault password` |

## What you need to know

- **Lose the master password of your computer and you lose the passwords.** There is no recovery. Keep it in a password manager.
- **The vault is in `.capiops/`, outside Git.** Whoever clones the project does not get the passwords. If you want a copy, [make a backup](backup.md).
- **No command shows a value back.**
- **On the screen and in the history, the password becomes `***`.** It only escapes if your script transforms it, for example into base64.
- **Each password only goes to who uses it:** the script that mentions its variable, or the file that contains it.
- **Each project has its own passwords.** A task of one does not reach the ones of another.
- Writing the master password in `.zshrc` works, but then every program that you open can read it.
