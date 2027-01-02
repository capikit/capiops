# Backup

A backup saves all your projects in one encrypted file. With it, you can bring everything back on this computer or on another one.

## Make one

```bash
cops backup
```

capiops asks for the master password and leaves a file like `capiops-2026-01-31-0900.tar.gz.age` in the directory where you are. Before it says that the backup is ready, it opens the file and reads it until the end, to be sure that it works. Executions can continue meanwhile.

| To | Use |
|---|---|
| Save it in another place | `cops backup /mnt/disk/`, with a directory or the name of a file |
| Save only one project | `cops backup --project shop`, or the button in the settings of the project |
| Use the browser | **Settings**, then **Backup and directories**, and **Download a backup** |

### What is in it

| It has | Details |
|---|---|
| The projects | Everything in the directory of each one, [wherever it is](projects.md#where-things-are): servers, tasks, files, templates and modules |
| The history and the [vault](vault.md) | The passwords, SSH keys and tokens that you saved stay encrypted |
| The settings | Also the identities of the servers that you confirmed, and the certificate of the [web interface](../interfaces/web.md) |
| The users, their keys and the [audit](../server/audit.md) | The keys continue to work. A backup of only one project does not have this part |

**The SSH keys of `~/.ssh` are not in the backup**, because they are not in the projects. If your hosts use one of them, keep a copy in another place, or [save it in the vault](vault.md#save-one-that-you-already-have). Without it, you may not be able to get into the servers.

Two more things stay out. If a project has a link to a file outside of it, only the link is saved, and not the file. Older backups that are inside of a project are not saved either.

## Bring it back

```bash
cops restore capiops-2026-01-31-0900.tar.gz.age
```

capiops asks for the password and puts the projects in `~/.local/share/capiops/projects`. You can then move each one to where you want, and run `cops init` there.

To bring only one project, add `--project shop`. In the browser, use **Restore a backup**, on the page of the projects.

### On a new computer

If capiops was not used there yet, the users, the settings and the master password come too, and everything is as it was. If the new computer is a server, it keeps the settings that it already has, like its address. If your hosts use a key of `~/.ssh`, put it back too.

### Where you already use capiops

The projects come in and use the master password that you have there. Your users, your settings and your audit do not change.

**A backup never replaces a project.** If there is already one with the same name, nothing is restored. You can bring only another project, with `--project`, or make room for this one:

- If the project is in a directory that you chose, use `cops project delete shop`. It leaves the list, and its files stay where they are.
- If it is in `~/.local/share/capiops/projects`, rename its directory there.

If something goes wrong in the middle, capiops undoes what it started, and nothing is left behind.

## The password

A backup opens with the **master password that you had on the day that you made it**. If you change the password later, the older backups still need the old one. If you do not have a master password yet, capiops asks you to choose one for the file.

**Without the password, nobody can open the backup, not even you.** Keep it in a password manager, and not in the same place as the backup.

## Every day, by itself

A scheduled command cannot answer questions, so it reads the password from [a file that only you can read](projects.md#without-typing-it). Run `crontab -e` and add this line, which makes a backup every day at 3 in the morning:

```
0 3 * * * CAPIOPS_MASTER_PASSWORD_FILE=$HOME/.capiops-password $HOME/.local/bin/cops backup /mnt/disk/
```

Copy the backups to another computer too, because a copy on the same disk is lost if the disk breaks.

From time to time, test that you can bring one back. To do it without touching your projects, use `cops restore` with the variable `CAPIOPS_HOME` pointing to an empty directory.

## Of a server

If you use a [capiops server](../server/server.md), the commands are the same: `cops backup` saves the file on your computer, and `cops restore` sends it to the server. You can also use the browser.

What changes is the password. A server has no master password, so **you choose one for each backup**, with at least 10 characters. It opens only that file.

What happens to the vault depends on where you restore the backup:

- **On another server,** it is protected by the key of that server.
- **On your computer,** if capiops was not used there yet, the password of the backup becomes your master password.

The hosts with [`access`](hosts.md#how-capiops-gets-in) work at once, because their credential comes with the vault. The backup does not have the key that opens the vault of the server, nor the SSH key of the server itself.

## Without capiops

The backup is a common `.tar.gz` file, encrypted with [age](https://age-encryption.org), which is a known format. In an emergency, you can open it without capiops: `age -d FILE | tar xz`.
