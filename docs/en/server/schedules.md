# Schedules

A schedule runs a task by itself, at the time that you say. Only [a server](server.md) has them, because it is always on. On your computer, use `cops run`, or [cron](#without-a-server).

The task stays the same as always. The schedule is not in its file: it is in the server, and one task can have as many as you want.

## Make one

```bash
cops schedule create nightly --task backup --when "every day at 03:00"
```

It says at once when the next time is. In the browser, it is the page **Schedules**.

The task is checked when you make the schedule: one that does not exist, or that needs a variable that you did not give, is refused.

On a protected host, it does not run before somebody [approves it](approvals.md).

| I want to | Command |
|---|---|
| See them, with the next time and how the last one ended | `cops schedule list` |
| Run it only on some hosts | `--on web` |
| Give a variable to the task | `--var days=30` |
| Change the time | `cops schedule edit nightly --when "every sunday at 05:00"` |
| Stop it for a while, and start again | `cops schedule edit nightly --pause`, and then `--resume` |
| Delete it | `cops schedule delete nightly` |

Do not put a password in `--var`, because who can see the project can read it. Keep it in the [vault](../projects/vault.md), and use it in the task.

## The time

| Write | It runs |
|---|---|
| `every day at 03:00` | Every day |
| `every weekday at 07:00` | From Monday to Friday |
| `every monday, friday at 08:30` | On these days of the week |
| `every month on day 1 at 04:00` | On that day of the month. One that does not have the day is skipped |
| `every 15 minutes`, `every 2 hours` | Always, counted from the start of the hour or of the day |
| `*/20 8-18 * * mon-fri` | As in cron: minute, hour, day of the month, month and day of the week |

It is **the time of the server**. When yours is another one, the terminal and the browser show the next time in yours. To see or change the one of the server: `timedatectl`, and then `sudo cops server restart`. With [Docker](docker.md), it is `TZ` in `.env`.

## What happens at that time

The execution is in the history as any other, `by the schedule nightly`.

Sometimes it does not run, and the history says why:

- **The server was closed at that time.** It is not run later: it waits for the next time.
- **The server could not save anything at that time,** for example with a full disk. It waits for the next time too.
- **The execution before it had not ended.** The same schedule never runs twice at once.
- **The task cannot run,** for example because it was deleted or has a mistake.

## Who can make one

Only an [admin](users.md) of the project makes, changes and deletes schedules. The others see them. A schedule belongs to the project and not to who made it, so it goes on when that user is deleted.

An [AI agent](../interfaces/ai.md) can make them too, with `save_schedule`, if its key goes that far.

## In a backup

They go in the [backup](../projects/backup.md) of the server, and start to work where you restore it. If the old server is still on, pause them in one of the two, or each task runs twice.

## Without a server

On your computer, `crontab -e` does it, while the computer is on:

```
0 3 * * * cd $HOME/shop && $HOME/.local/bin/cops run backup
```

To schedule something inside of the hosts, and not from capiops, use the module [`cron`](../tasks/builtin.md).
