# Official modules

They are made and signed by capiops, like the [built-in ones](builtin.md), but do not come inside of the program. You install in the project only the ones that you need:

```bash
cops module list
cops module install firewall
```

A step writes them with `module.` before the name, as in `module.firewall:`, like [your own](modules.md).

| I want to | Command |
|---|---|
| See all modules: built in, official and mine | `cops module list` |
| Only the ones that are here | `cops module list --installed` |
| Only the official ones that I can still install | `cops module list --available` |
| See the options of one | `cops module show module.firewall` |
| Install one, or one version | `cops module install firewall` or `cops module install firewall@1.0.0` |
| Bring the ones that this project uses | `cops module install` |
| Update all, or only one | `cops module update` or `cops module update firewall` |
| Not let any task use one, and undo it | `cops module disable firewall` and `cops module enable firewall` |
| Delete one from the project | `cops module delete firewall` |

It is all in the page **Modules** of the [web interface](../interfaces/web.md) too. On a server, only an admin of the project changes them, and the [audit](../server/audit.md) has who did it.

An installed module is in `modules/`, with the project. To run a task, nothing is downloaded, and the version only changes when you ask for it. If you changed the files of one, the update leaves it as it is and says how to go on.

With one that is disabled, a task that uses it stops before anything runs. So does one that calls that task, and a schedule. It works for your own modules too.

## modules.yaml

Capiops writes this file, in the directory of the project, with the exact version of each module and the SHA-256 of its files:

```yaml
modules:
  firewall:
    version: 1.0.0
    official: true
    sha256: 6b1f0c5d9e2a47b8c3d4e5f60718293a4b5c6d7e8f90a1b2c3d4e5f60718293a
```

Keep it in Git. What about `modules/firewall/`? There are two ways, and capiops does not choose for you:

- **Keep it in Git too**, which is what happens if you do nothing. Who clones the project can run it at once, without internet. Each version adds some MB to the repository.
- **Leave it out**, with the line `modules/firewall/` in `.gitignore`. Then who clones the project, or a CI, runs `cops module install`, that brings exactly the same versions and checks them with `modules.yaml`. Without that, a run stops and says this command.

Never leave out your own modules: nobody else has them.

## Who signs them

GitHub builds them from the code, that is public. The owner of capiops builds the same files, compares them and signs a list with the SHA-256 of each one. The program has the public key inside, and nothing changes that key or the address.

Capiops refuses a list that has another signature, one that is older than the last that it saw, a file that is not the one of the list, and a module that needs a newer capiops.

If a serious defect is found in a version, the list says so: nobody installs it anymore, and `cops module list` warns who has it. Nothing is turned off by itself.

## Without internet

