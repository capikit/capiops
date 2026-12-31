# Receitas

Copie-as para `tasks/`, mude os nomes e rode primeiro com `--check`. Para as mais comuns, também há [modelos](tasks.md#começar-de-um-modelo).

## Olhar todos os servidores

Não precisa de uma tarefa:

```bash
cops exec all -- 'df -h / | tail -1'
cops exec all -- 'systemctl --failed --no-legend'
cops exec web --sudo -- 'journalctl -u nginx -n 20 --no-pager'
```

## Atualizar os pacotes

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

Comece com um servidor só: `cops run update --on web1`.

## Criar um usuário com a sua chave

Coloque a chave **pública** em `files/keys.pub`.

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

O `nginx -t` confere primeiro. Se a configuração está errada, a tarefa para ali e o site continua no ar com a antiga.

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

Se o `nginx -t` falhar, o arquivo novo já está no lugar. Corrija e rode de novo: o reload que ficou pendente acontece nessa hora.

## Atualizar só uma versão antiga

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

`docker compose up -d` só recria o que mudou, então pode rodar sempre.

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

Para atualizar, mude `version` e rode de novo. A versão antiga continua lá, então voltar é só mudar de novo.
