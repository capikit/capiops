# On a server

There are two ways to use capiops, and the commands are the same in both:

| | On your computer | On a server |
|---|---|---|
| For | Who looks after the servers alone, from one computer | More people, more computers, or something always on |
| To start | `cops init shop` | `sudo cops server install`, there, and `cops login`, here |
| The projects, the passwords and the history | In your computer | In the server. Nothing comes to your computer |
| Who connects to the hosts | Your computer, with your SSH key | The server, with a key of its own |
| Users and permissions | None: there is only you | [Yes](users.md) |

You do not need this page to use it on your computer: there, a [project](../projects/projects.md) is just a directory.

## Install it

In the server, [install the program](../../../README.md#install) and then:

```bash
sudo ~/.local/bin/cops server install
```

It asks from which network you reach it, if there is more than one, and shows three things:

1. **A link**, to come in as the owner with the browser. It has the key of everything, so do not give it to anybody.
2. **The line for your terminal**, for the next step.
3. **The SSH key of the server.** Put that line in the `~/.ssh/authorized_keys` of each host that it will look after.

It is a service of systemd that comes back when the server starts. It runs with a user of its own, `capiops`, that cannot change the system, and keeps everything in `/var/lib/capiops`. Without systemd, or if you prefer containers, use [Docker](docker.md).

**This server opens all the others, so look after it as the most important one.** Never leave its port open to the internet: use a private network or a VPN.

## Use it from your computer

```bash
cops login 192.0.2.10:7070 --name office
```

1. If your computer does not know the certificate, it shows the fingerprint. Compare it with the one that the installation showed. It asks only once, and from then on refuses any other.
2. The browser opens. Check that the code is the same as in the terminal, and press **Allow**.

Then make a project there, choose it, and work as always:

```bash
cops init shop
cops use shop
cops host create web1 192.0.2.20 --user root
cops exec all -- uptime
```

No directory is made in your computer. Each command that changes something says first where it is:

```
→ office, project shop
```

To see it in the browser, already signed in: `cops ui`.

## With projects on your computer too

One rule: **in the directory of a project, the commands are about that project. Outside of it, they are about the server.**

| I want to | Command |
|---|---|
| See the servers where I signed in, and the one in use | `cops use` |
| Choose a project of the server | `cops use shop` |
| Go to another server, and one of its projects | `cops use home/blog` |
| Say it only in one command | `--context office --project shop`, in any command |
| Make a project on my computer while a server is in use | `cops init shop --context local` |
| Leave | `cops logout office` |

## What is different there

- `cops ssh` works only with the projects of your computer, because no key or password comes out of the server. For a host of the server, open a [terminal in the browser](../interfaces/web.md#a-terminal-in-the-browser).
- A host behind another one (`ProxyJump`) needs the `~/.ssh/config` of the server, in `/var/lib/capiops/.ssh/config`, and to be confirmed once there: `sudo -Hu capiops ssh NAME`.
- `cops backup` saves the file in your computer, and `cops restore` sends it.
- The [vault](../projects/vault.md#on-a-server) is always open there, without a master password.
- A task with `hosts: here` runs on the server itself, so there it is off. To allow it: `cops config edit run_here true`. A step with `here` is not changed by this.
- If your connection falls while a task runs, it goes on. To see it again: `cops execution show`.

What you can do is what your [user](users.md) can do. To give access to somebody else, create a user for them instead of sharing yours.

## Look after the server

In the server itself:

| I want to | Command |
|---|---|
| Update it. What is running stops, and if the new version does not open, the old one comes back | `sudo cops update` |
| See whether it is open | `cops server status` |
| See what it tells | `sudo cops server logs -f` |
| Restart it. What is running stops | `sudo cops server restart` |
| Come in again, when the link was lost | `sudo cops server link`. The one before it stops working |
| Change the address where it is | `sudo cops server install --listen 192.0.2.10:7070` |
| Take it out. The data stays | `sudo cops server uninstall` |
| Remove it with everything, the data too | The line above, and then `curl -fsSL https://raw.githubusercontent.com/capikit/capiops/main/deploy/setup.sh \| sudo bash -s -- --purge` |

Make a [backup](../projects/backup.md) now and then, to another computer. On a new server, install it and restore the backup: everything comes back, also the users. The SSH key does not go in the backup, so the new server shows its own one.

To bring the projects that you have on your computer, make a backup of them here, and restore it there: `cops backup shop.age --context local` and `cops restore shop.age`.

### Memory, disk and time

- **Memory.** A backup needs about 450 MB free while it is made or restored, because of how its password is protected. Only one is made at a time, and the others wait. On a server with less than 1 GB, make it when nothing else runs.
- **A full disk.** Nothing new starts and nothing is changed, because it could not be saved. Who is already in still sees the history and stops what is running, in the browser and in the terminal, but nobody new comes in with the browser. How a task ended is saved when there is room again, but not what each step said meanwhile, and the execution says so. If you take back the access of somebody, it ends at once, but the answer says that it could not be saved: make room and do it again, because after a restart that access would work.
- **Time.** A step has no limit of time, so one that waits for something that never comes stays there. To stop the execution: `cops execution stop 42`, with its number in `cops execution list`, or the button in the browser. For a command that can hang, put the limit in it: `timeout 10m ./deploy.sh`.
- **A network that is cut.** The host notices that the server is gone, and stops the step in about 2 minutes.

## Run tasks by itself

It is always on, so it can run a task every night: [Schedules](schedules.md).

So that another person looks before something runs in production: [Approvals](approvals.md).

## The key of the terminal

Each terminal gets a key of its own, which starts with `terminal_` in **Settings**. Delete it there to take the access back, for example of a laptop that was lost. `cops logout` only makes this computer forget it.

It is in `~/.config/capiops/ctl.yaml`, that only you can read, and it goes only to the address where you signed in, always encrypted.

## An AI agent

It can come in too, with a limit that the admin chooses: [With an AI agent](../interfaces/ai.md#with-a-server).

## In a script

Do not sign in: give the address and a [key](users.md#keys-for-programs), and always say the project.

```bash
export CAPIOPS_SERVER=https://infra.example.com
export CAPIOPS_TOKEN=cops_...
cops run site --project shop
```

They win over the directory and over what `cops use` chose. With a certificate that the computer does not know, sign in once with a key: `cops login ADDRESS --trust FINGERPRINT --with-token < key`.
