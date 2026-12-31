# The server with Docker

Another way to have [a server](server.md), instead of `cops server install`. For your own computer you do not need it: [`cops ui`](../interfaces/web.md) is enough.

## Start it

In a new directory, copy [`compose.yaml`](../../../deploy/compose.yaml) and create the file `.env`, with the address of this computer that the others reach:

```bash
echo "CAPIOPS_LISTEN=192.0.2.10:7070" > .env
docker compose up -d
```

Use the address of a private network or of a VPN: **the server opens all your hosts, and cannot be open to the internet.** Then get the link to come in, the line for your terminal and the SSH key to put in the hosts:

```bash
docker exec capiops cops server link
```

From here on, all is as in [On a server](server.md#use-it-from-your-computer).

| I want to | Command |
|---|---|
| See what it tells | `docker compose logs -f` |
| Go to a new version | `docker compose pull`, and then `docker compose up -d` |
| Stop it | `docker compose down`. The projects stay as they are |
| Come in again, when the link was lost | `docker exec capiops cops server link` |
| Say its time zone, that the [schedules](schedules.md) use | `TZ=America/Sao_Paulo` in `.env` |

Updating, restarting or stopping interrupts what is running.

## What it receives

- **The volume `capiops`**, with everything: the projects, the passwords, the users, the settings and its SSH key. Inside of the container it is `/data`. To use a directory instead, write `CAPIOPS_DIR=/srv/capiops` in `.env`, and make it before, of the user 1000.
- **The network of the computer.** That is how it reaches the hosts and how you reach it.

It runs without root, as the user 1000, and cannot write anywhere else.

## Limits

- The [vault](../projects/vault.md#on-a-server) opens by itself, with a key that is in the volume. Who has a copy of the whole volume has the passwords: to take a copy, make a [backup](../projects/backup.md) instead.
- Docker on Mac and Windows does not give the network of the computer in the same way. This is for Linux.
- The image is for amd64.
