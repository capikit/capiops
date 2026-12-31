# Proyectos

Un proyecto es una carpeta con algunos servidores y lo que haces con ellos. La mayoría de las personas necesita solo uno. Crea otro cuando las cosas no deban mezclarse, como los servidores de cada cliente.

**Estás en el proyecto en cuya carpeta estás**, como con Git. Los comandos tratan de él:

```bash
cops init shop
cd shop
cops host create web1 192.0.2.10 --user root
cops exec all -- uptime
```

Para trabajar en otro, entra en su carpeta. Sin salir de donde estás, usa su nombre: `cops run site --project shop`. En cualquier otro lugar, un comando que necesita un proyecto se para y lo dice. Nunca adivina, para que una tarea no se ejecute en el lugar equivocado.

Lo que es de todos los proyectos funciona en cualquier carpeta: `status`, `ui`, `backup`, `restore`, y la contraseña maestra.

## Crea uno

| Quiero | Comando |
|---|---|
| Una carpeta nueva | `cops init shop` |
| La carpeta donde estoy | `cops init` |
| Un nombre que no es el de la carpeta | `cops init ~/work/shop/servers --name shop` |
| Uno que vino de Git | `cops init`, dentro de él. Sus archivos quedan como están. Las contraseñas no vienen con Git: guárdalas otra vez |

En el navegador, es **New project** (proyecto nuevo). Allí, si no eliges una carpeta, va a `~/.local/share/capiops/projects`.

Usa una carpeta solo para el proyecto: la [copia de seguridad](backup.md) se lleva todo lo que hay en ella.

## Dónde está cada cosa

`cops status` lo muestra, y también **Settings** (ajustes), en el navegador.

```
shop/                             a project, where you want
  hosts.yaml                      its servers
  hosts/                          more servers, if you want more files
  tasks/                          its tasks
  files/                          what the tasks send
  config.yaml                     its settings
  .capiops/                       its history and its passwords, encrypted

~/.local/share/capiops/           what is of all of them
  .capiops/                       the key that the master password opens
  projects/                       the list: a link to each project

~/.config/capiops/config.yaml     the settings of all projects
```

- **Para mover un proyecto**, mueve su carpeta y ejecuta `cops init` en el lugar nuevo. Si la carpeta ahora tiene otro nombre, añade `--name` con el que tenía.
- **Para quitar uno**, usa `cops project delete shop`. Sale de la lista, y no se borra ningún archivo: borra tú la carpeta si ya no la quieres, antes o después. Uno que se creó en el navegador sin elegir carpeta tiene sus archivos en `projects/`: borra `projects/shop` allí.
- **Para tener uno en Git**, usa `git init` dentro de él: `.capiops/` queda fuera por sí solo.

## La contraseña maestra

La eliges una vez, la primera vez que hay algo que proteger. capiops sugiere seis palabras, fáciles de teclear y difíciles de adivinar: úsalas, o usa cualquier contraseña tuya de 10 caracteres o más. Cuanto más larga, mejor.

- **Guárdala en un gestor de contraseñas.** capiops no la escribe en ningún lugar, así que nadie puede recuperarla por ti, y sin ella se pierden las contraseñas guardadas.
- **Para cambiarla:** `cops vault password`, o **Change password** (cambiar la contraseña) en la caja fuerte. Vale para todos los proyectos a la vez, y no tienes que volver a guardar nada.
- **Qué queda abierto, y cuánto tiempo,** está en [Caja fuerte](vault.md#cuánto-tiempo-queda-abierta).

Funciona como una caja fuerte con la llave dentro de otra caja fuerte. Cada proyecto tiene su propia clave, creada al azar. Esas claves están cerradas con una clave más, y solo esa última se cierra con tu contraseña. Por eso, cambiar la contraseña vuelve a cerrar una sola cosa, y no todo.

### Sin teclearla

Para scripts, una de estas variables abre todos los proyectos:

| Variable | Qué tiene |
|---|---|
| `CAPIOPS_MASTER_PASSWORD_FILE` | La ruta de un archivo con la contraseña, que solo tú puedes leer (`chmod 600`). Mejor esta |
| `CAPIOPS_MASTER_PASSWORD` | La contraseña |

[Un servidor](vault.md#en-un-servidor) no las necesita. Quien puede leer ese archivo, o las variables del programa, puede abrirlo todo. En tu propio ordenador, teclearla es más seguro.

## Otro lugar para lo que es de todos

`CAPIOPS_HOME=/srv/capiops` pone en esa carpeta lo que estaría en `~/.local/share/capiops` y en `~/.config/capiops`. La [imagen de Docker](../server/docker.md) lo hace, con `/data`. Dentro de una carpeta así, capiops la encuentra solo.

Sin ella, valen `XDG_DATA_HOME` y `XDG_CONFIG_HOME`, si las usas.
