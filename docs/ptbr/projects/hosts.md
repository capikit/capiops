# Servidores

Aqui você diz ao capiops de quais servidores ele vai cuidar. Eles ficam em um arquivo do projeto, o `hosts.yaml`, e você pode adicionar cada um pelo terminal, pelo navegador ou à mão. Nos comandos e nos arquivos, um servidor se chama `host`.

## Adicionar um servidor

Na pasta do projeto, escolha um nome para o servidor e informe o endereço:

```bash
cops host create web1 192.0.2.10 --access production --group web
```

O nome (`web1`) é o que aparece na tela e o que você usa nos outros comandos. O grupo é opcional, e ajuda quando você tem [vários servidores](#grupos).

`production` é uma chave SSH do [cofre](vault.md#entrar-nos-servidores-com-uma-chave-ssh), que você cria uma vez para todos os servidores. Se você ainda não tem uma e o seu `ssh` já entra neste servidor, tire o `--access` e diga o usuário, com `--user root`. As outras formas estão em [Como o capiops entra](#como-o-capiops-entra).

Na primeira vez, o capiops mostra a identidade do servidor e pergunta se ele é seu. A identidade é um código que só aquele servidor tem, e serve para você saber que não é outra máquina respondendo no lugar dele. Para comparar, abra o console do servidor, no painel do seu provedor, e rode `ssh-keygen -lf /etc/ssh/ssh_host_ed25519_key.pub`.

Depois que você confirma, o capiops escreve o servidor no `hosts.yaml` e testa a conexão. O teste também deixa o servidor preparado, então os próximos comandos são mais rápidos. Se o teste falhar, o servidor continua no arquivo, e você pode tentar de novo com `cops exec web1 -- uptime`.

Se preferir clicar, use **Add a host** (adicionar um servidor) no [painel web](../interfaces/web.md).

Alguns servidores precisam de mais uma opção no comando:

| Quando | Acrescente |
|---|---|
| Você entra com senha, e não com uma chave SSH | `--ask-password`. O capiops pede a senha e guarda no [cofre](vault.md), criptografada |
| O `sudo` pede senha nesse servidor | `--ask-sudo-password`. Essa senha também vai para o cofre |
| O SSH não está na porta 22 | `--port 2222` |
| O servidor está desligado agora | `--no-check`. Ele é adicionado sem teste, e você [confirma a identidade](#a-primeira-conexão) depois |
| Você já sabe qual é a identidade | `--trust FINGERPRINT`. O capiops compara para você |
| Você não quer que ele pergunte | `--yes` |

**Cuidado com o `--yes`:** ele confia na identidade que o servidor mostrar, sem ninguém comparar. Use só em um servidor que você acabou de criar ou em uma rede em que você confia.

## Como o capiops entra

Escreva `access` com o nome de uma credencial do [cofre](vault.md), que é uma chave SSH (`ssh_key`) ou um usuário com senha (`login`). Em `defaults`, uma linha basta para todos os servidores:

```yaml
# hosts.yaml
defaults:
  access: production

hosts:
  web1: { address: 192.0.2.10 }
  web2: { address: 192.0.2.11 }
  db: { address: 192.0.2.20, access: database }
```

Aqui, `web1` e `web2` usam `production`, e só o `db` usa `database`. Para adicionar um servidor que usa a de `defaults`, você não precisa do `--access`.

Há outras formas, que continuam boas em alguns casos:

| Você escreve | O capiops entra com | Quando usar |
|---|---|---|
| `access: production` | Uma credencial do cofre | Quase sempre. Funciona igual no seu computador e em um servidor do capiops, e vai no [backup](backup.md) |
| Nada | No seu computador, as chaves que o seu `ssh` já usa. Em [um servidor do capiops](../server/server.md), uma chave do próprio servidor, que o `cops status` mostra | Para começar rápido, com servidores em que você já entra |
| `key: ~/.ssh/my_key` | Um arquivo com uma chave privada, no computador onde está o capiops. Se ela tem senha, escreva em `key_password` | Quando a chave precisa ficar nesse arquivo |
| `password: ${{ vault.ssh_web1 }}` | Uma senha só deste servidor. O `--ask-password` escreve esta linha para você | Um servidor só, que não aceita chave |

### Quando mais de um lugar diz

- **Vale o mais próximo:** primeiro o servidor, depois os grupos dele, na ordem em que você escreveu, e por fim `defaults`.
- **Ele vale inteiro.** Se `defaults` tem `access` e um servidor tem `key`, esse servidor usa só a `key` dele. Os dois nunca se misturam.
- **No mesmo lugar, escolha um.** `access` junto com `key`, `password` ou `key_password` é um erro, e o `cops lint` mostra.
- **O `user` é à parte.** Vale o `user` mais próximo no `hosts.yaml`. O da credencial só é usado quando ninguém escreveu nenhum. Então, se `defaults` tem `user: admin`, um servidor com um `access` próprio também entra como `admin`.
- **O `sudo_password` também é à parte,** e pode ir junto com qualquer um deles.
- **Com `access`, nenhuma outra chave é tentada,** nem as do `~/.ssh/config`. O endereço e a porta continuam vindo de lá.

## Escrever o arquivo à mão

Você também pode abrir o `hosts.yaml` e escrever o servidor nele:

```yaml
# hosts.yaml
hosts:
  web1:
    address: 192.0.2.10
    user: root
```

### A primeira conexão

Os comandos `run` e `exec` só se conectam a servidores que o seu computador já conhece: os que você já acessou com o `ssh` e os que você confirmou ao adicionar. Por isso, quando você escreve um servidor no arquivo, precisa confirmar a identidade uma vez:

```bash
cops host trust web1
```

Depois disso, os comandos se conectam sem perguntar. Também funciona entrar com `cops ssh web1` e confirmar ali.

### Se você já usa o ~/.ssh/config

Escreva só o nome que o servidor tem lá. O endereço, o usuário e a chave vêm daquele arquivo:

```yaml
# hosts.yaml
hosts:
  vps:
  db:
```

### Opções de um servidor

| Opção | O que é |
|---|---|
| `address` | IP ou domínio. Sem essa opção, o capiops usa o nome |
| `access` | O nome da credencial do cofre [para entrar](#como-o-capiops-entra) |
| `user` | Usuário do SSH |
| `port` | Porta do SSH, se não for a 22 |
| `key` | Arquivo da chave SSH: um caminho dentro do projeto, ou um como `~/.ssh/my_key` |
| `groups` | Grupos em que o servidor está |
| `vars` | [Variáveis](#variáveis) só deste servidor |
| `password`, `key_password`, `sudo_password` | Senhas, que sempre [vêm do cofre](vault.md#senhas-para-entrar-nos-servidores) |

## Entrar em um servidor

```bash
cops ssh web1
```

Isso abre um terminal no servidor, com o endereço, o usuário, a chave e a senha que já estão no projeto. Você não precisa escrever nada no `~/.ssh/config`. Se a senha estiver no [cofre](vault.md), o capiops pode pedir antes a senha mestra, e depois se lembra dela por 15 minutos após o último uso.

Para rodar um comando sem entrar, use `cops exec web1 -- df -h`.

Você também pode passar opções para o próprio `ssh`, depois de `--`. O primeiro exemplo abre a porta de um banco de dados no seu computador, e o segundo inicia um programa que precisa de um terminal:

```bash
cops ssh db -- -L 5432:localhost:5432
cops ssh web1 -- -t htop
```

Se você estiver fora da pasta do projeto, informe o nome dele: `cops ssh web1 --project shop`. No [navegador](../interfaces/web.md#um-terminal-no-navegador), use o botão **Open terminal** (abrir terminal), na página do servidor.

## Grupos

Com um grupo, você roda algo em vários servidores de uma vez e escreve uma vez só as opções que eles têm em comum:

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

Onde um comando pede um servidor, você pode usar um grupo, uma lista ou `all` (todos):

```bash
cops exec web -- uptime
cops exec web1,db -- uptime
cops exec all -- uptime
```

Cada resposta aparece abaixo do nome do servidor, com o resultado e o tempo no fim. Quando são vários servidores e a resposta tem uma linha só, ela aparece ao lado do nome, o que facilita a comparação.

Quando você manda a saída para outro programa ou para um arquivo, toda linha começa com o nome do servidor. Assim, dá para filtrar: `cops exec all -- cat /etc/os-release | grep web1`.

### Grupos como etiquetas

Um servidor pode estar em vários grupos, e você não precisa criar o grupo antes: escreva o nome em `groups` e ele passa a existir. Por isso, os grupos também servem de etiquetas (tags), como `production`, `brazil` ou `customer-a`:

```yaml
# hosts.yaml
hosts:
  web1: { address: 192.0.2.10, groups: [web, production] }
  web2: { address: 192.0.2.11, groups: [web, test] }
  db1: { address: 192.0.2.20, groups: [db, production] }
```

Use vírgula para os servidores que estão em **qualquer um** dos grupos, e `+` para os que estão em **todos** eles:

```bash
cops exec web,production -- uptime   # web1, web2 and db1
cops exec web+production -- uptime   # only web1
cops run site --on web+production
```

O `+` também funciona no `hosts:` de uma tarefa.

## Variáveis

Uma variável guarda um valor que muda de um servidor para outro, como uma porta ou um domínio, para que a mesma tarefa sirva para todos. Você pode definir uma variável para todos os servidores, para um grupo ou para um servidor só:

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

Para usar uma variável em uma tarefa, veja [Tarefas](../tasks/tasks.md#variáveis). Para ver as variáveis de um servidor, e o que a última execução leu dele, use `cops host show web1`.

Se a mesma variável estiver em mais de um lugar, vale o valor mais específico. Nesta ordem, cada um substitui o anterior:

`everyone` → `group` → `host` → `task` → `--var port=9090`

No nome de uma variável, use letras minúsculas, números e `_`. Os nomes `host`, `saved` e `vault` já têm dono: o capiops usa esses três para os [valores que vêm de outros lugares](../tasks/tasks.md#variáveis).

## Mais arquivos

Um `hosts.yaml` basta para a maioria dos projetos. Se o seu ficar longo demais, crie uma pasta `hosts/` ao lado dele e separe os servidores em quantos arquivos quiser:

```
hosts.yaml            # what you write: defaults, groups and hosts
hosts/
  customers.yaml      # more hosts, if you want to separate them
  k3s-01.yaml         # one that a task created
```

O capiops lê todos juntos. Esses arquivos são escritos como o `hosts.yaml`, com duas regras:

- Eles só têm `hosts:`. O que vale para muitos servidores (`defaults`, `vars` e `groups`) fica no `hosts.yaml`, e assim você sempre sabe onde procurar.
- Cada servidor fica em um arquivo só. Se estiver em dois, o capiops para e diz quais são, e você tira o servidor de um deles.

Para saber em que arquivo está um servidor, use `cops host show NAME`. Para abrir esse arquivo no seu editor, use `cops host edit NAME`.

Uma tarefa também pode criar servidores, com o passo [`host`](../tasks/builtin.md#host). Ela escreve cada um em um arquivo próprio, em `hosts/`.

### Os mesmos servidores em vários projetos

Coloque os arquivos em uma pasta fora dos projetos e diga onde ela está no `config.yaml` de cada projeto:

```yaml
# config.yaml
host_dirs:
  - ~/shared/hosts
```

Se esses servidores tiverem uma `key`, o caminho dela começa na pasta de cima: neste exemplo, `~/shared`.

Se uma das pastas não existir, nenhuma tarefa ou comando roda. Sem esse cuidado, `all` deixaria servidores de fora, e você poderia não perceber.
