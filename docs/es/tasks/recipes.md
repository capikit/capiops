# Recetas

Tareas listas para trabajos comunes, para copiar y adaptar. Para usar una:

1. Cópiala en un archivo de `tasks/` y cambia los nombres y los valores por los tuyos.
2. Mira qué haría, como en `cops run update --check`.
3. Si es lo que quieres, ejecútala otra vez sin `--check`.

Cuando una receta tiene `from:` o `ssh_keys:`, ese archivo tiene que estar en la carpeta `files/` del proyecto. También hay [plantillas](tasks.md#empezar-desde-una-plantilla), que capiops copia por ti.

## Mirar todos los servidores

Para un vistazo rápido no necesitas una tarea. Estos comandos muestran el espacio libre en el disco, los servicios que fallaron y las últimas líneas del registro de nginx:

```bash
cops exec all -- 'df -h / | tail -1'
cops exec all -- 'systemctl --failed --no-legend'
cops exec web --sudo -- 'journalctl -u nginx -n 20 --no-pager'
```

## Actualizar los paquetes

Funciona en servidores que usan `apt` y en los que usan `dnf`, porque cada paso se ejecuta solo donde existe su programa. Al final, la tarea dice qué servidores necesitan reiniciarse. Solo los que usan `apt`, como Debian y Ubuntu, dejan el archivo que lo indica.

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

Empieza con un solo servidor, y después sigue con los demás: `cops run update --on web1`.

## Crear un usuario con tu clave

El usuario entra con tu clave SSH, sin contraseña. Pon la clave **pública**, la que termina en `.pub`, en `files/keys.pub`.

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

Pon tu configuración en `files/site.conf`. Antes de que nginx use el archivo, `nginx -t` comprueba si está bien. Si hay un error, la tarea se detiene ahí y el sitio sigue en pie con la configuración anterior.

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

Si `nginx -t` falla, el archivo equivocado ya está en el servidor, así que no reinicies nginx a mano. Corrige el archivo y ejecuta la tarea otra vez: la recarga que quedó pendiente se hace en ese momento.

## Actualizar solo una versión antigua

El primer paso lee la versión instalada. La actualización se ejecuta solo si no es la que está en `wanted`, y la aplicación se reinicia solo si se actualizó.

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

Pon tu `compose.yaml` en `files/` y guarda la contraseña con `cops vault set db_password`. Puedes ejecutar esta tarea tantas veces como quieras, porque `docker compose up -d` solo vuelve a crear lo que cambió.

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

Escribe el script de tu copia de seguridad en `files/backup.sh`. La tarea lo envía a los servidores y hace que `cron` lo ejecute todos los días a las 3 de la mañana.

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

La tarea descarga el programa de su sitio, abre el archivo y pone el programa donde el sistema lo encuentra.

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

Para actualizar el programa, cambia `version` y ejecuta la tarea otra vez. La versión anterior se queda en el servidor, así que para volver atrás solo tienes que cambiar `version` de nuevo.
