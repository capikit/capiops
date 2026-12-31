# Users

Users exist only in a capiops [installed on a server](server.md), where other people come in by the web interface, by the API or from their terminal. On your own computer there is only you. The commands here are about the server in use.

Each one has a token of their own. If you lose the phone, you delete only the one of the phone.

```bash
cops user create phone --role admin --all-projects
cops user create maria --project shop --role operator --on web
```

The token shows up once, already in the link. capiops keeps only a hash of it. The same can be done in the web interface, in Users.

## In which projects

A user sees only the [projects](../projects/projects.md) that you give, each one with its own role: Maria can run tasks in `shop`, only look at `clinic`, and not know that a third one exists. `--all-projects` gives all of them, also the ones that you create later.

```bash
cops user edit maria --project clinic --role viewer
cops user edit maria --project clinic --no-access
```

## What each role can do

| | viewer | operator | admin |
|---|---|---|---|
| See hosts, tasks, files of the project, executions and their outputs | yes | yes | yes |
| Run the tasks that exist, on the hosts of `--on`: all, or [only some](#only-some-tasks) | | yes | yes |
| Stop an execution | | only their own | yes |
| Run commands with `exec`, change files and settings | | | yes |
| Save passwords in the vault, and add hosts | | | yes |

What is of all projects asks for an admin of all projects: creating a project, the users, the general settings, creating, opening and changing the vault, and the backup of everything.

**An admin of one project is somebody that you trust with everything.** The page shows them only that project, but a task can also [run commands on the server itself](../tasks/tasks.md#here), where the other projects are. To give only a part, use operator.

There is no role only to edit tasks, because whoever writes a task can run anything on the servers.

An operator runs a task as it was written:

- They give only the variables without a value, and not the ones that have one.
- They cannot ask for `sudo` in a task that does not have it.
- They cannot take a file of the server that is outside of the project.
- A value never becomes a command in `run` or in `cron`. But the operator chooses it, so think of what the task does with a variable without a value: as a path, as the name of a package, as the name of another task, inside a file that is a script, or in a command that another shell reads, like `bash -c "..."` and `ssh host "..."`.

A task can use the secrets of the vault without the operator seeing them, but an admin of all projects has to open the vault first.

## Only some tasks

An operator runs all the tasks of the project, also the ones made later. With `--tasks`, only the ones that you say. A support team, for example, restarts the site and looks at the disk, but does not deploy:

```bash
cops user create maria --project shop --role operator --on web --tasks restart-nginx,check-disk
cops user edit maria --project shop --tasks restart-nginx,check-disk,clean-logs
cops user edit maria --project shop --tasks all
```

The names go with commas, and Tab completes them. In the web interface, choose them in Users. A name with a comma can only be chosen there.

- It is worth the same in the terminal, in the browser, in the API and for an AI agent. The other tasks are seen, but not run.
- `all` is every task. If one of yours is really called `all`, change its name before you give only that one.
- A task that runs another one, with [`task:`](../tasks/tasks.md), runs whole, even if the other one is not in the list: whoever wrote it decided that.
- What counts is the name. If a task changes its name or is deleted, the name stays in the list and allows nothing. **If a new task takes that name, it is allowed.**
- An operator of all projects runs all the tasks. To choose some, give one project at a time.
- A [schedule](schedules.md) is made by an admin, so it does not look at the list of anybody.
- To have somebody look before a task runs on some hosts, use [approvals](approvals.md).

## Day to day

| I want to | Command |
|---|---|
| See who there is, and when they last came in | `cops user list` |
| Change where somebody runs | `cops user edit maria --project shop --on web,db` |
| Change which tasks somebody runs | `cops user edit maria --project shop --tasks check-disk` |
| Let them run all the tasks again | `cops user edit maria --project shop --tasks all` |
| Change the role | `cops user edit maria --project shop --role viewer` |
| Take a project from them | `cops user edit maria --project shop --no-access` |
| Take back a token that got out, with all of their keys and open browsers | `cops user token maria` |
| Take somebody out | `cops user delete maria` |

It all counts at once. `cops execution list` shows who ran each thing. With nobody there, it was the owner.

## Keys for programs

A program that uses the [API](../internals.md#the-api), like a script or capiflow, has a key of its own. You make one in **Settings**, in the web interface, or here:

```bash
cops key create capiflow --read-only
```

| I want to | Command |
|---|---|
| Create a key that does everything that I do | `cops key create backup_script` |
| Create one that sees everything and changes nothing | `cops key create capiflow --read-only` |
| See my keys, and when each was last used | `cops key list` |
| Take one back | `cops key delete capiflow` |

Each one makes and sees only their own, and a key never does more than its user. All of them start with `cops_`, so that a key found in a file or in a log is easy to recognise.

The program sends it in each request, in the header `Authorization: Bearer cops_...`.

## Limits

- On the servers, everything goes in with the SSH key of the server. Who did what is in the history and in the [audit](audit.md) of capiops, and not in the logs of each server.
- A viewer sees the outputs of all the executions, of all the hosts of the project.
- The users of Linux, inside the servers, are another thing: they are of the module [`user`](../tasks/builtin.md).
