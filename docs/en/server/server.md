# On a server

Install capiops on a server when more than one person uses it, when you work from several computers, or when a task has to run while your computer is off. If you work alone and from one computer, you do not need any of this: a [project](../projects/projects.md) is only a directory, and you can start with `cops init`. The two ways are [compared at the end](#your-computer-or-a-server).

## Install it

You need a Linux server that you reach by a private network or a VPN, and that uses systemd, as almost all of them do. If you prefer containers, or there is no systemd, install it with [Docker](docker.md) and come back to [the next part](#use-it-from-your-computer).

**This server can get into all the others, so look after it as the most important one.** Never leave its port (7070) open to the internet.

**1. Install the program.** Run this in the server. It is the same [installer](../../../README.md#install) that you use on your own computer:

```bash
curl -fsSL https://raw.githubusercontent.com/capikit/capiops/main/deploy/setup.sh | bash
```

**2. Turn it into a server:**

```bash
sudo ~/.local/bin/cops server install
```

If the server is on more than one network, it asks from which one you reach it. Choose the private one or the VPN. At the end, it shows the two things that you need now:

```
✓ The server is open, and comes back with this computer

1. Open this address in your browser:

  https://192.0.2.10:7070/

2. Type this code there, and choose your name and your password:

  ABCD-EFGH-JKMN-PQRS

The code is good for one hour, and only once. The browser warns that it does not know the
certificate: that is expected, because this server made it. To check it: `sudo cops server status`
```

**3. Register the administrator.** Open the address in the browser of your computer, type the code, and fill in your full name, a username, your e-mail if you want, and a password. From then on, you sign in with the username or the e-mail. You are the owner of this server, who can do everything. While nobody registered, whoever opens the page can do nothing without the code.

The browser warns that it does not know the certificate, because the server made it by itself. Check that its SHA-256 fingerprint is the one that `sudo cops server status` shows on the server, and go on. To not see the warning again, [give the server a name](#a-name-without-the-warning) or [install the certificate](../interfaces/web.md#the-warning-the-first-time).

If the code does not work anymore, ask for another one with `sudo cops server setup`.

The server is ready. You can do everything from the browser, or connect your terminal too.

### A name without the warning

With a name, like `my-home.duckdns.org`, browsers stop warning, and you can use [passkeys](sign-in.md#passkey). It is free, and the server stays closed to the internet: the name leads to its private address.

**1.** Open [duckdns.org](https://www.duckdns.org), sign in, and choose a name. The token is in the same page.

**2.** In the web interface, open **Settings**, choose **Access to the server**, press **Give it a name**, and type the name and the token. Or do it in the terminal, which asks for the token:

```bash
cops config edit domain my-home.duckdns.org
```

In a minute or two the certificate comes, and from then on the server renews it by itself. It is of Let's Encrypt, a public authority: by going on, you accept its terms, and the name goes in the public list of certificates. A name of [desec.io](https://desec.io) is good too.

If the phone or the computer does not find the name, the router is hiding names that lead to private addresses. Allow this one there, in the protection against DNS rebinding.

### Start with everything ready

A file can say how a new server begins. It is good to make the same server again, or to prepare one for a team. Call it `setup.yaml`:

```yaml
domain: my-home.duckdns.org
projects:
  - {name: shop, from: "https://git.example.com/shop.git"}
  - name: site
users:
  - {name: ana, role: admin}
  - {name: maria, role: operator, projects: [shop], hosts: [web]}
```

```bash
sudo ~/.local/bin/cops server install --setup setup.yaml
```

At the end, it shows one code for each person. The first admin without `projects` is the owner.

| Field | What it does |
|---|---|
| `domain` | [The name of the server](#a-name-without-the-warning) |
| `projects` | The projects. With `from`, they come from a repository of Git |
| `users` | Who comes in, with the [role](users.md#what-each-role-can-do), and if you want `full_name`, `email`, `projects`, `hosts`, `tasks` and `vault` |
| `sign_in` | [The login of a company](sign-in.md#the-login-of-a-company) |
| `restore` | The path of a [backup](../projects/backup.md). It already has the projects and the users, so the only other field that goes with it is `domain` |

**No password or token goes in the file.** The terminal asks for them. To install without questions, put them in these variables, or the path of a file in the same name with `_FILE` at the end:

| Variable | What it is |
|---|---|
| `CAPIOPS_DNS_TOKEN` | The token of the DNS service, for `domain` |
| `CAPIOPS_GIT_TOKEN` | The token for private repositories, for `from` |
| `CAPIOPS_OIDC_SECRET` | The secret of the client, for `sign_in` |
| `CAPIOPS_LDAP_PASSWORD` | The password of the account of the directory, for `sign_in` |
| `CAPIOPS_MASTER_PASSWORD` | The password of the backup, for `restore` |

The file is read only once, while the server is empty. After that, change things as always. The settings go on in `config.yaml`.

## Use it from your computer

**1. Sign in.** In your computer, where capiops is also installed, use the address of your server and any name that you like:

```bash
cops login 192.0.2.10:7070 --name office
```

It shows the fingerprint of the certificate. Compare it with the one that `sudo cops server status` shows on the server, and confirm. It asks only once, and from then on refuses a server that shows another one.

Then the browser opens. Sign in, if you did not yet, check that the code is the same as in the terminal, and press **Allow**.

**2. Create a project there, and choose it:**

```bash
cops init shop
cops use shop
```

**3. Make the key that gets into the hosts.** A host is each machine that capiops looks after. The key stays in the vault of the server, and one is enough for all the hosts:

```bash
cops vault set production --kind ssh_key --user root --generate
```

The answer has a command to paste. Get into the host as that user, the way you already do, paste it there and press Enter.

[Vault](../projects/vault.md#get-into-the-hosts-with-an-ssh-key) explains it, and how to write the key only once for all the hosts. If the host only takes a password, skip this step and, in the next one, use `--user root --ask-password` instead of `--access production`.

**4. Add the host, and see if it answers:**

```bash
cops host create web1 192.0.2.20 --access production
cops exec all -- uptime
```

The server also has a key of its own, that `cops status` shows. A host without `access` uses that one, which is the same for all the projects and does not go in the backup. You can ignore it if you use the vault.

From here on, you work as you would without a server. The projects stay there and no directory is made in your computer. Before a command changes something, it says where:

```
→ office, project shop
```

To open the web interface of the server, use the same address in the browser.

## What to do next

- **Give access to other people.** Create a [user](users.md) for each one instead of sharing yours, and choose what they can do.
- **Make signing in easier, or safer**, with a passkey, a code of the phone or the login of your company: [Ways to sign in](sign-in.md).
- **Run a task every night**, or at any other time, with a [schedule](schedules.md).
- **Ask another person to look** before something runs in production, with [approvals](approvals.md).
- **Let an AI agent in**, with a limit that the admin chooses: [With an AI agent](../interfaces/ai.md#with-a-server).
- **Make a backup** now and then, and keep it in another computer. [How to do it](#backup-and-moving).

## With projects on your computer too

You can use a server and still have projects on your computer. **Inside the directory of a project, the commands are about that project. Anywhere else, they are about the server.**

| I want to | Command |
|---|---|
| See the servers where I signed in, and the one in use | `cops use` |
| Choose a project of the server | `cops use shop` |
| Go to another server, and one of its projects | `cops use home/blog` |
| Choose the server and the project for one command only | `--context office --project shop`, in any command |
| Make a project on my computer while a server is in use | `cops init shop --context local` |
| Sign out | `cops logout office` |

## What is different there

The commands are the same, with these differences:

- **`cops ssh` works only with the projects of your computer**, because no key or password leaves the server. For a host of the server, open a [terminal in the browser](../interfaces/web.md#a-terminal-in-the-browser).
- **If your connection drops while a task runs, the task goes on.** To see it again, run `cops execution show`.
- **The [vault](../projects/vault.md#on-a-server) is always open there**, without a master password.
- **A task with `hosts: here` does not run**, because "here" is the server itself, where the projects of everybody are. To allow it, run `cops config edit run_here true`. A step with `here` always works, whatever this setting says.
- **A host that is behind another one** (`ProxyJump` in SSH) has to be in the SSH settings of the server, in `/var/lib/capiops/.ssh/config`. Then confirm it once, in the server: `sudo -Hu capiops ssh NAME`.

## Look after the server

Run these in the server itself:

| I want to | Command |
|---|---|
| Update it | `sudo cops update` |
| See whether it is open, its address and its certificate | `sudo cops server status` |
| Read its log, live | `sudo cops server logs -f` |
| Restart it | `sudo cops server restart` |
| Get a code for the owner, who [lost the password](#if-the-owner-loses-the-password) | `sudo cops server setup` |
| Change its address | `sudo cops server install --listen 192.0.2.10:7070` |

- Updating and restarting stop the tasks that are running, so check first that there is none. If the new version does not open, the old one comes back.

### If the owner loses the password

Only who can use `sudo` in the server gets another one, and never through the network. Run this there:

```bash
sudo cops server setup
```

Then open the address in the browser, choose **I have a code**, and type your name, the code and a new password. The code is good for one hour, and only once. Your browsers have to sign in again, and your passkeys, your second step and your connection to a company are gone: turn on again the ones that you want. The keys of your terminals and programs go on.

Anybody else who lost the password asks an admin for [another invitation](users.md#who-lost-the-password).

### If you came in with a link before

Older versions did not have a password: the owner had a link with a token. After the update, that link does not work, and neither do the browsers that came in with it. The page asks you to register the administrator. Get the code with `sudo cops server setup`, and choose your name and password, only once.

The projects, the history and the users stay as they are. The keys of your terminals and programs are now of the owner that you registered. The other people go on with their terminals, and need [an invitation](users.md#who-lost-the-password) to come in with the browser.

### Behind a proxy

capiops only takes a password in an encrypted connection. It has its own certificate, so without a proxy there is nothing to do. With one in front, like Nginx or Caddy:

- **The address that people open has to be `https://`.**
- **From the proxy to capiops, it is also `https://`**, even in the same computer: `https://127.0.0.1:7070`. Give the proxy the certificate of capiops, which is in `https://IP:7070/ca.crt`, for it to trust the connection.

There is no setting for this. If something is missing, the page says that the address is not safe, and does not show the fields.

### Backup and moving

`cops backup` runs in your computer and saves the file there. `cops restore` sends the file to the server. The [backup](../projects/backup.md) has everything, also the users.

- **To move to another server**, install capiops there, register the administrator and restore the backup. The users come with their passwords. If the owner of the old server had another name, they come as an admin of all projects. The credentials of the vault come too, so the hosts with `access` work at once. The key of the server itself does not go in the backup: on the hosts that use it, put the one of the new server.
- **To bring the projects that you have on your computer**, make a backup of them with `cops backup shop.age --context local`, and send it with `cops restore shop.age`.

### Remove it

This stops the server and takes the service out. The data stays in `/var/lib/capiops`:

```bash
sudo cops server uninstall
```

To delete the data too, run this after it. **The projects, the passwords and the history of the server are lost**, so make a backup first if you may need them:

```bash
curl -fsSL https://raw.githubusercontent.com/capikit/capiops/main/deploy/setup.sh | sudo bash -s -- --purge
```

## When something is stuck or full

**A step that never ends.** A step that waits for something that never comes stays there, unless it has a time limit. Find the number of the execution with `cops execution list` and stop it with `cops execution stop 42`, or use the button in the browser. If a command can hang, give the step a [`time_limit`](../tasks/tasks.md#time_limit).

**A network that is cut.** If a host loses the connection to the server, it notices and stops the step in about 2 minutes.

**Little memory.** A backup needs about 450 MB free while it is made or restored, because of how its password is protected. If the server has less than 1 GB, make it when nothing else is running. If two people ask for one at the same time, the second waits.

**A full disk.** Nothing new starts and nothing can be changed until there is room. People who are already signed in can still see the history and stop what is running, but nobody new can sign in with the browser. When there is room again, the result of the tasks that were running is saved, but not what each step said meanwhile, and the execution tells you so.

If you take away the access of somebody while the disk is full, it ends at once, but the answer says that this could not be saved. **Make room and do it again**, because without that the access would work again after a restart.

## The key of the terminal

Each terminal that signs in gets a key of its own. **If a laptop is lost, delete its key** in **Settings**, in the web interface: the name starts with `terminal_`. `cops logout` is not enough for that, because it only makes this computer forget the key.

The key is in `~/.config/capiops/ctl.yaml`. Only you can read this file, and the key goes only to the address where you signed in, always encrypted.

## In a script

A script does not sign in. Give it the address and a [key](users.md#keys-for-programs) in these variables, and always say the project:

```bash
export CAPIOPS_SERVER=https://infra.example.com
export CAPIOPS_TOKEN=cops_...
cops run site --project shop
```

While the variables are there, the commands are about that server, even inside the directory of a project or with another choice in `cops use`.

If the computer does not know the certificate of the server, sign in there once with the key: `cops login ADDRESS --trust FINGERPRINT --with-token < key`.

## Your computer or a server

| | On your computer | On a server |
|---|---|---|
| Good for | One person, from one computer | More people, more computers, or tasks that run by themselves |
| To start | `cops init shop` | `sudo cops server install` in the server, and `cops login` in your computer |
| Where the projects, the passwords and the history are | In your computer | In the server. Nothing comes to your computer |
| Who connects to the hosts | Your computer, with a credential of the vault or your SSH key | The server, with a credential of the vault or a key of its own |
| Users and permissions | None: there is only you | [Yes](users.md) |

In the server, capiops is a systemd service that starts together with the machine. It runs with a user of its own, `capiops`, which cannot change the system, and keeps everything in `/var/lib/capiops`.
