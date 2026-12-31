# Servidores

La forma fácil es **Add a host** (añadir un servidor), en el [panel web](../interfaces/web.md), o aquí:

```bash
cops host create web1 192.0.2.10 --user root --group web
```

Muestra la identidad del servidor, para que la confirmes, lo escribe en `hosts.yaml`, en la carpeta del proyecto, y prueba la conexión. La prueba deja el servidor listo, así que los próximos comandos ya son rápidos. Para que no pregunte, añade `--yes`: confía en la identidad que muestre el servidor, sin que nadie la compare, así que déjalo para un servidor que acabas de crear o una red en la que confías. Si ya conoces la identidad, `--trust FINGERPRINT` la compara por ti. Si el servidor está apagado ahora, añade `--no-check`. Si entras con contraseña, añade `--ask-password`: va cifrada a la [caja fuerte](vault.md). También puedes escribir el archivo tú mismo, y luego confirmar cada servidor con `cops host trust NAME`:

```yaml
# hosts.yaml
hosts:
  web1:
    address: 192.0.2.10
    user: root
```

El nombre (`web1`) lo eliges tú, y es el que aparece en la pantalla.

## Si ya usas ~/.ssh/config

Escribe solo el nombre. La dirección, el usuario y la clave salen de allí:

```yaml
# hosts.yaml
hosts:
  vps:
  db:
```

## Opciones de un servidor

| Opción | Para qué |
|---|---|
| `address` | IP o dominio. Sin ella, se usa el nombre |
| `user` | Usuario de SSH |
| `port` | Puerto, si no es el 22 |
| `key` | Archivo de la clave, relativo al proyecto, o `~/.ssh/my_key` |
| `groups` | Grupos a los que pertenece |
| `vars` | Variables solo de este servidor |
| `password`, `key_password`, `sudo_password` | Contraseñas, siempre [de la caja fuerte](vault.md) |

## Grupos

Sirven para dar órdenes a varios servidores a la vez y no repetir opciones:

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

Donde se pide un servidor, también vale un grupo, una lista o `all`:

```bash
cops exec web -- uptime
cops exec web1,db -- uptime
cops exec all -- uptime
```

La respuesta sale debajo del nombre del servidor, con el resultado y el tiempo al final. Con más de un servidor, una respuesta de una línea sale al lado del nombre, para que las compares. En una tubería o en un archivo, cada línea empieza con el nombre: `cops exec all -- cat /etc/os-release | grep web1`.

Un servidor puede estar en varios grupos, y el grupo no hace falta crearlo antes: escribe un nombre en `groups` y ya existe. Por eso también sirven de **etiquetas** (tags), como `production`, `brazil` o `customer-a`:

```yaml
# hosts.yaml
hosts:
  web1: { address: 192.0.2.10, groups: [web, production] }
  web2: { address: 192.0.2.11, groups: [web, test] }
  db1: { address: 192.0.2.20, groups: [db, production] }
```

Con una coma, vale para quien está en **cualquiera** de ellos. Con `+`, solo para quien está en **todos**:

```bash
cops exec web,production -- uptime   # web1, web2 and db1
cops exec web+production -- uptime   # only web1
cops run site --on web+production
```

El `hosts:` de una tarea también acepta el `+`.

## Más archivos

Un `hosts.yaml` basta para la mayoría de los proyectos. Cuando se hace largo, también puede haber una carpeta `hosts/`, con tantos archivos como quieras:

```
hosts.yaml            # what you write: defaults, groups and hosts
hosts/
  customers.yaml      # more hosts, if you want to separate them
  k3s-01.yaml         # one that a task created
```

- Cada uno se escribe como `hosts.yaml`, pero solo con `hosts:`. Lo que vale para muchos servidores, como `defaults`, `vars` y `groups`, está solo en `hosts.yaml`, así que siempre sabes dónde buscar.
- capiops los junta todos. Un servidor en dos archivos es un error, y dice cuáles son: ninguno gana en silencio.
- `cops host show NAME` dice en qué archivo está un servidor, y `cops host edit NAME` lo abre.
- El paso [`host`](../tasks/builtin.md#host) de una tarea escribe aquí los servidores que crea, cada uno en su archivo.

Para tener los mismos servidores en muchos proyectos, `host_dirs` tiene más carpetas, como `task_dirs` hace con las tareas:

```yaml
# config.yaml
host_dirs:
  - ~/shared/hosts
```

La `key` de un servidor suyo se busca al lado de la carpeta: aquí, en `~/shared`. Si una de las carpetas no está, no se ejecuta nada, porque `all` serían menos servidores de los que piensas.

## Variables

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

Si la misma variable está en más de un lugar, gana la más específica, en este orden:

`everyone` → `group` → `host` → `task` → `--var port=9090`

- El nombre usa letras minúsculas, números y `_`.
- `host`, `saved` y `vault` no pueden ser nombres tuyos: son la primera palabra de [lo que viene de otros lugares](../tasks/tasks.md#variables).
- Para ver qué tiene un servidor, con lo que leyó de él la última ejecución: `cops host show web1`.
- Cómo usar una variable está en [Tareas](../tasks/tasks.md#variables).

## Entrar en un servidor

```bash
cops ssh web1
```

Usa la dirección, el usuario, la clave y la contraseña que el proyecto ya tiene. No hay nada que escribir en `~/.ssh/config`. Si necesita la [caja fuerte](vault.md), pide la contraseña maestra, y la recuerda durante 15 minutos desde el último uso.

Solo entra. Para ejecutar un comando, usa `cops exec web1 -- df -h`.

Lo que va después de `--` llega a `ssh` tal cual, por ejemplo para abrir aquí un puerto del servidor o iniciar un programa que necesita la terminal:

```bash
cops ssh db -- -L 5432:localhost:5432
cops ssh web1 -- -t htop
```

Fuera de la carpeta del proyecto, di cuál es: `cops ssh web1 --project shop`.

En el [navegador](../interfaces/web.md#una-terminal-en-el-navegador), es el botón **Open terminal** (abrir terminal), en la página del servidor.

## La primera conexión

`run` y `exec` solo se conectan a servidores que tu ordenador ya conoce: los de tu `ssh`, y los que confirmaste al añadirlos. Para uno que escribiste en el archivo, entra una vez y confirma su identidad:

```bash
cops ssh web1
```

Después de eso, se conectan solos.
