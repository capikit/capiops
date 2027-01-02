# Panel web

El panel web hace en el navegador lo que los comandos hacen en la terminal. Funciona en el ordenador y en el móvil, y viene con [un servidor de capiops](../server/server.md): la instalación muestra su dirección.

Entras con tu nombre de usuario, o tu correo, y tu contraseña, o de [otra forma](../server/sign-in.md). Si solo usas capiops en tu propio ordenador, tienes [la terminal](terminal.md) y [tu editor](editor.md), y no necesitas un servidor.

## La primera vez

1. **Registra al administrador.** La página pide un código, que [solo muestra la terminal del servidor](../server/server.md), tu nombre completo, y el nombre de usuario y la contraseña que quieres usar. El correo es opcional.
2. **Crea un proyecto**, que solo necesita un nombre, como `shop` o `home`.
3. **Añade un servidor.** Elige cómo entra capiops: con una credencial de la [caja fuerte](../projects/vault.md), que puedes crear allí mismo, o con la clave del propio servidor de capiops. Después muestra la identidad de la máquina (un número que no tiene ningún otro servidor) para que la confirmes, y prueba la conexión. Si algo está mal, lo corriges allí mismo.
4. **Ejecuta la primera tarea.** Una lista, llamada `hello`, crea un pequeño archivo de texto en `/tmp`. Primero ves qué cambiaría, y después la aplicas.
5. **Elige una hora** para que se ejecute sola, si quieres.

En la primera visita, un recorrido corto muestra qué hace capiops, y se puede saltar. Para verlo otra vez, abre el menú de tu cuenta y elige **Conocer capiops**.

La página **Primeros pasos** te lleva por todo esto, y una línea arriba en cada pantalla dice qué hacer allí. Se muestra al administrador del primer proyecto sin servidor, y el navegador la recuerda. **Saltar los primeros pasos** la quita. En un proyecto sin servidores, **Ver los primeros pasos** la trae de vuelta.

Si ya usas capiops en otro ordenador, elige **Restaurar una copia** en lugar de crear un proyecto.

## Ejecutar una tarea

1. Abre **Tareas**, elige una y haz clic en **Ejecutar**.
2. Elige los servidores y haz clic en **Ver qué cambiaría**. Todavía no se cambia nada.
3. Si es lo que quieres, haz clic en **Aplicar**.

El botón **Aplicar** solo aparece cuando hay algo que cambiar y no falló nada. Si no necesitas mirar antes, haz clic en **Ejecutar ahora** en el paso 2.

