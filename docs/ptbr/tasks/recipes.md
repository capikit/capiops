# Receitas

Tarefas prontas para trabalhos comuns, para você copiar e adaptar. Para usar uma:

1. Copie a receita para um arquivo em `tasks/` e troque os nomes e valores pelos seus.
2. Veja o que ela faria, como em `cops run update --check`.
3. Se for isso que você quer, rode de novo sem o `--check`.

Quando uma receita tem `from:` ou `ssh_keys:`, esse arquivo precisa estar na pasta `files/` do projeto. Também existem os [modelos](tasks.md#começar-de-um-modelo), que o capiops copia para você.

## Olhar todos os servidores

Para uma olhada rápida, você não precisa de uma tarefa. Estes comandos mostram o espaço livre no disco, os serviços que falharam e as últimas linhas do log do nginx:

```bash
cops exec all -- 'df -h / | tail -1'
cops exec all -- 'systemctl --failed --no-legend'
cops exec web --sudo -- 'journalctl -u nginx -n 20 --no-pager'
```

## Atualizar os pacotes

Funciona em servidores que usam `apt` e nos que usam `dnf`, porque cada passo só roda onde o programa dele existe. No fim, a tarefa diz quais servidores precisam reiniciar. Só os que usam `apt`, como Debian e Ubuntu, deixam o arquivo que avisa isso.

```yaml
# tasks/update.yaml
- name: update
  description: Updates the packages and says if a reboot is needed
  hosts: all
  sudo: true
  steps:
    - name: update with apt
      run: |
        export DEBIAN_FRONTEND=noninteractive
        apt-get update -q
        apt-get upgrade -y -q
      if: command -v apt-get

    - name: update with dnf
      run: dnf upgrade -y
      if: command -v dnf

    - name: say if it needs a reboot
      run: echo "${{ host.name }} needs a reboot"
      if: test -e /var/run/reboot-required
```

Comece com um servidor só, e depois faça os outros: `cops run update --on web1`.

## Criar um usuário com a sua chave

O usuário entra com a sua chave SSH, sem senha. Coloque a chave **pública**, a que termina em `.pub`, em `files/keys.pub`.

```yaml
# tasks/user.yaml
- name: user
  description: Creates a user that signs in with a key
  hosts: all
  sudo: true
  steps:
    - name: user of the deploy
      user:
        name: deploy
        state: present
        ssh_keys: keys.pub
```

## Configurar o nginx sem derrubar o site

Coloque a sua configuração em `files/site.conf`. Antes de o nginx usar o arquivo, o `nginx -t` confere se está certo. Se houver um erro, a tarefa para ali e o site continua no ar com a configuração antiga.

```yaml
# tasks/nginx.yaml
- name: nginx
  description: Configures nginx
  hosts: web
  sudo: true
  steps:
    - name: install nginx
      package:
        name: nginx
        state: installed

    - name: config
      copy:
        from: site.conf
        to: /etc/nginx/conf.d/site.conf

    - name: check the config
      run: nginx -t

    - name: start nginx
      service:
        name: nginx
        state: running
        at_boot: true

    - name: reload nginx
      service:
        name: nginx
        state: reloaded
      if_changed: config
```

Se o `nginx -t` falhar, o arquivo errado já está no servidor, então não reinicie o nginx à mão. Corrija o arquivo e rode a tarefa de novo: a recarga que ficou pendente acontece nessa hora.

## Atualizar só uma versão antiga

O primeiro passo lê a versão instalada. A atualização só roda se ela não for a que está em `wanted`, e a aplicação só reinicia se foi atualizada.

```yaml
# tasks/update-app.yaml
- name: update-app
  description: Updates the app if it is not the version we want
  hosts: web
  sudo: true
  vars: { wanted: "2.4" }
  steps:
    - name: version
      run:
        script: "cat /opt/app/VERSION 2>/dev/null || true"
        read_only: true
      save_as: current

    - name: update
      run: /opt/app/update.sh ${{ wanted }}
      if: test "${{ saved.current }}" != "${{ wanted }}"

    - name: restart
      service:
        name: app
        state: restarted
      if_changed: update
```

## Rodar uma aplicação com Docker Compose

Coloque o seu `compose.yaml` em `files/` e guarde a senha com `cops vault set db_password`. Você pode rodar esta tarefa quantas vezes quiser, porque o `docker compose up -d` só recria o que mudou.

```yaml
# tasks/app.yaml
- name: app
  description: Starts the application
  hosts: web
  sudo: true
  vars: { dir: /opt/app }
  steps:
    - name: compose file
      copy:
        from: compose.yaml
        to: "${{ dir }}/compose.yaml"

    - name: password of the database
      file:
        path: ${{ dir }}/.env
        content: |
          DB_PASSWORD=${{ vault.db_password }}
        mode: "0600"
        state: present

    - name: start the application
      run: |
        cd "${{ dir }}"
        docker compose pull --quiet
        docker compose up -d
        docker compose ps
```

## Agendar um backup

Escreva o script do seu backup em `files/backup.sh`. A tarefa envia o script para os servidores e faz o `cron` rodá-lo todo dia às 3 da manhã.

```yaml
# tasks/backup.yaml
- name: backup
  description: Daily backup at 3 am
  hosts: all
  sudo: true
  steps:
    - name: script of the backup
      copy:
        from: backup.sh
        to: /usr/local/bin/backup.sh
        mode: "0755"

    - name: every day at 3 am
      cron:
        name: backup
        schedule: "0 3 * * *"
        run: /usr/local/bin/backup.sh
        state: present
```

## Instalar um programa que não está nos pacotes

A tarefa baixa o programa do site dele, abre o arquivo e coloca o programa onde o sistema o encontra.

```yaml
# tasks/program.yaml
- name: program
  description: Installs a program from its site
  hosts: all
  sudo: true
  vars: { version: 1.2.3 }
  steps:
    - name: download
      http:
        url: https://example.com/program-${{ version }}.tar.gz
        download_to: /opt/program/${{ version }}.tar.gz

    - name: open the file
      archive:
        path: "/opt/program/${{ version }}.tar.gz"
        to: "/opt/program/${{ version }}"

    - name: put it in the path
      link:
        path: /usr/local/bin/program
        target: "/opt/program/${{ version }}/program"
        state: present
```

Para atualizar o programa, mude `version` e rode a tarefa de novo. A versão antiga continua no servidor, então, para voltar atrás, basta mudar `version` outra vez.
