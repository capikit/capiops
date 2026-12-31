# Com um agente de IA

Um agente de IA, como o Claude Code, pode usar o capiops por você. Você pede com as suas palavras, e ele escreve as tarefas, mostra o que elas mudariam, roda e descobre por que algo falhou.

## Conectar

No Claude Code, rode isto uma vez:

```bash
claude mcp add --scope user capiops -- cops mcp
```

Depois, abra o Claude Code na pasta de um projeto e peça o que você quer, como "instale o nginx nos servidores web, e me mostre antes o que mudaria".

Em qualquer outro agente, adicione um servidor MCP do tipo stdio, com o comando `cops` e o argumento `mcp`. MCP (Model Context Protocol) é o jeito que os agentes têm de usar outros programas. Muitos agentes guardam isso em um arquivo como este:

```json
{"mcpServers": {"capiops": {"command": "cops", "args": ["mcp"]}}}
```

O agente trabalha no projeto da pasta em que está, como todos os comandos. Para escolher outro, coloque `-p shop` depois de `mcp`.

Você não precisa deixar nada ligado. O agente inicia o `cops mcp` quando precisa, e encerra depois.

## Você decide o que ele faz sozinho

No seu computador, o agente pode fazer tudo o que você pode. **Quem pergunta antes de usar uma ferramenta é o agente, e não o capiops**. Por isso, é no agente que você escolhe o que ele pode fazer sem perguntar.

Um bom começo é liberar as ferramentas que só leem, e também a `preview_task`, que mostra o que uma tarefa mudaria. Deixe que ele pergunte antes de usar `run_task` e `run_command`, que mexem nos servidores. No Claude Code, isso fica em `~/.claude/settings.json`:

```json
{"permissions": {
  "allow": ["mcp__capiops__guide", "mcp__capiops__get_*", "mcp__capiops__list_*", "mcp__capiops__lint_*", "mcp__capiops__preview_task"],
  "ask": ["mcp__capiops__run_*"]
}}
```

Se você fechar o agente no meio de uma execução, ela para, como com `Ctrl+C` no terminal. No histórico, o que um agente rodou aparece com `by an AI agent` (por um agente de IA).

## Senhas e chaves SSH

O agente nunca recebe o valor de um segredo do [cofre](../projects/vault.md), e nunca pede a senha mestra. Para escrever uma tarefa ou adicionar um servidor, basta o nome.

