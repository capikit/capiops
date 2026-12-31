# Official modules

These modules are made and signed by capiops, but they do not come inside the program as the [built-in ones](builtin.md) do. You install in each project only the ones that you need.

| I want to | Module |
|---|---|
| Open and close ports, with `ufw` or `firewalld` | [firewall](#firewall) |
| Create virtual machines and their networks | [libvirt](#libvirt) |

To install one, go to the directory of the project and run:

```bash
cops module install firewall
```

In a step, its name has `module.` before it, as in `module.firewall:`. It is the same for [your own modules](modules.md).

## firewall

Use it to choose which ports of a host are open. It works with the firewall that the host already has: `ufw`, of Debian and Ubuntu, or `firewalld`, of Rocky and others like it. The task needs `sudo: true`.

```yaml
# tasks/firewall.yaml
- name: firewall
  hosts: web
  sudo: true
  steps:
    - name: the site
      module.firewall:
        port: [80, 443]
        state: open
    - name: the database, only for the network of the office
      module.firewall:
        port: 5432
        from: 10.0.0.0/8
        state: open
    - name: turn it on
      module.firewall:
        enabled: true
```

| Option | What it is |
|---|---|
| `port` | One port, a range like `8000-8010`, or a list |
| `state` | `open` or `closed`. Required with `port` |
| `protocol` | `tcp` or `udp`. Without this option, it is `tcp` |
| `from` | Opens the port only for this address or network. Without this option, it is open for everybody |
| `enabled` | `true` turns the firewall on, now and every time that the host starts |

**You do not get locked out.** Before it turns the firewall on, the module opens the port that SSH uses. It looks at the port of your connection, at the configuration of `sshd` and at the ports where systemd listens for it, and it refuses to close any of them. If it cannot find the port of SSH, or if a rule that is already there could close it, it changes nothing and says why.

- If the host has no firewall program, the step fails. Install one first, with a [package](builtin.md#package) step.
- Without `enabled: true`, the ports are configured, but a firewall that is off stays off. The step tells you when this happens.
- To close a port that was opened with `from`, use the same `from`. If another rule also opens that port, the step changes nothing and says which rule it is.
- With `firewalld`, the changes are made in the default zone.
- Ports that Docker publishes do not go through `ufw`, so this module cannot close them. Close them in Docker.

## libvirt

Use it to create virtual machines, and the networks where they are, on a Linux computer that has [libvirt](https://libvirt.org). That can be your own computer, with [`hosts: here`](tasks.md#the-whole-task), or one of your hosts.

Before you start, that computer needs:

- The program `virsh`, and a user of the group `libvirt`. Without that group, use `sudo: true`.
- A cloud image, which is a disk with the system already installed. Any system that has cloud-init works, like the images of [Ubuntu](https://cloud-images.ubuntu.com). Put the file in a pool of libvirt, which is a directory where it keeps disks. The image has to be for the processor of the computer, amd64 or arm64.

This task creates a network and a machine, waits for its SSH and adds it to the hosts of the project:

```yaml
# tasks/lab-create.yaml
- name: lab-create
  hosts: here
  steps:
    - name: network
      module.libvirt.network:
        name: lab
        cidr: 192.168.150.0/24
        state: present
    - name: machine
      module.libvirt.vm:
        name: k3s-01
        network: lab
        ip: 192.168.150.10
        image: noble-server-cloudimg-amd64.img
        cpus: 4
        memory: 4GB
        disk: 60GB
        ssh_key: ~/.ssh/id_ed25519.pub
        state: running
      save_as: vm
    - name: SSH answers
      wait:
        port: 22
        address: ${{ saved.vm.ip }}
        timeout: 180
    - name: it is a host of the project
      host:
        name: k3s-01
        address: ${{ saved.vm.ip }}
        user: ubuntu
        groups: [k3s]
        trust: true
        state: present
```

After `cops run lab-create`, you can already use the machine like any other host. This is because of the step [host](builtin.md#host), which works for machines created in any other way too:

```bash
cops exec k3s-01 -- uptime
```

When you do not need the machine anymore, this other task deletes everything:

```yaml
# tasks/lab-delete.yaml
- name: lab-delete
  hosts: here
  steps:
    - name: machine
      module.libvirt.vm:
        name: k3s-01
        state: absent
    - name: not a host anymore
      host:
        name: k3s-01
        state: absent
    - name: network
      module.libvirt.network:
        name: lab
        state: absent
```

The module has two parts, one for networks and another for machines. Both also take the option `uri`, for when you use another libvirt than the one of the system.

### module.libvirt.network

A network for the machines, which goes to the internet through the computer where they are.

| Option | What it is |
|---|---|
| `name` | The name of the network. Required |
| `cidr` | Its addresses, like `192.168.150.0/24`. The first one is of the computer itself. Required to create the network |
| `mode` | `nat`, with internet, or `isolated`, without it. Without this option, a new network is `nat` |
| `state` | `present` or `absent`. Without this option, it is `present` |

This network does not give addresses to the machines, so each one has to say its `ip`.

With `save_as`, you get `name`, `cidr` and `gateway`, which is the address of the computer in this network.

### module.libvirt.vm

A virtual machine, with its disk.

| Option | What it is |
|---|---|
| `name` | The name of the machine, which is also its hostname. Required |
| `image` | The cloud image: its name in the pool, or its path. It is only read, so many machines can use the same one. Required to create the machine |
| `ssh_key` | The public key that gets into the machine: a file, its text, or a list of them. Required to create the machine |
| `network` | The network where it is. Without this option, a new machine is in `default` |
| `ip` | Its address, always the same. Without this option, the network has to give one, as `default` does |
| `cpus`, `memory`, `disk` | Its size. Without them, a new machine has 2 processors, `2GB` of memory and `10GB` of disk |
| `state` | `running`, `stopped` or `absent`. Without this option, it is `running` |
| `autostart` | `true` starts the machine together with the computer |
| `rebuild` | `true` allows the machine to be deleted and created again, when a change needs that. Read below before you use it |
| `pool` | The pool where its disk is. Without this option, it is `default` |

With `save_as`, you get `name`, `ip` and `id`.

**Changing a machine.** You can change `cpus` and `memory` whenever you want, and the machine restarts for that. If it does not turn off when asked, nothing changes, because it is never turned off by force. The `disk` can grow while the machine is running.

**Changes that delete everything.** Another `image`, `network`, `ip`, `ssh_key` or `pool`, or a smaller `disk`, needs a new disk. The step fails, unless it has `rebuild: true`. In that case the machine is created again and **everything that was in it is lost**. After that, take `rebuild` out of the task.

**Deleting a machine.** If you only take the step out of the task, the machine stays there. To delete it, together with its disk, use `state: absent`.

The module puts a mark on each machine and network that it creates, and never changes or deletes one without that mark: the step fails and says so. If something goes wrong while a machine is created, what was already made is deleted.

## Install, update and delete

| I want to | Command |
|---|---|
| See all modules: built in, official and mine | `cops module list` |
| See only the ones that are here | `cops module list --installed` |
| See only the official ones that I can still install | `cops module list --available` |
| See the options of one | `cops module show module.firewall` |
| Install one | `cops module install firewall` |
| Install one version | `cops module install firewall@1.0.0` |
| Install the ones that this project uses, after cloning it | `cops module install` |
| Update all of them | `cops module update` |
| Update only one | `cops module update firewall` |
| Stop all tasks from using one | `cops module disable firewall` |
| Let the tasks use it again | `cops module enable firewall` |
| Delete one from the project | `cops module delete firewall` |

You can do the same in the page **Modules** of the [web interface](../interfaces/web.md). On a server of capiops, only an admin of the project can change the modules, and the [audit](../server/audit.md) shows who did it.

An installed module is in the directory `modules/` of the project. Nothing is downloaded when a task runs, and the version only changes when you ask for it. If you changed the files of a module, the update leaves it as it is and says how to go on.

When a module is disabled, a task that uses it stops before anything runs. The same happens to a schedule, and to a task that calls that one. You can also disable your own modules.

## modules.yaml

Capiops writes this file in the directory of the project. It has the exact version of each module, and the SHA-256 of its files:

```yaml
modules:
  firewall:
    version: 1.0.0
    official: true
    sha256: 6b1f0c5d9e2a47b8c3d4e5f60718293a4b5c6d7e8f90a1b2c3d4e5f60718293a
```

Keep this file in Git. For the directory of the module, `modules/firewall/`, you can choose:

- **Keep it in Git too.** Whoever clones the project can use it at once, without internet, but each new version adds some MB to the repository. This is what happens if you do nothing.
- **Leave it out**, with the line `modules/firewall/` in `.gitignore`. Then whoever clones the project, or a CI, has to run `cops module install`. It brings exactly the same versions and checks them with `modules.yaml`. Without that, a run stops and tells you to use this command.

Always keep your own modules in Git, because nobody else has them.

## Without internet

On a computer that has internet, download `capiops-modules.tar.gz` from [the page of the modules](https://github.com/capikit/capiops/releases/tag/modules). It has the latest version of all the official modules, and the signed list of them. Then take the file to the other computer and use it with `--from`:

```bash
cops module install firewall --from capiops-modules.tar.gz
cops module update --from capiops-modules.tar.gz
```

## A module that is not official

If somebody gave you a module in a `.tar.gz` or a `.zip`, install it from the file:

```bash
cops module install ./mine.zip
```

Nobody signed this module, so capiops first shows what is inside: the files, their sizes and the program that runs on the hosts. Only then it asks if you want to install it.

Say yes only if you know who made it, because with `sudo: true` that program can do anything on your hosts. In a script, `--yes` answers the question.

## Who signs them

You do not need to do anything about this: capiops checks the official modules by itself. This is how it works.

GitHub builds the modules from the code, which is public. The owner of capiops builds the same files, compares them, and signs a list with the SHA-256 of each one. The public key that checks this signature is inside the program, and no setting changes the key or the address of the list.

Capiops refuses:

- a list with another signature, or one older than the last that it saw;
- a file that is not the one of the list;
- a module that needs a newer capiops.

If a serious defect is found in a version, the list says so. From then on nobody can install that version, and `cops module list` warns whoever has it. Nothing is turned off by itself.

## Make an official one

This part is for whoever wants to contribute to capiops. Anybody can propose a module, with a pull request in [the repository](https://github.com/capikit/capiops). It has to be small and written in Go. Send only the code, because GitHub is what builds it.

| In `modules/NAME/` | What it has |
|---|---|
| `module.yaml` | The same as in [your own modules](modules.md), with `version`, `description`, `check: true` and a description for each option. `run` is the name of the module |
| `main.go` and others | The rules of the module. They can only use `pkg/sdk`, which does the rest, and the standard library |
| Files that end in `_test.go` | Its tests |

This is a whole module, which creates an empty file:

```go
package main

import (
	"os"

	"github.com/capikit/capiops/pkg/sdk"
)

func main() { sdk.Main(run) }

func run(r *sdk.Request) error {
	path := r.Text("path")
	if _, err := os.Stat(path); err == nil {
		return nil // it is already right
	}
	return r.Change("created "+path, func() error { return os.WriteFile(path, nil, 0o644) })
}
```

Everything that changes the host goes inside `Change`. With `--check`, what is there is only announced, and not done.

### When something exists or not

A user, a network or a page of a site either exists or does not. For things like that, use `Keep`. You say how to find, create, change and delete the thing, and `Keep` looks at how it is now, does only what is missing and says what was different:

```go
type page struct {
	Title string   `sdk:"title"`
	Limit sdk.Size `sdk:"limit"`
	Kind  string   `sdk:"kind,fixed"` // it cannot change while the page exists
}

func main() { sdk.Main(sdk.Parts{"page": keepPage}) }

func keepPage(r *sdk.Request) error {
	want := &page{}
	if err := r.Options(want); err != nil {
		return err
	}
	if r.Text("state") == "absent" {
		want = nil
	}
	return sdk.Keep(r, sdk.Resource[page]{
		Name:   "the page " + r.Text("name"),
		Want:   want,
		Find:   func() (*page, error) { /* how it is now, or nil */ },
		Create: func() error { /* make it */ },
		Change: func(now *page, names []string) error { /* correct these */ },
		Delete: func(now *page) error { /* end it */ },
	})
}
```

In the options of the example, `fixed` marks what cannot change while the thing exists. Changing it is an error, unless the step allows the thing to be made again, with `Rebuild`. There is also `grows`, for a number that can go up and never down, like the size of a disk.

Nothing is kept between two runs, so `Find` looks at the host every time. The package also has `Return`, which gives values to `save_as`, and `Progress`, to say what is happening when something takes a while.

The package `pkg/sdk` is only a shorter way of writing [what any module can do](modules.md), in any language. You can use it in a module of your own too, in another repository. Capiops has no special rule for an official module, and does not even know which one is official when it runs.

### Send your module

1. Write the module, and a part about it in this page, in the three languages.
2. Try it with `make try-modules`. It builds a capiops that sees the modules of your copy, only on your computer.
3. Run `make check-modules`. Each module that changed needs a new version in its `module.yaml`, even if the change was in `pkg/sdk` or in the version of Go. To raise the version of all of them, use `make raise-modules`.
4. After the merge, GitHub builds the module, and the owner of capiops signs it with `make sign-modules`.

If a version has a serious defect, it goes in `modules/defects.yaml`, as `NAME: { 1.0.0: the reason }`.
