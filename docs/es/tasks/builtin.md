# Módulos incluidos

Un módulo es lo que usa un paso para cuidar de un tipo de cosa, como un paquete, un archivo o un usuario. Los de esta página vienen con capiops, así que no tienes que instalar nada.

| Quiero | Módulo |
|---|---|
| Ejecutar un comando o un script | [run](#run) |
| Instalar, actualizar o quitar programas | [package](#package) |
| Iniciar, parar o reiniciar un servicio | [service](#service) |
| Ejecutar algo a ciertas horas | [cron](#cron) |
| Enviar un archivo | [copy](#copy) |
| Escribir un archivo corto en la tarea, o borrar un archivo | [file](#file) |
| Crear o borrar una carpeta | [directory](#directory) |
| Crear un enlace a otra ruta | [link](#link) |
| Cambiar algunas líneas de un archivo | [lines](#lines) |
| Llamar a una dirección o descargar un archivo | [http](#http) |
| Descomprimir un `.tar.gz`, un `.zip` y otros | [archive](#archive) |
| Traer el código de un repositorio | [git](#git) |
| Crear o borrar usuarios, y darles claves SSH | [user](#user) |
| Crear o borrar grupos de usuarios | [group](#group) |
| Añadir una máquina a los servidores del proyecto | [host](#host) |
| Cambiar el nombre del servidor | [hostname](#hostname) |
| Esperar hasta que algo esté listo | [wait](#wait) |
| Usar los pasos de otra tarea | [`task`](tasks.md#una-tarea-dentro-de-otra) |

¿No encuentras lo que necesitas? Mira los [módulos oficiales](official.md), que se instalan aparte, o [crea el tuyo](modules.md).

Muchos módulos tienen una opción llamada `state`. Dice **cómo debe quedar la cosa**, y no qué hacer. Si el servidor ya está así, el paso no cambia nada, y por eso puedes ejecutar la tarea todas las veces que quieras.

En la mayoría de los ejemplos, la tarea tiene `sudo: true`, porque solo root puede instalar programas o cambiar los archivos del sistema.

Para ver las opciones sin salir de la terminal, usa `cops module show package`. Un [editor](../interfaces/editor.md) también puede completarlas mientras escribes.

## run

Úsalo para ejecutar un comando o un script, cuando ningún otro módulo hace lo que necesitas.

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

| Opción | Qué es |
|---|---|
| `script` | Los comandos. Si no necesitas otra opción, escríbelos justo después de `run:` |
| `creates` | Una ruta en el servidor. Si ya existe, el paso no se ejecuta |
| `read_only` | `true` dice que el script solo mira y no cambia nada, así que `--check` también lo ejecuta. No se puede usar junto con `creates` |

El script se ejecuta en bash, o en `sh` si el servidor no tiene bash, y se para en el primer comando que falla.

Dentro del script, `${{ port }}` es una [variable](tasks.md#variables) de capiops, y `$used` es una variable del propio script.

## package

Úsalo para instalar, actualizar o quitar programas con el gestor de paquetes del servidor. El módulo descubre por sí solo cuál es: apt, dnf, yum, zypper, apk o pacman.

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

| Opción | Qué es |
|---|---|
| `name` | Un paquete o una lista. Obligatoria |
| `state` | `installed` (instalado), `latest` (en la última versión) o `removed` (quitado). Obligatoria |

- `installed` no toca un paquete que ya está instalado, aunque sea antiguo. Para actualizarlo también, usa `latest`.
- Con `--check`, un paso con `latest` siempre aparece como cambio, porque capiops no puede saber si hay una versión nueva sin actualizar la lista de paquetes.
- Si un servidor con apt se está actualizando en ese momento, el paso espera hasta dos minutos.

## service

Úsalo para iniciar, parar o reiniciar un servicio, y para elegir si arranca junto con el servidor. El servidor necesita systemd.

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

| Opción | Qué es |
|---|---|
| `name` | El nombre del servicio en systemd. Obligatoria |
| `state` | `running` (en marcha), `stopped` (parado), `restarted` (reiniciado) o `reloaded` (recargado). Obligatoria |
| `at_boot` | `true` hace que arranque con el servidor, y `false` que no. Sin esta opción, eso queda como está |

`running` y `stopped` solo actúan cuando hace falta. `restarted` y `reloaded` actúan siempre, así que se suelen usar con [`if_changed`](tasks.md#if_changed), como en el último paso del ejemplo.

## cron

Úsalo para ejecutar un comando a ciertas horas en el propio servidor, como una copia de seguridad cada noche.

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

| Opción | Qué es |
|---|---|
| `name` | El nombre de la tarea de cron, con letras, números, `-` y `_`. Obligatoria |
| `state` | `present` (existe) o `absent` (no existe). Obligatoria |
| `schedule` | Cuándo se ejecuta: los cinco campos de cron, que son minuto, hora, día, mes y día de la semana, o un nombre como `@hourly`, `@daily`, `@weekly`, `@monthly` o `@reboot` |
| `run` | El comando, en una sola línea |
| `user` | Quién lo ejecuta. Sin esta opción, es root |

- Cada tarea de cron es un archivo en `/etc/cron.d`.
- Algunos servidores no traen cron. Instálalo antes, con un paso [package](#package): el paquete es `cron` en Debian y Ubuntu, y `cronie` en Rocky y Fedora.
- Una variable de capiops dentro de `run` solo puede tener letras, números y `_ . / : @ % + = , -`, porque el shell de cron podría leer cualquier otra cosa como un comando. Si necesitas más que eso, envía un script con [copy](#copy) y programa el script.

## copy

Úsalo para enviar un archivo de tu proyecto a los servidores. El archivo va en la carpeta `files/`.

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

| Opción | Qué es |
|---|---|
| `from` | El nombre del archivo en `files/`. Obligatoria |
| `to` | La ruta completa en el servidor. Obligatoria |
| `vars` | `true` reemplaza cada `${{ ... }}` que está **dentro** del archivo. También puede tener [`for` e `if`](tasks.md#repetir-y-elegir-dentro-de-un-archivo) |
| `mode`, `owner`, `group` | Los permisos, el dueño y el grupo. Sin ellas, un archivo que ya existe conserva los suyos |

- Las carpetas que faltan en el servidor se crean.
- El archivo solo se envía cuando es diferente del que está en el servidor.
- Cada paso envía un archivo, de hasta 100 MB. Para una carpeta entera, usa [archive](#archive).
- Si el texto es corto, quizá prefieras escribirlo directamente en la tarea, con [file](#file).

## file

Úsalo para escribir un archivo corto directamente en la tarea, para definir el dueño y los permisos de un archivo, o para borrar uno.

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

| Opción | Qué es |
|---|---|
| `path` | La ruta completa en el servidor. Obligatoria |
| `state` | `present` (existe) o `absent` (no existe). Obligatoria |
| `content` | **Todo** lo que debe tener el archivo. También puede tener [`for` e `if`](tasks.md#repetir-y-elegir-dentro-de-un-archivo) |
| `mode`, `owner`, `group` | Los permisos, el dueño y el grupo |

- `content` reemplaza todo lo que había en el archivo. Para cambiar solo una parte, usa [lines](#lines).
- Sin `content`, lo que hay en el archivo queda como está. Si el archivo no existe, se crea vacío.
- Un texto largo se lee mejor en un archivo aparte, enviado con [copy](#copy).

## directory

Úsalo para crear una carpeta, definir su dueño y sus permisos, o borrarla.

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

| Opción | Qué es |
|---|---|
| `path` | La ruta completa en el servidor. Obligatoria |
| `state` | `present` (existe) o `absent` (no existe). Obligatoria |
| `mode`, `owner`, `group` | Los permisos, el dueño y el grupo |

`absent` borra la carpeta **con todo lo que hay dentro**, así que revisa la ruta antes de ejecutar la tarea. Las carpetas del sistema, como `/etc` o `/var/lib`, se rechazan.

## link

Úsalo para crear un enlace simbólico, que es una ruta que lleva a otra.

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

| Opción | Qué es |
|---|---|
| `path` | La ruta completa del enlace. Obligatoria |
| `state` | `present` (existe) o `absent` (no existe). `absent` borra solo el enlace, y no aquello a lo que lleva. Obligatoria |
| `target` | A dónde lleva el enlace. Obligatoria con `present` |

Si el enlace ya existe y lleva a otro lugar, el paso lo corrige. Si en esa ruta hay un archivo o una carpeta, el paso falla y no toca nada.

## lines

Úsalo para cambiar una o más líneas de un archivo y dejar el resto como está. El archivo tiene que existir.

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

| Opción | Qué es |
|---|---|
| `path` | La ruta completa del archivo. Obligatoria |
| `state` | `present` (el archivo tiene las líneas) o `absent` (no las tiene). Obligatoria |
| `content` | Las líneas, una o más |
| `match` | Una expresión regular que encuentra la línea que hay que cambiar o borrar. Con ella, `content` tiene una sola línea |
| `name` | Un nombre para estas líneas, para poder cambiarlas después. No se puede usar junto con `match` |
| `comment` | Con `name`, lo que empieza un comentario en este archivo. Sin esta opción, es `#` |

- Solo con `content`, cada línea que falta va al final del archivo. Las que ya están se quedan donde están.
- Con `match`, la última línea que coincide se reemplaza por `content`. Si ninguna coincide, `content` va al final del archivo.
- Con `state: absent`, se borran las líneas de `content`, y también todas las que coinciden con `match`.

**Cuando las líneas van a cambiar más adelante**, dales un `name`. Capiops escribe un comentario antes y otro después, y así sabe qué líneas reemplazar cuando cambia `content`:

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

- Sin un `name`, cambiar `10.0.0.5` por `10.0.0.9` dejaría las dos direcciones en el archivo.
- En el mismo archivo, cada grupo de líneas necesita su propio `name`.
- Si quitas un elemento de la lista, sus líneas siguen en el archivo. Para borrarlas, usa `state: absent` con ese `name`.

## http

Úsalo para ver si una dirección responde, llamar a una API o descargar un archivo. El servidor no necesita tener nada instalado para esto, así que funciona incluso en uno recién creado.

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

Estas opciones valen para cualquier petición:

| Opción | Qué es |
|---|---|
| `url` | La dirección, con `http://` o `https://`. Si no necesitas otra opción, escríbela justo después de `http:`. Obligatoria |
| `query` | Lo que va después del `?` de la dirección |
| `headers` | Las cabeceras, como `Authorization` |
| `user`, `password` | El usuario y la contraseña, cuando el sitio los pide de esta forma (autenticación básica) |
| `timeout` | Cuántos segundos esperar. Sin esta opción, son 30, y una descarga no tiene límite |
| `verify_certificate` | `false` acepta un certificado que nadie firmó. Úsala solo para una dirección tuya |

**Para descargar un archivo**, usa también estas:

| Opción | Qué es |
|---|---|
| `download_to` | La ruta completa del archivo en el servidor |
| `sha256` | El SHA-256 que debe tener el archivo. Si lo que llegó es diferente, se rechaza |
| `mode`, `owner`, `group` | Los permisos, el dueño y el grupo del archivo |

Sin `sha256`, un archivo que ya está allí nunca se vuelve a descargar, aunque el del sitio haya cambiado. Por eso conviene tener la versión en el nombre, como en el ejemplo.

**Para enviar algo o usar la respuesta**, como con una API:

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

| Opción | Qué es |
|---|---|
| `send_json` | Envía esto como JSON |
| `send_form` | Envía esto como un formulario |
| `send_text` | Envía un texto cualquiera |
| `method` | `GET`, `POST`, `PUT`, `PATCH`, `DELETE` o `HEAD`. Sin esta opción, es `POST` cuando se envía algo y `GET` cuando no |
| `expect_status` | Los códigos de estado que son correctos, como `[200, 404]`. Sin esta opción, cualquiera de 200 a 299 |
| `read_only` | `true` dice que la petición no cambia nada, así que `--check` también la hace. `GET` y `HEAD` ya son así |

- Usa solo una opción `send_` en cada paso. `method`, `expect_status` y `read_only` no se pueden usar junto con `download_to`.
- `GET` y `HEAD` aparecen como **ok**, y `--check` también hace esas peticiones. Los otros métodos aparecen como **ran** (ejecutado), y `--check` no los hace.
- En `send_json`, los números y `true` se envían como los escribes. Una variable se envía como texto, pero una que tiene una lista o un grupo va con todo lo que hay dentro, como en `items: ${{ saved.release.assets }}`.
- `save_as` guarda la respuesta entera, de hasta 5 MB. Si es JSON, puedes usar solo una parte: mira [valores con otros dentro](tasks.md#valores-con-otros-dentro).
- Si la dirección cambió, un `GET` va a la nueva. Cuando la nueva es de otro sitio, tus cabeceras no se envían, para que nadie más reciba tu clave.
- Para hacer la petición desde tu ordenador, y no desde el servidor, usa [`here`](tasks.md#here).

## archive

Úsalo para descomprimir un `.tar`, `.tar.gz`, `.tar.bz2`, `.tar.xz`, `.tar.zst` o `.zip`. También es la forma de enviar una carpeta entera.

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

| Opción | Qué es |
|---|---|
| `from` | Un paquete en `files/`, que se envía al servidor |
| `path` | Un paquete que ya está en el servidor. Usa `from` o `path`, y no los dos |
| `to` | La carpeta donde se descomprime. Obligatoria |
| `strip` | Cuántas carpetas quitar del principio de los nombres. `1` quita la `app-1.2/` que tienen muchos paquetes |
| `creates` | Una ruta en el servidor. Si ya existe, el paso ni siquiera abre el paquete |
| `owner`, `group` | El dueño y el grupo de lo que se descomprime |

- Cada archivo se compara con el que está en el servidor, y solo se escriben los diferentes. Con un paquete grande esto tarda, y `creates` evita esa espera.
- Los archivos que están en la carpeta y no en el paquete se quedan allí.
- Para abrir `.tar.xz` y `.tar.zst`, el servidor necesita el programa `xz` o `zstd`.

## git

Úsalo para traer el código de un repositorio al servidor, y para mantenerlo en la versión que elijas. El servidor necesita `git`.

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

| Opción | Qué es |
|---|---|
| `repo` | La dirección del repositorio. Obligatoria |
| `to` | La carpeta en el servidor. Obligatoria |
| `version` | Una rama, una etiqueta o un commit. Sin esta opción, es la rama principal |

- Si alguien cambió a mano los archivos de allí, el paso falla, para que esos cambios no se pierdan.
- Para un repositorio privado, el servidor necesita su propia forma de entrar, como una clave SSH. Capiops no envía la tuya.
- Con `sudo`, git se ejecuta como el dueño de la carpeta, y no como root, porque un repositorio puede tener ajustes que ejecutan programas. Así que, si la carpeta no es de root, es su dueño quien necesita acceso al repositorio privado.

## user

Úsalo para crear un usuario, dejar entrar a alguien con una clave SSH o borrar un usuario.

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

| Opción | Qué es |
|---|---|
| `name` | El nombre del usuario. Obligatoria |
| `state` | `present` (existe) o `absent` (no existe). Obligatoria |
| `groups` | Los grupos en los que debe estar. No se le quita de los demás |
| `ssh_keys` | Las claves **públicas** que pueden entrar: archivos de `files/` o el texto de las claves. Otras claves que ya están allí se quedan |
| `shell` | El shell del usuario. Sin esta opción, un usuario nuevo recibe `/bin/bash` |
| `home` | La carpeta personal. Sin esta opción, la elige el servidor, como `/home/ana` |
| `comment` | Normalmente, el nombre completo |
| `system` | `true` crea un usuario para un programa, y no para una persona |
| `remove_home` | Con `absent`, `true` borra también los archivos del usuario |

- Un usuario nuevo no tiene contraseña, y entra con la clave SSH.
- `absent` conserva los archivos del usuario, salvo que también uses `remove_home: true`.

## group

Úsalo para crear o borrar un grupo de usuarios.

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

| Opción | Qué es |
|---|---|
| `name` | El nombre del grupo. Obligatoria |
| `state` | `present` (existe) o `absent` (no existe). Obligatoria |
| `system` | `true` crea un grupo para un programa, y no para personas |

Para poner a alguien en el grupo, usa la opción `groups` de [user](#user).

## host

Úsalo en una tarea que crea máquinas, para añadir cada una a los servidores del proyecto. Las siguientes tareas ya ven la máquina nueva.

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

| Opción | Qué es |
|---|---|
| `name` | El nombre del servidor en el proyecto. Obligatoria |
| `state` | `present` (existe) o `absent` (no existe). Obligatoria |
| `address` | La IP o el dominio. Sin esta opción, se usa el nombre |
| `access` | El nombre de la credencial de la [caja fuerte](../projects/vault.md) para entrar. No puede ir junto con `key` |
| `user`, `port`, `key` | Cómo entrar por SSH, igual que en `hosts.yaml` |
| `groups` | Los grupos del servidor. Las contraseñas y las variables van en un grupo, y no aquí |
| `trust` | `true` acepta la identidad de una máquina recién creada. Lee abajo antes de usarla |

- El servidor se escribe en un archivo propio, como `hosts/web1.yaml`, que es uno de los [archivos de servidores](../projects/hosts.md#más-archivos). `state: absent` borra ese archivo.
- Un servidor que escribió una persona nunca se cambia. Si el nombre ya está en otro archivo, el paso falla y dice cuál es.
- El paso siempre se hace en el ordenador de capiops, así que no necesita `here`. Con `--check`, solo dice qué cambiaría.
- En un servidor de capiops, solo un administrador puede ejecutar una tarea con este paso.

**Sobre `trust`.** La [identidad](../projects/hosts.md#la-primera-conexión) de un servidor es lo que prueba que hablas con la máquina correcta. Normalmente una persona la comprueba en la primera conexión, pero con `trust: true` no lo hace nadie. Por eso, úsala solo para una máquina recién creada, en una red que es tuya.

Si la identidad cambia después, la conexión se rechaza. `state: absent` también olvida la identidad, para que la siguiente máquina pueda tener la misma dirección.

## hostname

Úsalo para cambiar el nombre que el servidor se da a sí mismo.

```yaml
# tasks/example-hostname.yaml
- name: example-hostname
  hosts: all
  sudo: true
  steps:
    - name: name of the host
      hostname: ${{ host.name }}
```

| Opción | Qué es |
|---|---|
| `name` | El nombre nuevo. Puedes escribirlo justo después de `hostname:`, como en el ejemplo. Obligatoria |

`${{ host.name }}` es el nombre que le diste al servidor en `hosts.yaml`. Hay [otros valores sobre el servidor](tasks.md#sobre-el-servidor) que puedes usar.

## wait

Úsalo para esperar hasta que algo esté listo antes del siguiente paso, como una base de datos que tarda en arrancar.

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

| Opción | Qué es |
|---|---|
| `port` | Espera hasta que algo responda en este puerto |
| `address` | Con `port`, dónde está el puerto. Sin esta opción, es en el propio servidor |
| `url` | Espera hasta que esta dirección responda sin error |
| `path` | Espera hasta que esta ruta exista en el servidor |
| `timeout` | Cuántos segundos esperar. Sin esta opción, son 60 |

Cada paso espera una sola cosa: `port`, `url` o `path`. Si el tiempo se acaba antes de que esté lista, el paso falla.

## Enlaces

Esta parte explica qué pasa cuando la ruta de un paso atraviesa un enlace simbólico en el servidor. Vale para `copy`, `file`, `directory`, `lines`, `http`, `archive` y `git`.

El paso sigue el enlace y escribe en el lugar al que lleva. Con `sudo`, solo sigue los enlaces que pertenecen a root, porque uno creado por otro usuario podría llevar a root a cambiar cualquier archivo. Si encuentra uno de esos, el paso falla y dice cuál es. En ese caso, usa la ruta verdadera en el paso, o haz el paso sin `sudo`.

## Módulos con el mismo nombre

En un paso, escribes un módulo incluido por su nombre, como en `file:`. Los [módulos de tu proyecto](modules.md) siempre llevan `module.` antes del nombre, como en `module.kubernetes:`. Así también puedes tener un módulo llamado `file`, y capiops siempre sabe cuál de los dos quieres.

Si quieres dejar claro que un módulo viene con capiops, puedes escribir `core.file:`. Es exactamente lo mismo que `file:`.