- **Quando uma tarefa precisar do cofre,** abra no seu terminal com `cops vault open`. Ele fecha depois de 15 minutos sem uso, a não ser que você tenha mudado essa [configuração](../projects/vault.md#por-quanto-tempo-ele-fica-aberto), ou quando você rodar `cops vault close`. Em um servidor do capiops ele está sempre aberto.
- **Para criar uma senha ou uma chave SSH nova,** peça ao agente. Ninguém vê o que foi guardado, nem ele. De uma chave SSH, ele recebe a parte pública, que vai para os servidores.
- **Para guardar uma que você já tem,** rode você mesmo `cops vault set db_password`, e não escreva o valor na conversa. Se um agente tentar mandar uma chave privada, o capiops recusa. Ele também não consegue trocar nem apagar a chave que abre os seus servidores: só uma pessoa faz isso.
- **Para deixar as tarefas usarem uma chave privada,** faça você mesmo também. Um agente não consegue.

### O que o agente consegue ver

O que você escreve para o agente, e tudo o que ele lê, vai para a empresa que faz o agente. Isso inclui os endereços dos seus servidores e a saída dos passos.

Um agente que roda comandos também consegue ler arquivos nos servidores, e um deles pode ter uma senha. Lembre disso ao liberar `run_command` sem pergunta.

## Com um servidor

Se você usa o capiops em [um servidor](../server/server.md) e já entrou com `cops login`, não precisa configurar mais nada. Fora da pasta de um projeto, o mesmo `cops mcp` trabalha naquele servidor, em seu nome.

Se o computador do agente não tem o capiops, conecte o agente ao endereço do servidor:

```bash
claude mcp add --scope user --transport http capiops https://infra.example.com/api/v1/mcp
```

1. Peça ao agente para entrar. No Claude Code, digite `/mcp` e escolha **capiops** e depois **Authenticate** (autenticar).
2. O navegador abre no painel web do servidor. Confira o nome do agente. Se você não conectou nenhum agora, clique em **Refuse** (recusar).
3. Marque **Read-only** (só leitura) se o agente só precisa olhar, e clique em **Allow** (permitir).

Você não copia nenhuma chave. O agente recebe uma só dele, que funciona apenas nesse endereço e vence em uma hora. Enquanto está em uso, o próprio agente renova a chave.

Para tirar o acesso, apague a chave em **Settings** (configurações). O nome dela começa com `agent_`.

Em um servidor, o que o agente roda continua mesmo que você feche o agente.

### Se o agente recusar o certificado

O servidor do capiops cria o próprio [certificado](web.md#o-aviso-da-primeira-vez), e você precisa dizer ao agente para confiar nele:

1. Abra o endereço do servidor no navegador. Nos detalhes do certificado, confira se o SHA-256 é o que a instalação mostrou. Se você não guardou, `sudo cops server setup` no servidor mostra de novo. Ele também mostra um código, de que você não precisa: se ninguém usar, nada muda.
2. Baixe `https://ADDRESS/ca.crt` desse mesmo endereço. O arquivo é salvo como `capiops.crt`.
3. Inicie o agente com esse arquivo:

```bash
NODE_EXTRA_CA_CERTS=capiops.crt claude
```

### O quanto um agente pode fazer lá

Um agente nunca faz mais do que a pessoa que deixou ele entrar. Ele tem o mesmo [papel](../server/users.md), os mesmos servidores e as mesmas tarefas. O admin também pode definir um limite para todos os agentes:

```bash
cops config edit agents operator
```

| `agents` | O máximo que um agente pode fazer |
|---|---|
| `admin` | Tudo o que a pessoa pode. É o padrão |
| `operator` | Ver, e rodar as tarefas que já existem |
| `viewer` | Só ver |
| `off` | Nada: nenhum agente entra |

O limite vale na hora, também para os agentes que já estão conectados.

Com o limite `operator` ou `viewer`, nenhum agente muda o cofre, nem o de uma pessoa que [cuida dele](../server/users.md#cuidar-do-cofre).

**Ele não vale para um agente que usa o seu terminal.** Quem entrou com `cops login` tem uma chave de pessoa, então um agente nesse terminal pode fazer tudo o que a pessoa pode. O limite é só para os agentes que se conectam a `/api/v1/mcp`.

Se você quer que o agente trabalhe à vontade, mas prefere olhar antes de qualquer mudança em produção, use as [aprovações](../server/approvals.md).

## O que ele pode fazer

Estas são as ferramentas que o agente recebe. Você não precisa saber os nomes para pedir algo, mas eles ajudam na hora de escolher o que ele pode fazer sozinho.

| Ele pode | Com |
|---|---|
| Aprender a escrever uma tarefa | `guide`, `list_modules`, `get_module` |
| Ler e escrever os arquivos do projeto | `list_tasks`, `get_file`, `lint_file`, `save_file`, `lint_project` |
| Começar de um modelo | `list_templates`, `get_template` |
| Ver o que uma tarefa mudaria | `preview_task` |
| Rodar uma tarefa ou um comando, e parar | `run_task`, `run_command`, `stop_execution` |
| Ver por que algo falhou | `list_executions`, `get_execution` |
| Ver os servidores, e adicionar um | `list_hosts`, `get_identity`, `add_host`, `trust_host` |
| Usar o cofre, sem ver os valores | `list_secrets`, `get_secret`, `set_secret`, `delete_secret` |
| Ver os [módulos oficiais](../tasks/official.md), instalar, atualizar, desativar e apagar | `list_modules`, `install_modules`, `update_modules`, `enable_module`, `delete_module` |
| Ver e mudar as configurações | `list_settings`, `change_setting` |
| Ver os projetos, e criar um | `list_projects`, `create_project` |
| Agendar uma tarefa, em um servidor do capiops | `list_schedules`, `save_schedule`, `delete_schedule` |
| Ver o que espera uma pessoa, sem aprovar | `list_approvals`, `get_approval` |
| Ver quem mudou o quê, para um admin | `list_audit` |

Quando o agente escreve um arquivo com erro, o arquivo não é salvo. O agente recebe a linha e o problema, e pode corrigir.
