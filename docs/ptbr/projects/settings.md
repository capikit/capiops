# Configurações

O capiops funciona sem configurar nada. Quando você quer algo diferente, como mais servidores ao mesmo tempo ou outra porta para o painel web, muda uma configuração.

## Mudar uma configuração

No terminal, informe o nome da configuração e o valor novo:

```bash
cops config edit forks 20
```

No navegador, use **Configurações**. As de um projeto ficam no menu do projeto. O valor novo vale **na hora**, inclusive em um painel que já está aberto, e mesmo quando você muda o endereço dele.

Os comandos são estes:

| Comando | O que faz |
|---|---|
| `cops config list` | Mostra as configurações e os valores em uso |
| `cops config edit NAME VALUE` | Muda uma configuração. O resto do arquivo e os comentários ficam como estão |
| `cops config edit domain NAME` | Em um servidor do capiops, [o nome dele](../server/server.md#um-nome-sem-o-aviso) |
| `cops config edit sign_in` | Em um servidor do capiops, [o login de uma empresa](../server/sign-in.md#o-login-de-uma-empresa) |
| `cops config edit` | Abre o arquivo do projeto no seu editor e só salva se não houver erros |
| `cops config reset NAME` | Volta uma configuração para o padrão |

## Onde ficam as configurações

Há dois arquivos chamados `config.yaml`. O comando sabe em qual deles fica cada configuração, então você só precisa saber disto se quiser editar os arquivos à mão.

**Para todos os projetos**, em `~/.config/capiops`. Esse arquivo é criado na primeira vez que você muda uma das configurações dele:

| Configuração | O que controla |
|---|---|
| `listen` | Onde o [painel web](../interfaces/web.md) abre |
| `log_level` | Quanta coisa aparece no [log](#o-log) |
| `vault_minutes` | Por quanto tempo o [cofre](vault.md#por-quanto-tempo-ele-fica-aberto) fica aberto |
| `audit_days` | Quantos dias a [auditoria](../server/audit.md) guarda, no mínimo 30 |
| `agents` | Em um servidor, o máximo que um agente de IA pode fazer |
| `run_here` | Em um servidor, se uma tarefa pode rodar no próprio servidor, com `hosts: here` |

**Para um projeto só**, na pasta dele:

| Configuração | O que controla |
|---|---|
| `forks` | Quantos servidores trabalham ao mesmo tempo |
| `keep_runs` | Quantas execuções ficam no histórico |
| `approval` | Quais servidores esperam uma [aprovação](../server/approvals.md) antes de algo rodar neles |
| `ssh_config` | Outro arquivo para usar no lugar do `~/.ssh/config` |
| `ssh_seconds` | Por quanto tempo uma conexão fica aberta para o próximo comando |
| `keep_helper` | Se o [pequeno programa do capiops](../internals.md#o-helper-que-fica) fica nos servidores, para a próxima execução ser mais rápida |
| `lint_ignore` | Quais avisos o `cops lint` não mostra |
| `task_dirs`, `host_dirs`, `module_dirs` | [Pastas compartilhadas](#compartilhar-pastas-entre-projetos) com outros projetos |

Cada arquivo tem todas as suas configurações, com uma explicação e o valor padrão. Elas começam como comentários, com `#` na frente, e uma configuração que está como comentário usa o padrão.

Se você salvar um arquivo com erro, o capiops avisa e continua usando as configurações anteriores. Você também pode usar o terminal e o navegador ao mesmo tempo, porque um espera o outro terminar de escrever.

## Compartilhar pastas entre projetos

Três configurações acrescentam pastas às que o projeto já tem:

| Configuração | O que as pastas têm |
|---|---|
| `task_dirs` | [Tarefas](../tasks/tasks.md#tarefas-de-outras-pastas) |
| `host_dirs` | [Servidores](hosts.md#mais-arquivos) |
| `module_dirs` | [Módulos](../tasks/modules.md#de-outras-pastas) |

Se houver mais de uma pasta, separe com vírgulas:

```bash
cops config edit task_dirs "~/shared/tasks, /srv/team/tasks"
```

## O log

O log mostra as execuções que começam e o que dá errado. O painel web escreve no terminal em que você o abriu, e [um servidor](../server/server.md) escreve no log dele.

Se você está investigando um problema, `debug` mostra também cada requisição:

```bash
cops config edit log_level debug
```

O padrão é `info`. Para ver menos, use `warn` ou `error`. As mudanças que vão para a auditoria aparecem em qualquer nível, e senhas, códigos e chaves nunca aparecem.

## Quando uma configuração está em mais de um lugar

O capiops usa o primeiro valor que encontrar, nesta ordem:

1. A opção do comando, como `--listen` ou `--forks`.
2. A variável de ambiente, que é o nome da configuração em letras maiúsculas depois de `CAPIOPS_`, como `CAPIOPS_FORKS`. Em uma lista, separe os valores com vírgulas.
3. O arquivo `config.yaml`.
4. O padrão.

## O que não fica nesses arquivos

Senhas não vão no `config.yaml`: guarde no [cofre](vault.md). Os logins que você fez em [servidores](../server/server.md) do capiops ficam em outro arquivo, `~/.config/capiops/ctl.yaml`.
