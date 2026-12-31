# Problemas

## Al conectar

**this host is not known yet, or its identity changed** (este servidor aún no se conoce, o su identidad cambió)
Ejecuta `cops host trust NAME`, o pulsa **See its identity** (ver su identidad) en la página del servidor, y confirma. Si ya te habías conectado a él y no reinstalaste el servidor, detente y averigua por qué cambió su identidad.

**this server has another identity than the one that was known** (este servidor tiene otra identidad, distinta de la conocida)
Lo mismo: se instaló de nuevo, o no es tu servidor. Si tienes la certeza de que es lo primero, ejecuta el comando que muestra el mensaje, que olvida la anterior, e inténtalo otra vez.

**the host did not accept your SSH key or password** (el servidor no aceptó tu clave SSH o tu contraseña)
Prueba `ssh user@address`. Si pide una contraseña, tu clave todavía no está ahí: `ssh-copy-id user@address` la pone. Si funciona ahí y no aquí, revisa `user`, `port` y `key` en `hosts.yaml`. Si tu clave tiene contraseña, usa `ssh-agent` o el `key_password` [de la caja fuerte](projects/vault.md).

**address not found** (no se encontró la dirección)
El `address` está mal, o el nombre no está en tu `~/.ssh/config`.

**the host did not answer in time** (el servidor no respondió a tiempo) o **refused the connection on this port** (rechazó la conexión en este puerto)
El servidor está apagado, hay un firewall, una VPN desconectada o el puerto no es el correcto.

**Un grupo nuevo, o un cambio en el SSH del servidor, aún no vale**
La conexión queda abierta un minuto después del último comando, y un usuario al que se añadió a un grupo solo está en él en una conexión nueva. Espera un minuto, o desactívalo con `cops config edit ssh_seconds 0`.

## Con sudo

**sudo on this host asks for a password** (sudo pide una contraseña en este servidor)
Usa `--ask-sudo` para escribirla ahora, o guárdala en la caja fuerte como `sudo_password`.

**the sudo password was not accepted** (no se aceptó la contraseña de sudo)
La contraseña está mal, o el usuario no tiene permiso para usar sudo.

## Con la caja fuerte

