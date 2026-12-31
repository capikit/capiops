# Configurações

As opções ficam em dois arquivos chamados `config.yaml`, e o capiops sabe para qual deles cada opção vai:

- **Em `~/.config/capiops`, para todos os projetos:** onde o [painel web](../interfaces/web.md) abre, o log, e por quanto tempo o cofre fica aberto.
- **Na pasta de um projeto, só para ele:** quantos servidores ao mesmo tempo, quanto do histórico fica, quais servidores esperam uma [aprovação](../server/approvals.md), as configurações do SSH, o que [fica nos servidores](../internals.md#o-helper-que-fica), e mais lugares com tarefas.

Todas as opções estão neles, explicadas, mas desativadas como comentário: enquanto estão assim, valem os padrões. O primeiro é criado quando você muda alguma coisa.

Para mudar uma:

```bash
cops config edit forks 20
```

| Comando | O que faz |
|---|---|
| `cops config list` | Lista as configurações em uso |
| `cops config edit NAME VALUE` | Muda uma opção. O resto do arquivo e os comentários ficam como estão |
| `cops config edit` | Abre o arquivo do projeto no seu editor e só salva se estiver certo |
| `cops config reset NAME` | Volta para o padrão |

Você também pode mudar em **Settings** (configurações), no painel web (as de um projeto ficam no menu dele), ou editando o arquivo direto. O que está aberto usa o valor novo **na hora**, mesmo quando o endereço muda. Se o arquivo tem um erro, ele avisa você e mantém as configurações anteriores.

O terminal e o painel web podem mudar o arquivo ao mesmo tempo: um espera o outro, e ninguém lê um arquivo pela metade.

## Uma lista

Três opções são listas de pastas para dividir entre projetos, além das do projeto: `task_dirs`, com [tarefas](../tasks/tasks.md#tarefas-de-outras-pastas), `host_dirs`, com [servidores](hosts.md#mais-arquivos), e `module_dirs`, com [módulos](../tasks/modules.md#de-outras-pastas). No comando e na variável de ambiente, separe com vírgulas:

```bash
cops config edit task_dirs "~/shared/tasks, /srv/team/tasks"
```

## O log

O painel web mostra no terminal dele, e [um servidor](../server/server.md) no log dele, as execuções que começam e o que dá errado. Com `log_level` você escolhe o quanto: `debug` mostra também cada pedido, e `warn` e `error` mostram menos. Nenhum token ou senha vai para lá. Cada mudança da [auditoria](../server/audit.md) aparece lá em qualquer nível.

```bash
cops config edit log_level debug
```

## O que vale mais

Do mais forte para o mais fraco:

1. A opção do comando, como `--listen` ou `--forks`.
2. A variável de ambiente, como `CAPIOPS_FORKS`.
3. O `config.yaml`.
4. O padrão.

Os logins em [servidores](../server/server.md) não ficam aqui: estão em `ctl.yaml`, em `~/.config/capiops`.

Senhas não vão no `config.yaml`. O lugar delas é o [cofre](vault.md).
