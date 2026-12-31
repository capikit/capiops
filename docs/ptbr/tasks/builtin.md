# Módulos prontos

| Eu quero cuidar de | Módulos |
|---|---|
| Comandos | [run](#run) |
| Programas | [package](#package), [service](#service), [cron](#cron) |
| Arquivos | [copy](#copy), [file](#file), [directory](#directory), [link](#link), [lines](#lines) |
| Coisas de fora | [http](#http), [archive](#archive), [git](#git) |
| Pessoas | [user](#user), [group](#group) |
| O servidor | [host](#host), [hostname](#hostname), [wait](#wait) |
| Os passos de outra tarefa | [`task`](tasks.md#uma-tarefa-dentro-de-outra) |

O que pode estar de mais de um jeito precisa de um `state`, que diz **como deve estar** e não o que fazer. Se já está assim, nada acontece.

`cops module show package` mostra as opções de um deles no terminal, e o [editor](../interfaces/editor.md) as completa. Se você precisa de outra coisa, veja os [módulos oficiais](official.md), ou [crie o seu](modules.md).

Um passo os escreve pelo nome, como em `file:`. `core.file:` é exatamente a mesma coisa, para quem quer deixar claro que ele vem com o capiops. Os [módulos do seu projeto](modules.md) sempre têm `module.` antes do nome, como em `module.kubernetes:`, então os dois nunca se confundem, mesmo com o mesmo nome.

## run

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

É shell de verdade (bash, se houver) e para no primeiro comando que falha. O que é `${{ port }}` é uma [variável](tasks.md#variáveis) do capiops, e o que é `$used` é do script.

## package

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

- `installed` não atualiza o que já está lá. `latest` atualiza.
- Ele descobre sozinho se é apt, dnf, yum, zypper, apk ou pacman.
- Se o servidor está se atualizando, com apt, ele espera até dois minutos.
- Com `--check`, `latest` não tem como saber se há uma versão nova, então sempre aparece como mudança.

## service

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

- `running` e `stopped` só agem se for preciso. `restarted` e `reloaded` sempre agem, por isso costumam andar com [`if_changed`](tasks.md#if_changed).
- Sem `at_boot`, iniciar ou não junto com o servidor fica como está.
- Precisa de um servidor com systemd.

## cron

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

Os cinco campos são minuto, hora, dia, mês e dia da semana. Cada agendamento é um arquivo em `/etc/cron.d`. Alguns servidores precisam do pacote `cron` (Debian, Ubuntu) ou `cronie` (Rocky, Fedora).

Uma variável em `run` só pode ter letras, números e `_ . / : @ % + = , -`, porque o shell do cron leria o resto como um comando. Para mais do que isso, envie um script com [`copy`](#copy) e agende o script.

## copy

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

- `from` procura em `files/`. Para escrever o texto direto na tarefa, use [file](#file).
- `vars: true` troca cada `${{ ... }}` **dentro** do arquivo enviado, que também pode ter [`for` e `if`](tasks.md#repetir-e-escolher-dentro-de-um-arquivo).
- As pastas que faltam são criadas. O arquivo só viaja se for diferente.
- Envia um arquivo por vez, de até 100 MB. Para uma pasta, use [archive](#archive).

### Links

`copy`, `file`, `directory`, `lines`, `http`, `archive` e `git` escrevem através de um link. Com `sudo`, só através de um que pertence ao root: um link criado por outro usuário do servidor poderia levar o root a qualquer arquivo, então o passo falha e diz qual é o link.

## file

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

- `content` é **tudo** o que o arquivo tem: o que havia antes é substituído. Para só uma parte dele, use [lines](#lines).
- Sem `content`, ele só define o dono e as permissões, e cria um arquivo vazio se não houver nenhum.
- Uma parte dele pode se repetir ou ficar de fora, com [`for` e `if`](tasks.md#repetir-e-escolher-dentro-de-um-arquivo).
- Um texto longo fica melhor de ler em um arquivo próprio, enviado com [copy](#copy).

## directory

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

`absent` remove a pasta **com tudo o que há dentro**. Pastas do sistema, como `/etc` ou `/var/lib`, são recusadas.

## link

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

Ele muda um link que leva a outro lugar, mas nunca substitui um arquivo.

## lines

Para uma parte de um arquivo que tem outras coisas: uma linha ou várias.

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

- Cada linha que falta vai para o fim do arquivo. As que já estão lá ficam onde estão.
- Com `match`, a última linha que combina vira o `content`. Se nenhuma combina, ele vai para o fim.
- Com `absent`, ele remove as linhas de `content`, e todas as que combinam.

Se as linhas vão mudar mais tarde, dê a elas um `name`. Dois comentários marcam onde começam e terminam, e assim um `content` novo fica no lugar do antigo:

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

- Sem um `name`, mudar `10.0.0.5` para `10.0.0.9` deixaria os dois no arquivo.
- No mesmo arquivo, cada um precisa do seu próprio `name`.
- Se `#` não começa um comentário naquele arquivo, diga o que começa com `comment`.
- Um item que sai da lista não sai do arquivo: para isso, use `state: absent` com o `name` dele.

## http

Faz uma requisição, ou baixa um arquivo com `download_to`. O servidor não precisa de nada instalado, então também funciona em um que acabou de ser criado.

```yaml
# tasks/example-http.yaml
- name: example-http
  hosts: all
  sudo: true
  vars:
    api: https://api.example.com
  steps:
    - name: the site answers
      http: https://example.com/health       # fails if the answer is not 200 to 299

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

    - name: download the app
      http:
        url: https://example.com/app-1.2
        download_to: /opt/app/app-1.2
        sha256: e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855
        mode: "0755"
```

| Para enviar | Escreva |
|---|---|
| JSON | `send_json:` |
| Um formulário | `send_form:` |
| Qualquer texto | `send_text:` |
| Algo depois do `?` | `query:` |
| Usuário e senha | `user:` e `password:` |

- `GET` e `HEAD` só olham: aparecem como **ok** e também rodam com `--check`. Os outros aparecem como **ran** (rodou) e esperam a execução de verdade. Para mudar isso, use `read_only`.
- `expect_status: [200, 404]` diz quais códigos de status estão certos.
- Em `send_json`, números e `true` ficam como você os escreve. Uma variável é um texto, mas uma que tem uma lista ou um grupo vai com tudo o que há dentro: `items: ${{ saved.release.assets }}`.
- Com `save_as`, a resposta inteira é guardada, até 5 MB. Quando é JSON, use as partes de que você precisa: [valores com outros dentro](tasks.md#valores-com-outros-dentro).
- Ele desiste depois de 30 segundos, ou do que você disser em `timeout`.
- Um `GET` segue o endereço quando ele mudou. Se mudou para outro site, os seus cabeçalhos não vão junto, então uma chave fica onde deve ficar.
- Para um endereço seu com um certificado que ninguém assinou, use `verify_certificate: false`.

Para baixar:

- Com `sha256`, um arquivo que não é exatamente o esperado é recusado.
- Sem ele, o que já está lá nunca é baixado de novo: coloque a versão no nome.

Para fazer a requisição do seu computador e não do servidor, use [`here`](tasks.md#here).

## archive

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

- `from` está em `files/`. `path` já está no servidor.
- `strip: 1` tira a primeira pasta dos nomes, como `app-1.2/`.
- Ele abre `.tar`, `.tar.gz`, `.tar.bz2`, `.tar.xz`, `.tar.zst` e `.zip`. Para `xz` e `zst`, o servidor precisa ter esse programa.
- Ele compara cada arquivo e só escreve os diferentes. Não remove o que o pacote não tem.
- Com `creates`, ele nem olha se aquele caminho já existe. É bom para pacotes grandes.

## git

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

- `version` é um branch, uma tag ou um commit. Sem ela, o branch principal.
- Se alguém mudou arquivos lá à mão, ele para em vez de perdê-los.
- O servidor precisa do `git` e, para um repositório privado, do seu próprio jeito de entrar.
- Com `sudo`, o git roda como o dono da pasta quando ele não é o root, porque um repositório pode ter configurações que rodam programas. Então é esse usuário que entra em um repositório privado.

## user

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

- `ssh_keys` recebe arquivos de `files/` ou o texto das chaves **públicas**. Outras chaves que já estão lá ficam.
- `groups` só adiciona: o usuário não sai dos outros grupos.
- `absent` mantém os arquivos da pessoa, a não ser que haja `remove_home: true`.
- Um usuário novo não tem senha. Ele entra com a chave.

## group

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

## host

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

Coloca um servidor no projeto, para uma tarefa que cria máquinas. As próximas tarefas já o veem. Ele é escrito em `hosts/web1.yaml`, um dos [arquivos de servidores](../projects/hosts.md#mais-arquivos), e `state: absent` apaga esse arquivo.

- As opções são as do `hosts.yaml`: `address`, `user`, `port`, `key` e `groups`. Senhas e variáveis vão em um grupo.
- É sempre feito no computador do capiops, então não precisa de `here`. Com `--check`, só diz o que mudaria.
- Ele nunca muda um servidor que uma pessoa escreveu. Se o nome está em outro arquivo, o passo falha e diz onde.
- `trust: true` aceita a [identidade](../projects/hosts.md#a-primeira-conexão) que o servidor mostra na primeira vez, sem ninguém olhar. Use só para uma máquina que acabou de ser criada, em uma rede que é sua. Se a identidade mudar depois, é um erro. `state: absent` também a esquece, para a próxima máquina com o mesmo endereço.
- Em um servidor central, só um admin pode rodar uma tarefa com este passo.

## hostname

```yaml
# tasks/example-hostname.yaml
- name: example-hostname
  hosts: all
  sudo: true
  steps:
    - name: name of the host
      hostname: ${{ host.name }}
```

`${{ host.name }}` é o nome que você deu em `hosts.yaml`. Há [mais sobre o servidor](tasks.md#sobre-o-servidor).

## wait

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

Ele tenta até funcionar ou até o tempo acabar, o que é uma falha. Sem `timeout`, espera 60 segundos. A porta é a do próprio servidor, a não ser que haja um `address`.