Puedes seguir todo en vivo, también lo que empezó en la terminal. Cuando algo falla en algunos servidores, **De nuevo donde falló** lo intenta [solo en ellos](../tasks/tasks.md#solo-donde-falló).

Para ver qué se hace detrás de cada paso, marca **Mostrar cada comando que se ejecuta en los hosts** antes de ejecutar. Es como `-vv` en la terminal, y no se guarda en el historial.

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
| Vault (caja fuerte) | Guardar claves SSH, contraseñas y otros [secretos](../projects/vault.md), ver dónde se usa cada uno y hasta cuándo vale, y cambiarlos o borrarlos. Los valores nunca se muestran. Solo para un admin, o para quien [cuida de la caja fuerte](../server/users.md#cuidar-de-la-caja-fuerte) |
| Settings (ajustes) | Cambiar los ajustes del proyecto, y hacer su copia de seguridad |

Y estas son para todos los proyectos:

| Pantalla | Para qué sirve |
|---|---|
| Projects (proyectos) | Ver cómo terminó cada uno la última vez, y qué espera aprobación. Crear un proyecto, restaurar una copia de seguridad, o quitar un proyecto de la lista sin borrar sus archivos |
| Settings (ajustes) | Cambiar los ajustes de todos los proyectos, y hacer una copia de seguridad de todos. En [un servidor](../server/server.md), aquí también están tus claves |
| Users (usuarios) | Elegir quién más puede entrar, y [en qué proyectos](../server/users.md#en-qué-proyectos). Solo en [un servidor](../server/server.md) |
| Audit (auditoría) | Ver [quién cambió qué](../server/audit.md), cuándo y desde dónde. Solo para un admin |

El menú de tu cuenta, arriba a la derecha, cambia entre el tema oscuro y el claro, y elige el idioma: español, inglés o portugués. Al principio es el de tu navegador. La página para entrar tiene la misma opción abajo.

Los otros colores están en **Configuración**, en **Tu cuenta**, **Apariencia**: cuatro temas, cada uno con su versión oscura y su versión clara. La elección vale solo en ese navegador.

### Las barritas

Las barritas al lado de un servidor o de una tarea son sus últimas 12 ejecuciones, con la más nueva a la derecha. Usan los [mismos colores que los pasos](#los-colores-de-los-pasos).

Lo que ves de un servidor es de la última vez que se ejecutó algo en él. capiops no vigila los servidores entre una ejecución y otra.

## Escribir los archivos

El panel edita los mismos archivos YAML que están en la carpeta del proyecto.

Si no conoces YAML, empieza con **Añadir un paso**, dentro de una tarea. El panel pregunta qué debe hacer el paso, muestra un campo para cada opción y escribe el texto por ti. Mira el resultado y guárdalo. Para cambiar un paso más tarde, haz clic en él, y el texto se abre en su línea.

Cuando escribes el YAML tú, la página te ayuda igual que [tu propio editor](editor.md):

- **Sugerencias** de módulos, opciones, servidores, archivos, variables y nombres de secretos. `Enter` acepta una, `Esc` cierra la lista y `Ctrl+Space` la abre.
- **Los errores** aparecen subrayados, con la explicación debajo del texto. Haz clic en uno para ir a su línea.
- **La ayuda** sobre un nombre aparece cuando dejas el ratón quieto encima.
- **Comentar líneas** convierte en comentarios las líneas seleccionadas, o lo deshace. En el ordenador, `Ctrl+/` hace lo mismo.
- **Un `-` nuevo** va solo al lugar correcto del siguiente paso.

No pierdes lo que escribiste. Si mientras tanto el archivo cambió en otro lugar, capiops no escribe encima: marca las diferencias, y tú eliges en cada parte. Si tu sesión termina, el texto sigue ahí cuando vuelves a entrar.

Algunas cosas todavía necesitan tu propio editor: los archivos de `files/` y `modules/`, y borrar una tarea.

## Una terminal en el navegador

Haz clic en **Abrir terminal** en la lista de servidores o en la página de uno de ellos. Entras igual que con `cops ssh`, con el usuario, la clave y la contraseña que el proyecto ya tiene.

**Cerrar la ventana termina lo que se está ejecutando en ella.** `Esc` y un clic fuera no la cierran, pero 30 minutos sin escribir nada sí.

Para copiar, selecciona el texto y pulsa `Ctrl+C`. Para pegar, pulsa `Ctrl+Shift+V`.

Solo un admin puede abrir una terminal. La [auditoría](../server/audit.md) guarda quién la abrió, cuándo y en qué servidor, pero no lo que se escribió. Si lo necesitas en el historial, ejecuta un comando o una tarea.

Un servidor que necesita [aprobación](../server/approvals.md) no se puede abrir así, porque nadie puede aprobar de antemano lo que se va a escribir.

## Úsalo en el móvil

El móvil tiene que llegar al servidor: estar en la misma red, o en la misma VPN. Abre la misma dirección que usas en el ordenador y entra con tu contraseña. La primera vez, el navegador muestra un aviso, que se explica abajo.

### El aviso de la primera vez

En la red, todo va cifrado con HTTPS. El certificado, que le demuestra al navegador con qué servidor está hablando, lo creó el propio capiops. El navegador no lo conoce, y por eso avisa.

Primero, comprueba que estás hablando con tu servidor, y no con alguien en el medio. En el aviso, abre los detalles del certificado y compara el SHA-256 con el que muestra `sudo cops server status` en el servidor. Esto importa todavía más en una red que no es tuya. Si son iguales, elige uno de estos caminos:

- **Ponerle un nombre al servidor.** Es gratis, y ningún dispositivo avisa más: [cómo hacerlo](../server/server.md#un-nombre-sin-el-aviso).
- **Solo seguir.** Es rápido, pero el navegador puede volver a preguntar de vez en cuando.
- **Instalar el certificado en el móvil**, y el aviso no vuelve. Descárgalo de `https://IP:7070/ca.crt` y después:
  - Android: Ajustes → Seguridad → Cifrado y credenciales → Instalar un certificado → Certificado de CA.
  - iPhone: abre el archivo, instálalo en Ajustes → General → VPN y gestión de dispositivos, y actívalo en Ajustes → General → Información → Ajustes de confianza de los certificados.

Es seguro instalarlo, porque solo funciona para direcciones de redes locales. Aunque alguien copiara su clave, no podría hacerse pasar por un sitio de internet.

### El móvil no lo abre

Casi siempre es el firewall del servidor. En Ubuntu con `ufw` activado, permite tu propia red. Cambia el rango por el de tu red:

```bash
sudo ufw allow from 192.168.0.0/24 to any port 7070 proto tcp
```

Si estás en una red de invitados, usa la principal. Las redes de invitados suelen impedir que un dispositivo hable con otro.

## Tu sesión

La sesión del navegador dura 30 días, o 12 horas con la cuenta de una empresa. Para salir antes, usa **Cerrar sesión**, en el menú de tu cuenta. Para cerrar las sesiones de tus otros navegadores, cambia tu contraseña en **Configuración**.

Después de entrar, el navegador guarda una cookie, y no la contraseña, y ningún script de una página puede leerla.
