# Users

When capiops is [on a server](server.md), create a user for each person who will use it, and choose which projects they see and what they can do there. On your own computer there are no users, because there is only you.

## Create a user

This lets Maria run the tasks of the project `shop`, on the hosts of the group `web`:

```bash
cops user create maria --project shop --role operator --on web
```

The answer has a link for her to come in with the browser. **It appears only once and works as a password**, so send it only to her and in a safe way. Once in, she can also connect her terminal, with [`cops login`](server.md#use-it-from-your-computer).

You can create users for your own devices too. If you lose the phone, you delete only the user of the phone:

```bash
cops user create phone --role admin --all-projects
```

In the web interface, all of this is in **Users**. The commands of this page are about the server in use, which is the one that `cops use` shows.

## What each role can do

| | viewer | operator | admin |
|---|---|---|---|
| See the hosts, the tasks, the files, and what ran, with its output | yes | yes | yes |
| Run the tasks that exist, on the hosts of `--on`: all, or [only some](#only-some-tasks) | | yes | yes |
| Stop an execution | | only their own | yes |
| Run any command with `exec`, change files and settings | | | yes |
| Save passwords in the vault, and add hosts | | | yes |

A viewer sees the output of everything that ran, on all the hosts of the project. Remember this if a task shows something private.

**Give the role of admin only to somebody that you trust with the whole server, even if it is in one project.** The page shows them only that project, but a task can [run commands on the server itself](../tasks/tasks.md#here), where the other projects are. To give only a part, use operator.

There is no role only for editing tasks, because whoever writes a task can run anything on the hosts.

What belongs to all projects needs an admin of all of them (`--all-projects`): creating projects, the users, the general settings, creating, opening and changing the vault, and the backup of everything.

## In which projects

A user sees only the [projects](../projects/projects.md) that you give, and the role can be different in each one. Maria can run tasks in `shop`, only look at `clinic`, and not even know that a third project exists.

```bash
cops user edit maria --project clinic --role viewer
cops user edit maria --project clinic --no-access
```

The first command gives access to `clinic`, and the second takes it away. With `--all-projects`, the person gets all of them, also the ones that you create later.

## Only some tasks

An operator can run all the tasks of the project, also the ones created later. To allow only some, use `--tasks`. A support team, for example, can restart the site and look at the disk, but not publish a new version:

```bash
cops user create maria --project shop --role operator --on web --tasks restart-nginx,check-disk
cops user edit maria --project shop --tasks restart-nginx,check-disk,clean-logs
cops user edit maria --project shop --tasks all
```

The last command allows all the tasks again. Separate the names with commas, and press Tab to complete them. In the web interface, choose them in **Users**, which is also the only place where you can choose a task that has a comma in its name.

The person still sees the other tasks, but cannot run them in any way: in the terminal, in the browser, by the API or with an AI agent.

- **The list keeps names.** If a task is renamed or deleted, its name stays in the list and allows nothing. But if somebody creates another task with that name, it is allowed. Take the old names out of the list.
- **A task that runs another one**, with [`task:`](../tasks/tasks.md), runs whole, even if the other one is not in the list.
- **`all` means every task.** If one of yours is really called `all`, rename it before you try to give only that one.
- **It works one project at a time.** An operator of all projects runs all the tasks.
- **[Schedules](schedules.md) do not look at this list**, because only an admin makes them.

If you want somebody to look before a task runs on some hosts, use [approvals](approvals.md).

## What an operator can change in a task

An operator runs a task as it was written, and can only fill in the variables that have no value. The ones that already have a value cannot be changed. An operator also cannot ask for `sudo` if the task does not have it, or take a file of the server that is outside of the project.

A task can use passwords of the vault without the operator seeing them. If the vault is closed, an admin of all projects has to open it first.

**If you write tasks for operators, think about the variables without a value**, because the operator chooses what goes there. In `run` and in `cron`, a value never becomes a command. But be careful when the task uses it:

- as a path, the name of a package or the name of another task;
- inside a file that is a script;
- in a command that another shell reads, like `bash -c "..."` and `ssh host "..."`.

## Day to day

| I want to | Command |
|---|---|
| See who there is, and when they last came in | `cops user list` |
| Change where somebody can run tasks | `cops user edit maria --project shop --on web,db` |
| Change which tasks somebody can run | `cops user edit maria --project shop --tasks check-disk` |
| Change the role | `cops user edit maria --project shop --role viewer` |
| Take a project away from somebody | `cops user edit maria --project shop --no-access` |
| Give a new token, because the old one was lost or leaked | `cops user token maria` |
| Delete somebody | `cops user delete maria` |

It all counts at once. A new token also ends all the keys and open browsers of that person.

To see who ran each thing, use `cops execution list`. When it names nobody, it was the owner. Who changed what is in the [audit](audit.md). Do not look for this in the logs of each host: there, everything comes in with the SSH key of the server.

These users are only of capiops. To create a Linux user inside the hosts, use the module [`user`](../tasks/builtin.md) in a task.

## Keys for programs

A script, or another program that uses the [API](../internals.md#the-api), needs a key. Create one for each program, so that you can take back only that one:

```bash
cops key create capiflow --read-only
```

With `--read-only`, the key sees everything that you see and changes nothing. Without it, the key does everything that you do.

| I want to | Command |
|---|---|
| Create a key that does everything that I do | `cops key create backup_script` |
| See my keys, and when each one was last used | `cops key list` |
| Take one back | `cops key delete capiflow` |

You can do the same in **Settings**, in the web interface. Each person sees only their own keys, and a key never does more than its user.

The program sends the key in each request, in the header `Authorization: Bearer cops_...`. All of them start with `cops_`, so that one forgotten in a file or in a log is easy to recognise.

The server does not keep the tokens and the keys themselves, only a hash, which is enough to check them. That is why it cannot show one again.
