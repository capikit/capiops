# Usuários

Só há usuários em um capiops [instalado em um servidor](server.md), onde outras pessoas entram pelo painel web, pela API ou pelo terminal delas. No seu próprio computador só existe você. Os comandos daqui valem para o servidor em uso.

Cada um tem o próprio token. Se você perder o celular, apaga só o do celular.

```bash
cops user create phone --role admin --all-projects
cops user create maria --project shop --role operator --on web
```

O token aparece uma vez só, já no link. O capiops guarda só um hash dele. Dá para fazer o mesmo no painel web, em Users (usuários).

## Em quais projetos

Um usuário vê só os [projetos](../projects/projects.md) que você der, cada um com o próprio papel: Maria pode rodar tarefas em `shop`, só olhar `clinic`, e não saber que existe um terceiro. `--all-projects` dá todos, também os que você criar depois.

```bash
cops user edit maria --project clinic --role viewer
cops user edit maria --project clinic --no-access
```

## O que cada papel pode fazer

| | viewer | operator | admin |
|---|---|---|---|
| Ver servidores, tarefas, arquivos do projeto, execuções e as saídas delas | sim | sim | sim |
| Rodar as tarefas que existem, nos servidores de `--on` | | sim | sim |
| Parar uma execução | | só as próprias | sim |
| Rodar comandos com `exec`, mudar arquivos e configurações | | | sim |
| Guardar senhas no cofre, e adicionar servidores | | | sim |

O que é de todos os projetos pede um admin de todos os projetos: criar um projeto, os usuários, as configurações gerais, criar, abrir e mudar o cofre, e o backup de tudo.

**Um admin de um projeto é alguém a quem você confia tudo.** A página mostra só aquele projeto para essa pessoa, mas uma tarefa também pode [rodar comandos no próprio servidor do capiops](../tasks/tasks.md#here), onde estão os outros projetos. Para dar só uma parte, use operator.

Não há um papel só para editar tarefas, porque quem escreve uma tarefa pode rodar qualquer coisa nos servidores.

Um operator roda uma tarefa como ela foi escrita:

- Ele dá só as variáveis sem valor, e não as que já têm um.
- Ele não pode pedir `sudo` em uma tarefa que não tem.
- Ele não pode pegar um arquivo do servidor do capiops que está fora do projeto.
- Um valor nunca vira um comando em `run` ou em `cron`. Mas é o operator que escolhe o valor, então pense no que a tarefa faz com uma variável sem valor: como um caminho, como o nome de um pacote, dentro de um arquivo que é um script, ou em um comando que outro shell lê, como `bash -c "..."` e `ssh host "..."`.

Uma tarefa pode usar os segredos do cofre sem que o operator os veja, mas um admin de todos os projetos tem que abrir o cofre antes.

## No dia a dia

| Eu quero | Comando |
|---|---|
| Ver quem existe, e quando entrou pela última vez | `cops user list` |
| Mudar onde alguém pode rodar | `cops user edit maria --project shop --on web,db` |
| Mudar o papel | `cops user edit maria --project shop --role viewer` |
| Tirar um projeto de alguém | `cops user edit maria --project shop --no-access` |
| Cancelar um token que vazou, com todas as chaves e navegadores abertos dessa pessoa | `cops user token maria` |
| Remover alguém | `cops user delete maria` |

Tudo vale na hora. `cops execution list` mostra quem rodou cada coisa. Quando não aparece ninguém, foi o dono.

## Chaves para programas

Um programa que usa a [API](../internals.md#a-api), como um script ou o capiflow, tem a própria chave. Você cria uma em **Settings** (configurações), no painel web, ou aqui:

```bash
cops key create capiflow --read-only
```

| Eu quero | Comando |
|---|---|
| Criar uma chave que faz tudo o que eu faço | `cops key create backup_script` |
| Criar uma que vê tudo e não muda nada | `cops key create capiflow --read-only` |
| Ver as minhas chaves, e quando cada uma foi usada pela última vez | `cops key list` |
| Cancelar uma | `cops key delete capiflow` |

Cada um cria e vê só as próprias, e uma chave nunca faz mais do que o usuário dela. Todas começam com `cops_`, para ser fácil reconhecer uma chave encontrada em um arquivo ou em um log.

O programa a envia em cada pedido, no cabeçalho `Authorization: Bearer cops_...`.

## Limites

- Nos servidores, tudo entra com a chave SSH do servidor central. Quem fez o quê está no histórico do capiops, e não nos logs de cada servidor.
- Um viewer vê as saídas de todas as execuções, de todos os servidores do projeto.
- Os usuários do Linux, dentro dos servidores, são outra coisa: quem cuida deles é o módulo [`user`](../tasks/builtin.md).
