# Users

When capiops is [on a server](server.md), create a user for each person who will use it, and choose which projects they see and what they can do there. On your own computer there are no users, because there is only you.

## Create a user

This lets Maria run the tasks of the project `shop`, on the hosts of the group `web`:

```bash
cops user create maria --full-name "Maria Silva" --email maria@example.com --project shop --role operator --on web
```

The answer has the address of the server and a code. Send them to her in a private way. She opens the address in the browser, chooses **I have a code**, and types her username, the code and a password that she chooses. **You never know the password of another person.** The code is good for 3 days and only once, and it is never shown again.

Once in, she can also connect her terminal, with [`cops login`](server.md#use-it-from-your-computer).

You do not need a user for yourself: who [registered the server](server.md#install-it) is the owner, who does everything and cannot be deleted. To share that work, create an admin of all projects:

```bash
cops user create joao --role admin --all-projects
```

In the web interface, all of this is in **Users**. The commands of this page are about the server in use, which is the one that `cops use` shows.

## The name, the username and the e-mail

| | What it is for | Can it change? |
|---|---|---|
| **Full name** | How the person shows up on the screens, as in Maria Silva. Without one, the username shows up | Yes |
| **Username** | To sign in, and to say who the person is in the commands and in the audit. Only lowercase letters, numbers and `_`, without spaces or accents, up to 40 | No |
| **E-mail** | Optional. To sign in with it too, instead of the username. Two users never have the same one | Yes |

Each person changes their own full name and e-mail in **Settings**, with **Edit your data**. An admin of all projects changes the ones of the others in **Users**, or in the terminal. An empty e-mail takes it out:

```bash
cops user edit maria --full-name "Maria Souza" --email maria@example.com
cops user edit maria --email ""
```

capiops sends no message to the e-mail, and does not check that it belongs to the person. That is why nobody gets in with it alone: it always takes the password.

## What each role can do

| | viewer | operator | admin |
|---|---|---|---|
| See the hosts, the tasks, the files, and what ran, with its output | yes | yes | yes |
| Run the tasks that exist, on the hosts of `--on`: all, or [only some](#only-some-tasks) | | yes | yes |
| Stop an execution | | only their own | yes |
| Run any command with `exec`, change files and settings | | | yes |
| Save, replace and delete what is in the vault | [if you say so](#look-after-the-vault) | [if you say so](#look-after-the-vault) | yes |
| Add hosts | | | yes |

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

## Look after the vault

Somebody can look after the SSH keys, passwords and tokens of a project without being an admin. Give the mark `vault` to a viewer or an operator. The second command takes it back:

```bash
cops user edit maria --project shop --vault
cops user edit maria --project shop --vault=false
```

It also works in `cops user create`. An admin does not need it, because they already look after the vault.

| With the mark, they can | They cannot |
|---|---|
| Create a secret of any [kind](../projects/vault.md#what-you-can-save), also with `--generate` | See a value, not even of what they saved |
| Replace, describe and delete one, and choose when it expires | Add a host, change `hosts.yaml` or try a credential on a server: only an admin does |
| See where each one is used, and the public keys | [Open to the tasks](../projects/vault.md#the-private-key-and-the-tasks) a private key that is already in the vault. They can only do it with a key that they are saving now, from a file of theirs |

**Whoever replaces or deletes the key of the hosts can leave capiops out of all of them.** Give the mark to somebody who knows that. The [audit](audit.md) says who changed what.

An operator without the mark uses the secrets through the tasks, and sees only the names that are in the files.

## What an operator can change in a task

An operator runs a task as it was written, and can only fill in the variables that have no value. The ones that already have a value cannot be changed. An operator also cannot ask for `sudo` if the task does not have it, or take a file of the server that is outside of the project.

A task can use what is in the vault without the operator seeing it.

**If you write tasks for operators, think about the variables without a value**, because the operator chooses what goes there. In `run` and in `cron`, a value never becomes a command. But be careful when the task uses it:

- as a path, the name of a package or the name of another task;
- inside a file that is a script;
- in a command that another shell reads, like `bash -c "..."` and `ssh host "..."`.

## Day to day

| I want to | Command |
|---|---|
| See who there is, and when they last came in | `cops user list` |
| Change the full name or the e-mail | `cops user edit maria --full-name "Maria Souza"` |
| Change where somebody can run tasks | `cops user edit maria --project shop --on web,db` |
| Change which tasks somebody can run | `cops user edit maria --project shop --tasks check-disk` |
| Let somebody [look after the vault](#look-after-the-vault) | `cops user edit maria --project shop --vault` |
| Change the role | `cops user edit maria --project shop --role viewer` |
| Take a project away from somebody | `cops user edit maria --project shop --no-access` |
| Invite again who lost the password or the code | `cops user invite maria` |
| Delete somebody | `cops user delete maria` |

It all counts at once.

To see who ran each thing, use `cops execution list`. When it names nobody, it was done in the terminal of the server itself, or by the owner before they had a name. Who changed what is in the [audit](audit.md). Do not look for this in the logs of each host: there, everybody comes in with the same SSH key.

These users are only of capiops. To create a Linux user inside the hosts, use the module [`user`](../tasks/builtin.md) in a task.

## Passwords

Each person changes their own password in **Settings**, in the web interface, with **Change password**. It asks for the current one, and the other browsers of that person have to sign in again. The keys of terminals and programs go on.

A password has at least 10 characters. After many wrong tries, the page asks to wait a little. This does not stop who already signed in before in the same browser.

### Who lost the password

Send another invitation:

```bash
cops user invite maria
```

The password that she had stops working at once, with all her browsers, keys, passkeys and the second step, and she chooses another one with the new code. Use the same command if the code was lost or its 3 days are over.

You cannot invite yourself. If you lost your password, another admin does it. [The owner](server.md#if-the-owner-loses-the-password) gets a code in the server itself.

### Users from before there were passwords

They keep what they can do, and their terminals go on working. To come in with the browser, they need an invitation, with this same command. It also ends the token of the link that they had, which until then still works as a key for programs, but does not open the browser.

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

The server does not keep the passwords, the codes and the keys themselves, only a hash, which is enough to check them. That is why it cannot show one again.
