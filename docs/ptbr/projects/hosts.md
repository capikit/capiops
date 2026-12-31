# Servidores

O jeito fácil é **Add a host** (adicionar um servidor), no [painel web](../interfaces/web.md), ou aqui:

```bash
cops host create web1 192.0.2.10 --user root --group web
```

Ele mostra a identidade do servidor, para você confirmar, escreve o servidor em `hosts.yaml`, na pasta do projeto, e testa a conexão. O teste já deixa o servidor pronto, então os próximos comandos já são rápidos. Para ele não perguntar, use `--yes`: ele confia na identidade que o servidor mostrar, sem ninguém comparar, então deixe para um servidor que você acabou de criar ou uma rede em que você confia. Se você já sabe a identidade, `--trust FINGERPRINT` compara por você. Se o servidor está desligado agora, use `--no-check`. Se você entra com senha, use `--ask-password`: ela vai cifrada para o [cofre](vault.md). Você também pode escrever o arquivo à mão, e depois confirmar cada servidor com `cops host trust NAME`:

```yaml
# hosts.yaml
hosts:
  web1:
    address: 192.0.2.10
    user: root
```

Você escolhe o nome (`web1`), e é ele que aparece na tela.

## Se você já usa o ~/.ssh/config

Escreva só o nome. O endereço, o usuário e a chave vêm de lá:

```yaml
# hosts.yaml
hosts:
  vps:
  db:
```

## Opções de um servidor

| Opção | Para quê |
|---|---|
| `address` | IP ou domínio. Sem ele, o nome é usado |
| `user` | Usuário do SSH |
| `port` | Porta, se não for a 22 |
| `key` | Arquivo da chave, a partir da pasta do projeto, ou `~/.ssh/my_key` |
| `groups` | Grupos de que ele faz parte |
| `vars` | Variáveis só deste servidor |
| `password`, `key_password`, `sudo_password` | Senhas, sempre [do cofre](vault.md) |

## Grupos

Com eles, você comanda vários servidores de uma vez e não precisa repetir opções:

```yaml
# hosts.yaml
defaults:                    # for every host
  user: admin

groups:
  web:
    port: 2222               # for the ones in the group
    vars: { port: 80 }

hosts:
  web1: { address: 192.0.2.10, groups: [web] }
  web2: { address: 192.0.2.11, groups: [web] }
  db: { address: 192.0.2.20, user: root }
```

Onde se pede um servidor, também vale um grupo, uma lista ou `all`:

```bash
cops exec web -- uptime
cops exec web1,db -- uptime
cops exec all -- uptime
```

A resposta fica abaixo do nome do servidor, com o resultado e o tempo no fim. Com mais de um servidor, uma resposta de uma linha fica ao lado do nome, para você comparar. Em um pipe ou em um arquivo, toda linha começa com o nome: `cops exec all -- cat /etc/os-release | grep web1`.

Um servidor pode estar em vários grupos, e o grupo não precisa ser criado antes: escreva um nome em `groups` e ele passa a existir. Por isso, eles também servem de **etiquetas** (tags), como `production`, `brazil` ou `customer-a`:

```yaml
# hosts.yaml
hosts:
  web1: { address: 192.0.2.10, groups: [web, production] }
  web2: { address: 192.0.2.11, groups: [web, test] }
  db1: { address: 192.0.2.20, groups: [db, production] }
```

Com vírgula, vale para quem está em **qualquer um** deles. Com `+`, só para quem está em **todos**:

```bash
cops exec web,production -- uptime   # web1, web2 and db1
cops exec web+production -- uptime   # only web1
cops run site --on web+production
```

O `hosts:` de uma tarefa também aceita o `+`.

## Mais arquivos

Um `hosts.yaml` basta para a maioria dos projetos. Quando ele fica longo, também pode haver uma pasta `hosts/`, com quantos arquivos você quiser:

```
hosts.yaml            # what you write: defaults, groups and hosts
hosts/
  customers.yaml      # more hosts, if you want to separate them
  k3s-01.yaml         # one that a task created
```

- Cada um é escrito como o `hosts.yaml`, mas só com `hosts:`. O que vale para muitos servidores, como `defaults`, `vars` e `groups`, fica só no `hosts.yaml`, então você sempre sabe onde procurar.
- O capiops junta todos. Um servidor em dois arquivos é um erro, e ele diz quais são: nenhum ganha em silêncio.
- `cops host show NAME` diz em que arquivo um servidor está, e `cops host edit NAME` o abre.
- O passo [`host`](../tasks/builtin.md#host) de uma tarefa escreve aqui os servidores que ela cria, cada um no seu arquivo.

Para ter os mesmos servidores em muitos projetos, `host_dirs` tem mais pastas, como `task_dirs` faz com as tarefas:

```yaml
# config.yaml
host_dirs:
  - ~/shared/hosts
```

A `key` de um servidor delas é procurada ao lado da pasta: aqui, em `~/shared`. Se uma das pastas não está lá, nada roda, porque `all` seriam menos servidores do que você pensa.

## Variáveis

```yaml
# hosts.yaml
vars: { domain: example.com }      # of every host

groups:
  web:
    vars: { port: 80 }             # of the group

hosts:
  web1:
    address: 192.0.2.10
    groups: [web]
    vars: { port: 8080 }           # of this one only
```

Se a mesma variável está em mais de um lugar, vale a mais específica, nesta ordem:

`everyone` → `group` → `host` → `task` → `--var port=9090`

- O nome usa letras minúsculas, números e `_`.
- `host`, `saved` e `vault` não podem ser nomes seus: são a primeira palavra do [que vem de outros lugares](../tasks/tasks.md#variáveis).
- Para ver o que um servidor tem, com o que a última execução leu dele: `cops host show web1`.
- Como usar uma variável está em [Tarefas](../tasks/tasks.md#variáveis).

## Entrar em um servidor

```bash
cops ssh web1
```

Ele usa o endereço, o usuário, a chave e a senha que o projeto já tem. Não precisa escrever nada no `~/.ssh/config`. Se precisar do [cofre](vault.md), ele pede a senha mestra, e depois se lembra dela por 15 minutos desde o último uso.

Ele só entra. Para rodar um comando, use `cops exec web1 -- df -h`.

O que vem depois de `--` vai para o `ssh` como está, por exemplo para abrir aqui uma porta do servidor ou iniciar um programa que precisa do terminal:

```bash
cops ssh db -- -L 5432:localhost:5432
cops ssh web1 -- -t htop
```

Fora da pasta do projeto, diga qual é: `cops ssh web1 --project shop`.

No [navegador](../interfaces/web.md#um-terminal-no-navegador), é o botão **Open terminal** (abrir terminal), na página do servidor.

## A primeira conexão

`run` e `exec` só conectam em servidores que o seu computador já conhece: os do seu `ssh`, e os que você confirmou quando adicionou. Para um que você escreveu no arquivo, entre uma vez e confirme a identidade dele:

```bash
cops ssh web1
```

Depois disso, eles conectam sozinhos.
