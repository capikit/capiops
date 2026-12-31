# Panel web

Todo lo que hace la terminal, en el navegador. Funciona en el ordenador y en el móvil.

```bash
cops ui
```

Ejecútalo desde cualquier carpeta: se abre el navegador, con la sesión ya iniciada. Es solo para ti, y sigue encendido hasta que pulses `Ctrl+C`. Para algo siempre abierto, o para más personas, existe [un servidor](../server/server.md).

## La primera vez

Te lleva de la mano, en tres pasos:

![La primera vez que se abre, con una contraseña fuerte lista para guardar.](../../images/start.png)

1. **La contraseña maestra.** Sugiere una fuerte. Guárdala en un gestor de contraseñas antes de seguir: [nadie puede recuperarla](../projects/projects.md#la-contraseña-maestra).
2. **Un proyecto**, que es solo un nombre, como `shop` o `home`.
3. **Un servidor:** un nombre, la dirección, y cómo entras: con tu clave SSH, o con una contraseña, que va cifrada a la caja fuerte. Muestra la identidad del servidor para que la confirmes, y luego lo prueba. Si el usuario o la contraseña están mal, lo dice, y lo corriges allí mismo.

Si vienes de otro ordenador, elige **Restore a backup** (restaurar una copia de seguridad).

## Qué puedes hacer

Con más de un [proyecto](../projects/projects.md), elígelo en la parte de arriba del menú, o en la página de los proyectos. Cada uno tiene su propia dirección, así que puedes guardarla en favoritos.

| Pantalla | Para qué |
|---|---|
| Overview (resumen) | Primero lo que te necesita: qué falló y dónde, qué espera aprobación y qué se está ejecutando. Después, una tarjeta para cada parte del proyecto, con su estado, y las últimas ejecuciones |
| Executions (ejecuciones) | Buscar lo que se ejecutó, ver solo una tarea o solo lo que falló o cambió, seguirlo en vivo, pararlo, ejecutarlo otra vez, en todos sus servidores o [solo donde falló](../tasks/tasks.md#solo-donde-falló) |
| Tasks (tareas) | Crear, editar y ejecutar. Cada tarea tiene sus pasos, su YAML y su historial. Los errores de todo el proyecto aparecen arriba, como en `cops lint` |
| Schedules (programación) | Solo en [un servidor](../server/server.md): qué [se ejecuta solo](../server/schedules.md), y cuándo |
| Approvals (aprobaciones) | Solo en [un servidor](../server/server.md): lo que espera a [otra persona](../server/approvals.md), para aprobar o rechazar: qué se ejecutaría y dónde, qué cambiaría, y qué es diferente desde la última vez |
| Modules (módulos) | Qué hace cada módulo, con sus opciones. Un administrador instala, actualiza, desactiva y borra allí los [oficiales](../tasks/official.md), o envía uno en un archivo |
| Hosts (servidores) | Ver la lista, añadir uno con un formulario, ejecutar un comando en todos o en un grupo, editar `hosts.yaml`, abrir uno en una terminal. Cada servidor tiene su propia página: el sistema, la memoria, el disco, lo que se ejecutó allí y las tareas para él |
| Vault (caja fuerte) | Crearla, abrirla y cerrarla, y guardar, cambiar y borrar contraseñas. Los valores nunca se muestran |
| Settings (ajustes) | Los del proyecto, y su copia de seguridad |
| Projects (proyectos) | Cómo terminó cada uno la última vez, y qué espera aprobación. Crear uno, quitar uno de la lista sin borrar sus archivos, restaurar una copia de seguridad |
| General settings (ajustes generales) | Los ajustes de todos los proyectos, y su copia de seguridad |
| Users (usuarios), y tus claves | Solo en [un servidor](../server/server.md): quién más puede entrar, y [en qué proyectos](../server/users.md#en-qué-proyectos) |
| Audit (auditoría) | Solo para un admin: [quién cambió qué](../server/audit.md), cuándo y desde dónde |

`Ctrl+K` busca servidores, tareas y páginas, y también ejecuta una tarea: escribe `run site`, o `ssh web1` para abrir una terminal. En el móvil, usa la lupa de arriba. El menú de tu cuenta, a su lado, cambia entre oscuro y claro.

Las barritas al lado de un servidor o de una tarea son sus últimas 12 ejecuciones, con la más nueva a la derecha. Los colores son los [de los pasos](#los-colores-de-los-pasos). Lo que se dice de un servidor habla de la última vez que se ejecutó algo allí: capiops no vigila los servidores entre una vez y otra.

Cuando ejecutas una tarea, el botón principal muestra primero **qué cambiaría**, y después aparece el botón **Apply** (aplicar). **Run now** (ejecutar ahora) se salta eso.

Marca **Show each command that runs on the hosts** (mostrar cada comando que se ejecuta en los servidores) para ver qué se hace detrás de cada paso, como `-vv` en la terminal. No se guarda en el historial.

## Una terminal en el navegador

**Open terminal** (abrir terminal), en la lista de servidores o en la página de uno de ellos, entra en él como `cops ssh`, con el usuario, la clave y la contraseña que el proyecto ya tiene.

- Cerrar la ventana termina lo que se ejecuta en ella. `Esc` y un clic fuera no la cierran.
- Con un texto seleccionado, `Ctrl+C` lo copia. `Ctrl+Shift+V` pega.
- Después de 30 minutos sin escribir nada, se cierra.
- Solo un admin puede abrirla, y la [auditoría](../server/audit.md) guarda quién la abrió, cuándo y en qué servidor. Lo que se escribe no se guarda: para eso, ejecuta un comando o una tarea.
- Un servidor que espera [aprobación](../server/approvals.md) no se abre, porque nadie puede aprobar lo que se escribe.

## Escribe los archivos

**Add a step** (añadir un paso), dentro de una tarea, pregunta qué debe hacer el paso y muestra un campo para cada opción. Solo escribe el YAML por ti: míralo y guarda. Para cambiar un paso, púlsalo y el texto se abre en su línea.

El editor ayuda mientras escribes, con las mismas respuestas que recibiría tu propio [editor](editor.md):

- **Sugerencias:** módulos, opciones, servidores, archivos, variables y nombres de secretos. `Enter` acepta una, `Esc` cierra la lista y `Ctrl+Space` la abre.
- **Errores:** subrayados, y explicados debajo del texto. Haz clic en uno para ir a su línea.
- **Ayuda:** deja el ratón quieto sobre un nombre.

Un `-` nuevo va solo al lugar del siguiente paso. Selecciona las líneas y pulsa **Comment lines** (comentar líneas) para comentarlas o quitarles el comentario. En el ordenador, `Ctrl+/` hace lo mismo.

Escribe en los mismos archivos YAML. Si editas un archivo en otro lugar mientras está abierto en la pantalla, no escribe encima: guarda tu texto y marca lo que es diferente, para que elijas en cada parte. Lo que escribiste también sigue ahí cuando la sesión termina y vuelves a entrar. No edita `files/` ni `modules/`, y no borra tareas: eso sigue siendo cosa de tu editor.

Lo que se ejecuta en la terminal también aparece aquí en vivo, y al revés.

## Los colores de los pasos

| Color | Significa |
|---|---|
| Gris | Ya estaba bien, o el script se ejecutó bien |
| Fuerte: blanco en el oscuro, negro en el claro | Cambió, o cambiaría |
| Ámbar | Se está ejecutando |
| Rojo | Falló |
| Apagado | Todavía no llegó, o se saltó |

El verde es solo para lo que está bien por entero, como una ejecución que salió bien. La que tú paraste queda gris, porque no falló.

## Úsalo en el móvil

El móvil tiene que estar en la misma red que el ordenador. Solo una vez, di que el panel puede escuchar en la red:

```bash
cops config edit listen 0.0.0.0:7070
```

Después, siempre que quieras usarlo:

```bash
cops ui
```

Apunta la cámara del móvil al código QR de la terminal. Cuando termines, `Ctrl+C` lo cierra todo.

Para volver a escuchar solo en este ordenador: `cops config reset listen`.

### El aviso de la primera vez

En la red, todo va por HTTPS. capiops crea el certificado él mismo, así que el navegador avisa de que no lo conoce. Hay dos formas de resolverlo:

- **Rápida:** en el aviso, abre los detalles del certificado, comprueba que el SHA-256 es el mismo que en la terminal, y sigue. El navegador puede volver a preguntar de vez en cuando.
- **Definitiva:** instala el certificado en el móvil. Descárgalo de `https://IP:7070/ca.crt`, después de comprobarlo como arriba.
  - Android: Ajustes → Seguridad → Cifrado y credenciales → Instalar un certificado → Certificado de CA.
  - iPhone: abre el archivo, instálalo en Ajustes → General → VPN y gestión de dispositivos, y actívalo en Ajustes → General → Información → Ajustes de confianza de los certificados.

Comprobar el SHA-256 importa en una red que no es tuya: es lo que te dice que estás hablando con tu ordenador, y no con alguien en el medio.

Este certificado solo funciona para direcciones de redes locales. Aunque alguien copie su clave, no puede hacerse pasar por un sitio de internet.

### El móvil no lo abre

Casi siempre es el firewall del ordenador. En Ubuntu, con `ufw` activado, permite solo tu propia red (usa tu rango):

```bash
sudo ufw allow from 192.168.0.0/24 to any port 7070 proto tcp
```

Las redes de invitados suelen impedir que un dispositivo hable con otro. En ese caso, usa la red principal.

## El token

El enlace que muestra `cops ui` tiene un token, y quien lo tiene manda en tus servidores. Trátalo como una contraseña.

- Cada vez que lo abres hay uno nuevo, y el anterior deja de funcionar.
- El navegador cambia el token por una cookie, que ningún script de una página puede leer. Termina con `cops ui`, o cuando se cierra el navegador. **Sign out** (cerrar sesión), en el menú de tu cuenta arriba, la termina antes.
- En [un servidor](../server/server.md), cada [usuario](../server/users.md) tiene un token, y la sesión del navegador dura 30 días. Allí, `cops ui` abre la página con un enlace que funciona una sola vez.
- Una caja fuerte que abres en la pantalla queda abierta hasta que pulsas **Close the vault** (cerrar la caja fuerte), en su página, o hasta que termina `cops ui`. Ese botón también la cierra para tus terminales.
