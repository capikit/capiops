# Cofre

O cofre guarda as chaves SSH, as senhas e os tokens de que os seus servidores e as suas tarefas precisam. Nos seus arquivos fica só o nome de cada um. O que você guarda é criptografado, e nenhum comando mostra de novo.

Os comandos desta página são os mesmos no seu computador e em [um servidor do capiops](#em-um-servidor).

## Entrar nos servidores com uma chave SSH

Uma chave só serve para todos os servidores de um projeto. Você faz isto uma vez.

**1. Crie a chave.** Escolha um nome para ela e diga qual usuário entra com ela. Esse usuário precisa existir nos servidores:

```bash
cops vault set production --kind ssh_key --user deploy --generate
```

No seu computador, na primeira vez, o capiops cria o cofre e pede para você escolher a [senha mestra](projects.md#a-senha-mestra). **Guarde essa senha em um gerenciador de senhas.** Se você perder a senha mestra, ninguém consegue recuperar o que está no cofre.

**2. Libere a chave no servidor.** A resposta do primeiro passo tem um comando que começa com `k='ssh-ed25519`. Entre no servidor com esse usuário, do jeito que você já entra, cole o comando lá e aperte Enter. Ele escreve a parte pública da chave no arquivo certo, e não tem problema rodar duas vezes.

A parte privada nunca sai do cofre. A pública não é segredo: o `cops vault show production` mostra quando você quiser. Se você ainda vai criar o servidor no painel de um provedor, cole a parte pública lá, onde o painel pede uma chave SSH.

**3. Diga no `hosts.yaml` que todos os servidores usam essa chave.** É uma linha só, mesmo para mil servidores:

```yaml
# hosts.yaml
defaults:
  access: production
```

**4. Adicione o servidor e use:**

```bash
cops host create web1 192.0.2.10
cops exec web1 -- uptime
```

Se um dos servidores precisa de outra chave, escreva `access` nele. Em [Servidores](hosts.md#como-o-capiops-entra) você vê qual delas vale.

## O que dá para guardar

| Tipo | Para que serve | Para guardar |
|---|---|---|
| `text` | Um segredo só, como a senha de um banco de dados, ou um arquivo inteiro. É o tipo usado quando você não escolhe nenhum | `cops vault set db_password` |
| `token` | A chave de uma API | `cops vault set github --kind token` |
| `login` | Um usuário e uma senha, de um servidor ou de um programa | `cops vault set registry --kind login --user robot` |
| `ssh_key` | Uma chave SSH privada, para entrar nos servidores | `cops vault set production --kind ssh_key --generate` |
| `certificate` | Um certificado de HTTPS, com a chave privada dele | `cops vault set site --kind certificate --certificate site.crt --file site.key` |
| `fields` | Vários segredos com um nome só, cada um em um campo que você escolhe | `cops vault set storage --kind fields --field access_key,secret_key` |

No nome, use letras minúsculas, números e `_`. Com `--description "..."`, você diz para que ele serve. A descrição não é secreta.

## Usar em uma tarefa

Escreva `${{ vault.NAME }}` no lugar do valor. Quando o segredo tem mais de uma parte, diga qual, como em `${{ vault.NAME.field }}`:

```yaml
# tasks/example-vault.yaml
- name: example-vault
  hosts: all
  steps:
    - name: configuration
      file:
        path: /etc/app.conf
        content: |
          password=${{ vault.db_password }}
          registry_user=${{ vault.registry.user }}
          registry_password=${{ vault.registry.password }}
        mode: "0600"
        state: present

    - name: check the token
      run: test -n "${{ vault.github }}" && echo "the token is here"
```

| Tipo | Como a tarefa escreve |
|---|---|
| `text`, `token` | `${{ vault.github }}` |
| `login` | `${{ vault.registry.user }}` e `${{ vault.registry.password }}` |
| `certificate` | `${{ vault.site.certificate }}`, `${{ vault.site.private_key }}` e, se você guardou, `${{ vault.site.chain }}` |
| `fields` | `${{ vault.storage.access_key }}`, com os nomes que você escolheu |
| `ssh_key` | `${{ vault.production.public_key }}`, `${{ vault.production.fingerprint }}` e, se você guardou, `${{ vault.production.user }}`. A chave privada fica [fechada para as tarefas](#a-chave-privada-e-as-tarefas) |

Você não precisa decorar isso. O `cops vault show NAME` mostra o que escrever, [o seu editor](../interfaces/editor.md) sugere, e o `cops lint` encontra um nome ou um campo que não existe.

Em um `run`, o valor vai em uma variável do shell e não fica escrito no script. Mas, se o seu script passar o valor para um programa como argumento, os outros usuários daquele servidor podem ver na lista de programas em execução.

## Guardar o que você já tem

O capiops pede o valor e não mostra o que você digita ou cola. Uma chave SSH vem do arquivo dela:

```bash
cops vault set db_password
cops vault set registry --kind login --user robot
cops vault set production --kind ssh_key --user deploy --file ~/keys/production
```

- **Se a chave tem senha,** o capiops pede e guarda também. Em um script, use `--password-file FILE`.
- **A chave precisa ser ed25519, ecdsa, ou RSA de pelo menos 2048 bits.** Informe a privada, que é o arquivo sem `.pub`.
- **Para guardar um arquivo,** como uma licença, use `--file`: `cops vault set app_license --file license.txt`.
- **Em um script,** mande o valor pela entrada padrão: `cops vault set db_password < password.txt`. No tipo `fields`, mande um `nome: valor` em cada linha.
- **Para uma senha que ninguém precisa saber,** use `--generate`. Funciona com `text`, `token` e `login`.

Nenhuma opção recebe o próprio valor, porque ele ficaria no histórico do seu shell.

## Trocar

Guarde de novo com o mesmo nome. O que você não informar fica como estava, como o usuário:

```bash
cops vault set registry
```

O valor novo vale a partir do próximo comando. Mas um arquivo que uma tarefa já escreveu em um servidor continua com o antigo, até você rodar essa tarefa de novo.

### Trocar a chave SSH dos servidores

Crie outra chave ao lado da antiga e troque no final. Os servidores só conhecem a antiga, então, com uma nova no lugar dela, o capiops ficaria do lado de fora de todos de uma vez. Por isso ele para quando você tenta: em um terminal, mostra onde a chave é usada e pergunta; em um script, recusa, a não ser com `--force`. Não há como recuperar uma chave antiga que o próprio capiops criou.

**1. Crie a chave nova,** com outro nome:

```bash
cops vault set production_2 --kind ssh_key --user deploy --generate
```

**2. Coloque a chave nos servidores,** com uma tarefa. Ela entra com a chave antiga, que ainda funciona:

```yaml
# tasks/new-key.yaml
- name: new-key
  hosts: all
  steps:
    - name: the new key gets in too
      run: |
        key="${{ vault.production_2.public_key }}"
        grep -qxF "$key" ~/.ssh/authorized_keys || echo "$key" >> ~/.ssh/authorized_keys
```

**3. Troque o nome no `hosts.yaml`,** para `access: production_2`, e veja se todos respondem, com `cops exec all -- uptime`.

**4. Apague a antiga,** com `cops vault delete production`. Tire também a linha dela do `authorized_keys` dos servidores: até lá, quem tiver uma cópia daquela chave ainda entra.

Se a chave antiga foi roubada, faça o mesmo, sem esperar.

## Saber antes de vencer

Diga até que dia uma senha ou um token vale. Um dia vazio tira o aviso:

```bash
cops vault edit github --expires 2030-01-31
cops vault edit github --expires ""
```

A partir de 30 dias antes, o `cops vault list`, o `cops vault show` e o `cops status` avisam. É só um aviso: o capiops continua usando um segredo vencido. Para um certificado você não precisa dizer nada, porque o dia está escrito nele.

## Ver onde é usado, e apagar

```bash
cops vault show registry
```

```
name       registry
kind       login
user       robot
secret     password (never shown)
expires    never
created    2026-12-31 16:54, by the owner
updated    2026-12-31 16:56, by the owner
last used  2026-12-31 16:54
in a host  `access: registry`
in a task  `${{ vault.registry.user }}`, `${{ vault.registry.password }}`

Used by
  task example-vault (tasks/example-vault.yaml)
```

O `cops vault list` mostra todos, e em quantos lugares cada um é usado.

Para apagar um, use `cops vault delete registry`. Se algo usa esse segredo, o capiops mostra onde e pergunta se você tem certeza. Em um script ninguém pode responder, então ele não é apagado, a não ser com `--force`. **Não dá para desfazer**, e o que usa o segredo para de funcionar: tire o nome desses lugares antes.

## Senhas para entrar nos servidores

Uma chave SSH é melhor, mas alguns servidores só aceitam senha. Se vários têm o mesmo usuário e a mesma senha, guarde uma vez só como `login`, e use o nome em `access`, como se faz com uma chave. Para um servidor só, o capiops pode pedir a senha na hora de adicionar:

```bash
cops host create web1 192.0.2.10 --user admin --ask-password
```

A senha vai para o cofre, e só o nome dela vai para o `hosts.yaml`. Você também pode escrever o nome à mão, e o da senha do `sudo` também:

```yaml
# hosts.yaml
hosts:
  web1:
    address: 192.0.2.10
    user: admin
    password: ${{ vault.ssh_web1 }}           # to get in
    sudo_password: ${{ vault.sudo_web1 }}     # if sudo asks for a password
```

O capiops recusa uma senha escrita direto no arquivo. Se a senha do `sudo` está em um `login`, use o campo: `${{ vault.admin.password }}`. Para digitar só desta vez, sem guardar, acrescente `--ask-sudo` ao `cops run` ou ao `cops exec`.

## Quem pode cuidar dele

No seu computador, só você. Em um servidor do capiops, os admins do projeto e [quem você escolher com a marca `vault`](../server/users.md#cuidar-do-cofre), que não precisa ser admin. Todos podem criar, trocar e apagar, e nenhum consegue ver um valor.

Um operator usa os segredos por meio das tarefas que roda, e não vê a página do cofre.

## Por quanto tempo ele fica aberto

Isto vale só para o seu computador. O capiops pede a senha mestra quando precisa dela. Depois disso, o cofre fica aberto em todos os seus terminais, até passar 15 minutos sem uso. Você pode mudar esse tempo, ou abrir e fechar o cofre quando quiser:

```bash
cops config edit vault_minutes 60     # one hour; 0 always asks
cops vault open                       # for the next commands, and for an AI agent
cops vault close                      # forget it now
```

Enquanto o cofre está aberto, qualquer programa que roda com o seu usuário pode usar o que está nele. Por isso, escolha um tempo que faça sentido para o seu computador.

O capiops não guarda a sua senha mestra durante esse tempo. Ele guarda uma chave, só na memória do Linux, que some quando o tempo acaba ou o computador reinicia. Em outros sistemas, ele pede a senha toda vez.

Um script não consegue responder à pergunta. Nesse caso, [use uma variável](projects.md#sem-digitar). Para trocar a senha mestra, use `cops vault password`.

## Em um servidor

Um servidor do capiops precisa trabalhar quando não há ninguém por perto, inclusive depois de reiniciar. Por isso, o cofre dele não tem senha mestra: abre sozinho, com uma chave aleatória que o servidor cria na primeira vez.

O lugar dessa chave depende de como você instalou o servidor:

| Instalado com | Onde está a chave |
|---|---|
| `cops server install` | Em `/etc/credstore.encrypted/capiops.server_key`, criptografada pelo systemd. Só funciona naquele computador |
| Docker, ou um computador em que o systemd não consegue fazer isso | Em `.capiops/server.key`, ao lado dos dados. Só o servidor consegue ler |

O que isso significa para você:

- **Quem é root no servidor pode ler o que está no cofre.** Com Docker, quem copia o volume inteiro também pode. Proteja os dois como você protege as suas senhas mais importantes.
- **Se a chave se perder, o cofre se perde.** Copiar a pasta dos dados para outro servidor não leva a chave junto. Para mudar de servidor, use um [backup](backup.md#de-um-servidor): você escolhe uma senha para ele, e com ela o cofre volta.
- **A chave não vai no backup**, então a segurança do backup depende da senha que você escolher para ele.

Se os dados vieram de um computador que tinha uma senha mestra, o servidor pede essa senha uma vez. Depois disso, ele abre o cofre sozinho.

## O que acontece por trás

- **Nenhum valor volta.** Nenhum comando, página, ferramenta ou rota da API mostra um valor, nem para o dono. Você só pode usar, trocar ou apagar.
- **A chave privada de um `ssh_key` nunca é escrita no disco como ela é.** No banco de dados ela fica criptografada e, na hora de usar, fica só na memória do capiops. O programa `ssh` também não recebe a chave: ele pede para o capiops assinar a entrada, e o servidor só vê a assinatura.
- **Com `access`, nenhuma outra chave é tentada.** As chaves que você tem em `~/.ssh` não são oferecidas àquele servidor.
- **Uma credencial trocada ou apagada para de valer na hora.** As conexões que o capiops deixou abertas com a antiga não são mais usadas.
- **Na tela e no histórico, um valor aparece como `***`.** Isso não funciona se o seu script transformar o valor, por exemplo em base64, então evite mostrar na saída. O histórico também diz quais segredos cada execução usou, pelo nome.
- **Cada projeto tem os próprios segredos.** Uma tarefa de um projeto não consegue usar os de outro.
- **Eles não vão para o Git.** O cofre está em `.capiops/`, que fica de fora, então quem clona o projeto não recebe nada dele. Para ter uma cópia, [faça um backup](backup.md).

### A chave privada e as tarefas

Uma tarefa não pode usar a chave privada de um `ssh_key`, nem a senha dela. Quem consegue escrever uma tarefa poderia mostrar a chave na saída, e depois entrar nos servidores sem o capiops. A chave pública é sempre livre.

Se uma tarefa precisa mesmo da privada, por exemplo para entregar a um programa que entra em outro lugar, um admin pode liberar:

```bash
cops vault edit production --allow-tasks
```

É melhor criar uma chave só para isso do que liberar a dos servidores. Quando você troca uma chave, a nova volta a ficar fechada. Para fechar você mesmo, use `--allow-tasks=false`.
