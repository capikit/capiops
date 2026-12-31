# Agendamentos

Um agendamento roda uma tarefa sozinho, na hora que você disser. Só [um servidor](server.md) tem agendamentos, porque está sempre ligado. No seu computador, use `cops run`, ou o [cron](#sem-um-servidor).

A tarefa continua a mesma de sempre. O agendamento não fica no arquivo dela: fica no servidor do capiops, e uma tarefa pode ter quantos você quiser.

## Criar um

```bash
cops schedule create nightly --task backup --when "every day at 03:00"
```

Ele diz na hora quando será a próxima vez. No navegador, é a página **Schedules** (agendamentos).

A tarefa é conferida quando você cria o agendamento: uma que não existe, ou que precisa de uma variável que você não deu, é recusada.

Em um servidor protegido, ele não roda antes de alguém [aprovar](approvals.md).

| Eu quero | Comando |
|---|---|
| Ver todos, com a próxima vez e como terminou a última | `cops schedule list` |
| Rodar só em alguns servidores | `--on web` |
| Dar uma variável para a tarefa | `--var days=30` |
| Mudar a hora | `cops schedule edit nightly --when "every sunday at 05:00"` |
| Parar por um tempo, e voltar | `cops schedule edit nightly --pause`, e depois `--resume` |
| Apagar | `cops schedule delete nightly` |

Não coloque uma senha em `--var`, porque quem pode ver o projeto pode ler. Guarde no [cofre](../projects/vault.md), e use na tarefa.

## A hora

| Escreva | Ele roda |
|---|---|
| `every day at 03:00` | Todo dia |
| `every weekday at 07:00` | De segunda a sexta |
| `every monday, friday at 08:30` | Nesses dias da semana |
| `every month on day 1 at 04:00` | Nesse dia do mês. Um mês que não tem o dia é pulado |
| `every 15 minutes`, `every 2 hours` | Sempre, contando do começo da hora ou do dia |
| `*/20 8-18 * * mon-fri` | Como no cron: minuto, hora, dia do mês, mês e dia da semana |

É **a hora do servidor do capiops**. Quando a sua é outra, o terminal e o navegador mostram a próxima vez na sua. Para ver ou mudar a do servidor: `timedatectl`, e depois `sudo cops server restart`. Com [Docker](docker.md), é o `TZ` no `.env`.

## O que acontece nessa hora

A execução fica no histórico como qualquer outra, `by the schedule nightly`.

Às vezes ele não roda, e o histórico diz por quê:

- **O servidor do capiops estava fora do ar nessa hora.** Ele não roda mais tarde: espera a próxima vez.
- **O servidor do capiops não conseguia gravar nada nessa hora,** por exemplo com o disco cheio. Também espera a próxima vez.
- **A execução anterior não tinha terminado.** O mesmo agendamento nunca roda duas vezes ao mesmo tempo.
- **A tarefa não pode rodar,** por exemplo porque foi apagada ou tem um erro.

## Quem pode criar um

Só um [admin](users.md) do projeto cria, muda e apaga agendamentos. Os outros podem ver. Um agendamento é do projeto e não de quem o criou, então continua quando esse usuário é apagado.

Um [agente de IA](../interfaces/ai.md) também pode criar, com `save_schedule`, se a chave dele permitir.

## Em um backup

Eles vão no [backup](../projects/backup.md) do servidor do capiops, e começam a funcionar onde você o restaura. Se o servidor antigo ainda está ligado, pause os agendamentos em um dos dois, ou cada tarefa roda duas vezes.

## Sem um servidor

No seu computador, o `crontab -e` faz isso, enquanto o computador está ligado:

```
0 3 * * * cd $HOME/shop && $HOME/.local/bin/cops run backup
```

Para agendar algo dentro dos servidores, e não pelo capiops, use o módulo [`cron`](../tasks/builtin.md).
