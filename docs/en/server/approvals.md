# Approvals

With approvals, what touches an important host, such as production, waits until **another person** looks at it and approves. It is for [a server](server.md) that more than one person uses, or a person and an [AI agent](../interfaces/ai.md). It is off until an admin turns it on.

## Turn it on

Say which hosts or groups of the project are protected:

```bash
cops config edit approval production
```

More than one goes with commas: `production, db1`. To turn it off: `cops config reset approval`. In the browser, it is in **Settings**, in the menu of the project.

On your own computer it does nothing, because there is nobody else to approve.

## Ask, look and approve

João is an operator, and Maria is an admin. João runs the task as always:

```bash
cops run site --reason "The new prices"
```

Nothing runs yet. The answer has the number of the request, and Maria uses it:

```bash
cops approval list
cops approval show 7 --check
cops approval approve 7
```

The first shows what waits, the second what would change on the hosts, without changing it, and the third runs it. In the browser, it is the page **Approvals**, with a number in the menu when something waits.

| I want to | Command |
|---|---|
| See only what waits | `cops approval list --state waiting` |
| Refuse, and say why | `cops approval refuse 7 --reason "Not on a Friday"` |
| Take back what I asked for | `cops approval refuse 7` |
| Ask, and stay there until it is answered | `cops run site --wait` |

In a script, a command that waits ends with the code 3, and nothing hangs.

The history says who asked and who approved, and the [audit](audit.md) has what was asked, approved, refused and taken back.

## What waits

- A task, `cops exec` and `--failed`, from the terminal, the browser, the [API](../internals.md) and an AI agent.
- The whole execution, if only one of its hosts is protected.
- A [schedule](schedules.md) that reaches a protected host, when somebody makes or changes it.

`--check` does not wait. It is for who can already run the task.

## Who approves

An admin of the project, and never who asked. There are two exceptions:

- **The owner of the server** can approve their own request, because the machine is already theirs.
- **What an AI agent asked for** can be approved by the person who let it in, in the browser or in the terminal. No agent approves anything.

## With an AI agent

Ana works alone with an agent, and wants to see what it does in production. She turns approvals on, and lets the agent in [as an operator](../interfaces/ai.md#how-much-an-agent-can-do-there):

```bash
cops config edit approval production
cops config edit agents operator
```

The agent runs what it wants in the other hosts. In production it gets a number and the address of the request, and stops there. Ana opens it on the phone, looks at what would change, and approves.

For an agent, `--check` on a protected host runs nothing of the task: what depends on the answer of a command shows up as unknown.

Connect the agent [to the server itself](../interfaces/ai.md#with-a-server), with a key of its own. One that uses your terminal, with your `cops login`, can pass for you.

## What is approved

Exactly what was asked: the task, the hosts, the variables, `--sudo`, and the version of the files, of `hosts.yaml` for these hosts, and of the modules that are not built in. If something changes before it runs, it does not run, and has to be asked for again. To install, update, disable or enable a [module](../tasks/official.md) that the task uses ends the request at once.

- It runs once, and only if somebody approves in 24 hours.
- Who asked still has to be able to run it at that moment. If their user was deleted, or can do less, it does not run.
- If the server stops in the middle, it does not run a second time.
- A request that came in a [backup](../projects/backup.md) is not valid any more.

An approved schedule runs each time without asking. If its task or the hosts change, it stops until somebody approves it again. The ones that existed before you turned approvals on wait too: open each one and ask.

## Passwords

- **The variables** that you give are kept encrypted with the [vault](../projects/vault.md). Who approves sees their names, not their values.
- **The password of sudo** is not kept, so `--ask-sudo` is refused here. Save it in the vault, and use `sudo_password` in `hosts.yaml`.
- **A command** of `cops exec` is kept as you write it, and so is the reason. Do not put a password there.

If the vault is closed when somebody approves, nothing runs and the request goes on waiting.

## What it does not stop

Approvals avoid mistakes and surprises. They do not hold an admin who wants to go around them:

- **An admin can turn it off,** or take the host out of the group. That is in the audit, as `approval hosts`, with the hosts before and after. Give the role of admin to few people.
- **Who gets into the host in another way** does not go through capiops. That is also who can use SSH on the server.
- **A step with `here`** runs on the server, and can connect to anything from there. Look for it before you approve.
- **`--check` of a person** runs what the task says that only reads, such as `if` and `read_only`. Who writes the task can say it of something that changes the host.
- **Another project** with the same host has its own setting. Protect it there too.
- **A value changed in the vault,** and what a step downloads or makes while it runs, are not compared.
