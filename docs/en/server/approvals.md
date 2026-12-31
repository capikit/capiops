# Approvals

With approvals, a task that touches an important host, such as the ones of production, waits until **another person** looks at it and says yes. They are useful when more than one person uses the same [server](server.md), or when an [AI agent](../interfaces/ai.md) works for you. They are off until an admin turns them on.

On your own computer this setting does nothing, because there is nobody else to approve.

## Turn it on

Say which hosts or groups of the project are protected:

```bash
cops config edit approval production
```

If there is more than one, separate them with commas: `production, db1`. In the browser, it is in **Settings**, in the menu of the project. To turn approvals off, run `cops config reset approval`.

If one of these names is later taken out of `hosts.yaml`, all the hosts of the project become protected, because capiops cannot know which ones you meant. Correct the setting and it goes back to normal.

## Ask, look and approve

In this example, João is an operator and Maria is an admin. João runs the task as always, and can say why:

```bash
cops run site --reason "The new prices"
```

Because the task reaches a protected host, nothing runs yet. João gets the number of the request:

```
warning: nothing ran yet: it waits for approval, as the request 7, because it reaches a protected host: web1
An admin can approve it with `cops approval approve 7`, or in the browser. To follow it: `cops approval show 7`
```

Maria sees what is waiting, looks at what would change on the hosts, and approves. The task runs at that moment:

```bash
cops approval list
cops approval show 7 --check
cops approval approve 7
```

In the browser, all of this is in the page **Approvals**. The menu shows a number when something waits.

| I want to | Command |
|---|---|
| See only what waits | `cops approval list --state waiting` |
| Refuse, and say why | `cops approval refuse 7 --reason "Not on a Friday"` |
| Take back what I asked for | `cops approval refuse 7` |
| Ask, and stay there until somebody answers | `cops run site --wait` |

Without `--wait`, the command does not hold the terminal: it ends with the code 3, which a script can check.

## Who can approve

Any admin of the project, except the person who asked. There are two exceptions:

- **The owner of the server** can approve their own request, because the machine is already theirs.
- **The person who let an AI agent in** can approve what the agent asked for, in the browser or in the terminal. An agent never approves anything.

## With an AI agent

Suppose that Ana works alone with an agent, and wants to see what it does in production. She protects the hosts and limits the agents to the role of [operator](../interfaces/ai.md#how-much-an-agent-can-do-there):

```bash
cops config edit approval production
cops config edit agents operator
```

On the other hosts, the agent runs the tasks that it wants. In production, it gets the number and the address of the request, and stops there. Ana opens the address on her phone, looks at what would change, and approves.

**Connect the agent [to the server itself](../interfaces/ai.md#with-a-server), with a key of its own.** If it uses your terminal, where you ran `cops login`, the server cannot tell it from you.

When an agent uses `--check` on a protected host, capiops runs nothing of the task there. What depends on the answer of a command appears as unknown.

## What has to wait

- Tasks, `cops exec` and `--failed`, from the terminal, the browser, the [API](../internals.md) or an AI agent. If only one of the hosts is protected, the whole execution waits.
- A [schedule](schedules.md) that reaches a protected host, when somebody creates or changes it.

`--check` does not wait, because it is made to change nothing. Only who can already run the task can use it.

### Schedules

Once approved, a schedule runs every time without asking again. If its task or its hosts change, it stops until somebody approves it once more.

**The schedules that already reached these hosts before you turned approvals on also stop.** To ask for the approval of each one, open it and save it in the browser, or run `cops schedule edit nightly --resume`.

## How long an approval is worth

Somebody has to answer in 24 hours, and the approval is good for one execution. What runs is exactly what was asked. If any of these things changes before that, nothing runs and it has to be asked again:

- the task, the hosts, the variables and `--sudo`;
- the files of the task, and what `hosts.yaml` says of these hosts;
- the [modules](../tasks/official.md) that are not built in. To install, update, disable or enable one that the task uses ends the request at once.

The request also ends if the person who asked was deleted, or cannot run that task anymore. If the server stops in the middle of the execution, it does not run a second time. A request that came in a [backup](../projects/backup.md) is not valid.

The history shows who asked and who approved. The [audit](audit.md) also has what was refused or taken back.

## Passwords

**Do not write a password in `cops exec` or in the reason**, because both are kept as you write them.

- **Variables** are kept encrypted in the [vault](../projects/vault.md). Who approves sees their names, but not their values.
- **The sudo password** is never kept, so `--ask-sudo` is refused here. Save it in the vault, and use `sudo_password` in `hosts.yaml`.

If the vault is closed when somebody approves, nothing runs and the request goes on waiting.

## What it does not stop

Approvals avoid mistakes and surprises. They do not stop an admin who wants to go around them, so give this role to few people.

- **An admin can turn approvals off**, or take the host out of the group. This is in the audit, as `approval hosts`, with the protected hosts before and after.
- **Whoever gets into the host in another way** does not go through capiops. The same is true for whoever can use SSH on the server.
- **A step with `here`** runs on the server, and from there it can connect to anything. Look for one before you approve.
- **The `--check` of a person** runs the parts that the task says that only read, such as `if` and `read_only`. Whoever writes the task can say this, wrongly, of something that changes the host.
- **Another project with the same host** has its own setting. Protect the host there too.
- **Some changes are not noticed**: a value that was changed in the vault, and what a step downloads or creates while it runs.
