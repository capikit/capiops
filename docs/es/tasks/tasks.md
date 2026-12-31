# Tareas

Una tarea tiene un nombre, dice dónde se ejecuta y lista sus pasos. Se ejecuta por el nombre: `cops run site`.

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

El nombre del archivo da igual. Un archivo de `tasks/` es una lista, con tantas tareas como quieras, y cada una empieza con `- name:`. También puedes repartirlas en carpetas, como en `tasks/web/nginx.yaml`. No puede haber dos tareas con el mismo nombre.

Para tener tareas también en otros lugares, como las que usan varios proyectos, mira [Tareas de otras carpetas](#tareas-de-otras-carpetas).

Los pasos se ejecutan **en orden**. Si uno falla, ese servidor se detiene ahí y los demás siguen. Solo se ejecutan todavía los pasos con [`always`](#always).

Un paso se escribe en este orden, para que todos se parezcan:

1. `name`: lo que ves mientras se ejecuta, y lo que usan otros pasos para referirse a él.
2. El módulo, con sus opciones dentro.
3. Lo que [decide si se ejecuta](#decidir-qué-se-ejecuta), como `if` y `for`, y lo que se hace con él, como `save_as`.

Solo el módulo es obligatorio. Otro orden también funciona, y un paso sin nombre muestra su comando o su ruta.

Cada paso usa un módulo. La mayoría dice **cómo debe estar algo**, con `state`: capiops mira el servidor y cambia solo lo que es diferente, así que una tarea se puede ejecutar tantas veces como quieras.

Míralos todos, con ejemplos, en [Módulos incluidos](builtin.md).

Las llaves son opcionales. Estas dos formas son iguales, así que usa la que prefieras:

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

## Decidir qué se ejecuta

| Quiero | Escribo |
|---|---|
| Solo si una prueba sale bien | [`if`](#if) |
| Solo si otro paso cambió algo | [`if_changed`](#if_changed) |
| El mismo paso para cada elemento de una lista | [`for`](#for) |
| Usar más tarde la salida de un comando | [`save_as`](#save_as) |
| Hacer un paso en mi ordenador | [`here`](#here) |
| Incluso cuando falló un paso anterior | [`always`](#always) |

Todos van debajo del módulo, y pueden estar juntos en un mismo paso.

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

Es una prueba de shell, como en un script: el paso se ejecuta si termina bien. Si no, el paso aparece como **skipped** (saltado), y la tarea sigue.

Una prueba que ni siquiera se pudo hacer es un **fallo**, y no un "no": un comando mal escrito (`tets -f x`) detiene el servidor ahí, y una variable desconocida se rechaza antes de conectar. Para preguntar si existe un programa, usa `command -v name`.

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

- Recibe el `name` de un paso anterior, o una lista de nombres: `[config, certificate]`. En una lista, basta con que uno haya cambiado.
- Un `run` cuenta como cambio siempre que se ejecuta.
- **Nada se olvida cuando algo falla.** Si `config` cambia y `nginx -t` falla, la recarga queda pendiente para ese servidor. En la siguiente ejecución el archivo ya está bien, pero la recarga se hace igual, con "pending from an earlier run" (pendiente de una ejecución anterior).

Lo pendiente se guarda en la base de datos de este proyecto, en este ordenador. Otra copia del proyecto no lo sabe.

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

- El nombre lo eliges tú.
- `if` se prueba de nuevo para cada elemento.
- Después de `in` va el nombre de una variable, sin `${{ }}`, o una lista corta entre `[ ]`. Los elementos con campos se leen mejor en `vars`.
- Puede ser de cualquier tipo: `sites`, `app.ports`, o lo que guardó un paso, `saved.users`. Una lista va elemento por elemento, y un texto, línea por línea.
- Se detiene en el primer elemento que falla.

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

- Funciona con `run`, [`http`](builtin.md#http), [`task`](#qué-entra-y-qué-sale) y un módulo que [devuelve algo](modules.md#devolver-algo). De `run` guarda lo que escribe el comando, sin los mensajes de error.
- Vale solo para ese servidor y esa ejecución.
- El valor no se muestra en la pantalla ni se guarda en el historial, porque puede ser una contraseña. Un `echo` posterior sí lo muestra.
- Si el paso se salta, la variable queda vacía.
- Con `read_only: true` prometes que el script solo mira. Entonces `--check` también lo ejecuta, y puede mostrar los pasos que necesitan el valor. Sin eso, aparecen como "needs kernel, which is only known when applying" (necesita kernel, que solo se sabe al aplicar).
- Cuando el valor es JSON, puedes entrar en él: mira [valores con otros dentro](#valores-con-otros-dentro).
- El valor no abre secretos de la caja fuerte, y no puede elegir qué archivo de tu ordenador se envía.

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

El paso se hace en el ordenador donde se ejecuta capiops, y no en el servidor. El paso entero: su `if` también.

- `here: true` lo hace para cada servidor, con las variables de ese servidor. Pueden ir a la vez.
- `here: once` lo hace una sola vez, cuando llega el primer servidor, y con las variables de ese. Los demás esperan y reciben el mismo resultado. Si falla, falla para todos.
- Es para `run`, `http` y `wait`. Nunca usa sudo, y `run` empieza en la carpeta del proyecto.
- Un secreto que solo se usa en un paso así nunca va al servidor.

#### La tarea entera

Con `hosts: here`, toda ella se hace en ese ordenador, sin servidor y sin SSH:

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

- Funcionan todos los módulos, también los del proyecto, y `sudo: true` también. `run` empieza en la carpeta del proyecto.
- `all` nunca incluye este ordenador. Si el proyecto ya tiene un servidor o un grupo con el nombre `here`, ese es el que se usa.
- En la terminal: `cops exec here -- uptime`.
- En un [servidor central](../server/server.md), este ordenador es el propio servidor central. Allí viene desactivado, hasta que quien lo cuida use `cops config edit run_here true`.

### always

Después de un fallo, el resto de la tarea no se ejecuta. Un paso con `always: true` sí, para que lo que se quitó vuelva a su sitio:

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

- La tarea sigue contando como fallida, con el motivo del primer fallo.
- Cuando nada falla, es un paso como los demás. Su lugar en el orden es el mismo.
- Si necesita un valor de un paso que no se ejecutó, falla y dice cuál.
- Con `for`, un elemento que falla no detiene los siguientes.
- En una tarea llamada por otra, se ejecuta si esa tarea había empezado.
- No se ejecuta si se pierde la conexión o si detienes la ejecución, porque entonces ya nada más llega al servidor.

## Un servidor antes que los demás

Un error en una tarea que va a todos los servidores a la vez está en todos a la vez. Con `batches` (tandas), unos pocos van primero:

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

Si un servidor falla, las tandas siguientes no empiezan: esos servidores quedan como estaban, y el resultado dice `not run` (no ejecutado). Los de la misma tanda siguen hasta su final. Termina la tarea con un paso que demuestre que funciona, como `wait` o `http`: un servicio puede arrancar y aun así no responder.

| Lo que se escribe | Lo que hace |
|---|---|
| `batches: [1, all]` | Un servidor, y después todos los demás |
| `batches: 2` | De dos en dos, hasta el final. Mientras tanto, los demás siguen respondiendo |
| `batches: [1, 5, 20]` | Uno, después cinco, y después de veinte en veinte |

Los servidores van en el orden de `hosts:`, y los de un grupo, por su nombre. Para elegir quién va primero, escríbelo primero: `hosts: [web-test, web]`. Con `--check` van todos juntos, porque nada cambia. En una tarea [llamada por otra](#una-tarea-dentro-de-otra), lo que cuenta es la que ejecutas tú.

## Variables

| Lo que se escribe | De quién es |
|---|---|
| `${{ port }}` | Tuya: de `vars` o de un `for` |
| `${{ saved.kernel }}` | Lo que un paso guardó con [`save_as`](#save_as) |
| `${{ host.name }}` | [Sobre el servidor](#sobre-el-servidor) |
| `${{ vault.db_password }}` | De la [caja fuerte](../projects/vault.md) |
| `$port`, `${port}`, `$(date)` | Del shell |

Así, un nombre sin punto es tuyo, y `host`, `saved` y `vault` no se pueden usar para los tuyos. Es igual en todas partes, también dentro de `run` y de `if`:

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

- En un script, un valor es siempre una sola pieza, con comillas alrededor o sin ellas, y nunca se convierte en un comando, tenga lo que tenga dentro. Para varias piezas, usa `for`.
- En un cálculo del shell, como `$((${{ port }} + 1))`, solo se acepta un número entero.
- Si escribes `$port` y `port` es de capiops, te avisa antes de conectar, en lugar de usar un valor vacío.
- En una sola línea, dentro de `{ }`, ponle comillas alrededor: `{ to: "${{ dir }}/x" }`. Sin ellas, YAML se confunde con las llaves.
- `$HOME` y `${HOME}` son del shell, y van tal cual. Así, un script o un `.env` se puede escribir en `content` sin cambiar nada.
- El valor de una variable de la tarea es fijo: puede tener un secreto, `${{ vault.x }}`, pero no otra variable. Júntalas en el paso: `${{ dir }}/${{ name }}`.
- Dentro van el nombre de una variable y, si hace falta, [funciones](#cambiar-un-valor). Para un cálculo, usa `run`.
- Para un `${{` literal, como en un archivo de GitHub Actions, escribe `$${{`.

### Cambiar un valor

Una `|` pasa el valor a una función, y el resultado puede ir a otra. Funcionan en cualquier `${{ }}`, también en `run` y en `if`:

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

| Función | Lo que sale |
|---|---|
| `default("x")` | Otro valor, cuando está vacío |
| `upper`, `lower` | Mayúsculas o minúsculas |
| `trim` | Sin los espacios ni las líneas vacías de alrededor |
| `replace("a", "b")` | Un texto en lugar de otro |
| `split(",")` | Una lista, a partir de un texto |
| `join(", ")` | Un texto, a partir de una lista |
| `first`, `last` | Un elemento de una lista |
| `count` | Cuántos elementos tiene |
| `sort`, `unique` | La lista en orden, o sin los repetidos |

- Estas son todas. Para cualquier otra cosa está el shell, en `run`, con [`save_as`](#save_as).
- Para las que son de listas, un texto es una lista de sus líneas, como en `for`.
- Una contraseña solo se puede usar tal cual, sin funciones: cambiada, no se podría ocultar en la salida.

### Repetir y elegir dentro de un archivo

En el `content` de [file](builtin.md#file), y en un archivo enviado por [copy](builtin.md#copy) con `vars: true`, una parte se puede repetir o quedar fuera:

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

| Quiero | Escribo |
|---|---|
| Comparar | `==`, `!=`, `<`, `>`, `<=`, `>=` |
| Saber si una lista tiene un elemento, o un texto contiene otro | `"web" in host.groups` |
| Unir condiciones | `and`, `or`, `not` |
| Más de dos caminos | `${{ else if port > 80 }}` |

- Un texto para comparar va entre comillas: `env == "production"`. Sin ellas, es el nombre de una variable.
- Una variable sola es un sí, salvo que esté vacía o sea `false`. Un campo que un elemento no tiene está vacío.
- Un `for` o un `if` solo en su línea no deja una línea vacía en el archivo.
- Lo hace capiops, antes de enviar el archivo. El [`if`](#if) de un paso es otra cosa: una prueba del shell, en el servidor.

### Sobre el servidor

Estas están siempre, en todas las tareas:

| Variable | Ejemplo |
|---|---|
| `${{ host.name }}` | `web1`, el nombre en `hosts.yaml` |
| `${{ host.address }}` | `192.0.2.10` |
| `${{ host.groups }}` | `["web"]` |
| `${{ host.os }}` | `ubuntu`, `debian`, `rocky` |
| `${{ host.os_version }}` | `24.04` |
| `${{ host.kernel }}` | `6.8.0-45-generic` |
| `${{ host.arch }}` | `amd64` o `arm64` |
| `${{ host.cpus }}` | `4` |
| `${{ host.memory_mb }}` | `7840` |
| `${{ host.disk_mb }}`, `${{ host.disk_free_mb }}` | `51200`, del disco de `/` |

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

De `os` en adelante, se leen del servidor al principio de cada ejecución, también con `--check`. `cops host show web1` muestra los de la última vez, sin conectar.

### Valores con otros dentro

Una variable puede ser una lista o un grupo. Lo que guardó un paso también, cuando es JSON. En los dos casos, un punto entra un nivel:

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

| Quiero | Escribo |
|---|---|
| Un campo | `${{ saved.release.tag_name }}` |
| Uno de una lista, desde 0 | `${{ saved.release.assets.0.name }}` |
| Todo, como JSON | `${{ saved.release.author }}` |

- Para tomar uno de una lista por lo que es, y no por su posición, usa `for` con `if`, como arriba.
- Funciona con la salida de cualquier comando que escriba JSON, como `docker inspect`, `ip -json address` o `lsblk --json`.
- Un campo que no existe es un error, y el mensaje dice cuáles hay.
- Un script no puede recibir un valor de más de 64 KB. Usa solo la parte que necesita.
- Un número queda como lo escribes: `1.10` no es `1.1`.

## Una tarea dentro de otra

Toda secuencia de pasos es una tarea, y una tarea puede usar otra como paso. No hay nada más para organizarlas: ni roles, ni playbooks.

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

- Pueden estar en el mismo archivo o en otros: solo cuenta el nombre.
- Cualquiera de ellas también se ejecuta sola, como `cops run "install nginx" --on web1`. Las comillas son por el espacio del nombre.
- Se ejecuta en el servidor donde está la que la llamó: su `hosts` es solo para cuando se ejecuta sola. Por lo mismo, si necesita `sudo: true`, la que ejecutas tú también debe tenerlo.
- `for`, `if` e `if_changed` funcionan como en cualquier paso. Con `name`, otro paso puede esperarla: `if_changed: install nginx`.
- En la pantalla, sus pasos aparecen como `install nginx › nginx`.

### Qué entra y qué sale

Una tarea no ve las variables de la que la llamó. Así, sus primeras líneas dicen todo lo que necesita y lo que entrega, y funciona igual en cualquier lugar donde se use.

| | Cómo |
|---|---|
| Entra | El paso da valores en `vars`, solo para los nombres que la tarea tiene en su propio `vars` |
| Sale | La tarea dice en `returns` lo que devuelve. El paso lo guarda con `save_as`, y un punto toma cada valor: `${{ saved.nginx.version }}` |

- Hay dos cosas que toda tarea ve sin que se las den: las variables del servidor, de `hosts.yaml`, y la [caja fuerte](../projects/vault.md).
- Si falta un valor, o un nombre no existe, es un error antes de conectar.
- Lo que guarda con `save_as` se queda en ella, salvo que esté en `returns`. Ahí no puede haber una contraseña: usa `${{ vault.name }}` donde haga falta.
- La tarea que ejecutas también puede pedir un valor: con `title:` solo en su `vars`, `cops run` necesita `--var title=Capivara`.
- `--var` es para la tarea que ejecutas. Cuando tiene el nombre de una variable del servidor, vale para todas.

## Mirar antes de aplicar

```bash
cops run site --check
```

Muestra qué cambiaría en cada servidor, sin cambiarlo. De los scripts muestra el texto, porque no hay forma de adivinar el resultado. Las pruebas de `if` sí se ejecutan con `--check`, así que usa en ellas solo lo que no cambia nada.

## Leer el resultado

| Ves | Significa |
|---|---|
| `✓ ok` | Ya estaba como pediste |
| `● changed` | Se cambió ahora |
| `● ran` | El script terminó bien. Solo él sabe si algo cambió |
| `- skipped` | La condición no se cumplió, o no cambió nada en el paso que espera |
| `✗ failed` | Algo salió mal. La salida está justo debajo |

Con varios servidores, cada uno aparece entero cuando termina. En un pipe o en un archivo sale solo texto simple: sin colores, marcos ni símbolos. Cada línea empieza con el nombre del servidor, y después viene el resultado, con `failed` en todo lo que salió mal:

```bash
cops run site | grep failed
cops execution show 12 | grep web1
cops execution list | grep failed
```

Para elegir el formato, como JSON, mira [En el terminal](../interfaces/terminal.md).

### Solo donde falló

```bash
cops run site --failed
cops execution list site --failed
```

El primero ejecuta la tarea otra vez solo en los servidores donde no llegó al final la última vez: donde falló, donde alguien la paró (`stopped`), y donde no se ejecutó por eso (`not run`). El segundo muestra las ejecuciones de una tarea que fallaron en algún servidor, o que se detuvieron sin avisar. La que alguien paró, como con `Ctrl+C`, no falló. Sin el nombre, muestra las de todas las tareas.

- La última vez es la última ejecución que terminó, sin contar las de `--check`. Con `--failed --check` ves antes qué cambiaría en ellos.
- Si llegó al final en todos, no se ejecuta nada: lo dice, y no termina con error. Con `-o json`, la respuesta es `null`.
- Si un servidor ya no está en `hosts.yaml`, o si la última ejecución se detuvo sin avisar, no se ejecuta nada y es un error. Di dónde con `--on`.
- Una ejecución que alguien detuvo no falló. Una que terminó porque se cerró el propio capiops, como cuando su servidor se reinicia, sí falló.
- Las variables de esa vez no se repiten: dalas de nuevo con `--var`.
- En la interfaz web, abre la ejecución y usa **Run again where it failed** (ejecutar otra vez donde falló), o **where it stopped** (donde se paró). Vale para esa ejecución, aunque la tarea se haya ejecutado después: ves los servidores, y puedes cambiarlos, antes de que se ejecute nada.

### Ver más

| Escribe | También ves |
|---|---|
| `cops run site -v` | La salida de cada paso |
| `cops run site -vv` | Lo que hay detrás: el comando `ssh`, cuánto tardó en conectar, y cada comando que se ejecutó en el servidor, con su resultado |

- `-vv` también funciona con `exec`, y es lo primero que conviene probar cuando un servidor no responde: muestra todo lo que dijo `ssh`.
- Los secretos de la caja fuerte aparecen como `***`. Un script muestra el lugar de cada valor (`${_capiops_1}`), y no el valor.
- Lo que muestra `-vv` no se guarda en el historial.

## Crear tu propio módulo

Cuando los pasos no bastan, un [módulo](modules.md) tuyo es un programa, en cualquier lenguaje. Antes de eso, mira si hay uno [oficial](official.md).

## Empezar desde una plantilla

No hace falta escribir desde cero una tarea común. Mira las que hay:

```bash
cops template list
```

Después crea tu tarea. `shop` es el nombre que le das, y `nginx` es la plantilla:

```bash
cops task create shop --from nginx
```

Se abre tu editor con una copia de la plantilla. Sin `--from`, la tarea empieza casi vacía.

- Lo que se suele cambiar está en `vars`, al principio del archivo.
- No dicen dónde se ejecutan. Escribe el `hosts`, o usa `--on` al ejecutarla.
- Al cerrar el editor se guarda la tarea, aunque no cambies nada. Para desistir, haz que el editor termine con un error: en Neovim, `:cq`.
- La copia es tuya. Una versión nueva de capiops no la cambia.

| Plantilla | Lo que hace |
|---|---|
| `nginx` | Instala nginx y pone un sitio en él |
| `docker` | Instala Docker y Docker Compose, desde el repositorio de Docker |
| `user` | Crea una persona que entra con una clave SSH |
| `updates` | Actualiza los paquetes y dice si hace falta reiniciar |
| `backup` | Guarda una copia comprimida de algunas carpetas, cada noche |

### Las tuyas

Una plantilla es un archivo normal de tareas, en `templates/`, y su nombre es el del archivo. Al usarla, solo cambia el nombre de su primera tarea. Una tuya ocupa el lugar de la de capiops que tenga el mismo nombre, así que puedes partir de ella:

```bash
cops template show nginx > templates/nginx.yaml
```

Una plantilla se **copia**. Para usar la misma tarea en muchos proyectos, y cambiarla en un solo lugar, usa las carpetas de abajo.

## Tareas de otras carpetas

En `config.yaml`, `task_dirs` tiene más lugares donde buscar tareas:

```yaml
# config.yaml
task_dirs:
  - ~/shared/tasks       # in your home
  - /srv/team/tasks
  - ../other-project/tasks   # from the directory of this project
```

- Se ejecutan y se usan por el nombre, como las demás. `cops task list` muestra dónde está cada una.
- Las carpetas que hay dentro también cuentan. Las que empiezan con un punto, no.
- Si un nombre está en dos lugares, capiops no elige: dice dónde están, para que cambies uno.
- `copy: { from: ... }` usa el `files/` que está al lado de la carpeta de la tarea: una tarea de `~/shared/tasks` los toma de `~/shared/files`.
- Los servidores, la caja fuerte y los módulos son siempre los de este proyecto.
- `cops lint` también las lee, y avisa cuando una carpeta no está.

Añade solo carpetas en las que confíes: una tarea puede ejecutar cualquier comando en tus servidores y, con `here`, en tu ordenador.
