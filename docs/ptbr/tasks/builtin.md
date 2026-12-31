# Módulos prontos

Um módulo é o que um passo usa para cuidar de um tipo de coisa, como um pacote, um arquivo ou um usuário. Os desta página já vêm com o capiops, então você não precisa instalar nada.

| Eu quero | Módulo |
|---|---|
| Rodar um comando ou um script | [run](#run) |
| Instalar, atualizar ou remover programas | [package](#package) |
| Iniciar, parar ou reiniciar um serviço | [service](#service) |
| Rodar algo em certos horários | [cron](#cron) |
| Enviar um arquivo | [copy](#copy) |
| Escrever um arquivo curto na tarefa, ou remover um arquivo | [file](#file) |
| Criar ou remover uma pasta | [directory](#directory) |
| Criar um link para outro caminho | [link](#link) |
| Mudar algumas linhas de um arquivo | [lines](#lines) |
| Chamar um endereço ou baixar um arquivo | [http](#http) |
| Abrir um `.tar.gz`, um `.zip` e outros | [archive](#archive) |
| Trazer o código de um repositório | [git](#git) |
| Criar ou remover usuários, e dar chaves SSH a eles | [user](#user) |
| Criar ou remover grupos de usuários | [group](#group) |
| Adicionar uma máquina aos servidores do projeto | [host](#host) |
| Mudar o nome do servidor | [hostname](#hostname) |
| Esperar até algo ficar pronto | [wait](#wait) |
| Usar os passos de outra tarefa | [`task`](tasks.md#uma-tarefa-dentro-de-outra) |

Não achou o que precisa? Veja os [módulos oficiais](official.md), que você instala, ou [crie o seu](modules.md).

Muitos módulos têm uma opção chamada `state`. Ela diz **como a coisa deve ficar**, e não o que fazer. Se o servidor já está assim, o passo não muda nada, e por isso você pode rodar a tarefa quantas vezes quiser.

Na maioria dos exemplos, a tarefa tem `sudo: true`, porque só o root pode instalar programas ou mudar os arquivos do sistema.

Para ver as opções sem sair do terminal, use `cops module show package`. Um [editor](../interfaces/editor.md) também pode completar as opções enquanto você digita.

## run

Use para rodar um comando ou um script, quando nenhum outro módulo faz o que você precisa.

```yaml
# tasks/example-run.yaml
- name: example-run
  hosts: all
  steps:
    - name: uptime
      run: uptime

    - name: check the disk
      run: |
        used=$(df --output=pcent / | tail -1 | tr -dc 0-9)
        if [ "$used" -gt 90 ]; then
          echo "disk at $used%"
          exit 1
        fi

    - name: install the app
      run:
        script: /opt/app/install.sh
        creates: /opt/app/README        # does not run if this path already exists

    - name: kernel
      run:   # only looks: --check runs it too
        script: uname -r
        read_only: true
      save_as: kernel                              # ${{ saved.kernel }} in the next steps
```

| Opção | O que é |
|---|---|
| `script` | Os comandos. Se você não precisa de outra opção, escreva os comandos logo depois de `run:` |
| `creates` | Um caminho no servidor. Se ele já existe, o passo não roda |
| `read_only` | `true` diz que o script só olha e não muda nada, então o `--check` também roda o script. Não pode ser usada junto com `creates` |

O script roda no bash, ou no `sh` se o servidor não tem bash, e para no primeiro comando que falha.

Dentro dele, `${{ port }}` é uma [variável](tasks.md#variáveis) do capiops, e `$used` é uma variável do próprio script.

## package

Use para instalar, atualizar ou remover programas com o gerenciador de pacotes do servidor. O módulo descobre sozinho qual é: apt, dnf, yum, zypper, apk ou pacman.

```yaml
# tasks/example-package.yaml
- name: example-package
  hosts: all
  sudo: true
  steps:
    - name: install nginx
      package:
        name: nginx
        state: installed

    - name: keep the tools up to date
      package:
        name: [git, curl, htop]
        state: latest

    - name: remove telnet
      package:
        name: telnet
        state: removed
```

| Opção | O que é |
|---|---|
| `name` | Um pacote ou uma lista. Obrigatória |
| `state` | `installed` (instalado), `latest` (na última versão) ou `removed` (removido). Obrigatória |

- `installed` não mexe em um pacote que já está lá, mesmo que seja antigo. Para atualizar também, use `latest`.
- Com `--check`, um passo com `latest` sempre aparece como mudança, porque o capiops não tem como saber se há uma versão nova sem atualizar a lista de pacotes.
- Se um servidor com apt está se atualizando naquele momento, o passo espera até dois minutos.

## service

Use para iniciar, parar ou reiniciar um serviço, e para escolher se ele inicia junto com o servidor. O servidor precisa ter systemd.

```yaml
# tasks/example-service.yaml
- name: example-service
  hosts: all
  sudo: true
  steps:
    - name: site
      copy:
        from: site.conf
        to: /etc/nginx/conf.d/site.conf

    - name: start nginx
      service:
        name: nginx
        state: running
        at_boot: true

    - name: stop the printers
      service:
        name: cups
        state: stopped
        at_boot: false

    - name: reload nginx
      service:
        name: nginx
        state: reloaded
      if_changed: site
```

| Opção | O que é |
|---|---|
| `name` | O nome do serviço no systemd. Obrigatória |
| `state` | `running` (rodando), `stopped` (parado), `restarted` (reiniciado) ou `reloaded` (recarregado). Obrigatória |
| `at_boot` | `true` faz o serviço iniciar junto com o servidor, e `false` faz não iniciar. Sem esta opção, isso fica como está |

`running` e `stopped` só agem quando é preciso. `restarted` e `reloaded` agem sempre, então costumam ser usados com [`if_changed`](tasks.md#if_changed), como no último passo do exemplo.

## cron

Use para rodar um comando em certos horários no próprio servidor, como um backup toda noite.

```yaml
# tasks/example-cron.yaml
- name: example-cron
  hosts: all
  sudo: true
  steps:
    - name: backup at 3 am
      cron:
        name: backup
        schedule: "0 3 * * *"
        run: /opt/backup.sh
        state: present

    - name: clean the old files
      cron:
        name: clean
        schedule: "@daily"
        run: "find /tmp/app -mtime +7 -delete"
        user: app
        state: present

    - name: stop the old job
      cron:
        name: old
        state: absent
```

| Opção | O que é |
|---|---|
| `name` | O nome do agendamento, com letras, números, `-` e `_`. Obrigatória |
| `state` | `present` (existe) ou `absent` (não existe). Obrigatória |
| `schedule` | Quando roda: os cinco campos do cron, que são minuto, hora, dia, mês e dia da semana, ou um nome como `@hourly`, `@daily`, `@weekly`, `@monthly` ou `@reboot` |
| `run` | O comando, em uma linha só |
| `user` | Quem roda o comando. Sem esta opção, é o root |

- Cada agendamento é um arquivo em `/etc/cron.d`.
- Alguns servidores não vêm com o cron. Instale antes, com um passo [package](#package): o pacote é `cron` no Debian e no Ubuntu, e `cronie` no Rocky e no Fedora.
- Uma variável do capiops dentro de `run` só pode ter letras, números e `_ . / : @ % + = , -`, porque o shell do cron poderia ler qualquer outra coisa como um comando. Se precisar de mais do que isso, envie um script com [copy](#copy) e agende o script.

## copy

Use para enviar um arquivo do seu projeto aos servidores. O arquivo fica na pasta `files/`.

```yaml
# tasks/example-copy.yaml
- name: example-copy
  hosts: all
  sudo: true
  vars:
    port: 8080
  steps:
    - name: configuration
      copy:
        from: app.conf
        to: /etc/app.conf
        vars: true
        mode: "0640"
        owner: root
        group: root
```

| Opção | O que é |
|---|---|
| `from` | O nome do arquivo em `files/`. Obrigatória |
| `to` | O caminho completo no servidor. Obrigatória |
| `vars` | `true` troca cada `${{ ... }}` que está **dentro** do arquivo. Ele também pode ter [`for` e `if`](tasks.md#repetir-e-escolher-dentro-de-um-arquivo) |
| `mode`, `owner`, `group` | As permissões, o dono e o grupo. Sem elas, um arquivo que já existe continua com os que tem |

- As pastas que faltam no servidor são criadas.
- O arquivo só é enviado quando é diferente do que está no servidor.
- Cada passo envia um arquivo, de até 100 MB. Para uma pasta inteira, use [archive](#archive).
- Se o texto é curto, talvez você prefira escrever direto na tarefa, com [file](#file).

## file

Use para escrever um arquivo curto direto na tarefa, para definir o dono e as permissões de um arquivo, ou para remover um.

```yaml
# tasks/example-file.yaml
- name: example-file
  hosts: all
  sudo: true
  steps:
    - name: local configuration
      file:
        path: /etc/app-local.conf
        content: |
          host=${{ host.name }}
        state: present
        mode: "0640"

    - name: owner of the configuration
      file:
        path: /etc/app.conf
        state: present
        owner: app

    - name: no welcome message
      file:
        path: /etc/motd
        state: absent
```

| Opção | O que é |
|---|---|
| `path` | O caminho completo no servidor. Obrigatória |
| `state` | `present` (existe) ou `absent` (não existe). Obrigatória |
| `content` | **Tudo** o que o arquivo deve ter. Também pode ter [`for` e `if`](tasks.md#repetir-e-escolher-dentro-de-um-arquivo) |
| `mode`, `owner`, `group` | As permissões, o dono e o grupo |

- O `content` substitui tudo o que havia no arquivo. Para mudar só uma parte, use [lines](#lines).
- Sem `content`, o que está no arquivo fica como está. Se o arquivo não existe, é criado vazio.
- Um texto longo é mais fácil de ler em um arquivo separado, enviado com [copy](#copy).

## directory

Use para criar uma pasta, definir o dono e as permissões dela, ou remover.

```yaml
# tasks/example-directory.yaml
- name: example-directory
  hosts: all
  sudo: true
  steps:
    - name: directory of the site
      directory:
        path: /srv/site
        state: present
        owner: app
        group: app
        mode: "0755"

    - name: remove the old site
      directory:
        path: /srv/old-site
        state: absent
```

| Opção | O que é |
|---|---|
| `path` | O caminho completo no servidor. Obrigatória |
| `state` | `present` (existe) ou `absent` (não existe). Obrigatória |
| `mode`, `owner`, `group` | As permissões, o dono e o grupo |

`absent` remove a pasta **com tudo o que há dentro**, então confira o caminho antes de rodar. Pastas do sistema, como `/etc` ou `/var/lib`, são recusadas.

## link

Use para criar um link simbólico, que é um caminho que leva a outro.

```yaml
# tasks/example-link.yaml
- name: example-link
  hosts: all
  sudo: true
  steps:
    - name: app in the path
      link:
        path: /usr/local/bin/app
        target: /opt/app/app
        state: present
```

| Opção | O que é |
|---|---|
| `path` | O caminho completo do link. Obrigatória |
| `state` | `present` (existe) ou `absent` (não existe). `absent` remove só o link, e não aquilo para onde ele leva. Obrigatória |
| `target` | Para onde o link leva. Obrigatória com `present` |

Se o link já existe e leva a outro lugar, o passo corrige. Se há um arquivo ou uma pasta naquele caminho, o passo falha e não mexe em nada.

## lines

Use para mudar uma ou mais linhas de um arquivo e deixar o resto como está. O arquivo precisa existir.

```yaml
# tasks/example-lines.yaml
- name: example-lines
  hosts: all
  sudo: true
  steps:
    - name: add two names
      lines:
        path: /etc/hosts
        content: |
          10.0.0.5 db
          10.0.0.6 cache
        state: present

    - name: no passwords in SSH
      lines:
        path: /etc/ssh/sshd_config
        match: "^#?PasswordAuthentication"
        content: PasswordAuthentication no
        state: present

    - name: remove the old server
      lines:
        path: /etc/hosts
        match: "old-server$"
        state: absent
```

| Opção | O que é |
|---|---|
| `path` | O caminho completo do arquivo. Obrigatória |
| `state` | `present` (o arquivo tem as linhas) ou `absent` (não tem). Obrigatória |
| `content` | As linhas, uma ou mais |
| `match` | Uma expressão regular que encontra a linha a trocar ou a remover. Com ela, o `content` tem uma linha só |
| `name` | Um nome para estas linhas, para você poder mudar depois. Não pode ser usada junto com `match` |
| `comment` | Com `name`, o que começa um comentário neste arquivo. Sem esta opção, é `#` |

- Só com `content`, cada linha que falta vai para o fim do arquivo. As que já estão lá ficam onde estão.
- Com `match`, a última linha que combina é trocada pelo `content`. Se nenhuma linha combina, o `content` vai para o fim do arquivo.
- Com `state: absent`, as linhas do `content` são removidas, e também todas as que combinam com o `match`.

**Quando as linhas vão mudar mais tarde**, dê um `name` a elas. O capiops escreve um comentário antes e outro depois, e assim sabe quais linhas trocar quando o `content` mudar:

```yaml
# tasks/example-lines-name.yaml
- name: example-lines-name
  hosts: all
  sudo: true
  vars:
    machines:
      - { name: db, address: 10.0.0.5 }
      - { name: cache, address: 10.0.0.6 }
  steps:
    - name: names of the machines
      lines:
        path: /etc/hosts
        name: ${{ machine.name }}
        content: ${{ machine.address }} ${{ machine.name }}
        state: present
      for: machine in machines
```

- Sem um `name`, mudar `10.0.0.5` para `10.0.0.9` deixaria os dois endereços no arquivo.
- No mesmo arquivo, cada grupo de linhas precisa do seu próprio `name`.
- Se você tirar um item da lista, as linhas dele continuam no arquivo. Para remover, use `state: absent` com aquele `name`.

## http

Use para ver se um endereço responde, chamar uma API ou baixar um arquivo. O servidor não precisa ter nada instalado para isso, então funciona até em um que acabou de ser criado.

```yaml
# tasks/example-http.yaml
- name: example-http
  hosts: all
  sudo: true
  steps:
    - name: the site answers
      http: https://example.com/health       # fails if the answer is not 200 to 299

    - name: download the app
      http:
        url: https://example.com/app-1.2
        download_to: /opt/app/app-1.2
        sha256: e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855
        mode: "0755"
```

Estas opções valem para qualquer requisição:

| Opção | O que é |
|---|---|
| `url` | O endereço, com `http://` ou `https://`. Se você não precisa de outra opção, escreva o endereço logo depois de `http:`. Obrigatória |
| `query` | O que vai depois do `?` do endereço |
| `headers` | Os cabeçalhos, como `Authorization` |
| `user`, `password` | O usuário e a senha, quando o site pede desse jeito (autenticação básica) |
| `timeout` | Quantos segundos esperar. Sem esta opção, são 30, e um download não tem limite |
| `verify_certificate` | `false` aceita um certificado que ninguém assinou. Use só para um endereço seu |

**Para baixar um arquivo**, use também estas:

| Opção | O que é |
|---|---|
| `download_to` | O caminho completo do arquivo no servidor |
| `sha256` | O SHA-256 que o arquivo deve ter. Se o que chegou é diferente, o arquivo é recusado |
| `mode`, `owner`, `group` | As permissões, o dono e o grupo do arquivo |

Sem `sha256`, um arquivo que já está lá nunca é baixado de novo, mesmo que o do site tenha mudado. Por isso é bom ter a versão no nome, como no exemplo.

**Para enviar algo ou usar a resposta**, como em uma API:

```yaml
# tasks/example-http-send.yaml
- name: example-http-send
  hosts: all
  vars:
    api: https://api.example.com
  steps:
    - name: latest release
      http:
        url: ${{ api }}/releases/latest
      save_as: release                       # everything that it answered

    - name: tell about the deploy
      http:
        url: ${{ api }}/deploys
        headers:
          Authorization: Bearer ${{ vault.api_token }}
        send_json:                           # sends a POST
          host: ${{ host.name }}
          version: ${{ saved.release.tag_name }}     # one field of it
          production: true
```

| Opção | O que é |
|---|---|
| `send_json` | Envia isto como JSON |
| `send_form` | Envia isto como um formulário |
| `send_text` | Envia um texto qualquer |
| `method` | `GET`, `POST`, `PUT`, `PATCH`, `DELETE` ou `HEAD`. Sem esta opção, é `POST` quando algo é enviado e `GET` quando não é |
| `expect_status` | Os códigos de status que estão certos, como `[200, 404]`. Sem esta opção, qualquer um de 200 a 299 |
| `read_only` | `true` diz que a requisição não muda nada, então o `--check` também faz a requisição. `GET` e `HEAD` já são assim |

- Use só uma opção `send_` em cada passo. `method`, `expect_status` e `read_only` não podem ser usadas junto com `download_to`.
- `GET` e `HEAD` aparecem como **ok**, e o `--check` também faz essas requisições. Os outros métodos aparecem como **ran** (rodou), e o `--check` não faz.
- Em `send_json`, números e `true` são enviados como você escreve. Uma variável é enviada como texto, mas uma que tem uma lista ou um grupo vai com tudo o que há dentro, como em `items: ${{ saved.release.assets }}`.
- O `save_as` guarda a resposta inteira, de até 5 MB. Se ela é JSON, você pode usar só uma parte: veja [valores com outros dentro](tasks.md#valores-com-outros-dentro).
- Se o endereço mudou, um `GET` vai para o novo. Quando o novo é de outro site, os seus cabeçalhos não são enviados, para que ninguém mais receba a sua chave.
- Para fazer a requisição do seu computador, e não do servidor, use [`here`](tasks.md#here).

## archive

Use para abrir um `.tar`, `.tar.gz`, `.tar.bz2`, `.tar.xz`, `.tar.zst` ou `.zip`. É também o jeito de enviar uma pasta inteira.

```yaml
# tasks/example-archive.yaml
- name: example-archive
  hosts: all
  sudo: true
  steps:
    - name: open the site
      archive:
        from: site.tar.gz
        to: /srv/site
        owner: app

    - name: open the app
      archive:
        path: /opt/app-1.2.zip
        to: /opt/app
        strip: 1
```

| Opção | O que é |
|---|---|
| `from` | Um pacote em `files/`, que é enviado ao servidor |
| `path` | Um pacote que já está no servidor. Use `from` ou `path`, e não os dois |
| `to` | A pasta onde o conteúdo é colocado. Obrigatória |
| `strip` | Quantas pastas tirar do começo dos nomes. `1` tira a `app-1.2/` que muitos pacotes têm |
| `creates` | Um caminho no servidor. Se ele já existe, o passo nem abre o pacote |
| `owner`, `group` | O dono e o grupo do que sai do pacote |

- Cada arquivo é comparado com o que está no servidor, e só os diferentes são escritos. Em um pacote grande isso demora, e o `creates` evita essa espera.
- Os arquivos que estão na pasta e não estão no pacote continuam lá.
- Para abrir `.tar.xz` e `.tar.zst`, o servidor precisa ter o programa `xz` ou `zstd`.

## git

Use para trazer o código de um repositório para o servidor, e para manter esse código na versão que você escolher. O servidor precisa ter o `git`.

```yaml
# tasks/example-git.yaml
- name: example-git
  hosts: all
  sudo: true
  steps:
    - name: code of the app
      git:
        repo: "https://github.com/example/app.git"
        to: /opt/app
        version: v1.2
```

| Opção | O que é |
|---|---|
| `repo` | O endereço do repositório. Obrigatória |
| `to` | A pasta no servidor. Obrigatória |
| `version` | Um branch, uma tag ou um commit. Sem esta opção, é o branch principal |

- Se alguém mudou os arquivos de lá à mão, o passo falha, para que essas mudanças não se percam.
- Para um repositório privado, o servidor precisa ter o seu próprio jeito de entrar, como uma chave SSH. O capiops não envia a sua.
- Com `sudo`, o git roda como o dono da pasta, e não como root, porque um repositório pode ter configurações que rodam programas. Então, se a pasta não é do root, é o dono dela que precisa ter acesso ao repositório privado.

## user

Use para criar um usuário, deixar alguém entrar com uma chave SSH ou remover um usuário.

```yaml
# tasks/example-user.yaml
- name: example-user
  hosts: all
  sudo: true
  steps:
    - name: user of ana
      user:
        name: ana
        state: present
        groups: [sudo]
        ssh_keys: ana.pub

    - name: remove joao
      user:
        name: joao
        state: absent
```

| Opção | O que é |
|---|---|
| `name` | O nome do usuário. Obrigatória |
| `state` | `present` (existe) ou `absent` (não existe). Obrigatória |
| `groups` | Os grupos em que o usuário deve estar. Ele não sai dos outros grupos |
| `ssh_keys` | As chaves **públicas** que podem entrar: arquivos de `files/` ou o texto das chaves. Outras chaves que já estão lá continuam |
| `shell` | O shell do usuário. Sem esta opção, um usuário novo recebe `/bin/bash` |
| `home` | A pasta pessoal. Sem esta opção, o servidor escolhe, como `/home/ana` |
| `comment` | Normalmente, o nome completo |
| `system` | `true` cria um usuário para um programa, e não para uma pessoa |
| `remove_home` | Com `absent`, `true` apaga também os arquivos do usuário |

- Um usuário novo não tem senha, e entra com a chave SSH.
- `absent` mantém os arquivos do usuário, a não ser que você também use `remove_home: true`.

## group

Use para criar ou remover um grupo de usuários.

```yaml
# tasks/example-group.yaml
- name: example-group
  hosts: all
  sudo: true
  steps:
    - name: group of the developers
      group:
        name: devs
        state: present
```

| Opção | O que é |
|---|---|
| `name` | O nome do grupo. Obrigatória |
| `state` | `present` (existe) ou `absent` (não existe). Obrigatória |
| `system` | `true` cria um grupo para um programa, e não para pessoas |

Para colocar alguém no grupo, use a opção `groups` de [user](#user).

## host

Use em uma tarefa que cria máquinas, para adicionar cada uma aos servidores do projeto. As próximas tarefas já enxergam a máquina nova.

```yaml
# tasks/example-host.yaml
- name: example-host
  hosts: here
  steps:
    - name: web1 is a host of the project
      host:
        name: web1
        address: 192.0.2.10
        user: root
        groups: [web]
        state: present
```

| Opção | O que é |
|---|---|
| `name` | O nome do servidor no projeto. Obrigatória |
| `state` | `present` (existe) ou `absent` (não existe). Obrigatória |
| `address` | O IP ou o domínio. Sem esta opção, é usado o nome |
| `access` | O nome da credencial do [cofre](../projects/vault.md) para entrar. Não pode ir junto com `key` |
| `user`, `port`, `key` | Como entrar por SSH, igual ao `hosts.yaml` |
| `groups` | Os grupos do servidor. Senhas e variáveis vão em um grupo, e não aqui |
| `trust` | `true` aceita a identidade de uma máquina que acabou de ser criada. Leia abaixo antes de usar |

- O servidor é escrito em um arquivo só dele, como `hosts/web1.yaml`, que é um dos [arquivos de servidores](../projects/hosts.md#mais-arquivos). `state: absent` apaga esse arquivo.
- Um servidor que uma pessoa escreveu nunca é mudado. Se o nome já está em outro arquivo, o passo falha e diz qual é.
- O passo é sempre feito no computador do capiops, então não precisa de `here`. Com `--check`, ele só diz o que mudaria.
- Em um servidor do capiops, só um administrador pode rodar uma tarefa com este passo.

**Sobre o `trust`.** A [identidade](../projects/hosts.md#a-primeira-conexão) de um servidor é o que prova que você está falando com a máquina certa. Normalmente uma pessoa confere a identidade na primeira conexão, mas com `trust: true` ninguém confere. Então use só para uma máquina que acabou de ser criada, em uma rede que é sua.

Se a identidade mudar depois, a conexão é recusada. `state: absent` também esquece a identidade, para que a próxima máquina possa ter o mesmo endereço.

## hostname

Use para mudar o nome que o servidor dá a si mesmo.

```yaml
# tasks/example-hostname.yaml
- name: example-hostname
  hosts: all
  sudo: true
  steps:
    - name: name of the host
      hostname: ${{ host.name }}
```

| Opção | O que é |
|---|---|
| `name` | O nome novo. Você pode escrever o nome logo depois de `hostname:`, como no exemplo. Obrigatória |

`${{ host.name }}` é o nome que você deu ao servidor no `hosts.yaml`. Há [outros valores sobre o servidor](tasks.md#sobre-o-servidor) que você pode usar.

## wait

Use para esperar até algo ficar pronto antes do próximo passo, como um banco de dados que demora para iniciar.

```yaml
# tasks/example-wait.yaml
- name: example-wait
  hosts: all
  steps:
    - name: wait for the database
      wait:
        port: 5432

    - name: wait for the app
      wait:
        url: "http://localhost:8080/health"
        timeout: 120

    - name: wait for the socket
      wait:
        path: /run/app.sock
```

| Opção | O que é |
|---|---|
| `port` | Espera até algo responder nesta porta |
| `address` | Com `port`, onde a porta está. Sem esta opção, é no próprio servidor |
| `url` | Espera até este endereço responder sem erro |
| `path` | Espera até este caminho existir no servidor |
| `timeout` | Quantos segundos esperar. Sem esta opção, são 60 |

Cada passo espera por uma coisa só: `port`, `url` ou `path`. Se o tempo acaba antes de ela ficar pronta, o passo falha.

## Links

Esta parte explica o que acontece quando o caminho de um passo passa por um link simbólico no servidor. Vale para `copy`, `file`, `directory`, `lines`, `http`, `archive` e `git`.

O passo segue o link e escreve no lugar para onde ele leva. Com `sudo`, só segue links que pertencem ao root, porque um link criado por outro usuário poderia levar o root a mudar qualquer arquivo. Se encontra um desses, o passo falha e diz qual é o link. Nesse caso, use o caminho verdadeiro no passo, ou faça o passo sem `sudo`.

## Módulos com o mesmo nome

Em um passo, você escreve um módulo pronto pelo nome, como em `file:`. Os [módulos do seu projeto](modules.md) sempre têm `module.` antes do nome, como em `module.kubernetes:`. Assim você também pode ter um módulo chamado `file`, e o capiops sempre sabe qual dos dois você quer.

Se quiser deixar claro que um módulo vem com o capiops, você pode escrever `core.file:`. É exatamente a mesma coisa que `file:`.
