# Ajustes

capiops funciona sin configurar nada. Cuando quieres algo distinto, como más servidores a la vez u otro puerto para el panel web, cambias un ajuste.

## Cambiar un ajuste

En la terminal, indica el nombre del ajuste y el valor nuevo:

```bash
cops config edit forks 20
```

En el navegador, usa **Configuración**. Los de un proyecto están en el menú del proyecto. El valor nuevo vale **al momento**, también en un panel que ya está abierto, e incluso cuando cambias su dirección.

Estos son los comandos:

| Comando | Qué hace |
|---|---|
| `cops config list` | Muestra los ajustes y los valores en uso |
| `cops config edit NAME VALUE` | Cambia un ajuste. El resto del archivo y los comentarios quedan como están |
| `cops config edit domain NAME` | En un servidor de capiops, [su nombre](../server/server.md#un-nombre-sin-el-aviso) |
| `cops config edit sign_in` | En un servidor de capiops, [la cuenta de una empresa](../server/sign-in.md#la-cuenta-de-una-empresa) |
| `cops config edit` | Abre el archivo del proyecto en tu editor y solo lo guarda si no tiene errores |
| `cops config reset NAME` | Devuelve un ajuste a su valor por defecto |

## Dónde están los ajustes

Hay dos archivos llamados `config.yaml`. El comando sabe en cuál va cada ajuste, así que solo necesitas esto si quieres editarlos a mano.

**Para todos los proyectos**, en `~/.config/capiops`. Este archivo se crea la primera vez que cambias uno de sus ajustes:

| Ajuste | Qué controla |
|---|---|
| `listen` | Dónde se abre el [panel web](../interfaces/web.md) |
| `log_level` | Cuánto aparece en [el registro](#el-registro) |
| `vault_minutes` | Cuánto tiempo queda abierta la [caja fuerte](vault.md#cuánto-tiempo-queda-abierta) |
| `audit_days` | Cuántos días guarda la [auditoría](../server/audit.md), como mínimo 30 |
| `agents` | En un servidor, lo máximo que puede hacer un agente de IA |
| `run_here` | En un servidor, si una tarea puede ejecutarse en el propio servidor, con `hosts: here` |

**Para un solo proyecto**, en su carpeta:

| Ajuste | Qué controla |
|---|---|
| `forks` | Cuántos servidores trabajan a la vez |
| `keep_runs` | Cuántas ejecuciones quedan en el historial |
| `approval` | Qué servidores esperan una [aprobación](../server/approvals.md) antes de que se ejecute algo en ellos |
| `ssh_config` | Otro archivo para usar en lugar de `~/.ssh/config` |
| `ssh_seconds` | Cuánto tiempo queda abierta una conexión para el próximo comando |
| `keep_helper` | Si el [pequeño programa de capiops](../internals.md#el-ayudante-que-se-queda) se queda en los servidores, para que la próxima ejecución sea más rápida |
| `lint_ignore` | Qué avisos no muestra `cops lint` |
| `task_dirs`, `host_dirs`, `module_dirs` | [Carpetas compartidas](#compartir-carpetas-entre-proyectos) con otros proyectos |

Cada archivo tiene todos sus ajustes, con una explicación y el valor por defecto. Empiezan como comentarios, con `#` delante, y un ajuste que está como comentario usa su valor por defecto.

Si guardas un archivo con un error, capiops te avisa y sigue usando los ajustes anteriores. También puedes usar la terminal y el navegador al mismo tiempo, porque uno espera a que el otro termine de escribir.

## Compartir carpetas entre proyectos

Tres ajustes añaden carpetas a las que ya tiene el proyecto:

| Ajuste | Qué hay en las carpetas |
|---|---|
| `task_dirs` | [Tareas](../tasks/tasks.md#tareas-de-otras-carpetas) |
| `host_dirs` | [Servidores](hosts.md#más-archivos) |
| `module_dirs` | [Módulos](../tasks/modules.md#de-otras-carpetas) |

Si hay más de una carpeta, sepáralas con comas:

```bash
cops config edit task_dirs "~/shared/tasks, /srv/team/tasks"
```

## El registro

El registro muestra las ejecuciones que empiezan y lo que sale mal. El panel web lo escribe en la terminal donde lo abriste, y [un servidor](../server/server.md) lo escribe en su propio registro.

Si estás investigando un problema, `debug` muestra también cada petición:

```bash
cops config edit log_level debug
```

El valor por defecto es `info`. Para ver menos, usa `warn` o `error`. Los cambios que van a la auditoría aparecen en cualquier nivel, y las contraseñas, los códigos y las claves no aparecen nunca.

## Cuando un ajuste está en más de un lugar

capiops usa el primer valor que encuentra, en este orden:

1. La opción del comando, como `--listen` o `--forks`.
2. La variable de entorno, que es el nombre del ajuste en mayúsculas después de `CAPIOPS_`, como `CAPIOPS_FORKS`. En una lista, separa los valores con comas.
3. El archivo `config.yaml`.
4. El valor por defecto.

## Lo que no está en estos archivos

Las contraseñas no van en `config.yaml`: guárdalas en la [caja fuerte](vault.md). Los accesos que hiciste a [servidores](../server/server.md) de capiops están en otro archivo, `~/.config/capiops/ctl.yaml`.
