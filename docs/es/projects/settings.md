# Ajustes

Las opciones están en dos archivos llamados `config.yaml`, y capiops sabe a cuál va cada una:

- **En `~/.config/capiops`, para todos los proyectos:** dónde se abre el [panel web](../interfaces/web.md), el registro, y cuánto tiempo queda abierta la caja fuerte.
- **En la carpeta de un proyecto, solo para él:** cuántos servidores a la vez, cuánto historial se guarda, qué servidores esperan una [aprobación](../server/approvals.md), los ajustes de SSH, lo que [se queda en los servidores](../internals.md#el-ayudante-que-se-queda), y más lugares con tareas.

Todas las opciones están en ellos, explicadas y comentadas: mientras estén así, se usan los valores por defecto. El primero se crea cuando cambias algo.

Para cambiar una:

```bash
cops config edit forks 20
```

| Comando | Qué hace |
|---|---|
| `cops config list` | Muestra los ajustes en uso |
| `cops config edit NAME VALUE` | Cambia una opción. El resto del archivo y los comentarios quedan como están |
| `cops config edit` | Abre el archivo del proyecto en tu editor y solo lo guarda si está bien |
| `cops config reset NAME` | Vuelve al valor por defecto |

También puedes cambiarlos en **Settings** (ajustes), en el panel web (los de un proyecto están en su menú), o editando el archivo directamente. Lo que está abierto usa el valor nuevo **al momento**, incluso cuando cambia la dirección. Si el archivo tiene un error, te avisa y mantiene los ajustes anteriores.

La terminal y el panel web pueden cambiar el archivo al mismo tiempo: uno espera al otro, y nadie lee medio archivo.

## Una lista

Tres opciones son listas de carpetas para compartir entre proyectos, además de las del proyecto: `task_dirs`, con [tareas](../tasks/tasks.md#tareas-de-otras-carpetas), `host_dirs`, con [servidores](hosts.md#más-archivos), y `module_dirs`, con [módulos](../tasks/modules.md#de-otras-carpetas). En el comando y en la variable de entorno, sepáralas con comas:

```bash
cops config edit task_dirs "~/shared/tasks, /srv/team/tasks"
```

## El registro

El panel web cuenta en su terminal, y [un servidor](../server/server.md) en su registro, las ejecuciones que empiezan y lo que sale mal. Con `log_level` eliges cuánto: `debug` muestra también cada petición, y `warn` y `error` muestran menos. Ningún token ni contraseña va allí. Cada cambio de la [auditoría](../server/audit.md) está allí con cualquier nivel.

```bash
cops config edit log_level debug
```

## Qué gana

De lo más fuerte a lo más débil:

1. La opción del comando, como `--listen` o `--forks`.
2. La variable de entorno, como `CAPIOPS_FORKS`.
3. `config.yaml`.
4. El valor por defecto.

Los accesos a [servidores](../server/server.md) no están aquí: están en `ctl.yaml`, en `~/.config/capiops`.

Las contraseñas no van en `config.yaml`. Su lugar es la [caja fuerte](vault.md).
