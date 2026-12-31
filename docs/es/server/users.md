# Usuarios

Los usuarios existen solo en un capiops [instalado en un servidor](server.md), donde otras personas entran por el panel web, por la API o desde su terminal. En tu propio ordenador solo estás tú. Los comandos de esta página tratan del servidor central en uso.

Cada uno tiene su propio token. Si pierdes el móvil, borras solo el del móvil.

```bash
cops user create phone --role admin --all-projects
cops user create maria --project shop --role operator --on web
```

El token aparece una sola vez, ya dentro del enlace. capiops guarda solo un hash de él. Lo mismo se puede hacer en el panel web, en Users (usuarios).

## En qué proyectos

Un usuario ve solo los [proyectos](../projects/projects.md) que le das, cada uno con su propio rol: Maria puede ejecutar tareas en `shop`, solo mirar `clinic`, y no saber que existe un tercero. `--all-projects` los da todos, también los que crees después.

```bash
cops user edit maria --project clinic --role viewer
cops user edit maria --project clinic --no-access
```

## Qué puede hacer cada rol

| | viewer | operator | admin |
|---|---|---|---|
| Ver servidores, tareas, archivos del proyecto, ejecuciones y sus salidas | sí | sí | sí |
| Ejecutar las tareas que existen, en los servidores de `--on`: todas, o [solo algunas](#solo-algunas-tareas) | | sí | sí |
| Parar una ejecución | | solo las suyas | sí |
| Ejecutar comandos con `exec`, cambiar archivos y ajustes | | | sí |
| Guardar contraseñas en la caja fuerte, y añadir servidores | | | sí |

Lo que es de todos los proyectos pide un admin de todos los proyectos: crear un proyecto, los usuarios, los ajustes generales, crear, abrir y cambiar la caja fuerte, y la copia de seguridad de todo.

**Un admin de un proyecto es alguien a quien le confías todo.** La página le muestra solo ese proyecto, pero una tarea también puede [ejecutar comandos en el propio servidor central](../tasks/tasks.md#here), donde están los demás proyectos. Para dar solo una parte, usa operator.

No hay un rol solo para editar tareas, porque quien escribe una tarea puede ejecutar cualquier cosa en los servidores.

Un operator ejecuta una tarea tal como se escribió:

- Da solo las variables que no tienen valor, y no las que ya tienen uno.
- No puede pedir `sudo` en una tarea que no lo tiene.
- No puede tomar un archivo del servidor central que esté fuera del proyecto.
- Un valor nunca se convierte en un comando en `run` ni en `cron`. Pero lo elige el operator, así que piensa en qué hace la tarea con una variable sin valor: como ruta, como nombre de un paquete, como nombre de otra tarea, dentro de un archivo que es un script, o en un comando que lee otro shell, como `bash -c "..."` y `ssh host "..."`.

Una tarea puede usar los secretos de la caja fuerte sin que el operator los vea, pero antes un admin de todos los proyectos tiene que abrir la caja fuerte.

## Solo algunas tareas

Un operator ejecuta todas las tareas del proyecto, también las que se crean después. Con `--tasks`, solo las que digas. Un equipo de soporte, por ejemplo, reinicia el sitio y mira el disco, pero no publica una versión nueva:

```bash
cops user create maria --project shop --role operator --on web --tasks restart-nginx,check-disk
cops user edit maria --project shop --tasks restart-nginx,check-disk,clean-logs
cops user edit maria --project shop --tasks all
```

Los nombres van separados por comas, y Tab los completa. En el panel web, elígelas en Users (usuarios). Un nombre que tiene una coma solo se puede elegir allí.

- Vale igual en la terminal, en el navegador, en la API y para un agente de IA. Las demás tareas se ven, pero no se ejecutan.
- `all` es cualquier tarea. Si una de las tuyas se llama de verdad `all`, cámbiale el nombre antes de dar solo esa.
- Una tarea que ejecuta otra, con [`task:`](../tasks/tasks.md), se ejecuta entera, aunque la otra no esté en la lista: lo decidió quien la escribió.
- Lo que cuenta es el nombre. Si una tarea cambia de nombre o se borra, el nombre se queda en la lista y no permite nada. **Si una tarea nueva toma ese nombre, queda permitida.**
- Un operator de todos los proyectos ejecuta todas las tareas. Para elegir algunas, da un proyecto cada vez.
- Una [programación](schedules.md) la hace un admin, así que no mira la lista de nadie.
- Para que alguien mire antes de que una tarea se ejecute en algunos servidores, usa las [aprobaciones](approvals.md).

## El día a día

| Quiero | Comando |
|---|---|
| Ver quién hay, y cuándo entró por última vez | `cops user list` |
| Cambiar dónde ejecuta alguien | `cops user edit maria --project shop --on web,db` |
| Cambiar qué tareas ejecuta alguien | `cops user edit maria --project shop --tasks check-disk` |
| Dejarle ejecutar todas las tareas otra vez | `cops user edit maria --project shop --tasks all` |
| Cambiar el rol | `cops user edit maria --project shop --role viewer` |
| Quitarle un proyecto | `cops user edit maria --project shop --no-access` |
| Retirar un token que se filtró, con todas sus claves y navegadores abiertos | `cops user token maria` |
| Quitar a alguien | `cops user delete maria` |

Todo vale al momento. `cops execution list` muestra quién ejecutó cada cosa. Si no aparece nadie, fue el responsable del servidor.

## Claves para programas

Un programa que usa la [API](../internals.md#la-api), como un script o capiflow, tiene una clave propia. La creas en **Settings** (ajustes), en el panel web, o aquí:

```bash
cops key create capiflow --read-only
```

| Quiero | Comando |
|---|---|
| Crear una clave que hace todo lo que hago yo | `cops key create backup_script` |
| Crear una que lo ve todo y no cambia nada | `cops key create capiflow --read-only` |
| Ver mis claves, y cuándo se usó cada una por última vez | `cops key list` |
| Retirar una | `cops key delete capiflow` |

Cada uno crea y ve solo las suyas, y una clave nunca hace más que su usuario. Todas empiezan por `cops_`, para que una clave encontrada en un archivo o en un registro sea fácil de reconocer.

El programa la envía en cada petición, en la cabecera `Authorization: Bearer cops_...`.

## Límites

- En los servidores, todo entra con la clave SSH del servidor central. Quién hizo qué está en el historial y en la [auditoría](audit.md) de capiops, y no en los registros de cada servidor.
- Un viewer ve las salidas de todas las ejecuciones, de todos los servidores del proyecto.
- Los usuarios de Linux, dentro de los servidores, son otra cosa: son del módulo [`user`](../tasks/builtin.md).
