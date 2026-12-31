# Módulos incluidos

| Quiero cuidar de | Módulos |
|---|---|
| Comandos | [run](#run) |
| Programas | [package](#package), [service](#service), [cron](#cron) |
| Archivos | [copy](#copy), [file](#file), [directory](#directory), [link](#link), [lines](#lines) |
| Cosas de fuera | [http](#http), [archive](#archive), [git](#git) |
| Personas | [user](#user), [group](#group) |
| El servidor | [host](#host), [hostname](#hostname), [wait](#wait) |
| Los pasos de otra tarea | [`task`](tasks.md#una-tarea-dentro-de-otra) |

Lo que puede estar de más de una forma necesita un `state`, que dice **cómo debe estar** y no qué hacer. Si ya está así, no pasa nada.

`cops module show package` muestra en el terminal las opciones de uno de ellos, y el [editor](../interfaces/editor.md) las completa. Si necesitas otra cosa, mira los [módulos oficiales](official.md), o [crea el tuyo](modules.md).

Un paso los escribe por su nombre, como en `file:`. `core.file:` es exactamente lo mismo, para quien quiere dejar claro que viene con capiops. Los [módulos de tu proyecto](modules.md) siempre llevan `module.` antes del nombre, como en `module.kubernetes:`, así que los dos nunca se confunden, aunque tengan el mismo nombre.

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

Es shell de verdad (bash, si lo hay) y se detiene en el primer comando que falla. Lo que es `${{ port }}` es una [variable](tasks.md#variables) de capiops, y lo que es `$used` es del script.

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

- `installed` no actualiza lo que ya está. `latest` sí.
- Averigua solo si es apt, dnf, yum, zypper, apk o pacman.
- Si el servidor se está actualizando solo, con apt, espera hasta dos minutos.
- Con `--check`, `latest` no puede saber si hay una versión nueva, así que siempre aparece como cambio.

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

- `running` y `stopped` solo actúan si hace falta. `restarted` y `reloaded` actúan siempre, así que suelen ir con [`if_changed`](tasks.md#if_changed).
- Sin `at_boot`, que arranque o no con el servidor queda como está.
- Necesita un servidor con systemd.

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

Los cinco campos son minuto, hora, día, mes y día de la semana. Cada trabajo es un archivo en `/etc/cron.d`. Algunos servidores necesitan el paquete `cron` (Debian, Ubuntu) o `cronie` (Rocky, Fedora).

Una variable en `run` solo puede tener letras, números y `_ . / : @ % + = , -`, porque el shell de cron tomaría el resto como un comando. Para algo más que eso, envía un script con [`copy`](#copy) y programa el script.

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

- `from` busca en `files/`. Para escribir el texto en la propia tarea, usa [file](#file).
- `vars: true` reemplaza cada `${{ ... }}` **dentro** del archivo que se envía, que también puede tener [`for` e `if`](tasks.md#repetir-y-elegir-dentro-de-un-archivo).
- Las carpetas que faltan se crean. El archivo solo viaja si es diferente.
- Envía un archivo cada vez, de hasta 100 MB. Para una carpeta, usa [archive](#archive).

### Enlaces

`copy`, `file`, `directory`, `lines`, `http`, `archive` y `git` escriben a través de un enlace. Con `sudo`, solo a través de uno que pertenezca a root: un enlace creado por otro usuario del servidor podría llevar a root a cualquier archivo, así que el paso falla y dice cuál es.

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

- `content` es **todo** lo que tiene el archivo: lo que había antes se reemplaza. Para solo una parte, usa [lines](#lines).
- Sin `content`, solo define el dueño y los permisos, y crea un archivo vacío si no hay ninguno.
- Una parte se puede repetir o quedar fuera, con [`for` e `if`](tasks.md#repetir-y-elegir-dentro-de-un-archivo).
- Un texto largo se lee mejor en su propio archivo, enviado con [copy](#copy).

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

`absent` la elimina **con todo lo que hay dentro**. Las carpetas del sistema, como `/etc` o `/var/lib`, se rechazan.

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

Cambia un enlace que lleva a otro lugar, pero nunca reemplaza un archivo.

## lines

Para una parte de un archivo que tiene otras cosas: una línea o muchas.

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

- Cada línea que falta va al final del archivo. Las que ya están se quedan donde están.
- Con `match`, la última línea que coincide pasa a ser `content`. Si ninguna coincide, va al final.
- Con `absent`, elimina las líneas de `content`, y todas las que coinciden.

Si las líneas van a cambiar más adelante, dales un `name`. Dos comentarios marcan dónde empiezan y terminan, así que un `content` nuevo ocupa el lugar del anterior:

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

- Sin un `name`, cambiar `10.0.0.5` por `10.0.0.9` dejaría los dos en el archivo.
- En el mismo archivo, cada uno necesita su propio `name`.
- Si `#` no empieza un comentario en ese archivo, di qué lo hace con `comment`.
- Un elemento que sale de la lista no sale del archivo: para eso, usa `state: absent` con su `name`.

## http

Hace una petición, o descarga un archivo con `download_to`. El servidor no necesita tener nada instalado, así que también funciona en uno recién creado.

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

| Para enviar | Escribe |
|---|---|
| JSON | `send_json:` |
| Un formulario | `send_form:` |
| Cualquier texto | `send_text:` |
| Algo después del `?` | `query:` |
| Usuario y contraseña | `user:` y `password:` |

- `GET` y `HEAD` solo miran: aparecen como **ok** y también se ejecutan con `--check`. Los demás aparecen como **ran** (ejecutado) y esperan a la ejecución de verdad. Para cambiar eso, usa `read_only`.
- `expect_status: [200, 404]` dice qué códigos de estado son correctos.
- En `send_json`, los números y `true` quedan como los escribes. Una variable es un texto, pero una con una lista o un grupo va con todo lo que tiene dentro: `items: ${{ saved.release.assets }}`.
- Con `save_as` se guarda toda la respuesta, hasta 5 MB. Cuando es JSON, usa las partes que necesites: [valores con otros dentro](tasks.md#valores-con-otros-dentro).
- Se rinde a los 30 segundos, o a los que digas en `timeout`.
- Un `GET` sigue la dirección cuando esta cambió. Si pasó a otro sitio, tus cabeceras no van con él, así que una clave se queda donde debe.
- Para una dirección tuya con un certificado que nadie firmó, usa `verify_certificate: false`.

Para descargar:

- Con `sha256`, se rechaza un archivo que no sea exactamente el esperado.
- Sin él, lo que ya está nunca se vuelve a descargar: pon la versión en el nombre.

Para hacer la petición desde tu ordenador y no desde el servidor, usa [`here`](tasks.md#here).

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

- `from` está en `files/`. `path` ya está en el servidor.
- `strip: 1` quita la primera carpeta de los nombres, como `app-1.2/`.
- Abre `.tar`, `.tar.gz`, `.tar.bz2`, `.tar.xz`, `.tar.zst` y `.zip`. Para `xz` y `zst`, el servidor necesita ese programa.
- Compara cada archivo y escribe solo los diferentes. No elimina lo que no está en el archivo comprimido.
- Con `creates`, ni siquiera mira si esa ruta ya existe. Va bien para archivos comprimidos grandes.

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

- `version` es una rama, una etiqueta o un commit. Sin ella, la rama principal.
- Si alguien cambió archivos ahí a mano, se detiene en lugar de perderlos.
- El servidor necesita `git` y, para un repositorio privado, su propia forma de entrar.
- Con `sudo`, git se ejecuta como el dueño de la carpeta cuando no es root, porque un repositorio puede tener ajustes que ejecutan programas. Así que es ese usuario quien entra en un repositorio privado.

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

- `ssh_keys` recibe archivos de `files/` o el texto de las claves **públicas**. Las otras claves que ya están se quedan.
- `groups` solo añade: no lo saca de los demás.
- `absent` conserva los archivos de la persona, salvo que haya `remove_home: true`.
- Un usuario nuevo no tiene contraseña. Entra con la clave.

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

Pone un servidor en el proyecto, para una tarea que crea máquinas. Las próximas tareas ya lo ven. Se escribe en `hosts/web1.yaml`, uno de los [archivos de servidores](../projects/hosts.md#más-archivos), y `state: absent` borra ese archivo.

- Las opciones son las de `hosts.yaml`: `address`, `user`, `port`, `key` y `groups`. Las contraseñas y las variables van en un grupo.
- Siempre se hace en el ordenador de capiops, así que no necesita `here`. Con `--check`, solo dice qué cambiaría.
- Nunca cambia un servidor que escribió una persona. Si el nombre está en otro archivo, el paso falla y dice dónde.
- `trust: true` acepta la [identidad](../projects/hosts.md#la-primera-conexión) que el servidor muestra la primera vez, sin que nadie la mire. Úsalo solo para una máquina recién creada, en una red que es tuya. Si la identidad cambia después, es un error. `state: absent` también la olvida, para la próxima máquina con la misma dirección.
- En un servidor central, solo un admin puede ejecutar una tarea con este paso.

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

`${{ host.name }}` es el nombre que diste en `hosts.yaml`. Hay [más sobre el servidor](tasks.md#sobre-el-servidor).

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

Lo intenta hasta que funciona o hasta que se acaba el tiempo, y eso es un fallo. Sin `timeout`, espera 60 segundos. El puerto es el del propio servidor, salvo que haya un `address`.
