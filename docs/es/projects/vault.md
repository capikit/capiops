# Caja fuerte

Guarda las contraseñas cifradas, cada una en su proyecto. Una sola [**contraseña maestra**](projects.md#la-contraseña-maestra) abre las de todos los proyectos.

En [un servidor](../server/server.md) no hay contraseña maestra: [el servidor la abre solo](#en-un-servidor).

## Úsala

**1. Guarda una contraseña.** La primera vez se crea la caja fuerte, y eliges la contraseña maestra:

```bash
cops vault set db_password
```

**2. Usa su nombre** en los archivos:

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

Funciona también dentro de `run`. La contraseña nunca se escribe en el script: va en una variable del shell, así que no aparece en la lista de programas del servidor, a no ser que el script se la pase a un programa como argumento.

## Cuánto tiempo queda abierta

La contraseña maestra se pide cuando hace falta. Después, la caja fuerte queda abierta durante 15 minutos desde el último uso, en todas tus terminales.

```bash
cops config edit vault_minutes 60     # one hour; 0 always asks
cops vault open                       # for the next commands, and for an AI agent
cops vault close                      # forget it now
```

Lo que recuerda es una clave, y no tu contraseña. Está solo en la memoria de Linux, y desaparece cuando se acaba el tiempo o se reinicia el ordenador. Mientras está abierta, cualquier programa de tu usuario puede usar las contraseñas, así que elige un tiempo que tenga sentido para tu ordenador. En otros sistemas, la pide cada vez.

En un script, donde nadie puede responder, [usa una variable](projects.md#sin-teclearla).

## En un servidor

Un servidor trabaja cuando no hay nadie, también después de reiniciarse. Por eso su caja fuerte se abre sola, con una clave aleatoria que el servidor crea la primera vez. No tecleas nada ni tienes nada que guardar.

| Dónde está el servidor | Dónde está la clave |
|---|---|
| `cops server install` | Cifrada por systemd, en `/etc/credstore.encrypted/capiops.server_key`. Solo funciona en ese ordenador |
| Docker, o un ordenador donde systemd no puede hacerlo | En `.capiops/server.key`, junto a los datos, que solo el servidor puede leer |

- **Quien es root en el servidor puede leer las contraseñas.** Con Docker, también quien copia su volumen entero. Cuida de los dos como de lo más importante.
- **La clave no va en una copia de seguridad.** Eliges una contraseña para cada [copia de seguridad](backup.md#de-un-servidor), y con ella las contraseñas vuelven en otro servidor.
- **Si se pierde la clave, se pierden las contraseñas.** Copiar la carpeta de los datos a otro servidor no se lleva la clave: usa una copia de seguridad.
- Si los datos vinieron de un ordenador que tenía contraseña maestra, el servidor la pide una vez, y a partir de ahí abre solo.

## Contraseñas para entrar en los servidores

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

El formulario de **Add a host** (añadir un servidor), y `cops host create web1 192.0.2.10 --ask-password`, hacen las dos cosas por ti: la contraseña va a la caja fuerte, y al archivo solo va su nombre.

Si varios servidores tienen la misma contraseña, ponla en `defaults:` o en el grupo. capiops rechaza una contraseña escrita directamente en el archivo.

¿Solo por esta vez, sin guardar nada? Usa `--ask-sudo`.

## Otros comandos

| Quiero | Comando |
|---|---|
| Ver los nombres guardados | `cops vault list` |
| Guardar un archivo, como un certificado | `cops vault set certificate < cert.pem` |
| Cambiar el valor | `cops vault set db_password`, otra vez |
| Borrarla | `cops vault delete db_password` |
| Abrir la caja fuerte por un tiempo | `cops vault open` |
| Cerrarla ahora | `cops vault close` |
| Cambiar la contraseña maestra, de todos los proyectos | `cops vault password` |

## Lo que necesitas saber

- **Si pierdes la contraseña maestra de tu ordenador, pierdes las contraseñas.** No hay forma de recuperarlas. Guárdala en un gestor de contraseñas.
- **La caja fuerte está en `.capiops/`, fuera de Git.** Quien clona el proyecto no recibe las contraseñas. Si quieres una copia, [haz una copia de seguridad](backup.md).
- **Ningún comando vuelve a mostrar un valor.**
- **En la pantalla y en el historial, la contraseña se convierte en `***`.** Solo se escapa si tu script la transforma, por ejemplo a base64.
- **Cada contraseña va solo a quien la usa:** el script que menciona su variable, o el archivo que la contiene.
- **Cada proyecto tiene sus propias contraseñas.** Una tarea de uno no llega a las de otro.
- Escribir la contraseña maestra en `.zshrc` funciona, pero entonces todos los programas que abras pueden leerla.