In a computer that has it, download `capiops-modules.tar.gz` from [the page of the modules](https://github.com/capikit/capiops/releases/tag/modules). It has the signed list and the latest version of all of them:

```bash
cops module install firewall --from capiops-modules.tar.gz
cops module update --from capiops-modules.tar.gz
```

## A module that is not official

Somebody gave you a module in a `.tar.gz` or a `.zip`:

```bash
cops module install ./mine.zip
```

Nobody signed it, so capiops shows what is inside before it asks: the files, their sizes and the program that runs on the hosts. With `sudo: true` that program can do anything there. Install it only if you know who made it. In a script, `--yes` answers the question.

## firewall

Opens and closes ports with the firewall of the host: `ufw`, of Debian and Ubuntu, or `firewalld`, of Rocky and others like it. It needs `sudo: true`.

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
| `port` | One, a range like `8000-8010`, or a list |
| `state` | `open` or `closed`. Required with `port` |
| `protocol` | `tcp`, which is the normal, or `udp` |
| `from` | Only from this address or network. Without it, from anywhere |
| `enabled` | `true` turns the firewall on, now and when the host starts |

**You are never locked out.** Before it turns the firewall on, it opens the port where SSH is: the one of your connection, the ones of the configuration of `sshd` and the ones where systemd listens for it. It refuses to close any of them. If it cannot find that port, or a rule that is already there could close it, it changes nothing and says why.

- If the host has no firewall program, the step fails and says so. Install one before, with a [`package`](builtin.md#package) step.
- Without `enabled: true`, the ports are written, but a firewall that is off stays off. The step says so.
- `closed` takes an opening out. What was opened with `from` is closed with the same `from`. If another rule also opens the port, it changes nothing and says which.
- With `firewalld`, it changes the default zone.
- Ports that Docker publishes do not go through `ufw`: close them in Docker.

## libvirt

Creates, changes and deletes virtual machines and their networks on a Linux computer with [libvirt](https://libvirt.org). With [`hosts: here`](tasks.md#the-whole-task), it is on your own computer. With a host, it is there.

```yaml
# tasks/lab.yaml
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

After `cops run lab-create`, the machine is already one more host: `cops exec k3s-01 -- uptime`. That is the step [`host`](builtin.md#host), which works for a machine made by anything.

It needs `virsh`, and a user of the group `libvirt` or `sudo: true`. The image is a cloud image of any system that has cloud-init, like the ones of [Ubuntu](https://cloud-images.ubuntu.com), in a pool of libvirt. It is only read, so many machines can use the same one. It has to be for the same processor as the computer, amd64 or arm64.

**`module.libvirt.network`** is a network that goes to the internet through this computer:

| Option | What it is |
|---|---|
| `name` | The name. Required |
| `cidr` | Its addresses, like `192.168.150.0/24`. The first one is of this computer. Required to create it |
| `mode` | `nat`, which is the normal, or `isolated`, without internet |
| `state` | `present`, which is the normal, or `absent` |

It returns `name`, `cidr` and `gateway`. It does not give addresses by itself, so each machine says its `ip`.

**`module.libvirt.vm`** is a machine, with its disk:

| Option | What it is |
|---|---|
| `name` | The name, which is also the hostname. Required |
| `image` | The cloud image: the name of a volume of the pool, or a path. Required to create it |
| `ssh_key` | The public key that gets in, as a file or as its text, or a list of them. Required to create it |
| `network` | Its network. Without it, a new one is in `default` |
| `ip` | Its address, always the same. Without it, the network gives one, as `default` does |
| `cpus`, `memory`, `disk` | Its size. Without them, a new one has 2, `2GB` and `10GB` |
| `state` | `running`, which is the normal, `stopped` or `absent` |
| `autostart` | `true` starts it with the computer |
| `rebuild` | `true` allows deleting it and creating it again, when a change needs that |
| `pool` | The pool of its disk. Without it, `default` |

It returns `name`, `ip` and `id`. Both parts also take `uri`, to use another libvirt.

- **Only what it made.** Each machine and network has a mark. One without it is never changed or deleted: the step fails and says so.
- **Without the step, the machine stays.** To delete it, with its disk, use `state: absent`.
- `cpus` and `memory` can change, and the machine restarts for that. If it does not turn off by itself, nothing changes: it is never turned off by force. `disk` can grow while it runs.
- Another `image`, `network`, `ip` or `ssh_key`, or a smaller `disk`, needs a new disk. The step fails, unless it has `rebuild: true`. Then **all that is in the machine is lost**. Take it out afterwards.
- If something goes wrong while it is created, what was already made is deleted.

## Make an official one

Anybody can propose one, in a pull request in [the repository](https://github.com/capikit/capiops). It is always in Go, and small. Only the code goes there: GitHub builds it.

| In `modules/NAME/` | What it has |
|---|---|
| `module.yaml` | As in [your own](modules.md), with `version`, `description`, `check: true` and a description for each option. `run` is the name of the module |
| `main.go` and others | The rules of the module. The rest comes from `pkg/sdk`, and it only uses that and the standard library |
| Files that end in `_test.go` | Its tests |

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

Everything that changes the host goes inside of `Change`: in `--check` it is only said, and not done. Your own module can use the same package, in its own repository.

For something that exists or not, like a user, a network or a page, `Keep` does the rest: it looks, compares, does only what is missing and says what was different. The module says how to find it, create it, change it and delete it. A number that can be more and never less, like the size of a disk, is `grows`. What is `fixed` is an error, unless the step allows to build it again, with `Rebuild`:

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

Nothing is kept between two runs: what exists is looked at again each time. There are also `Return`, for `save_as`, and `Progress`, for what takes a while.

All of this is only a shorter way of writing [what any module can do](modules.md), in any language. Capiops has no rule about a module, and does not know which one is official when it runs.

1. Write it, with a part about it in this page, in the three languages.
2. Try it with `make try-modules`: it builds a capiops that sees the modules of your copy, only in your computer.
3. Run `make check-modules`. What changed needs a new version in its `module.yaml`, also when the change was in `pkg/sdk` or in the version of Go. `make raise-modules` raises all of them.
4. After the merge, GitHub builds it, and the owner signs it with `make sign-modules`. A version with a serious defect goes in `modules/defects.yaml`, as `NAME: { 1.0.0: the reason }`.
