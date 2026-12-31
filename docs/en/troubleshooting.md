# Troubleshooting

Look for a part of the message that is on your screen, with `Ctrl+F`. Below each message is why it happens, and then what to do.

If your message is not here, `cops status` shows which project or server the commands are about, and `cops lint` looks for mistakes in the files.

## When connecting

### `this host is not known yet, or its identity changed`

Each server has its own identity, which capiops checks before it connects. Either nobody confirmed the identity of this one yet, or it is not the same as before.

- **If it is the first time,** run `cops host trust NAME` and confirm. In the browser, open the page of the host and press **See its identity**, in **Details**.
- **If you connected to it before** and did not install the server again, stop. Find out why the identity changed before you go on, because another computer can be answering in its place.

### `this server has another identity than the one that was known`

The server was installed again, or another computer is answering in its place.

If you are sure that it was installed again, run the command that the message shows. It forgets the old identity, and then you can try again. If you are not sure, do not connect.

### `the host did not accept your SSH key or password`

The user, the key or the password is not the right one for this host. To find out which, try without capiops: `ssh user@address`.

- **If it asks for a password,** your key is not there yet. Run `ssh-copy-id user@address` to put it there.
- **If the host has [`access`](projects/hosts.md#how-capiops-gets-in),** the key is the one of the vault, and not yours. See its public part and its user with `cops vault show NAME`, and [put it on the host](projects/vault.md#get-into-the-hosts-with-an-ssh-key). If somebody replaced that key with `--force`, the hosts still have the old one.
- **If you use a [capiops server](server/server.md) and the host has no `access`,** the key is the one of that server. An admin sees it with `cops status`. Put that line at the end of `~/.ssh/authorized_keys` in the host, or change to a [key of the vault](projects/vault.md#get-into-the-hosts-with-an-ssh-key).
- **If it works there and not in capiops,** check `user`, `port`, `key` and `access` in `hosts.yaml`, also in `defaults`. A `user` written there wins over the one of the credential.
- **If your key has a password,** use `ssh-agent`, or save the key with its password in the [vault](projects/vault.md#save-one-that-you-already-have) and use it in `access`.

### `address not found`

The `address` in `hosts.yaml` is wrong, or it is a name that is not in your `~/.ssh/config`. Correct it with `cops host edit`.

### `the host did not answer in time`

The server is off, or something between you and it stops the connection. Check that the server is on, that your VPN is connected and that no firewall is in the way.

### `the host refused the connection on this port`

There is a computer at that address, but SSH does not answer on that port. Check `port` in `hosts.yaml`, whether SSH is running there, and the firewall.

### A new group, or a change in the SSH of the host, does not count yet

capiops keeps the connection open for a minute after the last command, and the change only counts in a new connection. For example, a user that you put in a group is only in it the next time that they come in.

Wait a minute and try again. If this happens often, turn it off with `cops config edit ssh_seconds 0`. Each command then connects again, so it is a bit slower.

## With sudo

### `sudo on this host asks for a password`

The task or the command needs root, and the user of this host has to type a password for that. Add `--ask-sudo` to type it now, or save it [in the vault](projects/vault.md) as `sudo_password`, so that it is not asked again.

### `the sudo password was not accepted`

The password is wrong, or the user is not allowed to use sudo. Get in with `cops ssh NAME` and try `sudo -v` there.

### `sudo: cops: command not found`

Some systems, like Rocky and Fedora, do not look in `/usr/local/bin` when you use sudo. Write the whole path: `sudo /usr/local/bin/cops server setup`.

## With the vault

### `the vault is closed: the master password is missing`

Something needs the vault, and nobody could type the master password. In a terminal, capiops asks for it. In a script, give it with [a variable](projects/projects.md#without-typing-it).

### `that is not the master password of this vault`

The password is wrong. There is only one, for all projects. When you restore a backup, the right one is the password that you had on the day when the backup was made.

### `only the server opens this vault`

You ran the command inside the computer of the capiops server, but only the server itself has the key of that vault. Use it [from your own computer](server/server.md#use-it-from-your-computer), with `cops login`, or in the browser.

### `the key of this server is not the one of its vault`

The data was copied from another server, or the key was lost. Without that key, the vault cannot be opened.

1. Move `/var/lib/capiops` to another place, and do not delete it.
2. Install the server again.
3. [Bring a backup back](projects/backup.md#bring-it-back).

### `the secret "x" is not in the vault`

A file uses a name that was not saved, that was saved in another way, or that was deleted. See the names with `cops vault list`. If it is missing, save it with `cops vault set x`. When the name is in `access`, it has to be an SSH key or a login: `cops vault set x --kind ssh_key --generate`.

### `the secret "x" has more than one field, so say which one`

The secret has parts, like a user and a password. Write the one that you want, as in `${{ vault.x.password }}`. The message shows the ones that exist.

### `private_key of the secret "x" is not for tasks`

This SSH key only gets into the hosts, with `access`. A task cannot read it, so that nobody prints it. If the task really needs a private key, see [The private key and the tasks](projects/vault.md#the-private-key-and-the-tasks).

## In the files

### `something was not closed or separated`

It is almost always a `${{ ... }}` inside `{ }` without quotes. Put quotes around it: `{ to: "${{ dir }}/x" }`.

### `invalid YAML near here`

The mistake is in that line or right after it. Look for one space too many or too few at the start of the line, or for a `:` in the middle of a text. A text with `:` needs quotes around it.

### `unknown module "x"`

The name is misspelled, or the module is not in the project. See the ones that you can use with `cops module list`. If it is `module.x`, the project needs the directory `modules/x/` with a `module.yaml` inside.

### `"module.x" is an official module that is not in this project`

Official modules are not inside capiops: each project installs the ones that it uses. Run `cops module install x`. See [Official modules](tasks/official.md).

If you have just cloned the project, `cops module install` without a name brings everything that is in its `modules.yaml`.

### `the module "module.x" is disabled in this project`

Somebody turned it off with `cops module disable x`. If it can be used again, run `cops module enable x`.

### `"x" is a module of this project: write module.x`

The [modules of the project](tasks/modules.md) always have `module.` before the name, so that they are not mistaken for the ones that come with capiops. Write `module.x` in the step.

### `unknown option "x"`

The option is misspelled, or is in the wrong place, like inside the module when it should be beside it. See the options of a module with `cops module show copy`, or in [Built-in modules](tasks/builtin.md).

## Projects and servers

### Where are my files?

Run `cops status`. It shows where everything is.

### `There is no project yet`

capiops needs a project to know which servers to look after. Create one with `cops init shop`.

### `there is no project here`

The commands are about the project of the directory where you are, and this directory is not in one. Go into the directory of the project, or say its name with `--project shop`. To see where each project is, run `cops project list`.

### `is not in your list yet`

You are in the directory of a project that capiops does not know, for example one that you have just cloned with Git. Run `cops init` there. The files stay as they are.

### `the project "shop" is not in ... anymore`

The directory of the project was moved or deleted.

- **If you moved it,** run `cops init --name shop` in the new place.
- **If you deleted it,** take it out of the list with `cops project delete shop`.

### A command shows other hosts than I expected

In the directory of a project, the commands are about that project. In any other place, they are about the [server](server/server.md) where you signed in. Run `cops status` to see which one it is now.

### `is only for a capiops installed on a server`

Some commands, like the ones for users and keys, do not make sense on your own computer, because there is only you. To use them, install capiops [on a server](server/server.md).

### `no project was chosen`

On a capiops server there is no directory to say which project you want. Choose one with `cops use NAME`.

### `the certificate of the server is not the one that you confirmed`

capiops was installed again on that server or its data is new, or somebody is between you and the server.

- **If it was installed again,** run `cops login` once more, and compare the fingerprint with the one that the server shows.
- **If nothing changed there,** do not go on, and find out what is answering in its place.

### `does not accept this key anymore`

The key of this terminal was deleted on the server, or your user was. Run `cops login` again. If you cannot get in, talk to the admin.

## While running

### The task stopped halfway

A step failed. Look for `✗ failed`: right below it is the output of the command. Correct the problem and run the task again.

It is safe to repeat the steps that were already right, because they show up as `ok` and are not done again. The exception is a `run` without `creates`, which runs every time.

### `the output is kept in the vault, which is closed`

The output of the commands is saved encrypted, because it can have something private. Open the vault with `cops vault open`, and look again.

### `there was output, but it was not kept`

The vault was not open when the command ran, so the output could not be saved, and it cannot be recovered. For the next times, create the vault with `cops vault init`, and keep it open while something runs. In a script, [give the master password](projects/projects.md#without-typing-it).

### `the task x needs root`

The task that you ran uses another one that has `sudo: true`, but does not have it itself. Write `sudo: true` in the task that you run.

### `this host does not have the program that runs the module`

The module was written in a language that the host does not have, like Python. Install that language before, with a `package` step, or write the module in shell.

### `the module ended without an answer`

A module has to write its [answer](tasks/modules.md#what-it-answers) in a single line, and this one did not. If the module is yours, check that it always gets to that line.

### `no directory on this host allows running programs`

capiops has to run a small program on the host. `/tmp`, `/var/tmp` and the home of the user are all mounted with `noexec`, which does not let any program run there. Take `noexec` out of one of them.

### `the program that was running this stopped without notice`

The terminal or the program that was running the task was killed. The steps that ended still count, so run the task again.

## Before asking for help

Run these two commands, and send what they show:

```bash
cops version
cops exec web1 -- uname -a
```

The first one shows your version, with the commit and the day of its source. The second one shows whether the connection works. Take out any name or address that you do not want to share.
