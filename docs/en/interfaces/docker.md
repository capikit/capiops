# Without installing, with Docker

With Docker, you can use `cops` without installing anything. It is a good way to try capiops, or to use it on a computer where you only have Docker. For every day, [the installed program](../../../README.md#install) is simpler and faster. For a server that stays on, for you or for a team, see [The server with Docker](../server/docker.md).

## Create the command

Paste this line in your terminal, in bash or in zsh. It creates a function called `cops`, only in this terminal. You can [read it](../../../deploy/docker.sh) first:

```bash
source <(curl -fsSL https://raw.githubusercontent.com/capikit/capiops/main/deploy/docker.sh)
```

Then see if it works:

```bash
cops version
```

Each time that you type `cops`, Docker starts a container, runs that command in the directory where you are, and deletes the container. The first time takes longer, because the image has to be downloaded.

The function is gone when you close the terminal. To keep it, copy the function from [that file](../../../deploy/docker.sh) to the end of your `~/.zshrc` or `~/.bashrc`.

From here on, follow [the first five minutes](../../../README.md#the-first-five-minutes). The web interface works too. It does not open the browser by itself, so open the link that it shows:

```bash
cops ui
```

## What the function does

| Part | What it is for |
|---|---|
| `-v "$PWD:$PWD" -w "$PWD"` | The container sees the directory where you are, and your project stays in it |
| `--mount` of `~/.ssh`, `readonly` | It uses your SSH keys and your `~/.ssh/config`, and cannot change them |
| `-v capiops-cli:/data` | The vault and the list of projects stay in a Docker volume, from one command to the next |
| `--network host` | It reaches the same servers as your computer |
| `input` | It can ask questions in the terminal, and also works in a pipe, as in `cops host list \| grep web` |
| `-e TERM -e COLORTERM` | It knows which colors your terminal has |
| `--entrypoint cops` | It runs only the command that you typed. The image alone starts a server |

## What is different

- **It only sees the directory where you are.** Go into the directory of the project before each command, because `--project` does not find one that is in another place. The same goes for directories in `task_dirs`, `host_dirs` and `module_dirs`.
- **The vault does not stay open.** The container is gone after each command, so each one that needs a password of the vault asks for the master password again.
- **`hosts: here` and `here` are the container**, and not your computer.
- **The editor is `vi`**, because the image does not have yours. You can also edit the files of the project as usual, outside the container.
- **An SSH key with a password** needs it in the vault, as `key_password`, because the container does not see your `ssh-agent`.

It needs Linux, and your user has to have the number 1000, which is the one of the first user of a computer. To see yours, run `id -u`.

## Update and remove

To go to the newest version:

```bash
docker pull ghcr.io/capikit/capiops:latest
```

To remove what it keeps, close the terminal that has the function and delete the volume. **This deletes the passwords of the vault and the list of projects, for good.** The files of your projects stay:

```bash
docker volume rm capiops-cli
```
