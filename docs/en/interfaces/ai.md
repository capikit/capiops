# With an AI agent

An AI agent, like Claude Code, can use capiops for you. You ask in your own words, and it writes tasks, shows what they would change, runs them and finds out why something failed.

## Connect it

In Claude Code, run this once:

```bash
claude mcp add --scope user capiops -- cops mcp
```

Then open Claude Code in the directory of a project and ask for what you want, like "install nginx on the web servers, and show me first what would change".

For any other agent, add an MCP server of the type stdio, with the command `cops` and the argument `mcp`. MCP (Model Context Protocol) is how agents use other programs. Many agents keep this in a file like the one below:

```json
{"mcpServers": {"capiops": {"command": "cops", "args": ["mcp"]}}}
```

The agent works on the project of the directory where it is, as all the commands do. To choose another one, add `-p shop` after `mcp`.

You do not have to leave anything running. The agent starts `cops mcp` when it needs it, and ends it afterwards.

## You decide what it does alone

On your computer, the agent can do everything that you can. **It is the agent, and not capiops, that asks you before it uses a tool**, so you choose in the agent what it may do without asking.

A good start is to allow the tools that only read, and also `preview_task`, which shows what a task would change. Let it ask before `run_task` and `run_command`, which change the servers. In Claude Code, that goes in `~/.claude/settings.json`:

```json
{"permissions": {
  "allow": ["mcp__capiops__guide", "mcp__capiops__get_*", "mcp__capiops__list_*", "mcp__capiops__lint_*", "mcp__capiops__preview_task"],
  "ask": ["mcp__capiops__run_*"]
}}
```

If you close the agent in the middle of an execution, the execution stops, as with `Ctrl+C` in the terminal. The history marks what an agent ran with `by an AI agent`.

## Passwords and SSH keys

The agent never gets the value of a secret from the [vault](../projects/vault.md), and never asks for the master password. To write a task or add a host, it only needs the name.

- **When a task needs the vault,** open it in your terminal with `cops vault open`. It closes after 15 minutes without use, unless you changed that [setting](../projects/vault.md#how-long-it-stays-open), or when you run `cops vault close`. On a capiops server it is always open.
- **To make a new password or a new SSH key,** ask the agent. Nobody sees what is saved, not even the agent. Of an SSH key, it gets the public part, which goes to the hosts.
- **To save one that you already have,** use `cops vault set db_password` yourself, and do not write it in the conversation. If an agent tries to send a private key, capiops refuses it. It also cannot replace or delete the key that opens your hosts: only a person does.
- **To let the tasks use a private key,** do it yourself too. An agent cannot.

### What the agent can see

What you write to the agent, and what it reads, goes to the company that makes the agent. That includes the addresses of your servers and the output of the steps.

An agent that runs commands can also read files on the servers, and one of those files can have a password. Keep that in mind when you allow `run_command` without a question.

## With a server

If you use capiops on [a server](../server/server.md) and signed in with `cops login`, there is nothing else to set up. Outside of the directory of a project, the same `cops mcp` works on that server, in your name.

If the computer of the agent does not have capiops, connect the agent to the address of the server:

```bash
claude mcp add --scope user --transport http capiops https://infra.example.com/api/v1/mcp
```

1. Ask the agent to sign in. In Claude Code, type `/mcp`, and choose **capiops** and then **Authenticate**.
2. The browser opens in the web interface of the server. Check the name of the agent. If you did not connect one now, press **Refuse**.
3. Mark **Read-only** if the agent only needs to look, and press **Allow**.

You do not copy any key. The agent gets one of its own, which only works for this address and ends in an hour. While the agent is in use, it renews the key by itself.

To take the access back, delete the key in **Settings**. Its name starts with `agent_`.

On a server, what the agent runs goes on even if you close the agent.

### If the agent refuses the certificate

A capiops server makes its own [certificate](web.md#the-warning-the-first-time), and the agent has to be told to trust it:

1. Open the address of the server in the browser. In the details of the certificate, check that the SHA-256 is the one that the installation showed. If you did not keep it, `sudo cops server setup` on the server shows it again. It also shows a code, that you do not need: if nobody uses it, nothing changes.
2. Download `https://ADDRESS/ca.crt` from that same address. The file is saved as `capiops.crt`.
3. Start the agent with that file:

```bash
NODE_EXTRA_CA_CERTS=capiops.crt claude
```

### How much an agent can do there

An agent never does more than the person who let it in. It has the same [role](../server/users.md), the same hosts and the same tasks. The admin can also set a limit for all the agents:

```bash
cops config edit agents operator
```

| `agents` | The most that an agent can do |
|---|---|
| `admin` | Everything that the person can. This is the default |
| `operator` | See, and run the tasks that already exist |
| `viewer` | Only see |
| `off` | Nothing: no agent comes in |

The limit takes effect at once, also for the agents that are already connected.

With the limit `operator` or `viewer`, no agent changes the vault, not even the one of a person who [looks after it](../server/users.md#look-after-the-vault).

**It does not cover an agent that uses your terminal.** Somebody who signed in with `cops login` has the key of a person, so an agent in that terminal can do everything that the person can. The limit is only for agents that connect to `/api/v1/mcp`.

If you want the agent to work freely, but to look yourself before it changes production, use [approvals](../server/approvals.md).

## What it can do

These are the tools that the agent gets. You do not need to know their names to ask for something, but they help when you choose what it may do alone.

| It can | With |
|---|---|
| Learn how to write a task | `guide`, `list_modules`, `get_module` |
| Read and write the files of the project | `list_tasks`, `get_file`, `lint_file`, `save_file`, `lint_project` |
| Start from a template | `list_templates`, `get_template` |
| See what a task would change | `preview_task` |
| Run a task or a command, and stop it | `run_task`, `run_command`, `stop_execution` |
| See why something failed | `list_executions`, `get_execution` |
| See the servers, and add one | `list_hosts`, `get_identity`, `add_host`, `trust_host` |
| Use the vault, without seeing the values | `list_secrets`, `get_secret`, `set_secret`, `delete_secret` |
| See the [official modules](../tasks/official.md), install, update, disable and delete them | `list_modules`, `install_modules`, `update_modules`, `enable_module`, `delete_module` |
| See and change the settings | `list_settings`, `change_setting` |
| See the projects, and create one | `list_projects`, `create_project` |
| Schedule a task, on a server | `list_schedules`, `save_schedule`, `delete_schedule` |
| See what waits for a person, without approving it | `list_approvals`, `get_approval` |
| See who changed what, for an admin | `list_audit` |

When the agent writes a file with a mistake, the file is not saved. The agent gets the line and the problem, and can correct it.
