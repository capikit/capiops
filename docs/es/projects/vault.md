# Caja fuerte

La caja fuerte guarda las contraseñas que necesitan tus tareas y tus servidores, para que nunca escribas una en un archivo. Están cifradas en tu ordenador, y una sola [**contraseña maestra**](projects.md#la-contraseña-maestra) abre las de todos tus proyectos.

Esta página trata de capiops en tu propio ordenador. En [un servidor](../server/server.md) no hay contraseña maestra: [la caja fuerte se abre sola](#en-un-servidor).

## Guardar una contraseña y usarla

**1. Guarda la contraseña con un nombre.** La primera vez, capiops crea la caja fuerte y te pide que elijas la contraseña maestra:

```bash
cops vault set db_password
```

**Guarda la contraseña maestra en un gestor de contraseñas.** Si la pierdes, pierdes lo que hay en la caja fuerte, porque nadie puede recuperarla.

**2. Usa el nombre en tus archivos**, en lugar de la contraseña:

```yaml
# tasks/example-vault.yaml
- name: example-vault
  hosts: all
  vars: { password: "${{ vault.db_password }}" }
  steps:
    - name: configuration
      file:
        path: /etc/app.conf
        content: "password=${{ vault.db_password }}\n"
        mode: "0600"
        state: present

    - name: check the password
      run: test -n "${{ password }}" && echo "the password is here"
```

También funciona en un `run`. En ese caso, la contraseña va en una variable del shell y no queda escrita en el script. Pero si tu script se la pasa a un programa como argumento, los demás usuarios de ese servidor pueden verla en la lista de programas en ejecución.

## Contraseñas para entrar en los servidores

Si entras en un servidor con contraseña, capiops puede guardarla en el momento de añadir el servidor:

```bash
cops host create web1 192.0.2.10 --ask-password
```

La contraseña va a la caja fuerte, y a `hosts.yaml` solo va su nombre. El formulario **Add a host** (añadir un servidor), en el navegador, hace lo mismo.

También puedes escribir los nombres a mano:

```yaml
# hosts.yaml
hosts:
  web1:
    address: 192.0.2.10
    user: admin
    password: ${{ vault.ssh_web1 }}           # if it does not take a key
    key_password: ${{ vault.my_key }}         # if your SSH key has a password
    sudo_password: ${{ vault.sudo_web1 }}     # if sudo asks for a password
```

Si varios servidores tienen la misma contraseña, escribe su nombre una sola vez, en `defaults:` o en el grupo. capiops rechaza una contraseña escrita directamente en el archivo.

Para usar una contraseña de `sudo` solo esta vez, sin guardarla, añade `--ask-sudo` a `cops run` o a `cops exec`.

## Cuánto tiempo queda abierta

capiops pide la contraseña maestra cuando la necesita. Después, la caja fuerte queda abierta en todas tus terminales, hasta que pasan 15 minutos sin que nadie la use. Puedes cambiar ese tiempo, o abrirla y cerrarla cuando quieras:

```bash
cops config edit vault_minutes 60     # one hour; 0 always asks
cops vault open                       # for the next commands, and for an AI agent
cops vault close                      # forget it now
```

Mientras la caja fuerte está abierta, cualquier programa que se ejecuta con tu usuario puede usar las contraseñas. Por eso, elige un tiempo que tenga sentido para tu ordenador.

capiops no guarda tu contraseña maestra durante ese tiempo. Guarda una clave, solo en la memoria de Linux, que desaparece cuando se acaba el tiempo o se reinicia el ordenador. En otros sistemas, pide la contraseña cada vez.

Un script no puede responder a la pregunta. En ese caso, [usa una variable](projects.md#sin-teclearla).

## Otros comandos

| Para | Usa |
|---|---|
| Ver los nombres guardados | `cops vault list` |
| Guardar un archivo, como un certificado | `cops vault set certificate < cert.pem` |
| Cambiar una contraseña | `cops vault set db_password`, otra vez |
| Borrar una contraseña | `cops vault delete db_password` |
| Cambiar la contraseña maestra, de todos los proyectos | `cops vault password` |

## Quién puede ver una contraseña

- **Ningún comando muestra una contraseña guardada.** Solo puedes cambiarla o borrarla.
- **En la pantalla y en el historial aparece como `***`.** Esto no funciona si tu script transforma la contraseña, por ejemplo a base64, así que evita mostrarla en la salida.
- **Cada contraseña va solo a donde se usa:** el script que menciona su variable, o el archivo que la contiene.
- **Cada proyecto tiene sus propias contraseñas.** Una tarea de un proyecto no puede usar las de otro.
- **No van a Git.** La caja fuerte está en `.capiops/`, que queda fuera, así que quien clona el proyecto no recibe las contraseñas. Para tener una copia, [haz una copia de seguridad](backup.md).
- **Evita escribir la contraseña maestra en `.zshrc`.** Funciona, pero entonces cualquier programa que abras puede leerla.

## En un servidor

Un servidor de capiops tiene que trabajar cuando no hay nadie, también después de reiniciarse. Por eso, su caja fuerte se abre sola, con una clave aleatoria que el servidor crea la primera vez. No tecleas nada, y no hay ninguna contraseña que guardar.

El lugar de esa clave depende de cómo instalaste el servidor:

| Instalado con | Dónde está la clave |
|---|---|
| `cops server install` | En `/etc/credstore.encrypted/capiops.server_key`, cifrada por systemd. Solo funciona en ese ordenador |
| Docker, o un ordenador donde systemd no puede hacerlo | En `.capiops/server.key`, junto a los datos. Solo el servidor puede leerla |

Qué significa esto para ti:

- **Quien es root en el servidor puede leer las contraseñas.** Con Docker, también puede quien copia el volumen entero. Protege los dos como proteges tus contraseñas más importantes.
- **Si se pierde la clave, se pierden las contraseñas.** Copiar la carpeta de los datos a otro servidor no se lleva la clave. Para cambiar de servidor, usa una [copia de seguridad](backup.md#de-un-servidor): eliges una contraseña para ella, y con ella vuelven las que tenías guardadas.
- **La clave no va en la copia de seguridad**, así que la seguridad de la copia depende de la contraseña que elijas para ella.

Si los datos vinieron de un ordenador que tenía contraseña maestra, el servidor pide esa contraseña una vez. Después, abre la caja fuerte solo.
