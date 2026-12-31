# En la terminal

Todo en capiops se puede hacer con el comando `cops`. Aquí tienes la lista de comandos y las formas de recibir las respuestas en un formato que pueda leer un script u otro programa.

## Todos los comandos

No hace falta recordar los nombres. Si dejas uno fuera, como en `cops run`, aparece una lista para elegir. Además, todos los comandos explican lo que hacen con `--help`.

### Ejecutar algo en los servidores

| Quiero | Comando |
|---|---|
| Ejecutar un comando ahora | `cops exec web -- df -h` |
| Entrar en un servidor | `cops ssh web1` |
| Ver qué cambiaría una tarea | `cops run site --check` |
| Aplicar una tarea | `cops run site` |
| Aplicarla solo en algunos servidores | `cops run site --on web1,web2` |
| Ejecutarla otra vez solo donde falló | `cops run site --failed` |
| Ver la salida de cada paso | `cops run site -v` |
| Ver qué se hace detrás de cada paso | `cops run site -vv` |
| Ver qué se ejecutó, o se está ejecutando | `cops execution list` |
| Seguir o revisar una ejecución | `cops execution show 12` (sin número, la última) |
| Parar una ejecución | `Ctrl+C`, o `cops execution stop 12` en otra terminal |

### Cambiar el proyecto

| Quiero | Comando |
|---|---|
| Ver la lista de servidores y de tareas | `cops host list` y `cops task list` |
| Añadir un servidor | `cops host create web1 192.0.2.10 --user root` |
| Empezar una tarea en mi editor | `cops task create site` |
| Empezar desde una ya hecha | `cops template list` y `cops task create shop --from nginx` |
| Cambiar una tarea, o los servidores | `cops task edit site` y `cops host edit` |
| Ver las opciones de un módulo | `cops module show copy` |
| Buscar errores en los archivos | `cops lint` |
| Guardar una contraseña | `cops vault set db_password` |
| Abrir la caja fuerte por un tiempo | `cops vault open` |

### Ocuparte de lo demás

| Quiero | Comando |
|---|---|
| Ver dónde está cada cosa | `cops status` |
| Crear un proyecto, o ver todos | `cops init shop` y `cops project list` |
| Cambiar de proyecto | Entra en su carpeta, o usa `--project shop` en cualquier comando |
| Guardar todos los proyectos en un archivo | `cops backup` |
| Cambiar un ajuste | `cops config edit forks 20` |
| Pasar una respuesta a otro programa | `cops host list -o json` |
| Usar el navegador | `cops ui` |
| Conectar un agente de IA | `cops mcp`, que [inicia el propio agente](ai.md) |
| Usar el capiops de [un servidor](../server/server.md) | `cops login 192.0.2.10:7070` |

### Cómo funcionan los nombres

La mayoría de los comandos dice **la parte del proyecto y qué hacer con ella**, como `cops task list`. Los verbos son siempre los mismos: `list`, `show`, `create`, `edit` y `delete`. Un comando que vale para todo el proyecto tiene una sola palabra, como `run` o `lint`.

El plural y `ls` también funcionan, así que `hosts ls` hace lo mismo que `cops host list`.

## Elegir el formato de la respuesta

En la terminal, la respuesta sale con colores y marcos, para que la lea una persona. Cuando envías la salida a un archivo o a otro programa, se convierte en texto simple. Para elegir otro formato, usa `-o`:

```bash
cops host list -o json
cops exec all -o text -- uptime
cops run site -o yaml > result.yaml
```

| Formato | Qué es |
|---|---|
| `pretty` | Colores, marcos y un resumen. Es lo normal en una terminal |
| `text` | Columnas simples, con una línea para cada cosa. Es lo normal en una tubería (pipe) o en un archivo |
| `json` | Todos los datos, para otro programa |
| `yaml` | Los mismos datos que `json`, más fáciles de leer |
| `jsonpath='...'` | Solo la parte que pidas, con un valor en cada línea |

En `cops exec`, escribe `-o` antes del `--`, porque todo lo que va después forma parte del comando que se envía al servidor.

## Filtrar con grep y awk

En una tubería el texto ya es simple, así que no necesitas ninguna opción. Cada línea empieza con el nombre, y todo lo que salió mal lleva la palabra `failed`:

```bash
cops run site | grep failed
cops host list | awk 'NR>1 {print $1}'
```

Por la tubería solo pasa la respuesta. Los errores y avisos de `cops`, el progreso y las preguntas de contraseña van a la salida de error (stderr), y así no se mezclan con ella.

## Sacar solo una parte de los datos

Con `jsonpath` sacas solo los valores que quieres, sin instalar otro programa. Los textos salen sin comillas:

```bash
cops host list -o jsonpath='$[*].name'
cops exec all -o jsonpath='$.results[*].result.output' -- hostname
cops execution list -o jsonpath='$[?@.state=="running"].id'
```

| Parte | Qué significa |
|---|---|
| `$` | Todos los datos |
| `[*]` | Cada elemento de una lista |
| `[?...]` | Solo los elementos que cumplen una condición |

Para saber los nombres de los campos, ejecuta el mismo comando con `-o json`. Son los mismos que en la [API](../internals.md). La forma con llaves y sin el `$` también funciona, como en `jsonpath='{[*].name}'`.

## Usarlo en un script

`cops run` y `cops exec` terminan con error cuando falla un servidor, sea cual sea el formato, y así el script puede parar ahí. En un script, `cops` no abre listas para elegir.

Con `json`, `yaml` y `jsonpath`, toda la respuesta llega de una vez, cuando termina el comando.

Los comandos que cambian algo también responden con datos. Siempre están `kind`, `name` y `result`, y el resultado es una o dos palabras, como `created`, `deleted` o `unchanged`:

```bash
cops host create web1 192.0.2.10 --yes -o json
cops vault set db_password -o jsonpath='$.result' < password.txt
```

En el primer ejemplo, `--yes` confía en el servidor sin que nadie compare su identidad. Úsalo solo con un servidor que acabas de crear, o en una red en la que confías.

**Cuida dónde guardas estas respuestas.** Los valores de la caja fuerte y tus claves de acceso nunca aparecen en ellas, pero lo que escribió un comando en el servidor sí, y ahí puede haber algo privado.

<details>
<summary><b>Los comandos que no aceptan <code>-o</code></b></summary>

- Los que quedan abiertos o hablan con otro programa: `cops ui`, `cops ssh`, `cops mcp`, `cops lsp` y `cops completion`.
- Los que se usan en el propio ordenador del servidor de capiops: `cops server`.
- Los que muestran una clave o un código nuevo: `cops key create`, `cops user create` y `cops user invite`.
- `cops approval approve`, porque solo una persona puede aprobar.

</details>
