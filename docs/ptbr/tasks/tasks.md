# Tarefas

Uma tarefa é uma lista de passos que o capiops faz nos seus servidores, como instalar um programa, enviar um arquivo ou iniciar um serviço. Você escreve a tarefa uma vez, em um arquivo, e depois roda pelo nome quantas vezes quiser.

## A sua primeira tarefa

Você precisa de um [projeto](../projects/projects.md) com pelo menos um servidor. Esta tarefa instala o nginx e publica uma página. Salve em `tasks/site.yaml`:

```yaml
# tasks/site.yaml
- name: site
  hosts: web
  sudo: true
  steps:
    - name: install nginx
      package:
        name: nginx
        state: installed

    - name: page
      copy:
        from: index.html
        to: /var/www/html/index.html

    - name: start nginx
      service:
        name: nginx
        state: running
```

Ela roda nos servidores do grupo `web`. Se você não tem esse grupo, escreva no lugar dele o nome de um servidor seu, ou `all` para rodar em todos.

Coloque uma página qualquer em `files/index.html`, porque o `copy` pega os arquivos da pasta `files/` do projeto. Depois, veja o que mudaria, sem mudar nada:

```bash
cops run site --check
```

Se for isso mesmo que você quer, aplique:

```bash
cops run site
```

Com dois servidores no grupo, o resultado é este. No seu terminal, ele também tem cores e símbolos:

```
web2           changed  package    install nginx (installed nginx) 7.1s
web2           changed  copy       page (created it)
web2           changed  service    start nginx (started it)
web1           changed  package    install nginx (installed nginx) 8.0s
web1           changed  copy       page (created it)
web1           changed  service    start nginx (started it)

HOST  OK  CHANGED  RAN  SKIPPED  RESULT  TIME
web1  0   3        0    0        ok      8.3s
web2  0   3        0    0        ok      7.3s
```

Se você rodar de novo, tudo aparece como `ok`, porque não há mais nada para mudar.

