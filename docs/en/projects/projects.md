# Projects

A project is a directory with some servers and what you do with them. Most people need only one. Make another when things should not mix, like the servers of each client.

**You are in the project whose directory you are in**, as with Git. The commands are about it:

```bash
cops init shop
cd shop
cops host create web1 192.0.2.10 --user root
cops exec all -- uptime
```

To work on another one, go into its directory. Without leaving where you are, use its name: `cops run site --project shop`. Anywhere else, a command that needs a project stops and says it. It never guesses, so that a task does not run in the wrong place.

What is of all projects works in any directory: `status`, `ui`, `backup`, `restore`, and the master password.

## Create one

| I want | Command |
|---|---|
| A new directory | `cops init shop` |
| The directory where I am | `cops init` |
| A name that is not the one of the directory | `cops init ~/work/shop/servers --name shop` |
| One that came from Git | `cops init`, inside of it. Its files stay as they are. The passwords do not come with Git: save them again |

In the browser, it is **New project**. There, without choosing a directory, it goes to `~/.local/share/capiops/projects`.

Use a directory only for the project: the [backup](backup.md) takes everything that is in it.

## Where things are

`cops status` shows it, and so does **Settings**, in the browser.

```
shop/                             a project, where you want
  hosts.yaml                      its servers
  hosts/                          more servers, if you want more files
  tasks/                          its tasks
  files/                          what the tasks send
  config.yaml                     its settings
  .capiops/                       its history and its passwords, encrypted

~/.local/share/capiops/           what is of all of them
  .capiops/                       the key that the master password opens
  projects/                       the list: a link to each project

~/.config/capiops/config.yaml     the settings of all projects
```

- **To move a project**, move its directory and run `cops init` in the new place. If the directory has another name now, add `--name` with the one that it had.
- **To remove one**, use `cops project delete shop`. It leaves the list, and no file is deleted: delete the directory yourself if you do not want it anymore, before or after. One that was made in the browser without choosing a directory has its files in `projects/`: delete `projects/shop` there.
- **To keep one in Git**, use `git init` inside of it: `.capiops/` stays outside by itself.

## The master password

You choose it once, the first time that there is something to protect. capiops suggests six words, which are easy to type and hard to guess: use them, or any password of yours with 10 characters or more. The longer, the better.

- **Keep it in a password manager.** capiops does not write it anywhere, so nobody can recover it for you, and without it the saved passwords are lost.
- **To change it:** `cops vault password`, or **Change password** in the vault. It counts for all projects at once, and you do not save anything again.
- **What stays open, and for how long,** is in [Vault](vault.md#how-long-it-stays-open).

It works like a safe with the key inside of another safe. Each project has its own key, made at random. Those keys are kept locked by one more key, and only that last one is locked with your password. So changing the password locks one thing again, and not everything.

### Without typing it

For scripts, one of these variables opens all projects:

| Variable | What it has |
|---|---|
| `CAPIOPS_MASTER_PASSWORD_FILE` | The path of a file with the password, that only you can read (`chmod 600`). Prefer this one |
| `CAPIOPS_MASTER_PASSWORD` | The password |

[A server](vault.md#on-a-server) does not need them. Whoever can read that file, or the variables of the program, can open everything. On your own computer, typing it is safer.

## Another place for what is of all

`CAPIOPS_HOME=/srv/capiops` puts in that directory what would be in `~/.local/share/capiops` and in `~/.config/capiops`. The [Docker image](../server/docker.md) does it, with `/data`. Inside of a directory like that, capiops finds it by itself.

Without it, `XDG_DATA_HOME` and `XDG_CONFIG_HOME` count, if you use them.
