# Tarefas

Uma tarefa tem um nome, diz onde roda e lista os seus passos. Você a executa pelo nome: `cops run site`.

```yaml
# tasks/site.yaml
- name: site
  description: Publishes the site   # shown by `cops task list`
  hosts: web                        # a host, a group, a list, all or here
  sudo: true                        # run as root
  vars: { dir: /srv/site }          # variables of this task only
  steps:
    - name: install nginx
      package:
        name: nginx
        state: installed

    - name: page of the site
      copy:
        from: index.html
        to: "${{ dir }}/index.html"

    - name: start nginx
      service:
        name: nginx
        state: running
        at_boot: true
```

O nome do arquivo não importa. Um arquivo de `tasks/` é uma lista, com quantas tarefas você quiser, cada uma começando com `- name:`. Você também pode separá-las em pastas, como em `tasks/web/nginx.yaml`. Duas tarefas não podem ter o mesmo nome.

Para guardar tarefas também em outros lugares, como as que vários projetos usam, veja [Tarefas de outras pastas](#tarefas-de-outras-pastas).

Os passos rodam **em ordem**. Se um falha, aquele servidor para ali e os outros continuam. Só os passos com [`always`](#always) ainda rodam.

Um passo é escrito nesta ordem, para que todos tenham a mesma cara:

1. `name`: o que você vê enquanto ele roda, e o que outros passos usam para se referir a ele.
2. O módulo, com as suas opções dentro.
3. O que [decide se ele roda](#decidir-o-que-roda), como `if` e `for`, e o que se faz com ele, como `save_as`.

Só o módulo é obrigatório. Outra ordem também funciona, e um passo sem nome mostra o seu comando ou o seu caminho.

Cada passo usa um módulo. A maioria deles diz **como algo deve estar**, com `state`: o capiops olha o servidor e só muda o que está diferente, então uma tarefa pode rodar quantas vezes você quiser.

Veja todos, com exemplos, em [Módulos prontos](builtin.md).

As chaves `{ }` são opcionais. Estas duas formas são iguais, então use a que preferir:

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

## Decidir o que roda

| Eu quero | Eu escrevo |
|---|---|
| Só se um teste der certo | [`if`](#if) |
| Só se outro passo mudou algo | [`if_changed`](#if_changed) |
| O mesmo passo para cada item de uma lista | [`for`](#for) |
| Usar a saída de um comando mais tarde | [`save_as`](#save_as) |
| Fazer um passo no meu computador | [`here`](#here) |
| Mesmo quando um passo anterior falhou | [`always`](#always) |

Todos ficam abaixo do módulo, e podem estar juntos em um passo.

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

É um teste do shell, como em um script: o passo roda se ele terminar bem. Se não, o passo aparece como **skipped** (pulado), e a tarefa continua.

Um teste que nem pôde ser feito é uma **falha**, e não um "não": um comando errado (`tets -f x`) para o servidor ali, e uma variável desconhecida é recusada antes de conectar. Para perguntar se um programa existe, use `command -v name`.

### if_changed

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

- Recebe o `name` de um passo que vem antes dele, ou uma lista de nomes: `[config, certificate]`. Em uma lista, basta que um tenha mudado.
- Um `run` conta como mudança sempre que roda.
- **Nada é esquecido quando algo falha.** Se `config` muda e `nginx -t` falha, o reload fica pendente para aquele servidor. Na próxima vez o arquivo já está certo, mas o reload acontece mesmo assim, com "pending from an earlier run" (pendente de uma execução anterior).

O que está pendente fica guardado no banco de dados deste projeto, neste computador. Outra cópia do projeto não sabe disso.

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

- Você escolhe o nome.
- O `if` é testado de novo para cada item.
- Depois de `in` vai o nome de uma variável, sem `${{ }}`, ou uma lista curta entre `[ ]`. Itens com campos são mais fáceis de ler em `vars`.
- Pode ser de qualquer tipo: `sites`, `app.ports`, ou o que um passo guardou, `saved.users`. Uma lista vai item por item, e um texto, linha por linha.
- Ele para no primeiro item que falha.

### save_as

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

- Funciona com `run`, [`http`](builtin.md#http), [`task`](#o-que-entra-e-o-que-sai) e um módulo que [devolve algo](modules.md#devolver-algo). Do `run`, ele guarda o que o comando escreve, sem as mensagens de erro.
- Vale só para aquele servidor e aquela execução.
- O valor não aparece na tela nem fica no histórico, porque pode ser uma senha. Um `echo` depois mostra o valor.
- Se o passo é pulado, a variável fica vazia.
- Com `read_only: true` você promete que o script só olha. Assim o `--check` também o roda, e consegue mostrar os passos que precisam do valor. Sem isso, eles aparecem como "needs kernel, which is only known when applying" (precisa de kernel, que só se sabe ao aplicar).
- Quando o valor é JSON, você pode entrar nele: veja [valores com outros dentro](#valores-com-outros-dentro).
- O valor não abre segredos do cofre, e não pode escolher qual arquivo do seu computador é enviado.

### here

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

O passo é feito no computador onde o capiops está rodando, e não no servidor. O passo inteiro: o `if` dele também.

- `here: true` faz o passo para cada servidor, com as variáveis daquele servidor. Podem ser vários ao mesmo tempo.
- `here: once` faz uma vez só, quando o primeiro servidor chega ali, e com as variáveis dele. Os outros esperam e recebem o mesmo resultado. Se falhar, falha para todos.
- Serve para `run`, `http` e `wait`. Nunca usa sudo, e o `run` começa na pasta do projeto.
- Um segredo usado só em um passo assim nunca vai para o servidor.

#### A tarefa inteira

Com `hosts: here`, ela toda é feita naquele computador, sem servidor e sem SSH:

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

- Todos os módulos funcionam, também os do projeto, e `sudo: true` também. O `run` começa na pasta do projeto.
- `all` nunca inclui este computador. Se o projeto já tem um servidor ou um grupo com o nome `here`, é ele que vale.
- No terminal: `cops exec here -- uptime`.
- Em um [servidor central](../server/server.md), este computador é o próprio servidor central. Lá isso vem desligado, até quem cuida dele usar `cops config edit run_here true`.

### always

Depois de uma falha, o resto da tarefa não roda. Um passo com `always: true` roda, e assim o que foi tirado do lugar volta:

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

- A tarefa ainda conta como falha, com o motivo da primeira falha.
- Quando nada falha, é um passo como os outros. O lugar dele na ordem é o mesmo.
- Se ele precisa de um valor de um passo que não rodou, ele falha e diz qual.
- Com `for`, um item que falha não impede os próximos.
- Em uma tarefa que outra chama, ele roda se aquela tarefa tinha começado.
- Ele não roda se a conexão cair ou se você parar a execução, porque aí nada mais chega ao servidor.

## Um servidor antes dos outros

Um erro em uma tarefa que vai para todos os servidores ao mesmo tempo está em todos eles ao mesmo tempo. Com `batches` (lotes), alguns vão primeiro:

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

Se um servidor falha, os próximos lotes não começam: aqueles servidores ficam como estavam, e o resultado diz `not run`. Os do mesmo lote vão até o fim. Termine a tarefa com um passo que prove que funciona, como `wait` ou `http`: um serviço pode iniciar e mesmo assim não responder.

| O que se escreve | O que faz |
|---|---|
| `batches: [1, all]` | Um servidor, e depois todos os outros |
| `batches: 2` | Dois por vez, até o fim. Enquanto isso, os outros continuam respondendo |
| `batches: [1, 5, 20]` | Um, depois cinco, e depois vinte por vez |

Os servidores vão na ordem de `hosts:`, e os de um grupo, pelo nome. Para escolher quem é o primeiro, escreva-o primeiro: `hosts: [web-test, web]`. Com `--check` vão todos juntos, porque nada muda. Em uma tarefa que [outra chama](#uma-tarefa-dentro-de-outra), o que vale é o da tarefa que você executa.

## Variáveis

| O que se escreve | De quem é |
|---|---|
| `${{ port }}` | Sua: de `vars` ou de um `for` |
| `${{ saved.kernel }}` | O que um passo guardou com [`save_as`](#save_as) |
| `${{ host.name }}` | [Sobre o servidor](#sobre-o-servidor) |
| `${{ vault.db_password }}` | Do [cofre](../projects/vault.md) |
| `$port`, `${port}`, `$(date)` | Do shell |

Ou seja, um nome sem ponto é seu, e `host`, `saved` e `vault` não podem ser usados para os seus. É igual em todo lugar, também dentro de `run` e `if`:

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

- Em um script, um valor é sempre uma peça só, com ou sem aspas em volta, e nunca vira um comando, não importa o que tenha dentro. Para várias peças, use `for`.
- Em uma conta do shell, como `$((${{ port }} + 1))`, só um número inteiro é aceito.
- Se você escreve `$port` e `port` é do capiops, ele avisa antes de conectar, em vez de usar um valor vazio.
- Em uma linha só, dentro de `{ }`, coloque aspas em volta: `{ to: "${{ dir }}/x" }`. Sem elas, o YAML se confunde com as chaves.
- `$HOME` e `${HOME}` são do shell, e vão como estão. Assim, um script ou um `.env` pode ser escrito em `content` sem mudar nada.
- O valor de uma variável da tarefa é fixo: ele pode ter um segredo, `${{ vault.x }}`, mas não outra variável. Junte-as no passo: `${{ dir }}/${{ name }}`.
- Dentro vão o nome de uma variável e, se você precisar, [funções](#mudar-um-valor). Para uma conta, use `run`.
- Para um `${{` literal, como em um arquivo do GitHub Actions, escreva `$${{`.

### Mudar um valor

Um `|` entrega o valor a uma função, e o resultado pode ir para outra. Elas funcionam em todo `${{ }}`, também em `run` e em `if`:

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

- São só essas. Para qualquer outra coisa existe o shell, em `run`, com [`save_as`](#save_as).
- Para as que trabalham com lista, um texto é uma lista das suas linhas, como no `for`.
- Uma senha só pode ser usada como está, sem funções: modificada, não daria para escondê-la na saída.

### Repetir e escolher dentro de um arquivo

No `content` de [file](builtin.md#file), e em um arquivo enviado por [copy](builtin.md#copy) com `vars: true`, uma parte pode se repetir ou ficar de fora:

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
| Saber se uma lista tem um item, ou se um texto tem outro | `"web" in host.groups` |
| Juntar condições | `and`, `or`, `not` |
| Mais de dois caminhos | `${{ else if port > 80 }}` |

- Um texto para comparar vai entre aspas: `env == "production"`. Sem elas, é o nome de uma variável.
- Uma variável sozinha é um sim, a não ser que esteja vazia ou seja `false`. Um campo que um item não tem é vazio.
- Um `for` ou um `if` sozinho na sua linha não deixa uma linha vazia no arquivo.
- Quem faz isso é o capiops, antes de enviar o arquivo. O [`if`](#if) de um passo é outra coisa: um teste do shell, no servidor.

### Sobre o servidor

Estas estão sempre disponíveis, em todas as tarefas:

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

De `os` em diante, elas são lidas do servidor no começo de cada execução, com `--check` também. `cops host show web1` mostra as da última vez, sem conectar.

### Valores com outros dentro

Uma variável pode ser uma lista ou um grupo. O que um passo guardou também pode, quando é JSON. Nos dois, um ponto entra um nível:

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

| Eu quero | Escreva |
|---|---|
| Um campo | `${{ saved.release.tag_name }}` |
| Um de uma lista, contando do 0 | `${{ saved.release.assets.0.name }}` |
| Tudo, em JSON | `${{ saved.release.author }}` |

- Para pegar um item de uma lista pelo que ele é, e não pela posição, use `for` com `if`, como acima.
- Funciona com a saída de qualquer comando que escreva JSON, como `docker inspect`, `ip -json address` ou `lsblk --json`.
- Um campo que não existe é um erro, e a mensagem diz quais existem.
- Um script não pode receber um valor de mais de 64 KB. Use só a parte de que ele precisa.
- Um número fica como você escreve: `1.10` não é `1.1`.

## Uma tarefa dentro de outra

Toda sequência de passos é uma tarefa, e uma tarefa pode usar outra como um passo. Para organizá-las, é só isso: sem roles, sem playbooks.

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

- Elas podem estar no mesmo arquivo ou em arquivos diferentes: só o nome conta.
- Qualquer uma delas também roda sozinha, como `cops run "install nginx" --on web1`. As aspas são por causa do espaço no nome.
- Ela roda no servidor em que está a tarefa que a chamou: o `hosts` dela só serve para quando roda sozinha. Pelo mesmo motivo, se ela precisa de `sudo: true`, a que você executa também precisa ter.
- `for`, `if` e `if_changed` funcionam como em qualquer passo. Com `name`, outro passo pode depender dela: `if_changed: install nginx`.
- Na tela, os passos dela aparecem como `install nginx › nginx`.

### O que entra e o que sai

Uma tarefa não vê as variáveis de quem a chamou. Assim, as primeiras linhas dela dizem tudo de que ela precisa e tudo o que ela entrega, e ela funciona igual onde quer que seja usada.

| | Como |
|---|---|
| Entrada | O passo passa valores em `vars`, só para os nomes que a tarefa tem no seu próprio `vars` |
| Saída | A tarefa diz em `returns` o que devolve. O passo guarda isso com `save_as`, e um ponto pega cada valor: `${{ saved.nginx.version }}` |

- Duas coisas toda tarefa vê sem ninguém passar: as variáveis do servidor, de `hosts.yaml`, e o [cofre](../projects/vault.md).
- Se falta um valor, ou se um nome não existe, é um erro antes de conectar.
- O que ela guarda com `save_as` fica nela, a não ser que esteja em `returns`. Uma senha não pode estar ali: use `${{ vault.name }}` onde ela for necessária.
- A tarefa que você executa também pode pedir um valor: com `title:` sozinho no `vars` dela, o `cops run` precisa de `--var title=Capivara`.
- `--var` é para a tarefa que você executa. Quando tem o nome de uma variável do servidor, vale para todas.

## Olhar antes de aplicar

```bash
cops run site --check
```

Mostra o que cada servidor mudaria, sem mudar. Para scripts, mostra o texto, porque não há como adivinhar o resultado. Os testes de `if` rodam mesmo com `--check`, então use neles só o que não muda nada.

## Ler o resultado

| Você vê | Quer dizer |
|---|---|
| `✓ ok` | Já estava como você pediu |
| `● changed` | Foi mudado agora |
| `● ran` | O script terminou bem. Só ele sabe se algo mudou |
| `- skipped` | A condição não foi atendida, ou nada mudou no passo que ele espera |
| `✗ failed` | Algo deu errado. A saída está logo abaixo |

Com poucos servidores, cada um aparece inteiro quando termina. Em um pipe ou em um arquivo sai só texto simples: sem cores, molduras ou símbolos. Cada linha começa com o nome do servidor, e depois vem o resultado, com `failed` em tudo o que deu errado:

```bash
cops run site | grep failed
cops execution show 12 | grep web1
cops execution list | grep failed
```

Para escolher o formato, como JSON, veja [No terminal](../interfaces/terminal.md).

### Só onde falhou

```bash
cops run site --failed
cops execution list site --failed
```

O primeiro executa a tarefa de novo só nos servidores onde ela não chegou ao fim na última vez: onde falhou, onde alguém a parou (`stopped`), e onde não rodou por causa disso (`not run`). O segundo mostra as execuções de uma tarefa que falharam em algum servidor, ou que pararam sem avisar. A que alguém parou, como com `Ctrl+C`, não falhou. Sem o nome, mostra as de todas as tarefas.

- A última vez é a última execução que terminou, sem contar as de `--check`. Com `--failed --check` você vê antes o que mudaria neles.
- Se ela chegou ao fim em todos, nada roda: ele diz isso, e não termina com erro. Com `-o json`, a resposta é `null`.
- Se um servidor não está mais no `hosts.yaml`, ou se a última execução parou sem avisar, nada roda e é um erro. Diga onde com `--on`.
- Uma execução que alguém parou não falhou. Uma que acabou porque o próprio capiops foi fechado, como quando o servidor dele reinicia, falhou.
- As variáveis daquela vez não se repetem: passe de novo com `--var`.
- Na interface web, abra a execução e use **Run again where it failed** (rodar de novo onde falhou), ou **where it stopped** (onde parou). Vale para aquela execução, mesmo que a tarefa tenha rodado depois dela: você vê os servidores, e pode mudá-los, antes de qualquer coisa rodar.

### Ver mais

| Escreva | Você também vê |
|---|---|
| `cops run site -v` | A saída de cada passo |
| `cops run site -vv` | O que há por trás: o comando `ssh`, quanto tempo levou para conectar, e cada comando que rodou no servidor, com o resultado |

- `-vv` também funciona com `exec`, e é a primeira coisa a tentar quando um servidor não responde: mostra tudo o que o `ssh` disse.
- Os segredos do cofre aparecem como `***`. Um script mostra o lugar de cada valor (`${_capiops_1}`), e não o valor.
- O que o `-vv` mostra não fica no histórico.

## Criar o seu próprio módulo

Quando os passos não bastam, um [módulo](modules.md) seu é um programa, em qualquer linguagem. Antes disso, veja se existe um [oficial](official.md).

## Começar de um modelo

Você não precisa escrever uma tarefa comum do zero. Veja o que existe:

```bash
cops template list
```

Depois crie a sua tarefa. `shop` é o nome que você dá a ela, e `nginx` é o modelo:

```bash
cops task create shop --from nginx
```

O seu editor abre com uma cópia do modelo. Sem `--from`, a tarefa começa quase vazia.

- O que costuma mudar está em `vars`, no começo do arquivo.
- Eles não dizem onde rodam. Escreva o `hosts`, ou use `--on` ao executar.
- Fechar o editor salva a tarefa, mesmo sem mudar nada. Para desistir, faça o editor terminar com erro: no Neovim, `:cq`.
- A cópia é sua. Uma versão nova do capiops não mexe nela.

| Modelo | O que faz |
|---|---|
| `nginx` | Instala o nginx e coloca um site nele |
| `docker` | Instala o Docker e o Docker Compose, do repositório do Docker |
| `user` | Cria uma pessoa que entra com uma chave SSH |
| `updates` | Atualiza os pacotes e diz se é preciso reiniciar |
| `backup` | Guarda uma cópia comprimida de algumas pastas, toda noite |

### Os seus

Um modelo é um arquivo normal de tarefas, em `templates/`, e o nome dele é o do arquivo. Quando é usado, só o nome da primeira tarefa muda. Um modelo seu fica no lugar do que vem no capiops com o mesmo nome, então você pode partir dele:

```bash
cops template show nginx > templates/nginx.yaml
```

Um modelo é **copiado**. Para usar a mesma tarefa em muitos projetos, e mudá-la em um lugar só, use as pastas abaixo.

## Tarefas de outras pastas

No `config.yaml`, `task_dirs` tem mais lugares onde procurar tarefas:

```yaml
# config.yaml
task_dirs:
  - ~/shared/tasks       # in your home
  - /srv/team/tasks
  - ../other-project/tasks   # from the directory of this project
```

- Elas rodam e são usadas pelo nome, como as outras. `cops task list` mostra onde está cada uma.
- As pastas dentro delas também contam. As que começam com um ponto, não.
- Se um nome está em dois lugares, o capiops não escolhe: ele diz onde estão, para você mudar um deles.
- `copy: { from: ... }` usa o `files/` que fica ao lado da pasta da tarefa: uma tarefa de `~/shared/tasks` pega os arquivos de `~/shared/files`.
- Os servidores, o cofre e os módulos são sempre os deste projeto.
- O `cops lint` também as lê, e avisa quando uma pasta não está lá.

Só adicione pastas em que você confia: uma tarefa pode rodar qualquer comando nos seus servidores e, com `here`, no seu computador.
