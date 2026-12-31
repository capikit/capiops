# Proyectos

Un proyecto es una carpeta con algunos servidores y lo que haces con ellos. La mayoría de las personas necesita solo uno. Crea otro cuando las cosas no deban mezclarse, como los servidores de cada cliente.

## Crear un proyecto

```bash
cops init shop
cd shop
cops host create web1 192.0.2.10 --user root
cops exec all -- uptime
```

El primer comando crea la carpeta `shop`. Los demás entran en ella, añaden un servidor y comprueban que responde.

Hay otras formas de empezar:

| Quieres | Usa |
|---|---|
| Usar la carpeta donde estás | `cops init` |
| Dar al proyecto un nombre distinto del de la carpeta | `cops init ~/work/shop/servers --name shop` |
| Usar un proyecto que vino de Git | `cops init`, dentro de su carpeta. Los archivos quedan como están, pero las contraseñas no vienen con Git, así que tienes que guardarlas otra vez |
| Usar el navegador | **New project** (proyecto nuevo). Si no eliges una carpeta, el proyecto va a `~/.local/share/capiops/projects` |

Deja en esa carpeta solo lo que forma parte del proyecto, porque la [copia de seguridad](backup.md) guarda todo lo que hay en ella.

## Elegir el proyecto de un comando

Como en Git, un comando vale para el proyecto de la carpeta donde estás. Para trabajar en otro proyecto, entra en su carpeta o indica su nombre:

```bash
cops run site --project shop
```

Si estás fuera de cualquier proyecto y no indicas un nombre, el comando se detiene y te avisa. capiops no intenta adivinarlo, porque una tarea podría ejecutarse en los servidores equivocados.

Algunos comandos valen para todos los proyectos, así que funcionan en cualquier carpeta: `status`, `ui`, `backup`, `restore` y los de la contraseña maestra.

## Dónde está cada cosa

Para ver dónde están tus proyectos y los ajustes, usa `cops status` o abre **Settings** (ajustes) en el navegador. Esto es lo que hay en cada carpeta:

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

## Mover, quitar o guardar en Git

**Para mover un proyecto,** mueve su carpeta y ejecuta `cops init` en el lugar nuevo. Si también cambiaste el nombre de la carpeta, añade `--name` con el nombre antiguo, para que capiops sepa que es el mismo proyecto.

**Para quitar un proyecto,** usa `cops project delete shop`. Sale de la lista, pero no se borra ningún archivo. Si ya no quieres los archivos, borra tú la carpeta, antes o después.

Un proyecto que creaste en el navegador sin elegir una carpeta, o que volvió de una copia de seguridad, solo tiene los archivos que están en `~/.local/share/capiops/projects/shop`. Para quitar un proyecto así, borra esa carpeta, y los archivos se van con ella.

**Para guardar un proyecto en Git,** ejecuta `git init` dentro de él. La carpeta `.capiops/`, con el historial y las contraseñas, ya queda fuera de Git.

## La contraseña maestra

La contraseña maestra protege las contraseñas que guardas en capiops, en todos los proyectos. La eliges una sola vez, cuando hay algo que proteger por primera vez.

capiops sugiere seis palabras, que son fáciles de teclear y difíciles de adivinar. Puedes usarlas o elegir una contraseña tuya, de al menos 10 caracteres. Cuanto más larga, mejor.

**Guárdala en un gestor de contraseñas.** capiops no la escribe en ningún lugar, así que nadie puede recuperarla por ti. Sin ella, se pierden las contraseñas guardadas.

Para cambiarla, usa `cops vault password`, o **Change password** (cambiar la contraseña) en la página de la caja fuerte. El cambio vale para todos los proyectos a la vez, y no tienes que guardar otra vez las demás contraseñas.

No hace falta teclearla en cada comando, porque la caja fuerte [queda abierta durante un tiempo](vault.md#cuánto-tiempo-queda-abierta).

<details>
<summary><b>Cómo una sola contraseña abre todos los proyectos</b></summary>

Cada proyecto tiene su propia clave, creada al azar, que cifra sus contraseñas. Otra clave protege las claves de los proyectos, y tu contraseña maestra protege solo esta última. Por eso cambiar la contraseña es rápido: solo hay que volver a cifrar una clave.

</details>

### Sin teclearla

Un script no puede teclear la contraseña, así que la lee de una de estas variables:

| Variable | Qué poner en ella |
|---|---|
| `CAPIOPS_MASTER_PASSWORD_FILE` | La ruta de un archivo con la contraseña. Es la mejor opción, y solo tu usuario debe poder leer el archivo, con `chmod 600` |
| `CAPIOPS_MASTER_PASSWORD` | La propia contraseña |

Quien puede leer ese archivo, o las variables del programa, puede abrir las contraseñas de todos los proyectos. Por eso, cuando eres tú quien usa capiops, teclear la contraseña es más seguro.

[Un servidor de capiops](vault.md#en-un-servidor) no necesita estas variables, porque su caja fuerte se abre sola.

## Otro lugar para lo que es de todos los proyectos

Si quieres los datos y los ajustes de capiops en otro lugar, define la variable `CAPIOPS_HOME`, por ejemplo `CAPIOPS_HOME=/srv/capiops`. Esa carpeta pasa a tener lo que estaría en `~/.local/share/capiops` y en `~/.config/capiops`. La [imagen de Docker](../server/docker.md) lo hace, con `/data`.

Cuando estás dentro de una carpeta así, capiops la encuentra aunque no definas la variable.

Si no defines `CAPIOPS_HOME`, capiops sigue `XDG_DATA_HOME` y `XDG_CONFIG_HOME`, las variables que muchos programas de Linux usan para esto.
