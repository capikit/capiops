# Troubleshooting

## When connecting

**this host is not known yet, or its identity changed**
Run `cops host trust NAME`, or press **See its identity** in the page of the host, and confirm. If you had connected to it before and did not reinstall the server, stop and find out why its identity changed.

**this server has another identity than the one that was known**
The same: it was installed again, or it is not your server. If you are sure that it is the first, run the command that the message shows, which forgets the old one, and try again.

**the host did not accept your SSH key or password**
Try `ssh user@address`. If it asks for a password, your key is not there yet: `ssh-copy-id user@address` puts it there. If it works there and not here, check `user`, `port` and `key` in `hosts.yaml`. If your key has a password, use `ssh-agent` or the `key_password` [from the vault](projects/vault.md).

**address not found**
The `address` is wrong, or the name is not in your `~/.ssh/config`.

**the host did not answer in time** or **refused the connection on this port**
The server is off, a firewall, a disconnected VPN or the wrong port.

**a new group, or a change in the SSH of the host, does not count yet**
The connection stays open for a minute after the last command, and a user who was put in a group is only in it in a new one. Wait a minute, or turn that off with `cops config edit ssh_seconds 0`.

## With sudo

**sudo on this host asks for a password**
Use `--ask-sudo` to type it now, or save it in the vault as `sudo_password`.

**the sudo password was not accepted**
The password is wrong, or the user is not allowed to use sudo.

## With the vault

**the vault is closed: the master password is missing**
In a terminal, it asks for it. A script needs [a variable](projects/projects.md#without-typing-it).

**that is not the master password of this vault**
It is the same for all projects. For a backup, it is the one that you had on the day when it was made.

**only the server opens this vault**
The command was run in the computer of the capiops server, but not by the server. Use it [from another computer](server/server.md#use-it-from-your-computer), or in the browser.

**the key of this server is not the one of its vault**
The data was copied from another server, or the key was lost. The passwords do not open without it: move `/var/lib/capiops` to another place, install the server again and [bring a backup back](projects/backup.md#bring-it-back).

**the secret "x" is not in the vault**
Save it with `cops vault set x`, or check the name in `cops vault list`.

## In the files

**something was not closed or separated**
There are quotes missing around a `${{ ... }}` inside `{ }`. Write `{ to: "${{ dir }}/x" }`.

**invalid YAML near here**
The mistake is in that line or right after it. It is almost always one space too many or too few at the start, or a `:` in the middle of a text without quotes.

**unknown module "x"**
The name is misspelled. If it is `module.x`, the directory `modules/x/` with its `module.yaml` is missing.

**"module.x" is an official module that is not in this project**
Install it with `cops module install x`. If it is in `modules.yaml` and its files are not here, as in a new clone, `cops module install` brings all that the project uses. See [Official modules](tasks/official.md).

**the module "module.x" is disabled in this project**
Somebody turned it off with `cops module disable x`. To use it again: `cops module enable x`.

**"x" is a module of this project: write module.x**
The [modules of the project](tasks/modules.md) are always written with `module.`, and the ones that come with capiops are not.

**unknown option "x"**
The name is misspelled, or in the wrong place. See the ones of each module with `cops module show copy`, or in [Built-in modules](tasks/builtin.md).

**There is no project yet**
Create one with `cops init shop`, or in the browser with `cops ui`.

**there is no project here**
The commands are about the project whose directory you are in. Go into it, or say its name: `--project shop`. `cops project list` shows where each one is.

**is not in your list yet**
You are in a project that capiops does not know, like one that came from Git. Run `cops init`.

**is not in ... anymore**
The directory of that project was moved or deleted. If you moved it, run `cops init` in its new place. If you deleted it, take it out of the list: `cops project delete shop`.

**A command shows other hosts than the ones that I expected**
In the directory of a project, the commands are about it. Outside, they are about the [server](server/server.md) where you signed in. `cops status` says which one it is now.

**is only for a capiops installed on a server**
Users and keys do not exist in your own computer, because there is only you. See [On a server](server/server.md).

**sudo: cops: command not found**
Some systems, like Rocky and Fedora, do not look in `/usr/local/bin` with sudo. Say the whole path: `sudo /usr/local/bin/cops server link`.

**no project was chosen**
In a server there is no directory to say it: choose it with `cops use NAME`.

**the certificate of the server is not the one that you confirmed**
If capiops was installed again there, or its data is new, run `cops login` again and compare the fingerprint. If nothing changed there, do not go on: somebody can be in the middle.

**does not accept this key anymore**
It was deleted there, or the user was. Run `cops login` again.

**Where are my files?** `cops status` shows it.

## While running

**The task stopped halfway.** The step with `✗ failed` shows the output of the command. Fix it and run again: what was already right shows up as `ok` and is not done again. Each `run` without `creates` runs once more.

**the output is kept in the vault, which is closed**
The output of the commands is only saved encrypted. Open the vault with `cops vault open` and look again.

**there was output, but it was not kept**
The vault was not open when it ran, so nothing was saved, and it cannot be seen anymore. For the next ones, create the vault with `cops vault init` and keep the master password set.

**the task x needs root**
A task that has `sudo: true` was used by another that does not. Write `sudo: true` in the one that you run.

**this host does not have the program that runs the module**
The module is in Python or another language that the host does not have. Install it before, with a `package` step, or write the module in shell.

**the module ended without an answer**
It has to write the [answer](tasks/modules.md#what-it-answers) in a single line.

**no directory on this host allows running programs**
`/tmp`, `/var/tmp` and the home of the user are mounted with `noexec`. capiops needs one of them.

**stopped without notice**
The terminal that was running it was killed. The steps already done count; run the task again.

## Before asking for help

```bash
cops version
cops exec web1 -- uname -a
```

The first one tells your version, with the commit and the day of its source, and the second one whether the connection works.
