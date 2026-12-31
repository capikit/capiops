# Tareas

Una tarea es una lista de pasos que capiops hace en tus servidores, como instalar un programa, enviar un archivo o iniciar un servicio. La escribes una vez en un archivo y después la ejecutas por su nombre, tantas veces como quieras.

## Tu primera tarea

Necesitas un [proyecto](../projects/projects.md) con al menos un servidor. Esta tarea instala nginx y publica una página. Guárdala en `tasks/site.yaml`:

```yaml
# tasks/site.yaml
- name: site
  hosts: web
  sudo: true
  steps:
    - name: install nginx
      package:
        name: nginx
        state: installed

    - name: page
      copy:
        from: index.html
        to: /var/www/html/index.html

    - name: start nginx
      service:
        name: nginx
        state: running
```

Se ejecuta en los servidores del grupo `web`. Si no tienes ese grupo, escribe en su lugar el nombre de uno de tus servidores, o `all` para usar todos.

Pon una página cualquiera en `files/index.html`, porque `copy` toma los archivos de la carpeta `files/` del proyecto. Después, mira qué cambiaría, sin cambiar nada:

```bash
cops run site --check
```

Si eso es lo que quieres, aplícalo:

```bash
cops run site
```

Con dos servidores en el grupo, el resultado es este. En tu terminal también tiene colores y símbolos:

```
web2           changed  package    install nginx (installed nginx) 7.1s
web2           changed  copy       page (created it)
web2           changed  service    start nginx (started it)
web1           changed  package    install nginx (installed nginx) 8.0s
web1           changed  copy       page (created it)
web1           changed  service    start nginx (started it)

HOST  OK  CHANGED  RAN  SKIPPED  RESULT  TIME
web1  0   3        0    0        ok      8.3s
web2  0   3        0    0        ok      7.3s
```

Si la ejecutas otra vez, todo aparece como `ok`, porque ya no queda nada por cambiar.

