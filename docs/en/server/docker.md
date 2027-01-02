# The server with Docker

Use this page to have capiops [on a server](server.md) in a container, if you prefer Docker or the machine has no systemd. On your own computer you do not need a server: use [the terminal](../interfaces/terminal.md), or [the command with Docker](../interfaces/docker.md) if you do not want to install anything.

It needs Linux, on amd64 or arm64. Docker on Mac and Windows does not give the container the network of the computer in the same way.

## Start it

**1.** Make a new directory in the server, and copy [`compose.yaml`](../../../deploy/compose.yaml) to it.

**2.** Create the file `.env` with the address that the other computers use to reach this one, and start it:

```bash
echo "CAPIOPS_LISTEN=192.0.2.10:7070" > .env
docker compose up -d
```

**Use the address of a private network or of a VPN, and never one that is open to the internet**, because this server can get into all your hosts.

**3.** Ask for the code to register the administrator:

```bash
docker exec capiops cops server setup
```

It shows the address and a code, that is good for one hour and only once. Open the address in the browser, type the code, and choose a username and a password.

From here on, follow [the same steps as on any server](server.md#use-it-from-your-computer).

To start with the projects and the users ready, write a [`setup.yaml`](server.md#start-with-everything-ready) beside `compose.yaml` and add this to the service. Then `docker compose up -d` does what is in it, only the first time:

```yaml
    command: [server, run, --setup, /setup.yaml]
    volumes:
      - ${CAPIOPS_DIR:-capiops}:/data
      - ./setup.yaml:/setup.yaml:ro
```

The codes of the users do not go in the log. `docker exec capiops cops server setup` shows the one of the owner, who invites the others again in **Users**.

## Look after it

| I want to | Command |
|---|---|
| Read its log, live | `docker compose logs -f` |
| Go to a new version | `docker compose pull`, and then `docker compose up -d` |
| Stop it. The projects stay as they are | `docker compose down` |
| Get a code for the owner, who [lost the password](server.md#if-the-owner-loses-the-password) | `docker exec capiops cops server setup` |
| Choose the time zone, which the [schedules](schedules.md) use | `TZ=America/Sao_Paulo` in `.env` |

Updating, restarting or stopping the container interrupts the tasks that are running.

## Where the data is

Everything is in the volume `capiops`: the projects, the passwords, the users, the settings and the SSH key of the server. In the container, it is `/data`.

**Whoever copies the whole volume has the passwords**, because the key that opens the [vault](../projects/vault.md#on-a-server) by itself is there too. When you need a copy, make a [backup](../projects/backup.md), which has a password.

To keep the data in a directory instead of the volume, create the directory with the user 1000 as its owner, and write `CAPIOPS_DIR=/srv/capiops` in `.env`.

## What the container can do

It runs without root, as the user 1000, and writes only to its data. It uses the network of the computer directly, because that is how it reaches the hosts and how you reach it.
