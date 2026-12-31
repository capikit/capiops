# Usuarios

Cuando capiops está [en un servidor](server.md), crea un usuario para cada persona que lo vaya a usar, y elige qué proyectos ve y qué puede hacer en cada uno. En tu propio ordenador no hay usuarios, porque solo estás tú.

## Crea un usuario

Este comando permite que Maria ejecute las tareas del proyecto `shop` en los servidores del grupo `web`:

```bash
cops user create maria --project shop --role operator --on web
```

La respuesta trae un enlace para que ella entre con el navegador. **El enlace aparece una sola vez y funciona como una contraseña**, así que envíaselo solo a ella y de una forma segura. Una vez dentro, también puede conectar su terminal, con [`cops login`](server.md#úsalo-desde-tu-ordenador).

También puedes crear usuarios para tus propios dispositivos. Si pierdes el móvil, borras solo el usuario del móvil:

```bash
cops user create phone --role admin --all-projects
```

En el panel web, todo esto está en **Users** (usuarios). Los comandos de esta página son para el servidor en uso, que es el que muestra `cops use`.

## Qué puede hacer cada rol

| | viewer | operator | admin |
|---|---|---|---|
| Ver los servidores, las tareas, los archivos y lo que se ejecutó, con sus salidas | sí | sí | sí |
| Ejecutar las tareas que existen, en los servidores de `--on`: todas o [solo algunas](#solo-algunas-tareas) | | sí | sí |
| Parar una ejecución | | solo las suyas | sí |
| Ejecutar cualquier comando con `exec`, cambiar archivos y ajustes | | | sí |
| Guardar contraseñas en la caja fuerte y añadir servidores | | | sí |

Un viewer ve la salida de todo lo que se ejecutó, en todos los servidores del proyecto. Tenlo en cuenta si alguna tarea muestra algo privado.

**Da el rol de admin solo a quien le confiarías el servidor entero, aunque sea en un solo proyecto.** El panel le muestra solo ese proyecto, pero una tarea puede [ejecutar comandos en el propio servidor de capiops](../tasks/tasks.md#here), donde están los demás proyectos. Para dar solo una parte, usa operator.

No hay un rol solo para editar tareas, porque quien escribe una tarea puede ejecutar cualquier cosa en los servidores.

Lo que es de todos los proyectos necesita un admin de todos ellos (`--all-projects`): crear proyectos, gestionar los usuarios y los ajustes generales, crear, abrir y cambiar la caja fuerte, y hacer la copia de seguridad de todo.

## En qué proyectos

Un usuario solo ve los [proyectos](../projects/projects.md) que le das, y el rol puede ser distinto en cada uno. Maria puede ejecutar tareas en `shop`, solo mirar `clinic` y ni siquiera saber que existe un tercer proyecto.

```bash
cops user edit maria --project clinic --role viewer
cops user edit maria --project clinic --no-access
```

El primer comando da acceso a `clinic`, y el segundo lo quita. Con `--all-projects`, la persona los recibe todos, también los que crees después.

## Solo algunas tareas

Un operator puede ejecutar todas las tareas del proyecto, también las que se creen después. Para permitir solo algunas, usa `--tasks`. Un equipo de soporte, por ejemplo, puede reiniciar el sitio y mirar el disco, pero no publicar una versión nueva:

```bash
cops user create maria --project shop --role operator --on web --tasks restart-nginx,check-disk
cops user edit maria --project shop --tasks restart-nginx,check-disk,clean-logs
cops user edit maria --project shop --tasks all
```

El último comando vuelve a permitir todas las tareas. Separa los nombres con comas y usa Tab para completarlos. En el panel web, elige las tareas en **Users**, que también es el único lugar donde se puede elegir una tarea con una coma en el nombre.

La persona sigue viendo las demás tareas, pero no puede ejecutarlas de ninguna forma: ni en la terminal, ni en el navegador, ni por la API, ni con un agente de IA.

- **La lista guarda nombres.** Si una tarea cambia de nombre o se borra, el nombre antiguo se queda en la lista y no permite nada. Pero, si alguien crea otra tarea con ese nombre, queda permitida. Quita de la lista los nombres antiguos.
- **Una tarea que llama a otra**, con [`task:`](../tasks/tasks.md), se ejecuta entera, aunque la otra no esté en la lista.
- **`all` significa todas las tareas.** Si una de las tuyas se llama de verdad `all`, cámbiale el nombre antes de intentar dar solo esa.
- **Funciona en un proyecto cada vez.** Un operator de todos los proyectos ejecuta todas las tareas.
- **Las [programaciones](schedules.md) no miran esta lista**, porque solo las crea un admin.

Si quieres que alguien mire antes de que una tarea se ejecute en ciertos servidores, usa las [aprobaciones](approvals.md).

## Qué puede cambiar un operator en una tarea

Un operator ejecuta la tarea tal como está escrita y solo rellena las variables que no tienen valor. Las que ya tienen uno no se pueden cambiar. Tampoco puede pedir `sudo` si la tarea no lo tiene, ni tomar un archivo del servidor de capiops que esté fuera del proyecto.

Una tarea puede usar contraseñas de la caja fuerte sin que el operator las vea. Si la caja fuerte está cerrada, antes tiene que abrirla un admin de todos los proyectos.

**Si escribes tareas para operators, piensa en las variables sin valor**, porque es el operator quien elige lo que va en ellas. En `run` y en `cron`, un valor nunca se convierte en un comando. Pero ten cuidado cuando la tarea usa el valor:

- como ruta, nombre de un paquete o nombre de otra tarea;
- dentro de un archivo que es un script;
- en un comando que lee otro shell, como `bash -c "..."` y `ssh host "..."`.

## El día a día

| Quiero | Comando |
|---|---|
| Ver quién tiene acceso y cuándo entró por última vez | `cops user list` |
| Cambiar dónde puede ejecutar tareas alguien | `cops user edit maria --project shop --on web,db` |
| Cambiar qué tareas puede ejecutar alguien | `cops user edit maria --project shop --tasks check-disk` |
| Cambiar el rol | `cops user edit maria --project shop --role viewer` |
| Quitarle un proyecto a alguien | `cops user edit maria --project shop --no-access` |
| Dar un token nuevo, porque el anterior se perdió o se filtró | `cops user token maria` |
| Quitar a alguien | `cops user delete maria` |

Todo se aplica al momento. Un token nuevo también anula todas las claves de esa persona y cierra la sesión en todos sus navegadores.

Para ver quién ejecutó cada cosa, usa `cops execution list`. Si no aparece ningún nombre, fue el propietario. Quién cambió qué está en la [auditoría](audit.md). No lo busques en los registros de cada servidor: allí, todo entra con la clave SSH del servidor de capiops.

Estos usuarios son solo de capiops. Para crear un usuario de Linux dentro de los servidores, usa el módulo [`user`](../tasks/builtin.md) en una tarea.

## Claves para programas

Un script, u otro programa que usa la [API](../internals.md#la-api), necesita una clave. Crea una para cada programa, para poder anular solo esa:

```bash
cops key create capiflow --read-only
```

Con `--read-only`, la clave ve todo lo que ves tú y no cambia nada. Sin esa opción, hace todo lo que haces tú.

| Quiero | Comando |
|---|---|
| Crear una clave que hace todo lo que hago yo | `cops key create backup_script` |
| Ver mis claves y cuándo se usó cada una por última vez | `cops key list` |
| Anular una clave | `cops key delete capiflow` |

Puedes hacer lo mismo en **Settings** (ajustes), en el panel web. Cada persona ve solo sus propias claves, y una clave nunca puede más que su usuario.

El programa envía la clave en cada petición, en la cabecera `Authorization: Bearer cops_...`. Todas empiezan por `cops_`, para que una clave olvidada en un archivo o en un registro sea fácil de reconocer.

El servidor no guarda los tokens ni las claves, solo un hash, un código que basta para comprobarlos. Por eso no puede volver a mostrarlos.
