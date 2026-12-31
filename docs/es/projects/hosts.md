# Servidores

Aquí le dices a capiops de qué servidores va a cuidar. Están en un archivo del proyecto, `hosts.yaml`, y puedes añadir cada uno desde la terminal, en el navegador o a mano. En los comandos y en los archivos, un servidor se llama `host`.

## Añadir un servidor

En la carpeta del proyecto, elige un nombre para el servidor e indica su dirección:

```bash
cops host create web1 192.0.2.10 --user root --group web
```

El nombre (`web1`) es el que aparece en la pantalla y el que usas en los demás comandos. El grupo es opcional, y ayuda cuando tienes [varios servidores](#grupos).

La primera vez, capiops muestra la identidad del servidor y pregunta si es tuyo. La identidad es un código que solo tiene ese servidor, y sirve para saber que no es otra máquina la que responde en su lugar. Para compararla, abre la consola del servidor, en el panel de tu proveedor, y ejecuta `ssh-keygen -lf /etc/ssh/ssh_host_ed25519_key.pub`.

Cuando la confirmas, capiops escribe el servidor en `hosts.yaml` y prueba la conexión. La prueba también deja el servidor preparado, así que los próximos comandos son más rápidos. Si la prueba falla, el servidor sigue en el archivo, y puedes intentarlo otra vez con `cops exec web1 -- uptime`.

Si prefieres hacer clic, usa **Add a host** (añadir un servidor) en el [panel web](../interfaces/web.md).

Algunos servidores necesitan una opción más en el comando:

| Cuando | Añade |
|---|---|
| Entras con contraseña, y no con una clave SSH | `--ask-password`. capiops te la pide y la guarda cifrada en la [caja fuerte](vault.md) |
| `sudo` pide contraseña en ese servidor | `--ask-sudo-password`. Esta también va a la caja fuerte |
| SSH no está en el puerto 22 | `--port 2222` |
| El servidor está apagado ahora | `--no-check`. Se añade sin probarlo, y [confirmas su identidad](#la-primera-conexión) después |
| Ya sabes cuál es la identidad | `--trust FINGERPRINT`. capiops la compara por ti |
| No quieres que pregunte | `--yes` |

**Cuidado con `--yes`:** confía en la identidad que muestre el servidor, sin que nadie la compare. Úsalo solo con un servidor que acabas de crear o en una red en la que confías.

## Escribir el archivo a mano

También puedes abrir `hosts.yaml` y escribir el servidor allí:

```yaml
# hosts.yaml
hosts:
  web1:
    address: 192.0.2.10
    user: root
```

### La primera conexión

Los comandos `run` y `exec` solo se conectan a servidores que tu ordenador ya conoce: los que has usado con `ssh` y los que confirmaste al añadirlos. Por eso, cuando escribes un servidor en el archivo, tienes que confirmar su identidad una vez:

```bash
cops host trust web1
```

Después de eso, los comandos se conectan sin preguntar. También puedes entrar con `cops ssh web1` y confirmarla allí.

### Si ya usas ~/.ssh/config

Escribe solo el nombre que el servidor tiene allí. La dirección, el usuario y la clave salen de ese archivo:

```yaml
# hosts.yaml
hosts:
  vps:
  db:
```

### Opciones de un servidor

| Opción | Qué es |
|---|---|
| `address` | IP o dominio. Sin esta opción, capiops usa el nombre |
| `user` | Usuario de SSH |
| `port` | Puerto de SSH, si no es el 22 |
| `key` | Archivo de la clave SSH: una ruta dentro del proyecto, o una como `~/.ssh/my_key` |
| `groups` | Grupos en los que está el servidor |
| `vars` | [Variables](#variables) solo de este servidor |
| `password`, `key_password`, `sudo_password` | Contraseñas, que siempre [salen de la caja fuerte](vault.md#contraseñas-para-entrar-en-los-servidores) |

## Entrar en un servidor

```bash
cops ssh web1
```

Esto abre una terminal en el servidor, con la dirección, el usuario, la clave y la contraseña que ya están en el proyecto. No tienes que escribir nada en `~/.ssh/config`. Si la contraseña está en la [caja fuerte](vault.md), capiops puede pedirte antes la contraseña maestra, y luego la recuerda durante 15 minutos después del último uso.

Para ejecutar un comando sin entrar, usa `cops exec web1 -- df -h`.

También puedes pasar opciones al propio `ssh`, después de `--`. El primer ejemplo abre el puerto de una base de datos en tu ordenador, y el segundo inicia un programa que necesita una terminal:

```bash
cops ssh db -- -L 5432:localhost:5432
cops ssh web1 -- -t htop
```

Si estás fuera de la carpeta del proyecto, indica su nombre: `cops ssh web1 --project shop`. En el [navegador](../interfaces/web.md#una-terminal-en-el-navegador), usa el botón **Open terminal** (abrir terminal), en la página del servidor.

## Grupos

Con un grupo puedes ejecutar algo en varios servidores a la vez, y escribir una sola vez las opciones que tienen en común:

```yaml
# hosts.yaml
defaults:                    # for every host
  user: admin

groups:
  web:
    port: 2222               # for the ones in the group
    vars: { port: 80 }

hosts:
  web1: { address: 192.0.2.10, groups: [web] }
  web2: { address: 192.0.2.11, groups: [web] }
  db: { address: 192.0.2.20, user: root }
```

Donde un comando pide un servidor, puedes usar un grupo, una lista o `all` (todos):

```bash
cops exec web -- uptime
cops exec web1,db -- uptime
cops exec all -- uptime
```

Cada respuesta aparece debajo del nombre del servidor, con el resultado y el tiempo al final. Cuando hay varios servidores y la respuesta tiene una sola línea, aparece al lado del nombre, y así es fácil compararlas.

Cuando envías la salida a otro programa o a un archivo, cada línea empieza con el nombre del servidor. Así puedes filtrarla: `cops exec all -- cat /etc/os-release | grep web1`.

### Grupos como etiquetas

Un servidor puede estar en varios grupos, y no hace falta crear el grupo antes: escribe su nombre en `groups` y ya existe. Por eso, los grupos también sirven de etiquetas (tags), como `production`, `brazil` o `customer-a`:

```yaml
# hosts.yaml
hosts:
  web1: { address: 192.0.2.10, groups: [web, production] }
  web2: { address: 192.0.2.11, groups: [web, test] }
  db1: { address: 192.0.2.20, groups: [db, production] }
```

Usa una coma para los servidores que están en **cualquiera** de los grupos, y `+` para los que están en **todos** ellos:

```bash
cops exec web,production -- uptime   # web1, web2 and db1
cops exec web+production -- uptime   # only web1
cops run site --on web+production
```

El `+` también funciona en el `hosts:` de una tarea.

## Variables

Una variable guarda un valor que cambia de un servidor a otro, como un puerto o un dominio, para que la misma tarea sirva en todos. Puedes definirla para todos los servidores, para un grupo o para un solo servidor:

```yaml
# hosts.yaml
vars: { domain: example.com }      # of every host

groups:
  web:
    vars: { port: 80 }             # of the group

hosts:
  web1:
    address: 192.0.2.10
    groups: [web]
    vars: { port: 8080 }           # of this one only
```

Para usar una variable en una tarea, mira [Tareas](../tasks/tasks.md#variables). Para ver las variables de un servidor, y lo que leyó de él la última ejecución, usa `cops host show web1`.

Si la misma variable está en más de un lugar, vale el valor más específico. En este orden, cada uno reemplaza al anterior:

`everyone` → `group` → `host` → `task` → `--var port=9090`

En el nombre de una variable, usa letras minúsculas, números y `_`. Los nombres `host`, `saved` y `vault` ya están ocupados, porque capiops los usa para los [valores que vienen de otros lugares](../tasks/tasks.md#variables).

## Más archivos

Un `hosts.yaml` basta para la mayoría de los proyectos. Si el tuyo se hace demasiado largo, crea una carpeta `hosts/` a su lado y separa los servidores en tantos archivos como quieras:

```
hosts.yaml            # what you write: defaults, groups and hosts
hosts/
  customers.yaml      # more hosts, if you want to separate them
  k3s-01.yaml         # one that a task created
```

capiops los lee todos juntos. Estos archivos se escriben como `hosts.yaml`, con dos reglas:

- Solo tienen `hosts:`. Lo que vale para muchos servidores (`defaults`, `vars` y `groups`) se queda en `hosts.yaml`, y así siempre sabes dónde buscar.
- Cada servidor está en un solo archivo. Si está en dos, capiops se detiene y dice cuáles son, y tú lo quitas de uno de ellos.

Para saber en qué archivo está un servidor, usa `cops host show NAME`. Para abrir ese archivo en tu editor, usa `cops host edit NAME`.

Una tarea también puede crear servidores, con el paso [`host`](../tasks/builtin.md#host). Escribe cada uno en su propio archivo, en `hosts/`.

### Los mismos servidores en varios proyectos

Pon los archivos en una carpeta fuera de los proyectos e indica dónde está en el `config.yaml` de cada proyecto:

```yaml
# config.yaml
host_dirs:
  - ~/shared/hosts
```

Si estos servidores tienen una `key`, su ruta empieza en la carpeta de arriba: en este ejemplo, `~/shared`.

Si una de las carpetas no existe, no se ejecuta ninguna tarea ni comando. Sin ese cuidado, `all` dejaría servidores fuera, y podrías no darte cuenta.
