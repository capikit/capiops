# Caja fuerte

La caja fuerte guarda las claves SSH, las contraseñas y los tokens que necesitan tus servidores y tus tareas. En tus archivos solo está el nombre de cada uno. Lo que guardas queda cifrado, y ningún comando lo vuelve a mostrar.

Los comandos de esta página son los mismos en tu propio ordenador y en [un servidor de capiops](#en-un-servidor).

## Entrar en los servidores con una clave SSH

Una sola clave sirve para todos los servidores de un proyecto. Esto se hace una vez.

**1. Crea la clave.** Elige un nombre y di qué usuario entra con ella. Ese usuario tiene que existir en los servidores:

```bash
cops vault set production --kind ssh_key --user deploy --generate
```

En tu ordenador, la primera vez, capiops crea la caja fuerte y te pide que elijas la [contraseña maestra](projects.md#la-contraseña-maestra). **Guárdala en un gestor de contraseñas.** Si la pierdes, nadie puede recuperar lo que hay en la caja fuerte.

**2. Autoriza la clave en el servidor.** La respuesta del primer paso tiene un comando que empieza por `k='ssh-ed25519`. Entra en el servidor con ese usuario, como ya lo haces, pega el comando allí y pulsa Enter. Escribe la parte pública de la clave en el archivo correcto, y no pasa nada si lo ejecutas dos veces.

La parte privada nunca sale de la caja fuerte. La pública no es secreta: `cops vault show production` la muestra cuando quieras. Si vas a crear el servidor en el panel de un proveedor, pégala allí, donde el panel pide una clave SSH.

**3. Di en `hosts.yaml` que todos los servidores la usan.** Es una sola línea, también para mil servidores:

```yaml
# hosts.yaml
defaults:
  access: production
```

**4. Añade el servidor y úsalo:**

```bash
cops host create web1 192.0.2.10
cops exec web1 -- uptime
```

Si uno de los servidores necesita otra clave, escribe `access` en él. En [Servidores](hosts.md#cómo-entra-capiops) se explica cuál cuenta.

## Qué puedes guardar

| Tipo | Para qué sirve | Para guardarlo |
|---|---|---|
| `text` | Un solo secreto, como la contraseña de una base de datos, o un archivo entero. Es el tipo que se usa si no eliges ninguno | `cops vault set db_password` |
| `token` | La clave de una API | `cops vault set github --kind token` |
| `login` | Un usuario y una contraseña, de un servidor o de un programa | `cops vault set registry --kind login --user robot` |
| `ssh_key` | Una clave SSH privada, para entrar en los servidores | `cops vault set production --kind ssh_key --generate` |
| `certificate` | Un certificado de HTTPS, con su clave privada | `cops vault set site --kind certificate --certificate site.crt --file site.key` |
| `fields` | Varios secretos con un solo nombre, cada uno en un campo que eliges tú | `cops vault set storage --kind fields --field access_key,secret_key` |

En el nombre, usa letras minúsculas, números y `_`. Con `--description "..."` dices para qué sirve. La descripción no es secreta.

## Usar uno en una tarea

Escribe `${{ vault.NAME }}` en el lugar del valor. Si el secreto tiene más de una parte, di cuál, como en `${{ vault.NAME.field }}`:

```yaml
# tasks/example-vault.yaml
- name: example-vault
  hosts: all
  steps:
    - name: configuration
      file:
        path: /etc/app.conf
        content: |
          password=${{ vault.db_password }}
          registry_user=${{ vault.registry.user }}
          registry_password=${{ vault.registry.password }}
        mode: "0600"
        state: present

    - name: check the token
      run: test -n "${{ vault.github }}" && echo "the token is here"
```

| Tipo | Cómo lo escribe una tarea |
|---|---|
| `text`, `token` | `${{ vault.github }}` |
| `login` | `${{ vault.registry.user }}` y `${{ vault.registry.password }}` |
| `certificate` | `${{ vault.site.certificate }}`, `${{ vault.site.private_key }}` y, si la guardaste, `${{ vault.site.chain }}` |
| `fields` | `${{ vault.storage.access_key }}`, con los nombres que elegiste |
| `ssh_key` | `${{ vault.production.public_key }}`, `${{ vault.production.fingerprint }}` y, si lo guardaste, `${{ vault.production.user }}`. La clave privada está [cerrada para las tareas](#la-clave-privada-y-las-tareas) |

No hace falta que te lo aprendas. `cops vault show NAME` muestra qué escribir, [tu editor](../interfaces/editor.md) lo sugiere, y `cops lint` encuentra un nombre o un campo que no existe.

En un `run`, el valor va en una variable del shell y no queda escrito en el script. Pero si tu script se lo pasa a un programa como argumento, los demás usuarios de ese servidor pueden verlo en la lista de programas en ejecución.

## Guardar uno que ya tienes

capiops te pide el valor y no muestra lo que escribes o pegas. Una clave SSH viene de su archivo:

```bash
cops vault set db_password
cops vault set registry --kind login --user robot
cops vault set production --kind ssh_key --user deploy --file ~/keys/production
```

- **Si la clave tiene contraseña,** capiops te la pide y la guarda también. En un script, usa `--password-file FILE`.
- **La clave tiene que ser ed25519, ecdsa, o RSA de al menos 2048 bits.** Indica la privada, que es el archivo sin `.pub`.
- **Para guardar un archivo,** como una licencia, usa `--file`: `cops vault set app_license --file license.txt`.
- **En un script,** envía el valor por la entrada estándar: `cops vault set db_password < password.txt`. Con el tipo `fields`, envía un `nombre: valor` en cada línea.
- **Para una contraseña que nadie necesita saber,** usa `--generate`. Funciona con `text`, `token` y `login`.

Ninguna opción recibe el propio valor, porque quedaría en el historial de tu shell.

## Cambiar uno

Guárdalo otra vez con el mismo nombre. Lo que no indicas se queda como estaba, como el usuario:

```bash
cops vault set registry
```

El valor nuevo cuenta desde el siguiente comando. Pero un archivo que una tarea ya escribió en un servidor sigue con el antiguo, hasta que ejecutes esa tarea otra vez.

### Cambiar la clave SSH de los servidores

Crea otra clave al lado de la antigua y haz el cambio al final. Los servidores solo conocen la antigua, así que, con una nueva en su lugar, capiops se quedaría fuera de todos a la vez. Por eso se detiene cuando lo intentas: en un terminal muestra dónde se usa la clave y pregunta, y en un script lo rechaza, salvo con `--force`. Una clave antigua que generó capiops no se puede recuperar.

**1. Crea la clave nueva,** con otro nombre:

```bash
cops vault set production_2 --kind ssh_key --user deploy --generate
```

**2. Ponla en los servidores,** con una tarea. Entra con la clave antigua, que todavía funciona:

```yaml
# tasks/new-key.yaml
- name: new-key
  hosts: all
  steps:
    - name: the new key gets in too
      run: |
        key="${{ vault.production_2.public_key }}"
        grep -qxF "$key" ~/.ssh/authorized_keys || echo "$key" >> ~/.ssh/authorized_keys
```

**3. Cambia el nombre en `hosts.yaml`,** a `access: production_2`, y mira si todos responden, con `cops exec all -- uptime`.

**4. Borra la antigua,** con `cops vault delete production`. Quita también su línea del `authorized_keys` de los servidores: hasta entonces, quien tenga una copia de esa clave todavía entra.

Si robaron la clave antigua, haz lo mismo, sin esperar.

## Saberlo antes de que caduque

Di hasta qué día vale una contraseña o un token. Un día vacío quita el aviso:

```bash
cops vault edit github --expires 2030-01-31
cops vault edit github --expires ""
```

Desde 30 días antes, `cops vault list`, `cops vault show` y `cops status` te avisan. Es solo un aviso: capiops sigue usando un secreto caducado. Para un certificado no tienes que decir nada, porque el día está escrito en él.

## Ver dónde se usa uno, y borrarlo

```bash
cops vault show registry
```

```
name       registry
kind       login
user       robot
secret     password (never shown)
expires    never
created    2026-12-31 16:54, by the owner
updated    2026-12-31 16:56, by the owner
last used  2026-12-31 16:54
in a host  `access: registry`
in a task  `${{ vault.registry.user }}`, `${{ vault.registry.password }}`

Used by
  task example-vault (tasks/example-vault.yaml)
```

`cops vault list` los muestra todos, y en cuántos lugares se usa cada uno.

Para borrar uno, usa `cops vault delete registry`. Si algo lo usa, capiops muestra dónde y pregunta si estás seguro. En un script nadie puede responder, así que no se borra, salvo con `--force`. **No se puede deshacer**, y lo que lo usa deja de funcionar: quítalo antes de esos lugares.

## Contraseñas para entrar en los servidores

Una clave SSH es mejor, pero algunos servidores solo aceptan contraseña. Si varios tienen el mismo usuario y la misma contraseña, guárdalos una sola vez como `login`, y usa su nombre en `access`, igual que con una clave. Para un solo servidor, capiops puede pedirte la contraseña al añadirlo:

```bash
cops host create web1 192.0.2.10 --user admin --ask-password
```

La contraseña va a la caja fuerte, y a `hosts.yaml` solo va su nombre. También puedes escribirlo a mano, igual que el de la contraseña de `sudo`:

```yaml
# hosts.yaml
hosts:
  web1:
    address: 192.0.2.10
    user: admin
    password: ${{ vault.ssh_web1 }}           # to get in
    sudo_password: ${{ vault.sudo_web1 }}     # if sudo asks for a password
```

capiops rechaza una contraseña escrita directamente en el archivo. Si la contraseña de `sudo` está en un `login`, usa el campo: `${{ vault.admin.password }}`. Para escribirla solo esta vez, sin guardarla, añade `--ask-sudo` a `cops run` o a `cops exec`.

## Quién puede cuidar de ella

En tu ordenador, solo tú. En un servidor de capiops, los admins del proyecto y [quien elijas con la marca `vault`](../server/users.md#cuidar-de-la-caja-fuerte), que no necesita ser admin. Todos pueden crear, cambiar y borrar, y ninguno puede ver un valor.

Un operator usa los secretos a través de las tareas que ejecuta, y no ve la página de la caja fuerte.

## Cuánto tiempo queda abierta

Esto es solo para tu propio ordenador. capiops pide la contraseña maestra cuando la necesita. Después, la caja fuerte queda abierta en todas tus terminales, hasta que pasan 15 minutos sin que nadie la use. Puedes cambiar ese tiempo, o abrirla y cerrarla cuando quieras:

```bash
cops config edit vault_minutes 60     # one hour; 0 always asks
cops vault open                       # for the next commands, and for an AI agent
cops vault close                      # forget it now
```

Mientras la caja fuerte está abierta, cualquier programa que se ejecuta con tu usuario puede usar lo que hay en ella. Por eso, elige un tiempo que tenga sentido para tu ordenador.

capiops no guarda tu contraseña maestra durante ese tiempo. Guarda una clave, solo en la memoria de Linux, que desaparece cuando se acaba el tiempo o se reinicia el ordenador. En otros sistemas, pide la contraseña cada vez.

Un script no puede responder a la pregunta. En ese caso, [usa una variable](projects.md#sin-teclearla). Para cambiar la contraseña maestra, usa `cops vault password`.

## En un servidor

Un servidor de capiops tiene que trabajar cuando no hay nadie, también después de reiniciarse. Por eso, su caja fuerte no tiene contraseña maestra: se abre sola, con una clave aleatoria que el servidor crea la primera vez.

El lugar de esa clave depende de cómo instalaste el servidor:

| Instalado con | Dónde está la clave |
|---|---|
| `cops server install` | En `/etc/credstore.encrypted/capiops.server_key`, cifrada por systemd. Solo funciona en ese ordenador |
| Docker, o un ordenador donde systemd no puede hacerlo | En `.capiops/server.key`, junto a los datos. Solo el servidor puede leerla |

Qué significa esto para ti:

- **Quien es root en el servidor puede leer lo que hay en la caja fuerte.** Con Docker, también puede quien copia el volumen entero. Protege los dos como proteges tus contraseñas más importantes.
- **Si se pierde la clave, se pierde la caja fuerte.** Copiar la carpeta de los datos a otro servidor no se lleva la clave. Para cambiar de servidor, usa una [copia de seguridad](backup.md#de-un-servidor): eliges una contraseña para ella, y con ella vuelve la caja fuerte.
- **La clave no va en la copia de seguridad**, así que la seguridad de la copia depende de la contraseña que elijas para ella.

Si los datos vinieron de un ordenador que tenía contraseña maestra, el servidor pide esa contraseña una vez. Después, abre la caja fuerte solo.

## Qué pasa por detrás

- **Ningún valor vuelve.** Ningún comando, página, herramienta o ruta de la API lo muestra, ni siquiera al propietario. Solo puedes usarlo, cambiarlo o borrarlo.
- **La clave privada de un `ssh_key` nunca se escribe en el disco tal cual.** En la base de datos está cifrada y, cuando hace falta, está solo en la memoria de capiops. El programa `ssh` tampoco la recibe: le pide a capiops que firme la entrada, y el servidor solo ve la firma.
- **Con `access` no se prueba ninguna otra clave.** Las que tienes en `~/.ssh` no se ofrecen a ese servidor.
- **Una credencial cambiada o borrada deja de valer al momento.** Las conexiones que capiops dejó abiertas con la antigua ya no se usan.
- **En la pantalla y en el historial, un valor aparece como `***`.** Esto no funciona si tu script lo transforma, por ejemplo a base64, así que evita mostrarlo en la salida. El historial también dice qué secretos usó cada ejecución, por su nombre.
- **Cada proyecto tiene sus propios secretos.** Una tarea de un proyecto no puede usar los de otro.
- **No van a Git.** La caja fuerte está en `.capiops/`, que queda fuera, así que quien clona el proyecto no los recibe. Para tener una copia, [haz una copia de seguridad](backup.md).

### La clave privada y las tareas

Una tarea no puede usar la clave privada de un `ssh_key`, ni su contraseña. Quien puede escribir una tarea podría mostrar la clave, y después entrar en los servidores sin capiops. La clave pública siempre está libre.

Si una tarea necesita de verdad la privada, por ejemplo para dársela a un programa que entra en otro lugar, un admin puede permitirlo:

```bash
cops vault edit production --allow-tasks
```

Es mejor crear una clave solo para eso que abrir la de los servidores. Cuando cambias una clave, la nueva vuelve a estar cerrada. Para cerrarla tú, usa `--allow-tasks=false`.