Você também pode [começar de um modelo](#começar-de-um-modelo) ou copiar uma das [receitas](recipes.md).

## Como se escreve uma tarefa

No começo ficam o nome da tarefa e onde ela roda. Só `name` e `steps` estão sempre presentes:

| Campo | Para que serve |
|---|---|
| `name` | O nome que você usa para rodar a tarefa. Duas tarefas não podem ter o mesmo nome |
| `description` | O que ela faz. Aparece no `cops task list` |
| `hosts` | Onde ela roda: um servidor, um grupo, uma lista como `[web1, db1]`, `all` (todos) ou [`here`](#a-tarefa-inteira), que é o seu próprio computador. Sem esse campo, diga onde com `--on` |
| `sudo: true` | Roda a tarefa como root |
| `vars` | [Variáveis](#variáveis) só desta tarefa |
| `batches` | Quantos servidores [vão primeiro](#testar-primeiro-em-um-servidor) |
| `returns` | O que ela devolve quando [outra tarefa a usa](#uma-tarefa-dentro-de-outra) |
| `steps` | Os passos, em ordem |

Cada passo usa um **módulo**, que é quem sabe fazer alguma coisa: `package` cuida de pacotes, `copy` envia arquivos, `run` roda um comando. Veja todos, com exemplos, em [Módulos prontos](builtin.md).

A maioria dos módulos pergunta como algo deve **estar**, e não o que fazer. Com `state: installed`, o capiops olha o servidor e só instala o pacote se ele não estiver lá. É por isso que você pode rodar a mesma tarefa de novo sem medo.

Os passos rodam em ordem. Se um deles falha, aquele servidor para ali e os outros continuam. Nele, só os passos com [`always`](#always) ainda rodam.

### A ordem dentro de um passo

Escreva todos os passos nesta ordem, para que fiquem com a mesma cara:

1. `name`: o que você vê enquanto o passo roda. Os outros passos também usam esse nome para se referir a ele.
2. O módulo, com as suas opções.
3. O resto, como `if` e `for`, que [decidem se o passo roda](#decidir-o-que-roda), e `save_as`, que guarda o resultado.

Só o módulo é obrigatório. Outra ordem também funciona, e um passo sem nome mostra o seu comando ou o seu caminho.

As opções podem ficar em várias linhas ou em uma só, dentro de `{ }`. Estes dois passos são iguais:

```yaml
# tasks/example-forms.yaml
- name: example-forms
  hosts: web
  sudo: true
  steps:
    - name: in some lines
      service:
        name: nginx
        state: running

    - name: in a single line
      service: { name: nginx, state: running }
```

### Os arquivos de `tasks/`

Um arquivo pode ter quantas tarefas você quiser, cada uma começando com `- name:`. O nome do arquivo não importa, e você pode separar os arquivos em pastas, como em `tasks/web/nginx.yaml`.

Se vários projetos usam as mesmas tarefas, você pode guardá-las [em outra pasta](#tarefas-de-outras-pastas).

## Ver antes de aplicar

```bash
cops run site --check
```

Esse comando mostra o que mudaria em cada servidor, sem mudar nada. De um script, ele mostra só o texto, porque não há como adivinhar o que o script vai fazer.

Os testes do [`if`](#if) rodam mesmo com `--check`. Por isso, nunca coloque neles um comando que mude alguma coisa.

## Entender o resultado

| Você vê | Quer dizer |
|---|---|
| `✓ ok` | Já estava como você pediu |
| `● changed` | Foi mudado agora |
| `● ran` | O script terminou bem. Só o script sabe se algo mudou |
| `- skipped` | O passo foi pulado: a condição não foi atendida, ou o passo de que ele depende não mudou nada |
| `✗ failed` | Algo deu errado. A saída está logo abaixo |

Com vários servidores, cada um aparece inteiro quando termina.

Em um pipe ou em um arquivo, o resultado é texto simples, sem cores, molduras ou símbolos. Cada linha começa com o nome do servidor e, em seguida, traz o resultado. Assim fica fácil procurar:

```bash
cops run site | grep failed
cops execution show 12 | grep web1
cops execution list | grep failed
```

Para receber em JSON ou em outro formato, veja [No terminal](../interfaces/terminal.md).

### Ver mais

| Escreva | Você também vê |
|---|---|
| `cops run site -v` | A saída de cada passo |
| `cops run site -vv` | O que acontece por trás: o comando `ssh`, quanto tempo a conexão levou e cada comando que rodou no servidor, com o resultado |

Quando um servidor não responder, tente primeiro o `-vv`, porque ele mostra tudo o que o `ssh` disse. Ele também funciona com `cops exec`.

O que o `-vv` mostra não fica no histórico. As senhas do cofre aparecem como `***` e, em um script, você vê o lugar de cada valor (`${_capiops_1}`) em vez do valor.

### Só onde falhou

Depois de corrigir o problema, rode a tarefa de novo só nos servidores em que ela não chegou ao fim:

```bash
cops run site --failed
```

São os servidores em que ela falhou, os que alguém parou (`stopped`) e os que não chegaram a rodar por causa disso (`not run`).

- Se você usou `--var` naquela vez, passe as variáveis de novo, porque elas não se repetem.
- Para ver antes o que mudaria nesses servidores, use `--failed --check`.
- O que conta é a última execução que terminou, sem as de `--check`.
- Se ela chegou ao fim em todos os servidores, nada roda. O capiops avisa, e isso não é um erro. Com `-o json`, a resposta é `null`.
- Se um dos servidores não está mais no `hosts.yaml`, ou se a última execução parou sem avisar, nada roda e aparece um erro. Diga onde rodar com `--on`.

No painel web, abra a execução e clique em **Run again where it failed** (rodar de novo onde falhou) ou **where it stopped** (onde parou). Vale a execução que você abriu, mesmo que a tarefa já tenha rodado outra vez depois. Você vê a lista de servidores, e pode mudá-la, antes de qualquer coisa rodar.

Para encontrar as execuções que falharam, use este comando. Sem o nome da tarefa, ele mostra as de todas:

```bash
cops execution list site --failed
```

Aparecem as que falharam em algum servidor e as que pararam sem avisar, como quando o servidor do capiops reinicia no meio. Uma execução que alguém parou, com `Ctrl+C` por exemplo, não conta como falha.

## Começar de um modelo

Para as tarefas mais comuns, você não precisa começar do zero. Veja os modelos:

```bash
cops template list
```

Depois, crie a sua tarefa. Aqui, `shop` é o nome da tarefa nova e `nginx` é o modelo:

```bash
cops task create shop --from nginx
```

O seu editor abre com uma cópia do modelo. O que você normalmente vai mudar está em `vars`, no começo do arquivo. Os modelos não dizem onde rodam, então escreva também o `hosts`, ou use `--on` ao rodar a tarefa.

Quando você fecha o editor, a tarefa é salva, mesmo que você não tenha mudado nada. Para desistir, faça o editor terminar com erro: no Neovim, `:cq`.

| Modelo | O que faz |
|---|---|
| `nginx` | Instala o nginx e coloca um site nele |
| `docker` | Instala o Docker e o Docker Compose, do repositório do Docker |
| `user` | Cria uma pessoa que entra com uma chave SSH |
| `updates` | Atualiza os pacotes e diz se é preciso reiniciar |
| `backup` | Guarda uma cópia comprimida de algumas pastas, toda noite |

A cópia é sua, e uma versão nova do capiops não mexe nela. Sem `--from`, a tarefa começa quase vazia.

### Os seus

Qualquer arquivo de tarefas em `templates/` é um modelo, e o nome do arquivo é o nome do modelo. Quando você usa um, só muda o nome da primeira tarefa dele.

Se o seu modelo tem o mesmo nome de um que vem no capiops, vale o seu. Então você pode partir do que já existe e mudar o que quiser:

```bash
cops template show nginx > templates/nginx.yaml
```

Um modelo é **copiado** para cada projeto. Para manter uma tarefa em um lugar só e usá-la em muitos projetos, veja [Tarefas de outras pastas](#tarefas-de-outras-pastas).

## Variáveis

Uma variável é um nome para um valor que se repete ou que pode mudar. Escreva o valor em `vars` e use com `${{ }}`:

```yaml
# tasks/example-variables.yaml
- name: example-variables
  hosts: all
  vars:
    folder: /var/log
  steps:
    - name: size of the logs
      run: |
        used=$(du -sm ${{ folder }} | cut -f1)
        echo "${{ folder }} has $used MB on ${{ host.name }}"
```

Funciona do mesmo jeito em todo lugar, inclusive dentro de `run` e de `if`. O que vem antes do ponto diz de onde sai o valor:

| Você escreve | De onde vem |
|---|---|
| `${{ port }}` | De você: do `vars` da tarefa, de um [`for`](#for) ou das [variáveis do servidor](../projects/hosts.md#variáveis) |
| `${{ host.name }}` | Do servidor: veja [Sobre o servidor](#sobre-o-servidor) |
| `${{ vault.db_password }}` | Do [cofre](#usar-uma-senha) |
| `${{ saved.kernel }}` | De outro passo, que guardou o valor com [`save_as`](#save_as) |
| `$port`, `${port}`, `$(date)` | Do shell. O capiops não mexe nesses |

Por isso, você não pode usar `host`, `saved` ou `vault` como nome de uma variável sua.

Para mudar um valor só desta vez, use `--var`, como em `cops run example-variables --var folder=/srv`.

Algumas regras evitam surpresas:

- Dentro de `{ }`, coloque a variável entre aspas: `{ to: "${{ dir }}/x" }`. Sem elas, o YAML se confunde com as chaves.
- Em um script, um valor é sempre um pedaço só, com ou sem aspas em volta, e nunca vira um comando, não importa o que tenha dentro. Para usar vários pedaços, use `for`.
- Se você escreve `$port` em um script e `port` é uma variável do capiops, ele recusa antes de conectar e diz o que escrever, em vez de usar um valor vazio.
- `$HOME` e `${HOME}` ficam como estão. Assim, você pode colar um script ou um `.env` em `content` sem mudar nada.
- Um valor de `vars` não pode usar outra variável, só uma senha do cofre. Junte as duas no passo: `${{ dir }}/${{ name }}`.
- O capiops não faz contas: faça no `run`. Em uma conta como `$((${{ port }} + 1))`, só um número inteiro é aceito.
- Para escrever um `${{` de verdade, como em um arquivo do GitHub Actions, use `$${{`.

### Sobre o servidor

Estas variáveis já vêm prontas para usar em qualquer tarefa:

| Variável | Exemplo |
|---|---|
| `${{ host.name }}` | `web1`, o nome em `hosts.yaml` |
| `${{ host.address }}` | `192.0.2.10` |
| `${{ host.groups }}` | `["web"]` |
| `${{ host.os }}` | `ubuntu`, `debian`, `rocky` |
| `${{ host.os_version }}` | `24.04` |
| `${{ host.kernel }}` | `6.8.0-45-generic` |
| `${{ host.arch }}` | `amd64` ou `arm64` |
| `${{ host.cpus }}` | `4` |
| `${{ host.memory_mb }}` | `7840` |
| `${{ host.disk_mb }}`, `${{ host.disk_free_mb }}` | `51200`, do disco de `/` |

```yaml
# tasks/example-host.yaml
- name: example-host
  hosts: all
  sudo: true
  steps:
    - name: automatic updates
      package: { name: unattended-upgrades, state: installed }
      if: test ${{ host.os }} = ubuntu

    - name: warn about the memory
      run: echo "${{ host.name }} has little memory"
      if: test ${{ host.memory_mb }} -lt 1024
```

De `os` em diante, os valores são lidos do servidor no começo de cada execução, inclusive com `--check`. Para ver os da última vez sem conectar, use `cops host show web1`.

### Usar uma senha

Nunca escreva uma senha na tarefa. Guarde a senha no [cofre](../projects/vault.md), que é criptografado:

```bash
cops vault set db_password
```

Depois, use o nome dela:

```yaml
# tasks/example-password.yaml
- name: example-password
  hosts: web
  sudo: true
  steps:
    - name: settings of the app
      file:
        path: /etc/app.conf
        content: "password=${{ vault.db_password }}\n"
        mode: "0600"
        state: present
```

Uma senha precisa ser usada como está, sem as [funções](#mudar-um-valor) que mudam um valor. Se ela fosse modificada, o capiops não conseguiria reconhecê-la para esconder na saída.

## Decidir o que roda

| Eu quero | Eu escrevo |
|---|---|
| Rodar um passo só se um teste der certo | [`if`](#if) |
| Rodar só se outro passo mudou algo | [`if_changed`](#if_changed) |
| Repetir para cada item de uma lista | [`for`](#for) |
| Usar a saída de um comando mais tarde | [`save_as`](#save_as) |
| Fazer um passo no meu próprio computador | [`here`](#here) |
| Rodar mesmo se um passo anterior falhou | [`always`](#always) |
| Parar se demorar demais | [`time_limit`](#time_limit) |

Todos ficam abaixo do módulo, e um passo pode ter mais de um.

### if

```yaml
# tasks/example-if.yaml
- name: example-if
  hosts: all
  vars: { env: test }
  steps:
    - name: list the containers
      run: docker ps
      if: command -v docker

    - name: warn about production
      run: echo "careful"
      if: test ${{ env }} = production
```

O `if` é um teste do shell, como em um script. Se o comando termina bem, o passo roda. Se não, o passo aparece como **skipped** (pulado) e a tarefa continua.

Para perguntar se um programa existe, use `command -v name`.

Um teste com erro não conta como um "não". Se o comando não existe (`tets -f x`), o passo falha e aquele servidor para ali. Se a variável não existe, o capiops recusa a tarefa antes de conectar.

### if_changed

Use para o que só deve acontecer depois de uma mudança, como recarregar um serviço quando a configuração é nova:

```yaml
# tasks/example-if-changed.yaml
- name: example-if-changed
  hosts: web
  sudo: true
  steps:
    - name: config
      copy:
        from: site.conf
        to: /etc/nginx/conf.d/site.conf

    - name: check the config
      run: nginx -t

    - name: reload nginx
      service:
        name: nginx
        state: reloaded
      if_changed: config
```

Escreva o `name` de um passo que vem antes. Também pode ser uma lista, como `[config, certificate]`: nesse caso, basta que um deles tenha mudado. Um passo com `run` conta como mudança sempre que roda.

**Se algo falhar no meio, a recarga não se perde.** Imagine que `config` muda e o `nginx -t` falha. Você corrige o arquivo e roda de novo. Mesmo que desta vez `config` não tenha nada para mudar, a recarga acontece, com a mensagem "pending from an earlier run" (pendente de uma execução anterior).

O capiops guarda o que está pendente no banco de dados do projeto, neste computador. Outra cópia do projeto não sabe disso.

### for

```yaml
# tasks/example-for.yaml
- name: example-for
  hosts: all
  sudo: true
  vars:
    people:
      - name: ana
        shell: /bin/bash
      - name: bia
        shell: /bin/sh
  steps:
    - name: directories of the site
      directory:
        path: "/srv/${{ folder }}"
        state: present
      for: folder in [logs, cache]

    - name: people of the team
      user:
        name: "${{ person.name }}"
        shell: "${{ person.shell }}"
        state: present
      for: person in people
```

Antes de `in` vai um nome que você escolhe e, depois, a lista. A lista pode ser:

- Uma lista curta, escrita ali mesmo entre `[ ]`.
- O nome de uma variável, sem `${{ }}`, como `people` ou `app.ports`. Se os itens têm campos, assim fica mais fácil de ler.
- O que um passo guardou, como `saved.users`.

Se o valor é um texto, e não uma lista, ele vai linha por linha. O `if` do passo é testado de novo para cada item, e o passo para no primeiro item que falha.

### save_as

Guarda a saída de um passo, para que os próximos possam usá-la com `saved.` e o nome que você deu:

```yaml
# tasks/example-save-as.yaml
- name: example-save-as
  hosts: all
  steps:
    - name: version of the kernel
      run:
        script: uname -r
        read_only: true
      save_as: kernel

    - name: show the version
      run: echo "this host runs ${{ saved.kernel }}"

    - name: keep the version in a file
      file:
        path: /tmp/kernel.txt
        content: "kernel ${{ saved.kernel }}"
        state: present
```

Com `read_only: true`, você promete que o script só olha e não muda nada. Aí o `--check` também roda esse script e consegue mostrar os passos que precisam do valor. Sem isso, esses passos aparecem como "needs kernel, which is only known when applying" (precisa de kernel, que só se sabe ao aplicar).

- Funciona com `run`, com [`http`](builtin.md#http), com [`task`](#o-que-entra-e-o-que-sai) e com um módulo que [devolve algo](modules.md#devolver-algo). No caso do `run`, guarda o que o comando escreve, sem as mensagens de erro.
- O valor só vale para aquele servidor e aquela execução. Se o passo é pulado, o valor fica vazio.
- O valor não aparece na tela nem fica no histórico, porque pode ser uma senha. Mas, se você usar `echo` com ele depois, ele aparece.
- Se o valor é JSON, você pode [pegar só uma parte](#usar-parte-de-um-valor).
- Por segurança, um `${{ vault.x }}` que venha dentro do valor não abre o cofre, e o valor não pode escolher qual arquivo do seu computador é enviado.

### here

Faz o passo no computador onde o capiops está rodando, e não no servidor. Use para compilar um programa antes de enviá-lo, testar um endereço por fora ou avisar a equipe:

```yaml
# tasks/example-here.yaml
- name: example-here
  hosts: web
  vars:
    chat: https://chat.example.com/hook
  steps:
    - name: build
      run: make app
      here: once                        # on my computer, one time only

    - name: app
      copy:
        from: app                       # files/app, that was just made
        to: /opt/app/app
        mode: "0755"

    - name: wait for the app
      wait:
        url: http://${{ host.name }}.example.com/health  # does it open from my computer?
      here: true                        # on my computer, for each host

    - name: tell the team
      http:
        url: ${{ chat }}
        send_json:
          text: ${{ host.name }} has the new version
      if_changed: app
      here: true
```

| Você escreve | O que faz |
|---|---|
| `here: true` | Faz o passo para cada servidor, com as variáveis daquele servidor. Vários podem rodar ao mesmo tempo |
| `here: once` | Faz uma vez só, quando o primeiro servidor chega ali, com as variáveis desse servidor. Os outros esperam e recebem o mesmo resultado. Se falhar, falha para todos |

- O `if` do passo também é testado no seu computador.
- Funciona com `run`, `http` e `wait`. Nunca usa sudo, e o `run` começa na pasta do projeto.
- Uma senha usada só em um passo assim nunca vai para o servidor.

#### A tarefa inteira

Com `hosts: here`, a tarefa toda é feita naquele computador, sem nenhum servidor e sem SSH:

```yaml
# tasks/get-ready.yaml
- name: get-ready
  hosts: here
  sudo: true
  steps:
    - name: directory for the reports
      directory:
        path: /srv/reports
        state: present
```

Aqui todos os módulos funcionam, inclusive os do projeto, e o `sudo: true` também. O `run` começa na pasta do projeto. Para um comando só, use `cops exec here -- uptime`.

- `all` nunca inclui este computador.
- Se o projeto já tem um servidor ou um grupo chamado `here`, é ele que vale.
- Em um [servidor do capiops](../server/server.md), "este computador" é o próprio servidor do capiops. Lá isso vem desligado, até que quem cuida dele use `cops config edit run_here true`.

### always

Quando um passo falha, o resto da tarefa não roda. Um passo com `always: true` roda mesmo assim, o que é bom para pôr de volta algo que foi tirado do lugar:

```yaml
# tasks/update-site.yaml
- name: update-site
  hosts: web
  sudo: true
  steps:
    - name: close the site
      file: { path: /var/www/closed, state: present, content: "back soon" }

    - name: update
      run: /opt/site/update.sh          # even if this one fails...

    - name: open the site
      file: { path: /var/www/closed, state: absent }
      always: true                      # ...the site opens again
```

A tarefa continua contando como falha, com o motivo da primeira falha. Quando nada falha, esse passo é como qualquer outro e roda no lugar dele na ordem.

- Ele não roda se a conexão cair ou se você parar a execução, porque aí nada mais chega ao servidor.
- Se precisa de um valor de um passo que não rodou, ele falha e diz qual.
- Com `for`, um item que falha não impede os próximos.
- Em uma tarefa chamada por outra, ele só roda se aquela tarefa tinha começado.

### time_limit

Um comando travado deixaria a tarefa esperando para sempre. Com `time_limit`, você diz quanto tempo o passo pode levar:

```yaml
# tasks/example-time-limit.yaml
- name: example-time-limit
  hosts: web
  steps:
    - name: update the database
      run: /opt/app/migrate.sh
      time_limit: 10m
```

Escreva um número e a unidade: `30s`, `10m`, `2h`, ou juntos, como `1h30m`. Sem essa opção, o passo não tem limite.

Quando o tempo acaba, o capiops pede para parar tudo o que o passo iniciou e, 5 segundos depois, encerra à força o que ainda estiver lá. O passo falha naquele servidor, com a mensagem abaixo, e o resto é como em qualquer falha: só os passos com [`always`](#always) ainda rodam.

```
it did not end in 10m, the time_limit of this step, and was stopped
```

O tempo vale para tudo o que o passo faz:

| Em um passo com | O tempo é para |
|---|---|
| `if` | O teste e o passo |
| `for` | Todos os itens juntos. Os que faltarem não rodam |
| `task` | Todos os passos daquela tarefa juntos. Os que têm `always` ainda rodam, e ganham o mesmo tempo mais uma vez |

- Funciona com todos os módulos, e também com `here` e com `--check`.
- Não confunda com o `timeout` de [`http`](builtin.md#http) e de [`wait`](builtin.md#wait), que é uma opção desses módulos, em segundos.
- Com `package`, dê tempo de sobra. Parar uma instalação no meio pode deixar os pacotes do servidor quebrados.
- O que o passo só pediu para outro programa fazer não para, como um serviço que o systemd está iniciando ou um contêiner do Docker.

## Testar primeiro em um servidor

Se uma tarefa tem um erro e vai para todos os servidores juntos, todos quebram juntos. Com `batches` (lotes), alguns servidores vão primeiro:

```yaml
# tasks/release.yaml
- name: release
  hosts: web
  batches: [1, all]     # one, and then the others
  steps:
    - name: configuration
      copy: { from: app.conf, to: /etc/app.conf }

    - name: restart the app
      service: { name: app, state: restarted, at_boot: true }

    - name: wait until it answers
      wait: { port: 8080 }
```

Se um servidor falha, os próximos lotes não começam. Aqueles servidores ficam como estavam, e o resultado mostra `not run` (não rodou). Os servidores do mesmo lote vão até o fim.

Termine a tarefa com um passo que prove que tudo funciona, como `wait` ou `http`, porque um serviço pode iniciar e mesmo assim não responder.

| Você escreve | O que faz |
|---|---|
| `batches: [1, all]` | Um servidor, e depois todos os outros |
| `batches: 2` | Dois por vez, até o fim. Enquanto isso, os outros continuam respondendo |
| `batches: [1, 5, 20]` | Um, depois cinco, e depois vinte por vez |

Os servidores seguem a ordem de `hosts:`, e os de um grupo vão pela ordem do nome. Para escolher qual é o primeiro, escreva o nome dele antes: `hosts: [web-test, web]`.

Com `--check`, todos vão juntos, porque nada muda. Se a tarefa [chama outra](#uma-tarefa-dentro-de-outra), só conta o `batches` da que você roda.

## Uma tarefa dentro de outra

Quando você repete os mesmos passos em várias tarefas, coloque esses passos em uma tarefa separada e use essa tarefa como um passo, com `task`:

```yaml
# tasks/example-site.yaml
- name: example-site
  description: Puts a site on the web servers
  hosts: web
  sudo: true
  vars:
    title: Capivara
  steps:
    - name: nginx
      task: install nginx
      save_as: nginx

    - name: first page
      task:
        name: page
        vars:
          title: ${{ title }}

    - name: page about us
      task:
        name: page
        vars:
          title: About us
          file: about.html

    - name: show the version
      run: echo "nginx ${{ saved.nginx.version }} is ready"

- name: install nginx
  returns:
    version: ${{ saved.version }}
  steps:
    - name: install
      package:
        name: nginx
        state: installed

    - name: start
      service:
        name: nginx
        state: running

    - name: read the version
      run:
        script: nginx -v 2>&1 | cut -d/ -f2
        read_only: true
      save_as: version

- name: page
  vars:
    title:                 # without a value: who uses it has to give one
    file: index.html       # with a value: it is used when nothing is given
  steps:
    - name: file of the page
      file:
        path: /var/www/html/${{ file }}
        content: <h1>${{ title }}</h1>
        state: present
```

As tarefas podem estar no mesmo arquivo ou em arquivos diferentes, porque o capiops as encontra pelo nome. Na tela, os passos da tarefa de dentro aparecem depois do nome do passo que a usa: `nginx › install`.

- `for`, `if` e `if_changed` funcionam como em qualquer passo. Outro passo também pode depender dela, pelo nome do passo: `if_changed: nginx`.
- Ela roda no servidor em que está rodando a tarefa que a chamou. O `hosts` dela só conta quando você a roda sozinha.
- Se ela precisa de `sudo: true`, a tarefa que você roda também precisa ter.
- Você pode rodar só ela, como em `cops run "install nginx" --on web1`. As aspas são por causa do espaço no nome.

### O que entra e o que sai

Uma tarefa não vê as variáveis de quem a chamou. Por isso, as primeiras linhas dela mostram tudo de que ela precisa, e ela funciona do mesmo jeito onde quer que você a use.

| | Como |
|---|---|
| Entrada | O passo passa os valores em `vars`. Só pode passar nomes que a tarefa tem no próprio `vars` |
| Saída | A tarefa diz em `returns` o que devolve. O passo guarda com `save_as`, e você pega cada valor com um ponto: `${{ saved.nginx.version }}` |

Se falta um valor, ou se um nome não existe, você recebe um erro antes de o capiops conectar a qualquer servidor.

- Duas coisas não precisam ser passadas, porque toda tarefa as vê: as variáveis do servidor, de `hosts.yaml`, e o [cofre](../projects/vault.md).
- O que a tarefa guarda com `save_as` só é visto dentro dela, a não ser que esteja em `returns`. Uma senha não pode estar ali: use `${{ vault.name }}` onde precisar dela.
- A tarefa que você roda também pode pedir um valor. Com `title:` vazio no `vars` dela, você precisa usar `cops run` com `--var title=Capivara`.
- O `--var` é para a tarefa que você roda, e não para as que ela chama. Mas, se tiver o nome de uma variável do servidor, vale para todas.

## Fazer mais com um valor

### Mudar um valor

Para mudar um valor antes de usá-lo, escreva `|` e uma função. Você pode colocar uma depois da outra, e elas funcionam em qualquer `${{ }}`, inclusive em `run` e em `if`:

```yaml
# tasks/example-functions.yaml
- name: example-functions
  hosts: all
  vars:
    ports: [443, 80]
    domains: "example.com, www.example.com"
  steps:
    - name: show the ports
      run: echo "ports ${{ ports | sort | join(" and ") }}"

    - name: show each domain
      run: echo "${{ domain | trim | upper }}"
      for: domain in domains | split(",")
```

| Função | O que sai |
|---|---|
| `default("x")` | Outro valor, quando está vazio |
| `upper`, `lower` | Letras maiúsculas ou minúsculas |
| `trim` | Sem os espaços e as linhas vazias em volta |
| `replace("a", "b")` | Um texto no lugar de outro |
| `split(",")` | Uma lista, a partir de um texto |
| `join(", ")` | Um texto, a partir de uma lista |
| `first`, `last` | Um item de uma lista |
| `count` | Quantos itens ela tem |
| `sort`, `unique` | A lista em ordem, ou sem os repetidos |

Se uma função trabalha com listas e você passa um texto, cada linha é um item, como no `for`.

Essas são todas as funções. Para qualquer outra coisa, use um comando no `run` e guarde o resultado com [`save_as`](#save_as).

<a name="valores-com-outros-dentro"></a>

### Usar parte de um valor

Uma variável pode ser uma lista, ou um grupo de campos. O que um passo guardou também pode, se for JSON. Para pegar o que está dentro, use um ponto para cada nível:

```yaml
# tasks/example-values.yaml
- name: example-values
  hosts: all
  sudo: true
  vars:
    app:
      name: caddy
      ports: [80, 443]
  steps:
    - name: latest release
      http: https://api.github.com/repos/caddyserver/caddy/releases/latest
      save_as: release

    - name: version
      file:
        path: /etc/app-version
        content: |
          ${{ app.name }} ${{ saved.release.tag_name }}
          by ${{ saved.release.author.login }}
          first file: ${{ saved.release.assets.0.name }}
        state: present

    - name: file
      http:
        url: ${{ asset.browser_download_url }}
        download_to: /opt/${{ asset.name }}
      for: asset in saved.release.assets
      if: |
        tag=${{ saved.release.tag_name }}
        test ${{ asset.name }} = "caddy_${tag#v}_linux_amd64.tar.gz"

    - name: show the ports
      run: echo "port ${{ port }}"
      for: port in app.ports
```

| Eu quero | Eu escrevo |
|---|---|
| Um campo | `${{ saved.release.tag_name }}` |
| Um item de uma lista, pela posição, contando do 0 | `${{ saved.release.assets.0.name }}` |
| Tudo, em JSON | `${{ saved.release.author }}` |

Você pode usar a saída de qualquer comando que escreva JSON, como `docker inspect`, `ip -json address` ou `lsblk --json`.

- Para escolher um item pelo que ele tem, e não pela posição, use `for` com `if`, como no exemplo.
- Se o campo não existe, você recebe um erro, e a mensagem diz quais existem.
- Um script não pode receber um valor de mais de 64 KB. Passe só a parte de que ele precisa.
- Um número fica como você escreveu: `1.10` não vira `1.1`.

### Repetir e escolher dentro de um arquivo

Você também pode usar `for` e `if` no texto de um arquivo, para repetir uma parte ou deixá-la de fora. Funciona no `content` de [file](builtin.md#file) e em um arquivo enviado por [copy](builtin.md#copy) com `vars: true`:

```yaml
# tasks/example-text.yaml
- name: example-text
  hosts: web
  sudo: true
  vars:
    env: production
    servers:
      - { address: 10.0.0.11, port: 8080, active: true }
      - { address: 10.0.0.12, port: 8080, active: false }
  steps:
    - name: config
      file:
        path: /etc/nginx/conf.d/backend.conf
        state: present
        content: |
          upstream backend {
          ${{ for s in servers }}
            ${{ if s.active }}
            server ${{ s.address }}:${{ s.port }};
            ${{ end }}
          ${{ end }}
          }
          ${{ if env == "production" }}
          access_log off;
          ${{ else }}
          access_log /var/log/nginx/backend.log;
          ${{ end }}

    - name: test it
      run: nginx -t

    - name: reload
      service: { name: nginx, state: reloaded }
      if_changed: config
```

| Eu quero | Eu escrevo |
|---|---|
| Comparar | `==`, `!=`, `<`, `>`, `<=`, `>=` |
| Saber se uma lista tem um item, ou se um texto tem outro dentro | `"web" in host.groups` |
| Juntar condições | `and`, `or`, `not` |
| Mais de dois caminhos | `${{ else if port > 80 }}` |

- Coloque entre aspas um texto que você compara: `env == "production"`. Sem elas, é o nome de uma variável.
- Uma variável sozinha conta como "sim", a não ser que esteja vazia ou seja `false`. Se um item não tem o campo, ele é vazio.
- Um `for` ou um `if` sozinho na linha não deixa uma linha vazia no arquivo.

Não confunda esse `if` com o [`if`](#if) de um passo, que é um teste do shell no servidor. Este aqui é resolvido pelo capiops, antes de enviar o arquivo.

## Tarefas de outras pastas

Para usar as mesmas tarefas em vários projetos, guarde todas em uma pasta e acrescente essa pasta em `task_dirs`, no `config.yaml`:

```yaml
# config.yaml
task_dirs:
  - ~/shared/tasks       # in your home
  - /srv/team/tasks
  - ../other-project/tasks   # from the directory of this project
```

Só acrescente pastas em que você confia, porque uma tarefa pode rodar qualquer comando nos seus servidores e, com `here`, no seu computador.

Você roda e usa essas tarefas pelo nome, como as outras. O `cops task list` mostra onde está cada uma. O `cops lint` também confere essas tarefas, e avisa quando uma pasta não existe.

- As pastas dentro delas também contam, menos as que começam com um ponto.
- Se duas tarefas têm o mesmo nome, o capiops não escolhe uma. Ele diz onde elas estão, para você mudar um dos nomes.
- Os arquivos que o `copy` envia vêm do `files/` que fica ao lado da pasta da tarefa. Para uma tarefa de `~/shared/tasks`, é `~/shared/files`.
- Os servidores, o cofre e os módulos são sempre os deste projeto.

## Criar o seu próprio módulo

Se nenhum módulo faz o que você precisa, veja primeiro se existe um [oficial](official.md) para instalar. Se não existir, você pode [escrever o seu](modules.md), em qualquer linguagem.