También puedes [empezar desde una plantilla](#empezar-desde-una-plantilla) o copiar una de las [recetas](recipes.md).

## Cómo se escribe una tarea

Al principio van el nombre de la tarea y dónde se ejecuta. Solo `name` y `steps` están siempre:

| Campo | Para qué sirve |
|---|---|
| `name` | El nombre que usas para ejecutarla. No puede haber dos tareas con el mismo nombre |
| `description` | Qué hace. Se ve en `cops task list` |
| `hosts` | Dónde se ejecuta: un servidor, un grupo, una lista como `[web1, db1]`, `all` (todos) o [`here`](#la-tarea-entera), que es tu propio ordenador. Sin este campo, di dónde con `--on` |
| `sudo: true` | Ejecuta la tarea como root |
| `vars` | [Variables](#variables) solo de esta tarea |
| `batches` | Cuántos servidores [van primero](#probar-primero-en-un-servidor) |
| `returns` | Lo que devuelve cuando [otra tarea la usa](#una-tarea-dentro-de-otra) |
| `steps` | Los pasos, en orden |

Cada paso usa un **módulo**, que es el que sabe hacer algo: `package` se ocupa de los paquetes, `copy` envía archivos, `run` ejecuta un comando. Míralos todos, con ejemplos, en [Módulos incluidos](builtin.md).

La mayoría de los módulos pregunta cómo debe **estar** algo, y no qué hacer. Con `state: installed`, capiops mira el servidor e instala el paquete solo si falta. Por eso puedes ejecutar la misma tarea otra vez sin miedo.

Los pasos se ejecutan en orden. Si uno falla, ese servidor se detiene ahí y los demás siguen. En él solo se ejecutan todavía los pasos con [`always`](#always).

### El orden dentro de un paso

Escribe todos los pasos en este orden, para que se parezcan entre sí:

1. `name`: lo que ves mientras se ejecuta el paso. Los otros pasos también usan ese nombre para referirse a él.
2. El módulo, con sus opciones.
3. El resto, como `if` y `for`, que [deciden si el paso se ejecuta](#decidir-qué-se-ejecuta), y `save_as`, que guarda su resultado.

Solo el módulo es obligatorio. Otro orden también funciona, y un paso sin nombre muestra su comando o su ruta.

Las opciones pueden ir en varias líneas o en una sola, dentro de `{ }`. Estos dos pasos son iguales:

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

### Los archivos de `tasks/`

Un archivo puede tener tantas tareas como quieras, y cada una empieza con `- name:`. El nombre del archivo no importa, y puedes repartir los archivos en carpetas, como en `tasks/web/nginx.yaml`.

Si varios proyectos usan las mismas tareas, puedes tenerlas [en otra carpeta](#tareas-de-otras-carpetas).

## Mirar antes de aplicar

```bash
cops run site --check
```

Este comando muestra qué cambiaría en cada servidor, sin cambiar nada. De un script muestra solo el texto, porque no hay forma de adivinar lo que va a hacer.

Las pruebas de [`if`](#if) sí se ejecutan con `--check`. Por eso, nunca pongas en ellas un comando que cambie algo.

## Entender el resultado

| Ves | Significa |
|---|---|
| `✓ ok` | Ya estaba como pediste |
| `● changed` | Se cambió ahora |
| `● ran` | El script terminó bien. Solo el script sabe si algo cambió |
| `- skipped` | El paso se saltó: no se cumplió la condición, o el paso del que depende no cambió nada |
| `✗ failed` | Algo salió mal. La salida está justo debajo |

Con varios servidores, cada uno aparece entero cuando termina.

En un pipe o en un archivo, el resultado es texto simple, sin colores, marcos ni símbolos. Cada línea empieza con el nombre del servidor y sigue con el resultado, así que es fácil buscar:

```bash
cops run site | grep failed
cops execution show 12 | grep web1
cops execution list | grep failed
```

Para obtener JSON u otro formato, mira [En la terminal](../interfaces/terminal.md).

### Ver más

| Escribe | También ves |
|---|---|
| `cops run site -v` | La salida de cada paso |
| `cops run site -vv` | Lo que pasa por detrás: el comando `ssh`, cuánto tardó la conexión y cada comando que se ejecutó en el servidor, con su resultado |

Cuando un servidor no responda, prueba primero `-vv`, porque muestra todo lo que dijo `ssh`. También funciona con `cops exec`.

Lo que muestra `-vv` no se guarda en el historial. Las contraseñas de la caja fuerte aparecen como `***` y, en un script, ves el lugar de cada valor (`${_capiops_1}`) en vez del valor.

### Solo donde falló

Después de corregir el problema, ejecuta la tarea otra vez solo en los servidores donde no llegó al final:

```bash
cops run site --failed
```

Son los servidores donde falló, los que alguien detuvo (`stopped`) y los que no llegaron a ejecutarse por eso (`not run`).

- Si esa vez usaste `--var`, da las variables de nuevo, porque no se repiten.
- Para ver antes qué cambiaría en esos servidores, usa `--failed --check`.
- Lo que cuenta es la última ejecución que terminó, sin las de `--check`.
- Si llegó al final en todos los servidores, no se ejecuta nada. capiops lo dice, y no es un error. Con `-o json`, la respuesta es `null`.
- Si uno de los servidores ya no está en `hosts.yaml`, o si la última ejecución se detuvo sin avisar, no se ejecuta nada y aparece un error. Di dónde ejecutarla con `--on`.

En la interfaz web, abre la ejecución y haz clic en **Run again where it failed** (ejecutar otra vez donde falló) o **where it stopped** (donde se detuvo). Vale para la ejecución que abriste, aunque la tarea se haya ejecutado otra vez después. Ves la lista de servidores, y puedes cambiarla, antes de que se ejecute nada.

Para encontrar las ejecuciones que fallaron, usa este comando. Sin el nombre de la tarea, muestra las de todas:

```bash
cops execution list site --failed
```

Aparecen las que fallaron en algún servidor y las que se detuvieron sin avisar, como cuando el servidor de capiops se reinicia a la mitad. Una ejecución que alguien detuvo, con `Ctrl+C` por ejemplo, no cuenta como fallo.

## Empezar desde una plantilla

Para las tareas más comunes no hace falta empezar de cero. Mira las plantillas:

```bash
cops template list
```

Después, crea tu tarea. Aquí, `shop` es el nombre de la tarea nueva y `nginx` es la plantilla:

```bash
cops task create shop --from nginx
```

Tu editor se abre con una copia de la plantilla. Lo que normalmente vas a cambiar está en `vars`, al principio del archivo. Las plantillas no dicen dónde se ejecutan, así que escribe también el `hosts`, o usa `--on` al ejecutar la tarea.

Cuando cierras el editor, la tarea se guarda, aunque no hayas cambiado nada. Para cancelar, haz que el editor termine con un error: en Neovim, `:cq`.

| Plantilla | Qué hace |
|---|---|
| `nginx` | Instala nginx y pone un sitio en él |
| `docker` | Instala Docker y Docker Compose, desde el repositorio de Docker |
| `user` | Crea una persona que entra con una clave SSH |
| `updates` | Actualiza los paquetes y dice si hace falta reiniciar |
| `backup` | Guarda una copia comprimida de algunas carpetas, cada noche |

La copia es tuya, y una versión nueva de capiops no la cambia. Sin `--from`, la tarea empieza casi vacía.

### Las tuyas

Cualquier archivo de tareas en `templates/` es una plantilla, y el nombre del archivo es el nombre de la plantilla. Cuando la usas, solo cambia el nombre de su primera tarea.

Si tu plantilla se llama igual que una de capiops, se usa la tuya. Así puedes partir de la que ya existe y cambiar lo que quieras:

```bash
cops template show nginx > templates/nginx.yaml
```

Una plantilla se **copia** en cada proyecto. Para tener una tarea en un solo lugar y usarla en muchos proyectos, mira [Tareas de otras carpetas](#tareas-de-otras-carpetas).

## Variables

Una variable es un nombre para un valor que se repite o que puede cambiar. Escribe el valor en `vars` y úsalo con `${{ }}`:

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

Funciona igual en todas partes, también dentro de `run` y de `if`. Lo que va antes del punto dice de dónde sale el valor:

| Escribes | De dónde viene |
|---|---|
| `${{ port }}` | De ti: del `vars` de la tarea, de un [`for`](#for) o de las [variables del servidor](../projects/hosts.md#variables) |
| `${{ host.name }}` | Del servidor: mira [Sobre el servidor](#sobre-el-servidor) |
| `${{ vault.db_password }}` | De la [caja fuerte](#usar-una-contraseña) |
| `${{ saved.kernel }}` | De otro paso, que lo guardó con [`save_as`](#save_as) |
| `$port`, `${port}`, `$(date)` | Del shell. capiops no los toca |

Por eso no puedes usar `host`, `saved` ni `vault` como nombre de una variable tuya.

Para cambiar un valor solo esta vez, usa `--var`, como en `cops run example-variables --var folder=/srv`.

Algunas reglas evitan sorpresas:

- Dentro de `{ }`, pon la variable entre comillas: `{ to: "${{ dir }}/x" }`. Sin ellas, YAML se confunde con las llaves.
- En un script, un valor es siempre una sola pieza, con comillas o sin ellas, y nunca se convierte en un comando, tenga lo que tenga dentro. Para usar varias piezas, usa `for`.
- Si escribes `$port` en un script y `port` es una variable de capiops, la tarea se rechaza antes de conectar y el mensaje dice qué escribir, en lugar de usar un valor vacío.
- `$HOME` y `${HOME}` se quedan como están. Así puedes pegar un script o un `.env` en `content` sin cambiar nada.
- Un valor de `vars` no puede usar otra variable, solo una contraseña de la caja fuerte. Júntalas en el paso: `${{ dir }}/${{ name }}`.
- capiops no hace cálculos: hazlos en `run`. En uno como `$((${{ port }} + 1))`, solo se acepta un número entero.
- Para escribir un `${{` literal, como en un archivo de GitHub Actions, usa `$${{`.

### Sobre el servidor

Estas variables ya están listas para usar en cualquier tarea:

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

De `os` en adelante, los valores se leen del servidor al principio de cada ejecución, también con `--check`. Para ver los de la última vez sin conectar, usa `cops host show web1`.

### Usar una contraseña

Nunca escribas una contraseña en la tarea. Guárdala en la [caja fuerte](../projects/vault.md), que está cifrada:

```bash
cops vault set db_password
```

Después, usa su nombre:

```yaml
# tasks/example-password.yaml
- name: example-password
  hosts: web
  sudo: true
  steps:
    - name: settings of the app
      file:
        path: /etc/app.conf
        content: "password=${{ vault.db_password }}\n"
        mode: "0600"
        state: present
```

Una contraseña se tiene que usar tal cual, sin las [funciones](#cambiar-un-valor) que cambian un valor. Si se modificara, capiops no podría reconocerla para ocultarla en la salida.

## Decidir qué se ejecuta

| Quiero | Escribo |
|---|---|
| Ejecutar un paso solo si una prueba sale bien | [`if`](#if) |
| Ejecutarlo solo si otro paso cambió algo | [`if_changed`](#if_changed) |
| Repetirlo para cada elemento de una lista | [`for`](#for) |
| Usar más tarde la salida de un comando | [`save_as`](#save_as) |
| Hacer un paso en mi propio ordenador | [`here`](#here) |
| Ejecutarlo aunque haya fallado un paso anterior | [`always`](#always) |
| Detenerlo si tarda demasiado | [`time_limit`](#time_limit) |

Todos van debajo del módulo, y un paso puede tener más de uno.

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

`if` es una prueba del shell, como en un script. Si el comando termina bien, el paso se ejecuta. Si no, el paso aparece como **skipped** (saltado) y la tarea sigue.

Para preguntar si existe un programa, usa `command -v name`.

Una prueba con un error no cuenta como un "no". Si el comando no existe (`tets -f x`), el paso falla y ese servidor se detiene ahí. Si la variable no existe, capiops rechaza la tarea antes de conectar.

### if_changed

Úsalo para lo que solo debe pasar después de un cambio, como recargar un servicio cuando su configuración es nueva:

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

Escribe el `name` de un paso anterior. También puede ser una lista, como `[config, certificate]`: en ese caso basta con que uno de ellos haya cambiado. Un paso con `run` cuenta como cambio siempre que se ejecuta.

**Si algo falla a la mitad, la recarga no se pierde.** Imagina que `config` cambia y `nginx -t` falla. Corriges el archivo y ejecutas otra vez. Aunque esta vez `config` no tenga nada que cambiar, la recarga se hace, con el mensaje "pending from an earlier run" (pendiente de una ejecución anterior).

capiops guarda lo que está pendiente en la base de datos del proyecto, en este ordenador. Otra copia del proyecto no lo sabe.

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

Antes de `in` va un nombre que eliges tú y, después, la lista. La lista puede ser:

- Una lista corta, escrita ahí mismo entre `[ ]`.
- El nombre de una variable, sin `${{ }}`, como `people` o `app.ports`. Si los elementos tienen campos, así se lee mejor.
- Lo que guardó un paso, como `saved.users`.

Si el valor es un texto, y no una lista, va línea por línea. El `if` del paso se prueba de nuevo para cada elemento, y el paso se detiene en el primero que falla.

### save_as

Guarda la salida de un paso, para que los siguientes puedan usarla con `saved.` y el nombre que le diste:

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

Con `read_only: true`, prometes que el script solo mira y no cambia nada. Entonces `--check` también lo ejecuta, y puede mostrar los pasos que necesitan el valor. Sin eso, esos pasos aparecen como "needs kernel, which is only known when applying" (necesita kernel, que solo se sabe al aplicar).

- Funciona con `run`, con [`http`](builtin.md#http), con [`task`](#qué-entra-y-qué-sale) y con un módulo que [devuelve algo](modules.md#devolver-algo). De `run` guarda lo que escribe el comando, sin los mensajes de error.
- El valor es solo para ese servidor y esa ejecución. Si el paso se salta, el valor queda vacío.
- El valor no se muestra en la pantalla ni se guarda en el historial, porque puede ser una contraseña. Pero, si después usas `echo` con él, sí aparece.
- Si el valor es JSON, puedes [tomar solo una parte](#usar-parte-de-un-valor).
- Por seguridad, un `${{ vault.x }}` que venga dentro del valor no abre la caja fuerte, y el valor no puede elegir qué archivo de tu ordenador se envía.

### here

Hace el paso en el ordenador donde se ejecuta capiops, y no en el servidor. Úsalo para compilar un programa antes de enviarlo, probar una dirección desde fuera o avisar a tu equipo:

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

| Escribes | Qué hace |
|---|---|
| `here: true` | Hace el paso para cada servidor, con las variables de ese servidor. Pueden ir varios a la vez |
| `here: once` | Lo hace una sola vez, cuando llega el primer servidor, con las variables de ese servidor. Los demás esperan y reciben el mismo resultado. Si falla, falla para todos |

- El `if` del paso también se prueba en tu ordenador.
- Funciona con `run`, `http` y `wait`. Nunca usa sudo, y `run` empieza en la carpeta del proyecto.
- Una contraseña que solo se usa en un paso así nunca va al servidor.

#### La tarea entera

Con `hosts: here`, toda la tarea se hace en ese ordenador, sin ningún servidor y sin SSH:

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

Aquí funcionan todos los módulos, también los del proyecto, y `sudo: true`. `run` empieza en la carpeta del proyecto. Para un solo comando, usa `cops exec here -- uptime`.

- `all` nunca incluye este ordenador.
- Si el proyecto ya tiene un servidor o un grupo llamado `here`, se usa ese.
- En un [servidor de capiops](../server/server.md), "este ordenador" es el propio servidor de capiops. Allí viene desactivado, hasta que quien lo cuida use `cops config edit run_here true`.

### always

Cuando un paso falla, el resto de la tarea no se ejecuta. Un paso con `always: true` se ejecuta de todos modos, y eso sirve para volver a poner en su sitio algo que se quitó:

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

La tarea sigue contando como fallida, con el motivo del primer fallo. Cuando nada falla, este paso es como cualquier otro y se ejecuta en su lugar del orden.

- No se ejecuta si se pierde la conexión o si detienes la ejecución, porque entonces ya nada más llega al servidor.
- Si necesita un valor de un paso que no se ejecutó, falla y dice cuál.
- Con `for`, un elemento que falla no detiene los siguientes.
- En una tarea llamada por otra, se ejecuta solo si esa tarea había empezado.

### time_limit

Un comando atascado dejaría la tarea esperando para siempre. Con `time_limit` dices cuánto puede tardar el paso:

```yaml
# tasks/example-time-limit.yaml
- name: example-time-limit
  hosts: web
  steps:
    - name: update the database
      run: /opt/app/migrate.sh
      time_limit: 10m
```

Escribe un número y su unidad: `30s`, `10m`, `2h`, o juntos, como `1h30m`. Sin esta opción, el paso no tiene límite.

Cuando se acaba el tiempo, capiops pide que se detenga todo lo que el paso puso en marcha y, 5 segundos después, termina a la fuerza lo que siga ahí. El paso falla en ese servidor, con este mensaje, y lo demás es como en cualquier otro fallo: solo se ejecutan todavía los pasos con [`always`](#always).

```
it did not end in 10m, the time_limit of this step, and was stopped
```

El tiempo cuenta para todo lo que hace el paso:

| En un paso con | El tiempo es para |
|---|---|
| `if` | La prueba y el paso |
| `for` | Todos los elementos juntos. Los que falten no se ejecutan |
| `task` | Todos los pasos de esa tarea juntos. Los que tienen `always` se ejecutan de todos modos, y disponen del mismo tiempo una vez más |

- Funciona con todos los módulos, y también con `here` y con `--check`.
- No lo confundas con el `timeout` de [`http`](builtin.md#http) y de [`wait`](builtin.md#wait), que es una opción de esos módulos, en segundos.
- Con `package`, dale tiempo de sobra. Parar una instalación a medias puede dejar rotos los paquetes del servidor.
- Lo que el paso solo le pidió a otro programa no se detiene, como un servicio que systemd está arrancando o un contenedor de Docker.

## Probar primero en un servidor

Si una tarea tiene un error y va a todos los servidores juntos, todos se rompen juntos. Con `batches` (tandas), unos pocos servidores van primero:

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

Si un servidor falla, las tandas siguientes no empiezan. Esos servidores se quedan como estaban, y el resultado muestra `not run` (no ejecutado). Los servidores de la misma tanda siguen hasta el final.

Termina la tarea con un paso que demuestre que todo funciona, como `wait` o `http`, porque un servicio puede arrancar y aun así no responder.

| Escribes | Qué hace |
|---|---|
| `batches: [1, all]` | Un servidor, y después todos los demás |
| `batches: 2` | De dos en dos, hasta el final. Mientras tanto, los demás siguen respondiendo |
| `batches: [1, 5, 20]` | Uno, después cinco, y después de veinte en veinte |

Los servidores siguen el orden de `hosts:`, y los de un grupo van por orden de nombre. Para elegir cuál es el primero, escríbelo antes: `hosts: [web-test, web]`.

Con `--check` van todos juntos, porque nada cambia. Si la tarea [llama a otra](#una-tarea-dentro-de-otra), solo cuenta el `batches` de la que ejecutas tú.

## Una tarea dentro de otra

Cuando repites los mismos pasos en varias tareas, ponlos en una tarea aparte y úsala como un paso, con `task`:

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

Las tareas pueden estar en el mismo archivo o en archivos distintos, porque capiops las encuentra por el nombre. En la pantalla, los pasos de la tarea de dentro aparecen después del nombre del paso que la usa: `nginx › install`.

- `for`, `if` e `if_changed` funcionan como en cualquier otro paso. Otro paso también puede depender de ella, por el nombre del paso: `if_changed: nginx`.
- Se ejecuta en el servidor donde se está ejecutando la tarea que la llamó. Su propio `hosts` solo cuenta cuando la ejecutas sola.
- Si necesita `sudo: true`, la tarea que ejecutas tú también debe tenerlo.
- Puedes ejecutarla sola, como en `cops run "install nginx" --on web1`. Las comillas son por el espacio del nombre.

### Qué entra y qué sale

Una tarea no ve las variables de la que la llamó. Por eso, sus primeras líneas muestran todo lo que necesita, y funciona igual en cualquier lugar donde la uses.

| | Cómo |
|---|---|
| Entra | El paso da los valores en `vars`. Solo puede dar nombres que la tarea tenga en su propio `vars` |
| Sale | La tarea dice en `returns` lo que devuelve. El paso lo guarda con `save_as`, y tomas cada valor con un punto: `${{ saved.nginx.version }}` |

Si falta un valor, o si un nombre no existe, recibes un error antes de que capiops se conecte a ningún servidor.

- Hay dos cosas que no hace falta dar, porque toda tarea las ve: las variables del servidor, de `hosts.yaml`, y la [caja fuerte](../projects/vault.md).
- Lo que la tarea guarda con `save_as` solo se ve dentro de ella, salvo que esté en `returns`. Ahí no puede haber una contraseña: usa `${{ vault.name }}` donde la necesites.
- La tarea que ejecutas tú también puede pedir un valor. Con `title:` vacío en su `vars`, tienes que usar `cops run` con `--var title=Capivara`.
- `--var` es para la tarea que ejecutas tú, y no para las que ella llama. Pero, si tiene el nombre de una variable del servidor, vale para todas.

## Hacer más con un valor

### Cambiar un valor

Para cambiar un valor antes de usarlo, escribe `|` y una función. Puedes poner una después de otra, y funcionan en cualquier `${{ }}`, también en `run` y en `if`:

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

| Función | Qué sale |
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

Si una función trabaja con listas y le das un texto, cada línea es un elemento, como en `for`.

Estas son todas las funciones. Para cualquier otra cosa, usa un comando en `run` y guarda el resultado con [`save_as`](#save_as).

<a name="valores-con-otros-dentro"></a>

### Usar parte de un valor

Una variable puede ser una lista, o un grupo de campos. Lo que guardó un paso también puede serlo, si es JSON. Para tomar lo que hay dentro, usa un punto por cada nivel:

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
| Un elemento de una lista, por su posición, desde 0 | `${{ saved.release.assets.0.name }}` |
| Todo, como JSON | `${{ saved.release.author }}` |

Puedes usar la salida de cualquier comando que escriba JSON, como `docker inspect`, `ip -json address` o `lsblk --json`.

- Para elegir un elemento por lo que tiene, y no por su posición, usa `for` con `if`, como en el ejemplo.
- Si el campo no existe, recibes un error, y el mensaje dice cuáles hay.
- Un script no puede recibir un valor de más de 64 KB. Dale solo la parte que necesita.
- Un número se queda como lo escribiste: `1.10` no se convierte en `1.1`.

### Repetir y elegir dentro de un archivo

También puedes usar `for` e `if` en el texto de un archivo, para repetir una parte o dejarla fuera. Funciona en el `content` de [file](builtin.md#file) y en un archivo enviado por [copy](builtin.md#copy) con `vars: true`:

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
| Saber si una lista tiene un elemento, o si un texto contiene otro | `"web" in host.groups` |
| Unir condiciones | `and`, `or`, `not` |
| Más de dos caminos | `${{ else if port > 80 }}` |

- Pon entre comillas un texto que comparas: `env == "production"`. Sin ellas, es el nombre de una variable.
- Una variable sola cuenta como un "sí", salvo que esté vacía o sea `false`. Si un elemento no tiene el campo, está vacío.
- Un `for` o un `if` solo en su línea no deja una línea vacía en el archivo.

No confundas este `if` con el [`if`](#if) de un paso, que es una prueba del shell en el servidor. Este lo resuelve capiops, antes de enviar el archivo.

## Tareas de otras carpetas

Para usar las mismas tareas en varios proyectos, guárdalas en una carpeta y añádela a `task_dirs`, en `config.yaml`:

```yaml
# config.yaml
task_dirs:
  - ~/shared/tasks       # in your home
  - /srv/team/tasks
  - ../other-project/tasks   # from the directory of this project
```

Añade solo carpetas en las que confíes, porque una tarea puede ejecutar cualquier comando en tus servidores y, con `here`, en tu ordenador.

Ejecutas y usas estas tareas por el nombre, como las demás. `cops task list` muestra dónde está cada una. `cops lint` también las revisa, y avisa cuando una carpeta no existe.

- Las carpetas que hay dentro también cuentan, menos las que empiezan con un punto.
- Si dos tareas tienen el mismo nombre, capiops no elige una. Dice dónde están, para que cambies uno de los nombres.
- Los archivos que envía `copy` salen del `files/` que está al lado de la carpeta de la tarea. Para una tarea de `~/shared/tasks`, es `~/shared/files`.
- Los servidores, la caja fuerte y los módulos son siempre los de este proyecto.

## Crear tu propio módulo

Si ningún módulo hace lo que necesitas, mira primero si hay uno [oficial](official.md) para instalar. Si no lo hay, puedes [escribir el tuyo](modules.md), en cualquier lenguaje.
