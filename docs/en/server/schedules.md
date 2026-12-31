# Schedules

A schedule runs a task by itself, at the time that you choose, like a backup every night. It needs capiops [on a server](server.md), which is always on. On your computer, you can use [cron](#without-a-server).

## Make one

```bash
cops schedule create nightly --task backup --when "every day at 03:00"
```

The answer has the next time, so that you can check if it was understood:

```
✓ Schedule nightly saved
It runs backup every day at 03:00. The next time: 2026-12-31 03:00
```

In the browser, it is the page **Schedules**. The task itself does not change, and can have as many schedules as you want.

If the task does not exist, or needs a variable that you did not give, the schedule is refused at once. If it reaches a protected host, it only starts to work after somebody [approves it](approvals.md).

## Choose the time

| Write | It runs |
|---|---|
| `every day at 03:00` | Every day |
| `every weekday at 07:00` | From Monday to Friday |
| `every monday, friday at 08:30` | On these days of the week |
| `every month on day 1 at 04:00` | On that day of the month. A month without that day is skipped |
| `every 15 minutes`, `every 2 hours` | Again and again, counted from the start of the hour or of the day |
| `*/20 8-18 * * mon-fri` | As in cron: minute, hour, day of the month, month and day of the week |

**It is the time of the server, and not yours.** If they are different, the terminal and the browser show the next time in yours. To see the time zone of the server, run `timedatectl` there. If you change it, restart capiops with `sudo cops server restart`. With [Docker](docker.md), it is the option `TZ` in `.env`.

## Change it, pause it or delete it

| I want to | Command |
|---|---|
| See all of them, with the next time and how the last one ended | `cops schedule list` |
| Change the time | `cops schedule edit nightly --when "every sunday at 05:00"` |
| Stop it for a while | `cops schedule edit nightly --pause` |
| Start it again | `cops schedule edit nightly --resume` |
| Delete it | `cops schedule delete nightly` |

Two options work both in `create` and in `edit`: `--on web` runs it only on some hosts, and `--var days=30` gives a variable to the task.

Do not put a password in `--var`, because everybody who sees the project can read it. Keep it in the [vault](../projects/vault.md), and use it in the task.

## If it did not run

What a schedule runs is in the history, like everything else, marked with `by the schedule nightly`. When it could not run, the history says why:

- **The server was off at that time.** The task does not run later: it waits for the next time.
- **The server could not save anything**, for example because the disk was full. It also waits for the next time.
- **The time before had not ended yet.** The same schedule never runs twice at once.
- **The task cannot run**, for example because it was deleted or has a mistake.

## Who can make one

Only an [admin](users.md) of the project creates, changes and deletes schedules, and the others can see them. The schedule belongs to the project, so it goes on even if the user who made it is deleted.

An [AI agent](../interfaces/ai.md) can make them too, with the tool `save_schedule`, if its key allows it.

## When you move to another server

The schedules go in the [backup](../projects/backup.md) of the server, and start to work as soon as you restore it. **If the old server is still on, pause them in one of the two**, or each task will run twice.

## Without a server

On your computer, use the cron of Linux, which works while the computer is on. Run `crontab -e` and add a line like this one:

```
0 3 * * * cd $HOME/shop && $HOME/.local/bin/cops run backup
```

If you want the host itself to run something at a certain time, without capiops, use the module [`cron`](../tasks/builtin.md) in a task.
