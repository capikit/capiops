# Projects

A project is a directory with some servers and what you do with them. Most people need only one. Create another when things should not mix, like the servers of each client.

## Create a project

```bash
cops init shop
cd shop
cops host create web1 192.0.2.10 --user root
cops exec all -- uptime
```

The first command creates the directory `shop`. The other ones go into it, add a server and check that it answers.

There are other ways to start:

| You want | Use |
|---|---|
| To use the directory where you are | `cops init` |
| To give the project a name that is not the one of the directory | `cops init ~/work/shop/servers --name shop` |
| To use a project that came from Git | `cops init`, inside of its directory. The files stay as they are, but the passwords do not come with Git, so you save them again |
| To use the browser | **New project**. If you do not choose a directory, the project goes to `~/.local/share/capiops/projects` |

Keep in this directory only what is part of the project, because the [backup](backup.md) saves everything that is in it.

## Choose the project of a command

As with Git, a command is about the project of the directory where you are. To work on another project, go into its directory, or say its name:

```bash
cops run site --project shop
```

If you are outside of any project and do not say a name, the command stops and tells you. capiops does not guess, because a task could run on the wrong servers.

Some commands are about all projects, so they work in any directory: `status`, `ui`, `backup`, `restore` and the ones of the master password.

## Where things are

To see where your projects and settings are, use `cops status`, or open **Settings** in the browser. This is what each directory has:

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

## Move, remove or keep in Git

**To move a project,** move its directory and run `cops init` in the new place. If you also changed the name of the directory, add `--name` with the old name, so that capiops knows that it is the same project.

**To remove a project,** use `cops project delete shop`. It leaves the list, but no file is deleted. If you do not want the files anymore, delete the directory yourself, before or after.

A project that you created in the browser without choosing a directory, or that came back from a backup, has its only files in `~/.local/share/capiops/projects/shop`. To remove one like this, delete that directory, and its files go with it.

**To keep a project in Git,** run `git init` inside of it. The directory `.capiops/`, with the history and the passwords, already stays outside of Git.

## The master password

The master password protects the passwords that you save in capiops, in all projects. You choose it only once, when there is something to protect for the first time.

capiops suggests six words, which are easy to type and hard to guess. You can use them, or choose a password of yours with at least 10 characters. The longer it is, the better.

**Keep it in a password manager.** capiops does not write it anywhere, so nobody can recover it for you. Without it, the saved passwords are lost.

To change it, use `cops vault password`, or **Change password** in the page of the vault. The change counts for all projects at once, and you do not need to save the other passwords again.

You do not type it in every command, because the vault [stays open for some time](vault.md#how-long-it-stays-open).

<details>
<summary><b>How one password opens all projects</b></summary>

Each project has its own key, made at random, that encrypts its passwords. One more key locks the keys of the projects, and your master password locks only this last one. That is why changing the password is fast: only one key is locked again.

</details>

### Without typing it

A script cannot type the password, so it reads it from one of these variables:

| Variable | What to put in it |
|---|---|
| `CAPIOPS_MASTER_PASSWORD_FILE` | The path of a file with the password. Prefer this one, and let only your user read the file, with `chmod 600` |
| `CAPIOPS_MASTER_PASSWORD` | The password itself |

Who can read this file, or the variables of the program, can open the passwords of all projects. So, when you use capiops yourself, typing the password is safer.

[A capiops server](vault.md#on-a-server) does not need these variables, because its vault opens by itself.

## Another place for what is of all projects

If you want the data and the settings of capiops in another place, set the variable `CAPIOPS_HOME`, for example `CAPIOPS_HOME=/srv/capiops`. This directory then has what would be in `~/.local/share/capiops` and in `~/.config/capiops`. The [Docker image](../server/docker.md) does this, with `/data`.

When you are inside of a directory like this, capiops finds it even without the variable.

If you do not set `CAPIOPS_HOME`, capiops follows `XDG_DATA_HOME` and `XDG_CONFIG_HOME`, the variables that many Linux programs use for this.
