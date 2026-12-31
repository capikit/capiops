# With an AI agent

An agent, like Claude Code, can do in capiops what you do in the terminal: write tasks, see what they would change, run them and find out why something failed.

It uses the Model Context Protocol (MCP), and nothing stays on: the agent starts `cops mcp` when it needs it, and ends it afterwards.

## Connect it

In Claude Code, run this once:

```bash
claude mcp add --scope user capiops -- cops mcp
```

Open Claude Code in the directory of a project, and ask for what you want, like "install nginx on the web servers, and show me first what would change".

In any other agent, add an MCP server of the type stdio, with the command `cops` and the argument `mcp`. Many of them keep it in a file like this:

```json
{"mcpServers": {"capiops": {"command": "cops", "args": ["mcp"]}}}
```

The project is the one of the directory where the agent is, as in all the commands. For another one, add `-p shop` after `mcp`.

## With a server

If you signed in to [a server](../server/server.md) with `cops login`, you need nothing else: outside of a project, the same `cops mcp` works on that server, as you.

An agent in a computer without capiops connects to the server itself, at `/api/v1/mcp`:

```bash
claude mcp add --scope user --transport http capiops https://infra.example.com/api/v1/mcp
```

1. Ask the agent to sign in. In Claude Code, that is `/mcp`, then **capiops** and **Authenticate**.
2. The browser opens in the web interface of the server. Look at the name of the agent, choose **Read-only** if it is only to look, and press **Allow**.

Nobody copies a key. The agent gets one of its own, that ends in an hour, is renewed while the agent uses it, and opens only this address. To take it back, delete it in **Settings**, where it starts with `agent_`.

The agent has to trust [the certificate that the server made](web.md). Save the file `https://ADDRESS/ca.crt`, compare its fingerprint with the one that the installation showed, and start the agent with it: `NODE_EXTRA_CA_CERTS=capiops.crt claude`.

### How much an agent can do there

It never does more than the person who let it in, with their [role](../server/users.md), hosts and tasks. The admin can also set a limit for all the agents:

```bash
cops config edit agents operator
```

| `agents` | The most that an agent can do |
|---|---|
| `admin` | Everything that the person can. It is this one if nobody changes it |
| `operator` | See, and run the tasks that exist |
| `viewer` | Only see |
| `off` | No agent comes in |

It counts at once, also for the agents that are already in. The limit is of `/api/v1/mcp`: who signed in with `cops login` has a key of a person, and an agent that uses that terminal does what the person can.

To let it run what it wants, but look yourself before it touches production, use [approvals](../server/approvals.md).

## What it can do

| It can | With |
|---|---|
| Learn how to write a task | `guide`, `list_modules`, `get_module` |
| See the [official modules](../tasks/official.md), install and update them | `list_modules`, `install_modules`, `update_modules`, `enable_module`, `delete_module` |
| Read and write the files of the project | `list_tasks`, `get_file`, `lint_file`, `save_file`, `lint_project` |
| Start from a template | `list_templates`, `get_template` |
| See what a task would change | `preview_task` |
| Run a task or a command | `run_task`, `run_command`, `stop_execution` |
| See why something failed | `list_executions`, `get_execution` |
| See what waits for a person, without approving it | `list_approvals`, `get_approval` |
| Run a task by itself, in a server | `list_schedules`, `save_schedule`, `delete_schedule` |
| See the servers, and add one | `list_hosts`, `get_identity`, `add_host`, `trust_host` |
| Use the vault, without seeing the values | `list_secrets`, `set_secret`, `delete_secret` |
| See and change the settings | `list_settings`, `change_setting` |
| See who changed what, for an admin | `list_audit` |
| See the projects, and make one | `list_projects`, `create_project` |

A file with a mistake is not saved, and the agent gets the line and what is wrong. The history says what an agent ran: `by an AI agent`.

## You decide what it does alone

On your computer, the agent has the same power that you have. **It is the agent that asks you before it uses a tool**, and there you choose which ones do not need a question. A good start is to allow the ones that only read and `preview_task`, and to be asked about `run_task` and `run_command`.

In Claude Code, that is in `~/.claude/settings.json`:

```json
{"permissions": {
  "allow": ["mcp__capiops__guide", "mcp__capiops__get_*", "mcp__capiops__list_*", "mcp__capiops__lint_*", "mcp__capiops__preview_task"],
  "ask": ["mcp__capiops__run_*"]
}}
```

## The passwords

- No tool gives the value of a password, and none takes the master password. To write a task, the agent only needs the name.
- When a task needs the vault, open it for the agent in your terminal: `cops vault open`. It closes after some minutes without use, or with `cops vault close`. On a server it is always open.
- `set_secret` without a value makes a good password, that not even the agent sees. One that you already have is better saved by you, with `cops vault set db_password`: what you write to an agent goes to the company of the agent.
- An agent that runs commands can read the files of the servers, and one of them can have a password.

## Also good to know

- What the agent reads, like the addresses of the servers and the output of the steps, goes to the company of the agent.
- What an agent runs belongs to it: if you close the agent in the middle, the execution stops, like `Ctrl+C` in the terminal.
- On a server it is different: what an agent runs goes on, also if you close it.
