# Agendamentos

Um agendamento roda uma tarefa sozinho, no horário que você escolher, como um backup toda noite. Para isso, o capiops precisa estar [em um servidor](server.md), que fica sempre ligado. No seu computador, você pode usar o [cron](#sem-um-servidor).

## Criar um

```bash
cops schedule create nightly --task backup --when "every day at 03:00"
```

A resposta mostra a próxima vez, para você conferir se o horário foi entendido:

```
✓ Schedule nightly saved
It runs backup every day at 03:00. The next time: 2026-12-31 03:00
```

No navegador, é a página **Schedules** (agendamentos). A tarefa em si não muda, e pode ter quantos agendamentos você quiser.

Se a tarefa não existe, ou precisa de uma variável que você não informou, o agendamento é recusado na hora. Se ela mexe em um servidor protegido, o agendamento só começa a funcionar depois que alguém [aprovar](approvals.md).

## Escolher o horário

| Escreva | Ele roda |
|---|---|
| `every day at 03:00` | Todo dia |
| `every weekday at 07:00` | De segunda a sexta |
| `every monday, friday at 08:30` | Nesses dias da semana |
| `every month on day 1 at 04:00` | Nesse dia do mês. Se o mês não tem esse dia, ele é pulado |
| `every 15 minutes`, `every 2 hours` | Várias vezes, contando do começo da hora ou do dia |
| `*/20 8-18 * * mon-fri` | Como no cron: minuto, hora, dia do mês, mês e dia da semana |

**Vale o horário do servidor do capiops, e não o seu.** Se forem diferentes, o terminal e o navegador mostram a próxima vez no seu horário. Para ver o fuso do servidor, rode `timedatectl` nele. Se mudar o fuso, reinicie o capiops com `sudo cops server restart`. Com [Docker](docker.md), o fuso é a opção `TZ` no `.env`.

## Mudar, pausar ou apagar

| Eu quero | Comando |
|---|---|
| Ver todos, com a próxima vez e como terminou a última | `cops schedule list` |
| Mudar o horário | `cops schedule edit nightly --when "every sunday at 05:00"` |
| Parar por um tempo | `cops schedule edit nightly --pause` |
| Voltar a rodar | `cops schedule edit nightly --resume` |
| Apagar | `cops schedule delete nightly` |

Duas opções servem tanto no `create` quanto no `edit`: `--on web` roda a tarefa só em alguns servidores, e `--var days=30` passa uma variável para ela.

Não coloque uma senha em `--var`, porque todo mundo que vê o projeto consegue ler. Guarde a senha no [cofre](../projects/vault.md) e use na tarefa.

## Se ele não rodou

O que um agendamento roda aparece no histórico, como todo o resto, com a marca `by the schedule nightly`. Quando ele não pôde rodar, o histórico diz por quê:

- **O servidor do capiops estava desligado na hora.** A tarefa não roda mais tarde: fica para a próxima vez.
- **O servidor do capiops não conseguia salvar nada**, por exemplo porque o disco estava cheio. Também fica para a próxima vez.
- **A vez anterior ainda não tinha terminado.** O mesmo agendamento nunca roda duas vezes ao mesmo tempo.
- **A tarefa não pode rodar**, por exemplo porque foi apagada ou tem um erro.

## Quem pode criar

Só um [admin](users.md) do projeto cria, muda e apaga agendamentos, e as outras pessoas podem ver. O agendamento é do projeto, então continua funcionando mesmo que o usuário que o criou seja apagado.

Um [agente de IA](../interfaces/ai.md) também pode criar agendamentos, com a ferramenta `save_schedule`, se a chave dele permitir.

## Ao mudar de servidor

Os agendamentos vão no [backup](../projects/backup.md) do servidor e começam a funcionar assim que você restaura. **Se o servidor antigo ainda estiver ligado, pause os agendamentos em um dos dois**, senão cada tarefa vai rodar duas vezes.

## Sem um servidor

No seu computador, use o cron do Linux, que funciona enquanto o computador está ligado. Rode `crontab -e` e acrescente uma linha como esta:

```
0 3 * * * cd $HOME/shop && $HOME/.local/bin/cops run backup
```

Se você quer que o próprio servidor rode algo em certo horário, sem depender do capiops, use o módulo [`cron`](../tasks/builtin.md) em uma tarefa.
