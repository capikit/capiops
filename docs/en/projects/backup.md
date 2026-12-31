# Backup

All your projects go in one encrypted file, and come back on this computer or on another one.

## Make one

```bash
cops backup
```

It asks for the master password (in [a server](#of-a-server), for one that you choose) and leaves a file like `capiops-2026-01-31-0900.tar.gz.age` where you are. To put it somewhere else, say the directory or the name: `cops backup /mnt/disk/`. In the browser, it is in **Settings**, **Download a backup**.

Only one project? `cops backup --project shop`, or the button in the settings of the project.

Each backup is opened and read until the end before capiops says that it is ready. Executions can go on meanwhile.

| It has | It does not have |
|---|---|
| Everything in the directory of each project, [wherever it is](projects.md#where-things-are): servers, tasks, files, templates and modules | Your SSH keys and `~/.ssh`, which are not in the projects |
| The history and the saved passwords | What a link inside a project points to: only the link goes |
| The settings, the identities of the servers that you confirmed, and the certificate of the [web interface](../interfaces/web.md) | Older backups that are inside a project |
| The users and their keys, which go on working. Not in the backup of only one project | |
| The [audit](../server/audit.md). Not in the backup of only one project | |

## Bring it back

```bash
cops restore capiops-2026-01-31-0900.tar.gz.age
```

In the browser, it is **Restore a backup**, in the page of the projects. Add `--project shop` to bring only one.

**It never writes over a project.** If one with the same name is there, nothing is restored: rename the directory of the old one first, or bring only another. If something goes wrong halfway, nothing is left behind. The settings that a new server already has, like its address, stay. The projects come back to `~/.local/share/capiops/projects`: move them to where you want, and run `cops init` there.

- **On a computer where capiops was not used yet,** the users, the settings and the master password come too. It is all as it was. Put your SSH key back as well.
- **Where it was,** the projects come in under the master password that you use there. The users and the settings stay the ones that you have. The audit too.

## The password

- A backup is opened with the **master password that you had on that day**. If you change it later, the older backups still need the old one.
- If you have no master password yet, it asks you to choose one for the file.
- Without the password, nobody opens the backup, and you do not either. Keep it in a password manager, **not beside the backup**.

## Every day, by itself

A schedule cannot answer questions, so it reads the password from [a file](projects.md#without-typing-it). A line for `crontab -e`:

```
0 3 * * * CAPIOPS_MASTER_PASSWORD_FILE=$HOME/.capiops-password $HOME/.local/bin/cops backup /mnt/disk/
```

Copy the backups to another computer: a copy on the same disk goes away with it. And try to bring one back now and then, with `CAPIOPS_HOME` in an empty directory.

## Of a server

With the [server](../server/server.md) in use, the same commands count: `cops backup` leaves the file in your computer, and `cops restore` sends it. The browser does it too.

A server has no master password, so **you choose one for each backup**, with at least 10 characters. It opens that file, and nothing else. On another server, the passwords come under its own key. On your computer, if capiops was not used there yet, it becomes your master password.

The key of the server and its SSH key are not in the backup.

## Without capiops

The file is a common `.tar.gz` inside of [age](https://age-encryption.org), a known format. In an emergency, `age -d FILE | tar xz` opens it.