**the vault is closed: the master password is missing** (la caja fuerte está cerrada: falta la contraseña maestra)
En un terminal, la pide. Un script necesita [una variable](projects/projects.md#sin-teclearla).

**that is not the master password of this vault** (esa no es la contraseña maestra de esta caja fuerte)
Es la misma para todos los proyectos. Para una copia de seguridad, es la que tenías el día en que se hizo.

**only the server opens this vault** (solo el servidor abre esta caja fuerte)
El comando se ejecutó en el ordenador del servidor, pero no lo hizo el servidor. Úsalo [desde otro ordenador](server/server.md#úsalo-desde-tu-ordenador), o en el navegador.

**the key of this server is not the one of its vault** (la clave de este servidor no es la de su caja fuerte)
Los datos se copiaron de otro servidor, o se perdió la clave. Sin ella, las contraseñas no se abren: mueve `/var/lib/capiops` a otro lugar, instala el servidor de nuevo y [recupera una copia de seguridad](projects/backup.md#recupérala).

**the secret "x" is not in the vault** (el secreto "x" no está en la caja fuerte)
Guárdalo con `cops vault set x`, o revisa el nombre en `cops vault list`.

## En los archivos

**something was not closed or separated** (algo quedó sin cerrar o sin separar)
Faltan comillas alrededor de un `${{ ... }}` dentro de `{ }`. Escribe `{ to: "${{ dir }}/x" }`.

**invalid YAML near here** (YAML no válido cerca de aquí)
El error está en esa línea o justo después. Casi siempre es un espacio de más o de menos al principio, o un `:` en medio de un texto sin comillas.

**unknown module "x"** (módulo desconocido)
El nombre está mal escrito. Si es `module.x`, falta la carpeta `modules/x/` con su `module.yaml`.

**"module.x" is an official module that is not in this project** ("module.x" es un módulo oficial que no está en este proyecto)
Instálalo con `cops module install x`. Si está en `modules.yaml` y sus archivos no están aquí, como en un clon nuevo, `cops module install` trae todo lo que usa el proyecto. Mira [Módulos oficiales](tasks/official.md).

**the module "module.x" is disabled in this project** ("module.x" está desactivado en este proyecto)
Alguien lo desactivó con `cops module disable x`. Para usarlo otra vez: `cops module enable x`.

**"x" is a module of this project: write module.x** ("x" es un módulo de este proyecto: escribe module.x)
Los [módulos del proyecto](tasks/modules.md) siempre se escriben con `module.`, y los que vienen con capiops, no.

**unknown option "x"** (opción desconocida)
El nombre está mal escrito, o en el lugar equivocado. Mira las de cada módulo con `cops module show copy`, o en [Módulos incluidos](tasks/builtin.md).

**There is no project yet** (todavía no hay ningún proyecto)
Crea uno con `cops init shop`, o en el navegador con `cops ui`.

**there is no project here** (aquí no hay ningún proyecto)
Los comandos son sobre el proyecto en cuya carpeta estás. Entra en ella, o di su nombre: `--project shop`. `cops project list` muestra dónde está cada uno.

**is not in your list yet** (aún no está en tu lista)
Estás en un proyecto que capiops no conoce, como uno que vino de Git. Ejecuta `cops init`.

**is not in ... anymore** (ya no está en ...)
La carpeta de ese proyecto se movió o se borró. Si la moviste, ejecuta `cops init` en su nuevo lugar. Si la borraste, quítalo de la lista: `cops project delete shop`.

**Un comando muestra otros servidores, y no los que esperaba**
En la carpeta de un proyecto, los comandos son sobre él. Fuera, son sobre el [servidor](server/server.md) en el que entraste. `cops status` dice cuál es ahora.

**is only for a capiops installed on a server** (es solo para un capiops instalado en un servidor)
En tu propio ordenador no existen usuarios ni claves, porque solo estás tú. Mira [En un servidor](server/server.md).

**sudo: cops: command not found** (no se encontró el comando)
Algunos sistemas, como Rocky y Fedora, no buscan en `/usr/local/bin` con sudo. Di la ruta completa: `sudo /usr/local/bin/cops server link`.

**no project was chosen** (no se eligió ningún proyecto)
En un servidor no hay una carpeta que lo diga: elígelo con `cops use NAME`.

**the certificate of the server is not the one that you confirmed** (el certificado del servidor no es el que confirmaste)
Si capiops se instaló de nuevo allí, o sus datos son nuevos, ejecuta `cops login` otra vez y compara la huella. Si allí no cambió nada, no sigas: puede haber alguien en medio.

**does not accept this key anymore** (ya no acepta esta clave)
Se borró allí, o se borró el usuario. Ejecuta `cops login` otra vez.

**¿Dónde están mis archivos?** Lo muestra `cops status`.

## Durante la ejecución

**La tarea se detuvo a la mitad.** El paso con `✗ failed` muestra la salida del comando. Corrígelo y ejecuta otra vez: lo que ya estaba bien aparece como `ok` y no se vuelve a hacer. Cada `run` sin `creates` se ejecuta una vez más.

**the output is kept in the vault, which is closed** (la salida está guardada en la caja fuerte, que está cerrada)
La salida de los comandos solo se guarda cifrada. Abre la caja fuerte con `cops vault open` y mira otra vez.

**there was output, but it was not kept** (hubo salida, pero no se guardó)
La caja fuerte no estaba abierta cuando se ejecutó, así que no se guardó nada, y ya no se puede ver. Para las próximas, crea la caja fuerte con `cops vault init` y deja definida la contraseña maestra.

**the task x needs root** (la tarea x necesita root)
Una tarea que tiene `sudo: true` fue usada por otra que no lo tiene. Escribe `sudo: true` en la que ejecutas.

**this host does not have the program that runs the module** (este servidor no tiene el programa que ejecuta el módulo)
El módulo está en Python o en otro lenguaje que el servidor no tiene. Instálalo antes, con un paso `package`, o escribe el módulo en shell.

**the module ended without an answer** (el módulo terminó sin responder)
Tiene que escribir la [respuesta](tasks/modules.md#qué-responde) en una sola línea.

**no directory on this host allows running programs** (ninguna carpeta de este servidor permite ejecutar programas)
`/tmp`, `/var/tmp` y la carpeta personal del usuario están montados con `noexec`. capiops necesita uno de ellos.

**stopped without notice** (se detuvo sin aviso)
Se cerró a la fuerza el terminal que la ejecutaba. Los pasos ya hechos cuentan; ejecuta la tarea otra vez.

## Antes de pedir ayuda

```bash
cops version
cops exec web1 -- uname -a
```

El primero dice tu versión, con el commit y el día de su código, y el segundo, si la conexión funciona.
