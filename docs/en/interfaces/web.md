# Web interface

Everything that the terminal does, in the browser. It works on the computer and on the phone.

```bash
cops ui
```

Run it from any directory: the browser opens, already signed in. It is only for you, and stays on until you press `Ctrl+C`. For something always open, or for more people, there is [a server](../server/server.md).

## The first time

It takes you by the hand, in three steps:

![The first opening, with a strong password ready to keep.](../../images/start.png)

1. **The master password.** It suggests a strong one. Keep it in a password manager before going on: [nobody can recover it](../projects/projects.md#the-master-password).
2. **A project**, which is only a name, like `shop` or `home`.
3. **A server:** a name, the address, and how you get in: with your SSH key, or with a password, which goes encrypted to the vault. It shows the identity of the server for you to confirm, and then tests it. If the user or the password is wrong, it says so, and you correct it there.

If you come from another computer, choose **Restore a backup** instead.

## What you can do

With more than one [project](../projects/projects.md), choose it at the top of the menu, or in the page of the projects. Each one has its own address, so you can keep it in the favorites.

| Screen | What for |
|---|---|
| Overview | What needs you first: what failed and where, what waits for approval and what is running. Then a card for each part of the project, with how it is, and the last executions |
| Executions | Search what has run, see only one task or only what failed or changed, follow it live, stop it, run it again, on all its hosts or [only where it failed](../tasks/tasks.md#only-where-it-failed) |
| Tasks | Create, edit and run. Each task has its steps, its YAML and its history. The mistakes of the whole project show up at the top, as in `cops lint` |
| Schedules | Only in [a server](../server/server.md): what [runs by itself](../server/schedules.md), and when |
| Approvals | Only in [a server](../server/server.md): what waits for [another person](../server/approvals.md), to approve or refuse: what would run and where, what it would change, and what is different since the last time |
| Modules | What each module does, with its options. An admin installs, updates, disables and deletes the [official ones](../tasks/official.md) there, or sends one in a file |
| Hosts | See the list, add one by a form, run a command on all or on a group, edit `hosts.yaml`, open one in a terminal. Each host has its own page: the system, the memory, the disk, what ran there and the tasks for it |
| Vault | Create, open and close it, and save, change and delete passwords. The values are never shown |
| Settings | The ones of the project, and its backup |
| Projects | How each one ended the last time, and what waits for approval. Create one, take one out of the list without deleting its files, restore a backup |
| General settings | The settings of all projects, and their backup |
| Users, and your keys | Only in [a server](../server/server.md): who else can come in, and [in which projects](../server/users.md#in-which-projects) |
| Audit | Only for an admin: [who changed what](../server/audit.md), when and from where |

`Ctrl+K` searches hosts, tasks and pages, and also runs a task: type `run site`, or `ssh web1` to open a terminal. On the phone, use the magnifying glass at the top. The menu of your account, beside it, changes between dark and light.

The little bars beside a host or a task are its last 12 executions, the newest at the right. The colors are the ones [of the steps](#the-colors-of-the-steps). What is said of a host is about the last time that something ran there: capiops does not watch the hosts in the meantime.

When you run a task, the main button shows first **what would change**, and then the **Apply** button shows up. **Run now** skips that.

Mark **Show each command that runs on the hosts** to see what is done behind each step, like `-vv` in the terminal. It is not kept in the history.

## A terminal in the browser

**Open terminal**, in the list of hosts or in the page of one, gets into it as `cops ssh` does, with the user, the key and the password that the project already has.

- Closing the window ends what runs in it. `Esc` and a click outside do not close it.
- With a text selected, `Ctrl+C` copies it. `Ctrl+Shift+V` pastes.
- After 30 minutes with nothing typed, it closes.
- Only an admin can open one, and the [audit](../server/audit.md) keeps who opened it, when and where. What is typed is not kept: for that, run a command or a task.
- A host that waits for [approval](../server/approvals.md) does not open, because nobody can approve what is typed.

## Write the files

**Add a step**, inside a task, asks what the step should do and shows a field for each option. It only writes the YAML for you: look at it and save. To change a step, press it and the text opens at its line.

The editor helps as you type, with the same answers that your own [editor](editor.md) would get:

- **Suggestions:** modules, options, hosts, files, variables and names of secrets. `Enter` accepts one, `Esc` closes the list and `Ctrl+Space` opens it.
- **Mistakes:** underlined, and explained below the text. Click one to go to its line.
- **Help:** stop the mouse over a name.

A new `-` goes by itself to the place of the next step. Select the lines and press **Comment lines** to comment or uncomment them. On the computer, `Ctrl+/` does the same.

It writes to the same YAML files. If you edit a file somewhere else while it is open on the screen, it does not write over it: it keeps your text and marks what is different, for you to choose in each part. What you typed also stays there when the session ends and you sign in again. It does not edit `files/` or `modules/`, and it does not delete tasks: that is still for your editor.

What runs in the terminal also shows up here live, and the other way around.

## The colors of the steps

| Color | It means |
|---|---|
| Gray | It was already right, or the script ran well |
| Strong: white in the dark, black in the light | It changed, or would change |
| Amber | It is running |
| Red | It failed |
| Faded | Still to come, or skipped |

Green is only for what is well as a whole, like an execution that worked. One that you stopped is gray, because it did not fail.

## Use it on your phone

The phone has to be on the same network as the computer. Just once, say that the interface can listen on the network:

```bash
cops config edit listen 0.0.0.0:7070
```

Then, whenever you want to use it:

```bash
cops ui
```

Point the camera of the phone at the QR code in the terminal. When you are done, `Ctrl+C` closes everything.

To listen only on this computer again: `cops config reset listen`.

### The warning the first time

On the network, everything goes through HTTPS. capiops makes the certificate itself, so the browser warns that it does not know it. There are two ways to solve that:

- **Quick:** in the warning, open the details of the certificate, check that the SHA-256 is the same as in the terminal, and go on. The browser may ask again now and then.
- **For good:** install the certificate on the phone. Download it from `https://IP:7070/ca.crt`, after checking it as above.
  - Android: Settings → Security → Encryption & credentials → Install a certificate → CA certificate.
  - iPhone: open the file, install it in Settings → General → VPN & Device Management, and turn it on in Settings → General → About → Certificate Trust Settings.

Checking the SHA-256 matters on a network that is not yours: it is what tells you that you are talking to your computer, and not to somebody in the middle.

This certificate only works for addresses of local networks. Even if somebody copies its key, they cannot pretend to be a site on the internet.

### The phone does not open it

It is almost always the firewall of the computer. On Ubuntu, with `ufw` on, allow only your own network (use your range):

```bash
sudo ufw allow from 192.168.0.0/24 to any port 7070 proto tcp
```

Guest networks usually stop one device from talking to another. In that case, use the main network.

## The token

The link that `cops ui` shows has a token, and whoever has it commands your servers. Treat it like a password.

- Each time that you open it there is a new one, and the one before does not work anymore.
- The browser changes the token for a cookie, that no script of a page can read. It ends with `cops ui`, or when the browser closes. **Sign out**, in the menu of your account at the top, ends it before.
- In [a server](../server/server.md), each [user](../server/users.md) has a token, and the browser stays signed in for 30 days. There, `cops ui` opens the page with a link that works only once.
- A vault that you open on the screen stays open until you press **Close the vault**, in its page, or until `cops ui` ends. That button also closes it for your terminals.
