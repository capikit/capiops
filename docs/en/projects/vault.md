# Vault

The vault keeps the passwords that your tasks and hosts need, so that you never write them in a file. They stay encrypted on your computer, and one [**master password**](projects.md#the-master-password) opens the ones of all your projects.

This page is about capiops on your own computer. On [a server](../server/server.md), there is no master password: [the vault opens by itself](#on-a-server).

## Save a password and use it

**1. Save the password, with a name.** The first time, capiops creates the vault and asks you to choose the master password:

```bash
cops vault set db_password
```

**Keep the master password in a password manager.** If you lose it, you lose what is in the vault, because nobody can recover it.

**2. Use the name in your files**, in the place of the password:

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

It works in a `run` too. There, the password goes in a variable of the shell and is not written in the script. But if your script gives it to a program as an argument, the other users of that server can see it in the list of programs that are running.

## Passwords to get into the hosts

If you get into a server with a password, capiops can save it when you add the host:

```bash
cops host create web1 192.0.2.10 --ask-password
```

The password goes to the vault, and only its name goes to `hosts.yaml`. The form **Add a host**, in the browser, does the same.

You can also write the names yourself:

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

If several hosts have the same password, write it once, in `defaults:` or in the group. A password written directly in the file is refused.

To use a `sudo` password only once, without saving it, add `--ask-sudo` to `cops run` or `cops exec`.

## How long it stays open

capiops asks for the master password when it needs it. After that, the vault stays open in all your terminals, until 15 minutes pass without anybody using it. You can change this time, or open and close the vault yourself:

```bash
cops config edit vault_minutes 60     # one hour; 0 always asks
cops vault open                       # for the next commands, and for an AI agent
cops vault close                      # forget it now
```

While the vault is open, any program that runs with your user can use the passwords. So choose a time that makes sense for your computer.

capiops does not keep your master password during this time. It keeps a key, only in the memory of Linux, which disappears when the time ends or the computer restarts. On other systems, it asks every time.

A script cannot answer the question, so for scripts [use a variable](projects.md#without-typing-it).

## Other commands

| To | Use |
|---|---|
| See the names that are saved | `cops vault list` |
| Save a file, like a certificate | `cops vault set certificate < cert.pem` |
| Change a password | `cops vault set db_password`, again |
| Delete a password | `cops vault delete db_password` |
| Change the master password, of all projects | `cops vault password` |

## Who can see a password

- **No command shows a saved password.** You can only replace it or delete it.
- **On the screen and in the history, it appears as `***`.** This does not work if your script transforms the password, for example into base64, so avoid printing it.
- **Each password goes only to what uses it:** the script that mentions its variable, or the file that has it.
- **Each project has its own passwords.** A task of one project cannot use the ones of another.
- **They do not go to Git.** The vault is in `.capiops/`, which stays outside of it, so who clones the project does not get the passwords. To have a copy, [make a backup](backup.md).
- **Avoid writing the master password in `.zshrc`.** It works, but then every program that you open can read it.

## On a server

A capiops server has to work when nobody is there, also after it restarts. So its vault opens by itself, with a random key that the server creates the first time. You do not type anything, and there is no password to keep.

Where this key is depends on how you installed the server:

| Installed with | Where the key is |
|---|---|
| `cops server install` | In `/etc/credstore.encrypted/capiops.server_key`, encrypted by systemd. It only works on that computer |
| Docker, or a computer where systemd cannot do this | In `.capiops/server.key`, beside the data. Only the server can read it |

What this means for you:

- **Who is root on the server can read the passwords.** With Docker, so can anybody who copies the whole volume. Protect both as you protect your most important passwords.
- **If the key is lost, the passwords are lost.** Copying the directory of the data to another server does not take the key with it. To move to another server, use a [backup](backup.md#of-a-server): you choose a password for it, and with it the saved passwords come back.
- **The key is not in the backup**, so the backup is only as safe as the password that you choose for it.

If the data came from a computer that had a master password, the server asks for that password once. After that, it opens the vault by itself.
