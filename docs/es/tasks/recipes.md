# Recetas

Cópialas a `tasks/`, cambia los nombres y ejecútalas primero con `--check`. Para las más comunes también hay [plantillas](tasks.md#empezar-desde-una-plantilla).

## Mirar todos los servidores

No hace falta una tarea:

```bash
cops exec all -- 'df -h / | tail -1'
cops exec all -- 'systemctl --failed --no-legend'
cops exec web --sudo -- 'journalctl -u nginx -n 20 --no-pager'
```

## Actualizar los paquetes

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

Empieza con un solo servidor: `cops run update --on web1`.

## Crear un usuario con tu clave

Pon la clave **pública** en `files/keys.pub`.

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

## Configurar nginx sin tumbar el sitio

`nginx -t` comprueba primero. Si la configuración está mal, la tarea se detiene ahí y el sitio sigue en pie con la anterior.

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

Si `nginx -t` falla, el archivo nuevo ya está en su sitio. Corrígelo y ejecuta otra vez: la recarga que quedó pendiente se hace entonces.

## Actualizar solo una versión antigua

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

## Ejecutar una aplicación con Docker Compose

`docker compose up -d` solo vuelve a crear lo que cambió, así que se puede ejecutar siempre.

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

## Programar una copia de seguridad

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

## Instalar un programa que no está en los paquetes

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

Para actualizarlo, cambia `version` y ejecuta otra vez. El anterior se queda allí, así que volver atrás es cambiarla de nuevo.
