# Panel web

El panel web hace en el navegador lo que los comandos hacen en la terminal. Funciona en el ordenador y en el móvil, y no necesitas instalar nada más:

```bash
cops ui
```

Puedes ejecutarlo desde cualquier carpeta. Se abre el navegador, con la sesión ya iniciada, y la página funciona hasta que pulsas `Ctrl+C` en la terminal.

El panel es solo para ti. Si quieres que esté siempre abierto, o que lo usen más personas, instala capiops en [un servidor](../server/server.md).

## La primera vez

La primera página te ayuda con tres cosas:

![La primera vez que se abre, con una contraseña fuerte lista para guardar.](../../images/start.png)

1. **La contraseña maestra**, que protege todas las demás. capiops sugiere una fuerte. Guárdala en un gestor de contraseñas antes de seguir, porque [nadie puede recuperarla](../projects/projects.md#la-contraseña-maestra).
2. **Un proyecto**, que solo necesita un nombre, como `shop` o `home`.
3. **Un servidor.** Escribe su nombre, su dirección y cómo entras: con tu clave SSH, o con una contraseña, que se guarda cifrada. capiops muestra la identidad del servidor (un número que no tiene ningún otro servidor) para que la confirmes, y después prueba la conexión. Si el usuario o la contraseña están mal, los corriges allí mismo.

Si ya usas capiops en otro ordenador, elige **Restore a backup** (restaurar una copia de seguridad).

## Ejecutar una tarea

1. Abre **Tasks** (tareas), elige una y haz clic en **Run** (ejecutar).
2. Elige los servidores y haz clic en **See what would change** (ver qué cambiaría). Todavía no se cambia nada.
3. Si es lo que quieres, haz clic en **Apply** (aplicar).

El botón **Apply** solo aparece cuando hay algo que cambiar y no falló nada. Si no necesitas mirar antes, haz clic en **Run now** (ejecutar ahora) en el paso 2.

Puedes seguir todo en vivo, también lo que empezó en la terminal. Cuando algo falla en algunos servidores, **Run again where it failed** (ejecutar otra vez donde falló) lo intenta [solo en ellos](../tasks/tasks.md#solo-donde-falló).

Para ver qué se hace detrás de cada paso, marca **Show each command that runs on the hosts** (mostrar cada comando que se ejecuta en los servidores) antes de ejecutar. Es como `-vv` en la terminal, y no se guarda en el historial.

### Los colores de los pasos

| Color | Qué significa |
|---|---|
| Gris | Ya estaba bien, o el script se ejecutó bien |
| Fuerte (blanco en el tema oscuro, negro en el claro) | Cambió algo, o lo cambiaría |
| Ámbar | Se está ejecutando |
| Rojo | Falló |
| Apagado | Todavía no se ejecutó, o se saltó |

El verde es solo para lo que está bien en su conjunto, como una ejecución que salió bien. Una ejecución que paraste tú queda en gris, porque no falló.

## Encontrar lo que necesitas

Pulsa `Ctrl+K` para buscar servidores, tareas y páginas. También puedes escribir `run site` para ejecutar una tarea, o `ssh web1` para abrir una terminal. En el móvil, usa la lupa de arriba.

Si tienes más de un [proyecto](../projects/projects.md), elígelo en la parte de arriba de la página. Cada proyecto tiene su propia dirección, así que puedes guardarla en los favoritos del navegador.

Estas son las pantallas de un proyecto:

| Pantalla | Para qué sirve |
|---|---|
| Overview (resumen) | Ver primero lo que te necesita: qué falló, qué espera aprobación y qué se está ejecutando. Después vienen las partes del proyecto y las últimas ejecuciones |
| Executions (ejecuciones) | Buscar lo que se ejecutó, por tarea o solo lo que falló o cambió. Seguirlo, pararlo o ejecutarlo otra vez |
| Approvals (aprobaciones) | Aprobar o rechazar lo que espera a [otra persona](../server/approvals.md). Muestra qué se ejecutaría y dónde, qué cambiaría y qué es diferente desde la última vez. Solo en [un servidor](../server/server.md) |
| Schedules (programación) | Ver y elegir qué [se ejecuta solo](../server/schedules.md), y cuándo. Solo en [un servidor](../server/server.md) |
| Hosts (servidores) | Añadir un servidor, editar `hosts.yaml`, o ejecutar un comando en todos o en un grupo. La página de cada servidor tiene su sistema, su memoria y su disco, lo que se ejecutó allí y sus tareas |
| Tasks (tareas) | Crear, editar y ejecutar. Cada tarea tiene sus pasos, su YAML y su historial. Los errores de todo el proyecto aparecen arriba, como en `cops lint` |
| Modules (módulos) | Ver qué hace cada módulo, con sus opciones. Un admin puede instalar, actualizar, desactivar y borrar los [oficiales](../tasks/official.md), o enviar uno en un archivo |
| Vault (caja fuerte) | Crear, abrir y cerrar la caja fuerte, y guardar, cambiar o borrar contraseñas. Los valores nunca se muestran |
| Settings (ajustes) | Cambiar los ajustes del proyecto, y hacer su copia de seguridad |

Y estas son para todos los proyectos:

| Pantalla | Para qué sirve |
|---|---|
| Projects (proyectos) | Ver cómo terminó cada uno la última vez, y qué espera aprobación. Crear un proyecto, restaurar una copia de seguridad, o quitar un proyecto de la lista sin borrar sus archivos |
| Settings (ajustes) | Cambiar los ajustes de todos los proyectos, y hacer una copia de seguridad de todos. En [un servidor](../server/server.md), aquí también están tus claves |
| Users (usuarios) | Elegir quién más puede entrar, y [en qué proyectos](../server/users.md#en-qué-proyectos). Solo en [un servidor](../server/server.md) |
| Audit (auditoría) | Ver [quién cambió qué](../server/audit.md), cuándo y desde dónde. Solo para un admin |

El menú de tu cuenta, arriba a la derecha, cambia entre el tema oscuro y el claro.

### Las barritas

Las barritas al lado de un servidor o de una tarea son sus últimas 12 ejecuciones, con la más nueva a la derecha. Usan los [mismos colores que los pasos](#los-colores-de-los-pasos).

Lo que ves de un servidor es de la última vez que se ejecutó algo en él. capiops no vigila los servidores entre una ejecución y otra.

## Escribir los archivos

El panel edita los mismos archivos YAML que están en la carpeta del proyecto.

Si no conoces YAML, empieza con **Add a step** (añadir un paso), dentro de una tarea. El panel pregunta qué debe hacer el paso, muestra un campo para cada opción y escribe el texto por ti. Mira el resultado y guárdalo. Para cambiar un paso más tarde, haz clic en él, y el texto se abre en su línea.

Cuando escribes el YAML tú, la página te ayuda igual que [tu propio editor](editor.md):

- **Sugerencias** de módulos, opciones, servidores, archivos, variables y nombres de secretos. `Enter` acepta una, `Esc` cierra la lista y `Ctrl+Space` la abre.
- **Los errores** aparecen subrayados, con la explicación debajo del texto. Haz clic en uno para ir a su línea.
- **La ayuda** sobre un nombre aparece cuando dejas el ratón quieto encima.
- **Comment lines** (comentar líneas) convierte en comentarios las líneas seleccionadas, o lo deshace. En el ordenador, `Ctrl+/` hace lo mismo.
- **Un `-` nuevo** va solo al lugar correcto del siguiente paso.

No pierdes lo que escribiste. Si mientras tanto el archivo cambió en otro lugar, capiops no escribe encima: marca las diferencias, y tú eliges en cada parte. Si tu sesión termina, el texto sigue ahí cuando vuelves a entrar.

Algunas cosas todavía necesitan tu propio editor: los archivos de `files/` y `modules/`, y borrar una tarea.

## Una terminal en el navegador

Haz clic en **Open terminal** (abrir terminal) en la lista de servidores o en la página de uno de ellos. Entras igual que con `cops ssh`, con el usuario, la clave y la contraseña que el proyecto ya tiene.

**Cerrar la ventana termina lo que se está ejecutando en ella.** `Esc` y un clic fuera no la cierran, pero 30 minutos sin escribir nada sí.

Para copiar, selecciona el texto y pulsa `Ctrl+C`. Para pegar, pulsa `Ctrl+Shift+V`.

Solo un admin puede abrir una terminal. La [auditoría](../server/audit.md) guarda quién la abrió, cuándo y en qué servidor, pero no lo que se escribió. Si lo necesitas en el historial, ejecuta un comando o una tarea.

Un servidor que necesita [aprobación](../server/approvals.md) no se puede abrir así, porque nadie puede aprobar de antemano lo que se va a escribir.

## Úsalo en el móvil

El móvil tiene que estar en la misma red que el ordenador.

**1. Deja que la red llegue al panel.** Esto lo haces una sola vez:

```bash
cops config edit listen 0.0.0.0:7070
```

**2. Abre el panel**, siempre que quieras usarlo:

```bash
cops ui
```

**3. Apunta la cámara del móvil al código QR** de la terminal. La primera vez, el navegador muestra un aviso, que se explica abajo.

Cuando termines, `Ctrl+C` lo cierra todo. Para volver a usarlo solo en este ordenador, ejecuta `cops config reset listen`.

### El aviso de la primera vez

En la red, todo va cifrado con HTTPS. El certificado, que le demuestra al navegador con qué ordenador está hablando, lo creó el propio capiops. El navegador no lo conoce, y por eso avisa.

Primero, comprueba que estás hablando con tu ordenador, y no con alguien en el medio. En el aviso, abre los detalles del certificado y compara el SHA-256 con el de la terminal. Esto importa todavía más en una red que no es tuya. Si son iguales, elige uno de estos caminos:

- **Solo seguir.** Es rápido, pero el navegador puede volver a preguntar de vez en cuando.
- **Instalar el certificado en el móvil**, y el aviso no vuelve. Descárgalo de `https://IP:7070/ca.crt` y después:
  - Android: Ajustes → Seguridad → Cifrado y credenciales → Instalar un certificado → Certificado de CA.
  - iPhone: abre el archivo, instálalo en Ajustes → General → VPN y gestión de dispositivos, y actívalo en Ajustes → General → Información → Ajustes de confianza de los certificados.

Es seguro instalarlo, porque solo funciona para direcciones de redes locales. Aunque alguien copiara su clave, no podría hacerse pasar por un sitio de internet.

### El móvil no lo abre

Casi siempre es el firewall del ordenador. En Ubuntu con `ufw` activado, permite tu propia red. Cambia el rango por el de tu red:

```bash
sudo ufw allow from 192.168.0.0/24 to any port 7070 proto tcp
```

Si estás en una red de invitados, usa la principal. Las redes de invitados suelen impedir que un dispositivo hable con otro.

## Protege el enlace

El enlace que muestra `cops ui` tiene un token, y **quien tenga ese enlace puede mandar en tus servidores**. Trátalo como una contraseña.

Cada vez que ejecutas `cops ui` hay un token nuevo, y el anterior deja de funcionar. La sesión del navegador también termina cuando se cierra `cops ui` o el propio navegador. Para salir antes, usa **Sign out** (cerrar sesión), en el menú de tu cuenta.

Una caja fuerte que abres en la página sigue abierta hasta que termina `cops ui`, o hasta que haces clic en **Close the vault** (cerrar la caja fuerte), en su página. Ese botón también la cierra para tus terminales.

En [un servidor](../server/server.md) es un poco diferente:

- No hay enlace. Cada [usuario](../server/users.md) entra con un nombre y una contraseña, y la sesión del navegador dura 30 días.
- En tu ordenador, `cops ui` abre la página del servidor en uso, y allí entras con tu contraseña.

Después de entrar, el navegador guarda una cookie, y no la contraseña ni el token, y ningún script de una página puede leerla.
