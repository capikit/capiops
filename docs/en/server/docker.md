# The server with Docker

Use this page to have capiops [on a server](server.md) in a container, if you prefer Docker or the machine has no systemd. On your own computer you do not need it, because [`cops ui`](../interfaces/web.md) is enough.

It needs Linux, on amd64. Docker on Mac and Windows does not give the container the network of the computer in the same way.

## Start it

**1.** Make a new directory in the server, and copy [`compose.yaml`](../../../deploy/compose.yaml) to it.

**2.** Build the image. There is not one ready to download yet, so this takes a few minutes the first time:

```bash
docker build -t ghcr.io/capikit/capiops:latest --build-arg VERSION=v0.1.6 https://github.com/capikit/capiops.git#v0.1.6
```

**3.** Create the file `.env` with the address that the other computers use to reach this one, and start it:

```bash
echo "CAPIOPS_LISTEN=192.0.2.10:7070" > .env
docker compose up -d
```

**Use the address of a private network or of a VPN, and never one that is open to the internet**, because this server can get into all your hosts.

**4.** Ask for what you need to come in:

```bash
docker exec capiops cops server link
```

It shows the link of the owner, the command for your terminal and the SSH key to put in the hosts. Do not give the link to anybody, because whoever has it can do everything.

From here on, follow [the same steps as on any server](server.md#use-it-from-your-computer).

## Look after it

| I want to | Command |
|---|---|
| Read its log, live | `docker compose logs -f` |
| Go to a new version | Build it again with the number of the new version, as in step 2, and then `docker compose up -d` |
| Stop it. The projects stay as they are | `docker compose down` |
| Get a new link for the owner, if the first one was lost | `docker exec capiops cops server link` |
| Choose the time zone, which the [schedules](schedules.md) use | `TZ=America/Sao_Paulo` in `.env` |

Updating, restarting or stopping the container interrupts the tasks that are running.

## Where the data is

Everything is in the volume `capiops`: the projects, the passwords, the users, the settings and the SSH key of the server. In the container, it is `/data`.

**Whoever copies the whole volume has the passwords**, because the key that opens the [vault](../projects/vault.md#on-a-server) by itself is there too. When you need a copy, make a [backup](../projects/backup.md), which has a password.

To keep the data in a directory instead of the volume, create the directory with the user 1000 as its owner, and write `CAPIOPS_DIR=/srv/capiops` in `.env`.

## What the container can do

It runs without root, as the user 1000, and writes only to its data. It uses the network of the computer directly, because that is how it reaches the hosts and how you reach it.
