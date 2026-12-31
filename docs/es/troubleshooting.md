# Problemas

Busca una parte del mensaje que ves en la pantalla, con `Ctrl+F`. Debajo de cada mensaje está el motivo, y después qué hacer.

Si tu mensaje no está aquí, `cops status` muestra para qué proyecto o servidor valen ahora los comandos, y `cops lint` busca errores en los archivos.

## Al conectar

### `this host is not known yet, or its identity changed`

*Este servidor aún no se conoce, o su identidad cambió.* Cada servidor tiene una identidad propia, que capiops comprueba antes de conectarse. O nadie confirmó todavía la de este, o ya no es la misma.

- **Si es la primera vez,** ejecuta `cops host trust NAME` y confirma. En el navegador, abre la página del servidor y haz clic en **See its identity** (ver su identidad), en **Details** (detalles).
- **Si ya te habías conectado a él** y no lo reinstalaste, detente. Averigua por qué cambió la identidad antes de seguir, porque puede haber otro ordenador respondiendo en su lugar.

### `this server has another identity than the one that was known`

*Este servidor tiene una identidad distinta de la conocida.* El servidor se reinstaló, o hay otro ordenador respondiendo en su lugar.

Si tienes la certeza de que se reinstaló, ejecuta el comando que muestra el mensaje. Ese comando olvida la identidad anterior, y entonces puedes intentarlo otra vez. Si no la tienes, no te conectes.

### `the host did not accept your SSH key or password`

*El servidor no aceptó tu clave SSH o tu contraseña.* El usuario, la clave o la contraseña no es la correcta para ese servidor. Para saber cuál, prueba sin capiops: `ssh user@address`.

