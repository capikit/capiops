# Web interface

The web interface does in the browser what the commands do in the terminal. It works on the computer and on the phone, and you do not need to install anything else:

```bash
cops ui
```

You can run it from any directory. The browser opens, already signed in, and the page works until you press `Ctrl+C` in the terminal.

It is only for you. If you want it always open, or for more people, install capiops on [a server](../server/server.md).

## The first time

The first page helps you with three things:

![The first opening, with a strong password ready to keep.](../../images/start.png)

1. **The master password**, which protects all the others. capiops suggests a strong one. Keep it in a password manager before you go on, because [nobody can recover it](../projects/projects.md#the-master-password).
2. **A project**, which only needs a name, like `shop` or `home`.
3. **A server.** Give it a name, the address, and how you get in: with your SSH key, or with a password, which is saved encrypted. capiops shows the identity of the server (a number that no other server has) for you to confirm, and then tests the connection. If the user or the password is wrong, you can correct it right there.

If you already use capiops on another computer, choose **Restore a backup** instead.

## Run a task

1. Open **Tasks**, choose one and press **Run**.
2. Choose the hosts, and press **See what would change**. Nothing is changed yet.
3. If it is what you want, press **Apply**.

**Apply** only shows up when there is something to change and nothing failed. If you do not need to look first, press **Run now** in step 2.

You follow everything live, also what was started in the terminal. When something fails on some hosts, **Run again where it failed** tries [only those](../tasks/tasks.md#only-where-it-failed).

To see what is done behind each step, mark **Show each command that runs on the hosts** before you run. It is the same as `-vv` in the terminal, and it is not kept in the history.

### The colors of the steps

| Color | What it means |
|---|---|
| Gray | It was already right, or the script ran well |
| Strong (white in the dark theme, black in the light one) | It changed something, or would change |
| Amber | It is running |
| Red | It failed |
| Faded | It has not run yet, or was skipped |

Green is only for something that is well as a whole, like an execution that worked. An execution that you stopped is gray, because it did not fail.

## Find what you need

Press `Ctrl+K` to search for hosts, tasks and pages. You can also type `run site` to run a task, or `ssh web1` to open a terminal. On the phone, use the magnifying glass at the top.

If you have more than one [project](../projects/projects.md), choose it at the top of the page. Each project has its own address, so you can keep it in the favorites of the browser.

These are the screens of a project:

| Screen | What it is for |
|---|---|
| Overview | See first what needs you: what failed, what waits for approval and what is running. Then come the parts of the project and the last executions |
| Executions | Search what has run, by task or only what failed or changed. Follow, stop or run again |
| Approvals | Approve or refuse what waits for [another person](../server/approvals.md). It shows what would run and where, what it would change, and what is different since the last time. Only on [a server](../server/server.md) |
| Schedules | See and choose what [runs by itself](../server/schedules.md), and when. Only on [a server](../server/server.md) |
| Hosts | Add a host, edit `hosts.yaml`, or run a command on all of them or on a group. The page of each host has its system, memory and disk, what ran there and its tasks |
| Tasks | Create, edit and run. Each task has its steps, its YAML and its history. The mistakes of the whole project show up at the top, as in `cops lint` |
| Modules | See what each module does, with its options. An admin can install, update, disable and delete the [official ones](../tasks/official.md), or send one in a file |
| Vault | Create, open and close the vault, and save, change or delete passwords. The values are never shown |
| Settings | Change the settings of the project, and make its backup |

And these are about all the projects:

| Screen | What it is for |
|---|---|
| Projects | See how each one ended the last time, and what waits for approval. Create a project, restore a backup, or take a project out of the list without deleting its files |
| Settings | Change the settings of all projects, and make a backup of all of them. On [a server](../server/server.md), your keys are here too |
| Users | Choose who else can come in, and [in which projects](../server/users.md#in-which-projects). Only on [a server](../server/server.md) |
| Audit | See [who changed what](../server/audit.md), when and from where. Only for an admin |

The menu of your account, at the top right, changes between the dark and the light theme.

### The little bars

The bars beside a host or a task are its last 12 executions, with the newest one at the right. They use the same [colors as the steps](#the-colors-of-the-steps).

What you see about a host is from the last time that something ran there. capiops does not watch the hosts between one execution and the next.

## Write the files

The web interface edits the same YAML files that you have in the directory of the project.

If you do not know the YAML, start with **Add a step**, inside a task. It asks what the step should do, shows a field for each option and writes the text for you. Look at the result and save it. To change a step later, click on it, and the text opens at its line.

When you write the YAML yourself, the page helps in the same way as [your own editor](editor.md):

- **Suggestions** of modules, options, hosts, files, variables and names of secrets. `Enter` accepts one, `Esc` closes the list and `Ctrl+Space` opens it.
- **Mistakes** are underlined, and explained below the text. Click on one to go to its line.
- **Help** about a name shows up when you stop the mouse over it.
- **Comment lines** turns the selected lines into comments, or back. On the computer, `Ctrl+/` does the same.
- **A new `-`** goes by itself to the right place for the next step.

You do not lose what you typed. If the file was changed somewhere else in the meantime, capiops does not write over it: it marks the differences, and you choose in each part. If your session ends, the text is still there when you sign in again.

Some things still need your own editor: the files in `files/` and `modules/`, and deleting a task.

## A terminal in the browser

Press **Open terminal** in the list of hosts or in the page of one of them. You get in as with `cops ssh`, with the user, the key and the password that the project already has.

**Closing the window ends what is running in it.** `Esc` and a click outside do not close it, but 30 minutes with nothing typed do.

To copy, select the text and press `Ctrl+C`. To paste, press `Ctrl+Shift+V`.

Only an admin can open a terminal. The [audit](../server/audit.md) keeps who opened it, when and on which host, but not what was typed. If you need that in the history, run a command or a task instead.

A host that needs [approval](../server/approvals.md) cannot be opened in this way, because nobody can approve in advance what will be typed.

## Use it on your phone

The phone has to be on the same network as the computer.

**1. Let the network reach the web interface.** You do this only once:

```bash
cops config edit listen 0.0.0.0:7070
```

**2. Open it**, whenever you want to use it:

```bash
cops ui
```

**3. Point the camera of the phone at the QR code** in the terminal. The first time, the browser shows a warning, explained below.

When you are done, `Ctrl+C` closes everything. To go back to using it only on this computer, run `cops config reset listen`.

### The warning the first time

On the network, everything is encrypted with HTTPS. The certificate, which proves to the browser which computer it is talking to, was made by capiops itself. The browser does not know it, and warns you.

First, check that you are talking to your own computer, and not to somebody in the middle. In the warning, open the details of the certificate and compare the SHA-256 with the one in the terminal. This matters most on a network that is not yours. If they are the same, choose one of these:

- **Only go on.** It is quick, but the browser may ask again now and then.
- **Install the certificate on the phone**, and the warning does not come back. Download it from `https://IP:7070/ca.crt`, and then:
  - Android: Settings → Security → Encryption & credentials → Install a certificate → CA certificate.
  - iPhone: open the file, install it in Settings → General → VPN & Device Management, and turn it on in Settings → General → About → Certificate Trust Settings.

It is safe to install, because it only works for addresses of local networks. Even if somebody copied its key, they could not use it to pretend to be a site on the internet.

### The phone does not open it

It is almost always the firewall of the computer. On Ubuntu with `ufw` on, allow your own network. Change the range to the one of your network:

```bash
sudo ufw allow from 192.168.0.0/24 to any port 7070 proto tcp
```

If you are on a guest network, use the main one. Guest networks usually stop one device from talking to another.

## Keep the link safe

The link that `cops ui` shows has a token, and **whoever has that link can command your servers**. Treat it like a password.

Each time that you run `cops ui`, there is a new token, and the old one stops working. The browser also signs out when `cops ui` ends or when you close the browser. To sign out before that, use **Sign out** in the menu of your account.

A vault that you open in the page stays open until `cops ui` ends, or until you press **Close the vault** in its page. That button also closes it for your terminals.

On [a server](../server/server.md) it is a little different:

- There is no link. Each [user](../server/users.md) signs in with a name and a password, and the browser stays signed in for 30 days.
- `cops ui`, on your computer, opens the page of the server in use, where you sign in.

After you sign in, the browser keeps a cookie, and not the password or the token, and no script of a page can read it.
