# Com um agente de IA

Um agente, como o Claude Code, pode fazer no capiops o que você faz no terminal: escrever tarefas, ver o que elas mudariam, executá-las e descobrir por que algo falhou.

Ele usa o Model Context Protocol (MCP), e nada fica ligado: o agente inicia `cops mcp` quando precisa, e encerra depois.

## Conectar

No Claude Code, rode isto uma vez:

```bash
claude mcp add --scope user capiops -- cops mcp
```

Abra o Claude Code na pasta de um projeto, e peça o que você quer, como "instale o nginx nos servidores web, e me mostre antes o que mudaria".

Em qualquer outro agente, adicione um servidor MCP do tipo stdio, com o comando `cops` e o argumento `mcp`. Muitos deles guardam isso em um arquivo assim:

```json
{"mcpServers": {"capiops": {"command": "cops", "args": ["mcp"]}}}
```

O projeto é o da pasta em que o agente está, como em todos os comandos. Para outro, coloque `-p shop` depois de `mcp`.

## Com um servidor

Se você entrou em [um servidor](../server/server.md) com `cops login`, não precisa de mais nada: fora de um projeto, o mesmo `cops mcp` trabalha naquele servidor, como você.

Um agente em um computador sem o capiops conecta direto no servidor, em `/api/v1/mcp`:

```bash
claude mcp add --scope user --transport http capiops https://infra.example.com/api/v1/mcp
```

1. Peça ao agente para entrar. No Claude Code, é `/mcp`, depois **capiops** e **Authenticate** (autenticar).
2. O navegador abre no painel web do servidor. Olhe o nome do agente, escolha **Read-only** (só leitura) se for só para olhar, e aperte **Allow** (permitir).

Ninguém copia uma chave. O agente recebe uma só dele, que vale por uma hora, é renovada enquanto o agente a usa, e abre só este endereço. Para tirar o acesso, apague a chave em **Settings** (configurações), onde ela começa com `agent_`.

O agente tem que confiar no [certificado que o servidor criou](web.md). Salve o arquivo `https://ADDRESS/ca.crt`, compare a impressão digital dele com a que a instalação mostrou, e inicie o agente com ele: `NODE_EXTRA_CA_CERTS=capiops.crt claude`.

### O quanto um agente pode fazer lá

Ele nunca faz mais do que a pessoa que o deixou entrar, com o [papel](../server/users.md), os servidores e as tarefas dela. O admin também pode definir um limite para todos os agentes:

```bash
cops config edit agents operator
```

| `agents` | O máximo que um agente pode fazer |
|---|---|
| `admin` | Tudo o que a pessoa pode. É este, se ninguém mudar |
| `operator` | Ver, e executar as tarefas que existem |
| `viewer` | Só ver |
| `off` | Nenhum agente entra |

Vale na hora, também para os agentes que já entraram. O limite é de `/api/v1/mcp`: quem entrou com `cops login` tem uma chave de pessoa, e um agente que usa aquele terminal faz o que a pessoa pode.

Para deixar que ele rode o que quiser, mas olhar você mesmo antes de ele mexer em produção, use as [aprovações](../server/approvals.md).

## O que ele pode fazer

| Ele pode | Com |
|---|---|
| Aprender a escrever uma tarefa | `guide`, `list_modules`, `get_module` |
| Ver os [módulos oficiais](../tasks/official.md), instalar e atualizar | `list_modules`, `install_modules`, `update_modules`, `enable_module`, `delete_module` |
| Ler e escrever os arquivos do projeto | `list_tasks`, `get_file`, `lint_file`, `save_file`, `lint_project` |
| Começar de um modelo | `list_templates`, `get_template` |
| Ver o que uma tarefa mudaria | `preview_task` |
| Executar uma tarefa ou um comando | `run_task`, `run_command`, `stop_execution` |
| Ver por que algo falhou | `list_executions`, `get_execution` |
| Ver o que espera uma pessoa, sem aprovar | `list_approvals`, `get_approval` |
| Fazer uma tarefa rodar sozinha, em um servidor | `list_schedules`, `save_schedule`, `delete_schedule` |
| Ver os servidores, e adicionar um | `list_hosts`, `get_identity`, `add_host`, `trust_host` |
| Usar o cofre, sem ver os valores | `list_secrets`, `set_secret`, `delete_secret` |
| Ver e mudar as configurações | `list_settings`, `change_setting` |
| Ver quem mudou o quê, para um admin | `list_audit` |
| Ver os projetos, e criar um | `list_projects`, `create_project` |

Um arquivo com erro não é salvo, e o agente recebe a linha e o que está errado. O histórico diz o que um agente executou: `by an AI agent`.

## Você decide o que ele faz sozinho

No seu computador, o agente tem o mesmo poder que você. **É o agente que pergunta a você antes de usar uma ferramenta**, e é nele que você escolhe quais não precisam de pergunta. Um bom começo é liberar as que só leem e `preview_task`, e deixar que ele pergunte sobre `run_task` e `run_command`.

No Claude Code, isso fica em `~/.claude/settings.json`:

```json
{"permissions": {
  "allow": ["mcp__capiops__guide", "mcp__capiops__get_*", "mcp__capiops__list_*", "mcp__capiops__lint_*", "mcp__capiops__preview_task"],
  "ask": ["mcp__capiops__run_*"]
}}
```

## As senhas

- Nenhuma ferramenta mostra o valor de uma senha, e nenhuma recebe a senha mestra. Para escrever uma tarefa, o agente só precisa do nome.
- Quando uma tarefa precisar do cofre, abra para o agente no seu terminal: `cops vault open`. Ele fecha depois de alguns minutos sem uso, ou com `cops vault close`. Em um servidor do capiops ele está sempre aberto.
- `set_secret` sem um valor cria uma boa senha, que nem o agente vê. Uma que você já tem, é melhor você mesmo guardar, com `cops vault set db_password`: o que você escreve para um agente vai para a empresa do agente.
- Um agente que executa comandos pode ler os arquivos dos servidores, e um deles pode ter uma senha.

## Também é bom saber

- O que o agente lê, como os endereços dos servidores e a saída dos passos, vai para a empresa do agente.
- O que um agente executa depende dele: se você fechar o agente no meio, a execução para, como com `Ctrl+C` no terminal.
- Em um servidor do capiops é diferente: o que um agente executa continua, mesmo se você o fechar.