- **Si pide una contraseña,** tu clave todavía no está allí. Ejecuta `ssh-copy-id user@address` para ponerla.
- **Si el servidor tiene [`access`](projects/hosts.md#cómo-entra-capiops),** la clave es la de la caja fuerte, y no la tuya. Mira su parte pública y su usuario con `cops vault show NAME`, y [ponla en el servidor](projects/vault.md#entrar-en-los-servidores-con-una-clave-ssh). Si alguien cambió esa clave con `--force`, los servidores todavía tienen la antigua.
- **Si usas un [servidor de capiops](server/server.md) y no hay `access`,** la clave es la de ese servidor. Un administrador la ve con `cops status`. Pon esa línea al final del archivo `~/.ssh/authorized_keys` del servidor que la rechazó, o pasa a usar una [clave de la caja fuerte](projects/vault.md#entrar-en-los-servidores-con-una-clave-ssh).
- **Si así funciona y en capiops no,** revisa `user`, `port`, `key` y `access` en `hosts.yaml`, también en `defaults`. Un `user` escrito allí gana al de la credencial.
- **Si tu clave tiene contraseña,** usa `ssh-agent`, o guarda la clave con su contraseña en la [caja fuerte](projects/vault.md#guardar-uno-que-ya-tienes) y úsala en `access`.

### `address not found`

*No se encontró la dirección.* El `address` de `hosts.yaml` está mal, o es un nombre que no está en tu `~/.ssh/config`. Corrígelo con `cops host edit`.

### `the host did not answer in time`

*El servidor no respondió a tiempo.* El servidor está apagado, o algo en el camino impide la conexión. Comprueba que está encendido, que tu VPN está conectada y que no lo bloquea un firewall.

### `the host refused the connection on this port`

*El servidor rechazó la conexión en este puerto.* Hay un ordenador en esa dirección, pero SSH no responde en ese puerto. Revisa el `port` en `hosts.yaml`, si SSH está funcionando allí, y el firewall.

### Un grupo nuevo, o un cambio en el SSH del servidor, aún no vale

capiops mantiene la conexión abierta un minuto después del último comando, y el cambio solo vale en una conexión nueva. Por ejemplo, un usuario que añadiste a un grupo solo está en él la próxima vez que entra.

Espera un minuto e inténtalo otra vez. Si te pasa a menudo, desactívalo con `cops config edit ssh_seconds 0`. Entonces cada comando se conecta de nuevo, y tarda un poco más.

## Con sudo

### `sudo on this host asks for a password`

*sudo pide una contraseña en este servidor.* La tarea o el comando necesita root, y el usuario de ese servidor tiene que escribir una contraseña para eso. Usa `--ask-sudo` para escribirla ahora, o guárdala [en la caja fuerte](projects/vault.md) como `sudo_password`, para no tener que escribirla otra vez.

### `the sudo password was not accepted`

*No se aceptó la contraseña de sudo.* La contraseña está mal, o el usuario no tiene permiso para usar sudo. Entra con `cops ssh NAME` y prueba `sudo -v` allí.

### `sudo: cops: command not found`

*No se encontró el comando.* Algunos sistemas, como Rocky y Fedora, no buscan en `/usr/local/bin` cuando usas sudo. Escribe la ruta completa: `sudo /usr/local/bin/cops server setup`.

## Con la caja fuerte

### `the vault is closed: the master password is missing`

*La caja fuerte está cerrada: falta la contraseña maestra.* Algo necesita la caja fuerte, y nadie pudo escribir la contraseña maestra. En una terminal, capiops la pide. En un script, pásala con [una variable](projects/projects.md#sin-teclearla).

### `that is not the master password of this vault`

*Esa no es la contraseña maestra de esta caja fuerte.* La contraseña está mal. Hay una sola, para todos los proyectos. Cuando restauras una copia de seguridad, la correcta es la que tenías el día en que se hizo la copia.

### `only the server opens this vault`

*Solo el servidor abre esta caja fuerte.* Ejecutaste el comando dentro del ordenador del servidor de capiops, pero solo el propio servidor tiene la clave de esa caja fuerte. Úsala [desde tu ordenador](server/server.md#úsalo-desde-tu-ordenador), con `cops login`, o en el navegador.

### `the key of this server is not the one of its vault`

*La clave de este servidor no es la de su caja fuerte.* Los datos se copiaron de otro servidor, o se perdió la clave. Sin esa clave, no se puede abrir la caja fuerte.

1. Mueve `/var/lib/capiops` a otro lugar, sin borrarlo.
2. Instala el servidor de nuevo.
3. [Recupera una copia de seguridad](projects/backup.md#recupérala).

### `the secret "x" is not in the vault`

*El secreto "x" no está en la caja fuerte.* Un archivo usa un nombre que no se guardó, que se guardó de otra forma o que se borró. Mira los nombres con `cops vault list`. Si falta, guárdalo con `cops vault set x`. Cuando el nombre está en `access`, tiene que ser una clave SSH o un login: `cops vault set x --kind ssh_key --generate`.

### `the secret "x" has more than one field, so say which one`

*El secreto "x" tiene más de un campo, así que di cuál.* Tiene partes, como un usuario y una contraseña. Escribe la que quieres, como en `${{ vault.x.password }}`. El mensaje muestra las que existen.

### `private_key of the secret "x" is not for tasks`

*La private_key del secreto "x" no es para tareas.* Esta clave SSH solo entra en los servidores, con `access`. Una tarea no puede leerla, para que nadie la muestre en la salida. Si la tarea necesita de verdad una clave privada, mira [La clave privada y las tareas](projects/vault.md#la-clave-privada-y-las-tareas).

## En los archivos

### `something was not closed or separated`

*Algo quedó sin cerrar o sin separar.* Casi siempre es un `${{ ... }}` dentro de `{ }` sin comillas. Pon las comillas: `{ to: "${{ dir }}/x" }`.

### `invalid YAML near here`

*YAML no válido cerca de aquí.* El error está en esa línea o justo después. Busca un espacio de más o de menos al principio de la línea, o un `:` en medio de un texto. Un texto con `:` necesita comillas alrededor.

### `unknown module "x"`

*Módulo desconocido.* El nombre está mal escrito, o el módulo no está en el proyecto. Mira los que puedes usar con `cops module list`. Si es `module.x`, el proyecto necesita la carpeta `modules/x/` con un `module.yaml` dentro.

### `"module.x" is an official module that is not in this project`

*Es un módulo oficial que no está en este proyecto.* Los módulos oficiales no vienen dentro de capiops: cada proyecto instala los que usa. Ejecuta `cops module install x`. Mira [Módulos oficiales](tasks/official.md).

Si acabas de clonar el proyecto, `cops module install` sin un nombre trae todo lo que está en su `modules.yaml`.

### `the module "module.x" is disabled in this project`

*El módulo está desactivado en este proyecto.* Alguien lo desactivó con `cops module disable x`. Si ya se puede usar otra vez, ejecuta `cops module enable x`.

### `"x" is a module of this project: write module.x`

*Es un módulo de este proyecto: escribe module.x.* Los [módulos del proyecto](tasks/modules.md) siempre llevan `module.` delante del nombre, para no confundirlos con los que vienen con capiops. Escribe `module.x` en el paso.

### `unknown option "x"`

*Opción desconocida.* La opción está mal escrita, o en el lugar equivocado, como dentro del módulo cuando debería estar a su lado. Mira las opciones de un módulo con `cops module show copy`, o en [Módulos incluidos](tasks/builtin.md).

## Proyectos y servidores

### ¿Dónde están mis archivos?

Ejecuta `cops status`. Muestra dónde está cada cosa.

### `There is no project yet`

*Todavía no hay ningún proyecto.* capiops necesita un proyecto para saber de qué servidores ocuparse. Crea uno con `cops init shop`.

### `there is no project here`

*Aquí no hay ningún proyecto.* Los comandos valen para el proyecto de la carpeta en la que estás, y esta carpeta no forma parte de uno. Entra en la carpeta del proyecto, o di su nombre con `--project shop`. Para ver dónde está cada proyecto, ejecuta `cops project list`.

### `is not in your list yet`

*Aún no está en tu lista.* Estás en la carpeta de un proyecto que capiops no conoce, por ejemplo uno que acabas de clonar con Git. Ejecuta `cops init` allí. Los archivos se quedan como están.

### `the project "shop" is not in ... anymore`

*El proyecto ya no está en ese lugar.* La carpeta del proyecto se movió o se borró.

- **Si la moviste,** ejecuta `cops init --name shop` en el lugar nuevo.
- **Si la borraste,** quita el proyecto de la lista con `cops project delete shop`.

### Un comando muestra otros servidores, y no los que esperaba

En la carpeta de un proyecto, los comandos valen para ese proyecto. En cualquier otro lugar, valen para el [servidor de capiops](server/server.md) en el que entraste. Ejecuta `cops status` para ver cuál es ahora.

### `is only for a capiops installed on a server`

*Es solo para un capiops instalado en un servidor.* Algunos comandos, como los de usuarios y claves, no tienen sentido en tu propio ordenador, porque allí solo estás tú. Para usarlos, instala capiops [en un servidor](server/server.md).

### `no project was chosen`

*No se eligió ningún proyecto.* En un servidor de capiops no hay una carpeta que diga qué proyecto quieres. Elige uno con `cops use NAME`.

### `the certificate of the server is not the one that you confirmed`

*El certificado del servidor no es el que confirmaste.* capiops se reinstaló en ese servidor o sus datos son nuevos, o bien hay alguien entre tú y el servidor.

- **Si se reinstaló,** ejecuta `cops login` una vez más, y compara la huella con la que muestra el servidor.
- **Si allí no cambió nada,** no sigas, y averigua qué está respondiendo en su lugar.

### `does not accept this key anymore`

*Ya no acepta esta clave.* La clave de esta terminal se borró en el servidor, o se borró tu usuario. Ejecuta `cops login` otra vez. Si no puedes entrar, habla con el admin.

## Durante la ejecución

### La tarea se detuvo a la mitad

Falló un paso. Busca `✗ failed`: justo debajo está la salida del comando. Corrige el problema y ejecuta la tarea otra vez.

Puedes repetir sin miedo los pasos que ya estaban bien, porque aparecen como `ok` y no se vuelven a hacer. La excepción es un `run` sin `creates`, que se ejecuta todas las veces.

### `the output is kept in the vault, which is closed`

*La salida está guardada en la caja fuerte, que está cerrada.* La salida de los comandos se guarda cifrada, porque puede tener algo privado. Abre la caja fuerte con `cops vault open` y mira otra vez.

### `there was output, but it was not kept`

*Hubo salida, pero no se guardó.* La caja fuerte no estaba abierta cuando se ejecutó el comando, así que la salida no se pudo guardar, y no hay forma de recuperarla. Para las próximas veces, crea la caja fuerte con `cops vault init` y déjala abierta mientras se ejecuta algo. En un script, [pasa la contraseña maestra](projects/projects.md#sin-teclearla).

### `the task x needs root`

*La tarea x necesita root.* La tarea que ejecutaste usa otra que tiene `sudo: true`, pero ella misma no lo tiene. Escribe `sudo: true` en la tarea que ejecutas.

### `this host does not have the program that runs the module`

*Este servidor no tiene el programa que ejecuta el módulo.* El módulo está escrito en un lenguaje que el servidor no tiene, como Python. Instala ese lenguaje antes, con un paso `package`, o escribe el módulo en shell.

### `the module ended without an answer`

*El módulo terminó sin responder.* Un módulo tiene que escribir su [respuesta](tasks/modules.md#qué-responde) en una sola línea, y este no lo hizo. Si el módulo es tuyo, comprueba que siempre llega a esa línea.

### `no directory on this host allows running programs`

*Ninguna carpeta de este servidor permite ejecutar programas.* capiops tiene que ejecutar un programa pequeño en el servidor. `/tmp`, `/var/tmp` y la carpeta personal del usuario están montadas con `noexec`, que no deja ejecutar ningún programa allí. Quita `noexec` de una de ellas.

### `the program that was running this stopped without notice`

*El programa que ejecutaba esto se detuvo sin aviso.* La terminal o el programa que ejecutaba la tarea se cerró a la fuerza. Los pasos que terminaron siguen valiendo, así que ejecuta la tarea otra vez.

## Antes de pedir ayuda

Ejecuta estos dos comandos y envía lo que muestren:

```bash
cops version
cops exec web1 -- uname -a
```

El primero muestra tu versión, con el commit y el día de su código. El segundo muestra si la conexión funciona. Quita los nombres o direcciones que no quieras compartir.
