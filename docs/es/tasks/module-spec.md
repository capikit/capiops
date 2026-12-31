# El protocolo de los módulos

Esta página describe todo lo que capiops y un [módulo](modules.md) se dicen. Con ella, cualquiera puede escribir un módulo sin ayuda, o un SDK que lo haga más fácil en algún lenguaje. `pkg/sdk`, para Go, es el que mantiene capiops, y la referencia para los demás.

Esta es la **versión 1** del protocolo. Los mensajes no llevan ese número: el `2.0` que aparece en ellos es la versión de [JSON-RPC](https://www.jsonrpc.org/specification).

**DEBE** y **NO DEBE** marcan aquello con lo que cuenta el otro lado. **DEBERÍA** marca lo que es mejor, salvo que haya un buen motivo para hacer otra cosa. **PUEDE** marca una elección libre.

## Cómo se ejecuta

- Un módulo es un solo programa. capiops lo inicia en el servidor, sin argumentos, una vez por cada paso y cada servidor.
- Recibe una [petición](#la-petición) por stdin, que después se cierra, y da una [respuesta](#la-respuesta) por stdout. Luego DEBE terminar.
- Se ejecuta como el usuario de la tarea: el de SSH, o root con `sudo: true`.
- Nada se guarda de una ejecución a otra. Un módulo DEBE mirar cómo está el servidor ahora, y DEBE responder `changed: false` cuando no hay nada que hacer.
- NO DEBE contar con la carpeta en la que empieza, con el nombre de su propio archivo, ni con ningún otro archivo de su carpeta en el proyecto: solo el programa va al servidor.
- No hay límite de tiempo, a no ser que el paso tenga un [`time_limit`](tasks.md#time_limit). Cuando se acaba, el programa y todo lo que inició reciben un SIGTERM y, 5 segundos después, se cierran a la fuerza. Cuando alguien detiene la tarea, o se pierde la conexión, el programa y todo lo que inició se cierran sin aviso. Así que la siguiente ejecución DEBE poder continuar un trabajo que quedó a medias.
- NO DEBE preguntar nada: no hay nadie delante.

## La petición

Una línea de JSON, en UTF-8:

```json
{"jsonrpc":"2.0","id":1,"method":"run","params":{"check":false,"part":"page","params":{"name":"index","text":"Hello"}}}
```

| Campo | Qué es |
|---|---|
| `jsonrpc` | Siempre `"2.0"` |
| `id` | Siempre `1` en esta versión. Un SDK DEBE repetir el que llegó, sea cual sea. Un script pequeño PUEDE escribir `1` |
| `method` | Siempre `"run"`. Un SDK DEBERÍA responder a cualquier otro con un [error](#errores) que tenga su nombre, sin hacer nada. Un script pequeño PUEDE no mirarlo |
| `params.check` | `true` cuando [nada puede cambiar](#--check). Siempre está |
| `params.part` | La [parte](#partes) que usa el paso. No está en un módulo sin partes |
| `params.params` | Las [opciones](#las-opciones) del paso, por nombre. Siempre está, aunque esté vacío |

Los campos pueden llegar en cualquier orden, y cualquier letra puede venir escrita como un escape, como `\u003c` en lugar de `<`. Así que un módulo DEBERÍA leerla con un lector de JSON de verdad. DEBE ignorar los campos que no conoce.

## Las opciones

Todas las opciones de `module.yaml` están siempre en la petición, y cada valor es **siempre un texto**. Una opción que no se indicó llega con su `default` o, si no tiene, vacía: `""`. Para un módulo, vacía y no indicada son lo mismo.

capiops revisa el `type` antes de ejecutar nada. Esto es lo que llega en el texto:

| `type` | Qué llega |
|---|---|
| `text`, o ninguno | Lo que se escribió. Una lista o un grupo que alguien escribió ahí llega como JSON |
| `number` | Dígitos, quizá con `-` delante y decimales después de un punto: `-3`, `1.50` |
| `bool` | `true` o `false` |
| `size` | Un número, quizá con decimales, y su unidad, en mayúsculas o minúsculas: `512MB`, `1.5gb`, `4 GiB`, `4G`. Las unidades son `K`, `M`, `G` y `T`, solas o con `B` o `iB`, y 1 KB son siempre 1024 bytes |
| `list` | Una lista JSON, como `[80,"443"]`, o el texto que se escribió: un solo valor, o varios con comas, como `80, 443` |
| `map` | Un objeto JSON, como `{"a":1.10}` |

- Dentro de una lista o de un grupo, un número queda como se escribió. Un SDK DEBERÍA entregarlo como el texto `1.10`, y no como el número 1.1, y NO DEBE perder dígitos de uno largo.
- `null` ahí DEBERÍA ser lo mismo que un texto vacío.
- Los valores ahí son simples: un texto, un número, `true`, `false` o `null`. capiops no busca otra lista u otro grupo dentro, así que un SDK DEBERÍA rechazarlo con un error.
- Si la opción tiene `values`, lo que llega es uno de ellos, o nada. En una lista, esto vale para cada elemento, y un texto con comas se rechaza.
- Si una opción está mal por un motivo que solo conoce el módulo, la respuesta es un [error](#errores), antes de cambiar nada. El error DEBERÍA tener el nombre de la opción, y todas las que están mal a la vez.

### En el entorno

Para facilitar los scripts, las mismas opciones son también variables de entorno, con los mismos nombres: `$name`. `$CAPIOPS_PART` es la parte. También están las [variables del servidor](../projects/hosts.md#variables) y lo que se [sabe de él](tasks.md#sobre-el-servidor), con `_` en lugar del punto, como `$host_os`. Si una opción tiene el mismo nombre que una de estas, vale el valor de la opción.

Una variable del servidor que tiene un secreto, o más de 64 KB, no está. Un SDK DEBERÍA leer las opciones de la petición, y no de aquí. El resto del entorno cambia de un servidor a otro.

## La respuesta

Una línea de JSON, en UTF-8:

```json
{"jsonrpc":"2.0","id":1,"result":{"changed":true,"message":"wrote index","data":{"path":"/srv/site/index.html"}}}
```

| Campo | Qué es |
|---|---|
| `jsonrpc` | DEBE ser `"2.0"` |
| `id` | DEBE ser el de la petición |
| `result.changed` | DEBE ser `true` si cambió algo en el servidor, o `false` |
| `result.message` | Un texto corto junto al paso, como lo que cambió. PUEDE estar vacío o no estar |
| `result.data` | Lo que [devuelve](#devolver-algo): un objeto. PUEDE no estar |

- DEBE haber exactamente una respuesta, con `result` o con `error`, y nunca los dos.
- DEBE estar en una línea propia, que empieza con `{`. Lo que se escribió antes sin un salto de línea quedaría pegado a ella, así que un SDK DEBERÍA escribir primero un salto de línea.
- Después de ella, el programa DEBE terminar con el código `0`. Con otro código, el paso falla incluso con una respuesta buena.

### Errores

```json
{"jsonrpc":"2.0","id":1,"error":{"code":1,"message":"the disk is full"}}
```

- `message` es lo que lee la persona. NO DEBE estar vacío, y DEBERÍA decir qué hacer.
- `code` DEBE ser un número entero. Es `1` cuando no hay nada mejor: capiops no lo mira.
- Después de un error, el programa DEBERÍA terminar con el código `1`. El paso falla con cualquier código, y un SDK NO DEBE terminar con `0`.
- Si el programa termina con otro código y sin respuesta, el paso también falla, y el mensaje tiene solo el código. Si termina con `0` y sin respuesta, el paso falla con `the module ended without an answer`.
- Un SDK DEBE responder con un error cuando el módulo dice que algo salió mal, y también cuando no puede leer la petición, porque no es JSON. DEBERÍA hacer lo mismo, sin ejecutar el módulo, con un JSON que no tiene `method` o no tiene `params`. Y también con lo que nadie esperaba, como una excepción.

### Todo el resto de la salida

Cualquier otra línea de stdout, y todo stderr, es la salida del paso, también cuando es JSON sin `"jsonrpc":"2.0"`. Un módulo PUEDE escribir ahí libremente, pero NO DEBE escribir líneas con `"jsonrpc":"2.0"` que no estén en esta página.

NO DEBE dejar un programa en marcha con su stdout o su stderr abierto.

## Decir qué está haciendo

Antes de la respuesta, un módulo PUEDE decir qué está haciendo ahora, tantas veces como quiera:

```json
{"jsonrpc":"2.0","method":"progress","params":{"message":"downloading","percent":40}}
```

Este mensaje no tiene `id`, y no hay respuesta para él. `message` es un texto de una línea. `percent` es opcional, y DEBE ser un número entero de 0 a 100. Un SDK DEBE enviarlo en el momento, y no guardarlo hasta el final. Solo lo ve quien está mirando, así que nada importante puede estar solo ahí.

## `--check`

Con `cops run --check`, alguien quiere saber qué cambiaría:

- Sin `check: true` en `module.yaml`, el programa no se ejecuta.
- Con él, la petición tiene `check: true`, y el módulo NO DEBE cambiar nada en el servidor. Responde como si lo hubiera hecho: el mismo `changed`, y el mismo `message`.
- Aun así, capiops PUEDE elegir no ejecutarlo. Un módulo NO DEBE contar con un `--check` anterior.

Un SDK DEBERÍA tener un solo lugar donde las cosas cambian, y ese lugar mira `check` por sí mismo, para que quien escribe un módulo no tenga que hacerlo.

## Devolver algo

`data` tiene lo que un paso guarda con [`save_as`](tasks.md#save_as). Tiene nombres, y el valor de cada uno es un texto, un número, `true` o `false`, una lista o un grupo. Cada nombre DEBE estar en `returns`, en `module.yaml`: un paso no puede usar `save_as` con un módulo que no tiene `returns`. Un módulo DEBERÍA dar los mismos nombres cuando nada cambió.

Un número llega a los siguientes pasos como se escribió. Con `--check` y `changed: true`, `data` no se guarda, porque todavía no existe.

## Partes

Un módulo que se ocupa de [más de una cosa](modules.md#partes) tiene `parts` en `module.yaml`, y siempre recibe una de ellas en `part`. Las opciones del módulo y las de la parte llegan juntas, en `params.params`. Una parte que el programa no conoce DEBE ser un error.

## Secretos

- Una opción puede tener una contraseña de la caja fuerte. Llega en texto plano, como cualquier otra, y nada en la petición dice que es un secreto.
- Un módulo NO DEBE escribirla en ningún sitio: ni en una respuesta, un error, un progreso o la salida, ni en los argumentos de otro programa, que cualquier usuario del servidor puede ver.
- capiops oculta los valores de la caja fuerte que encuentra, pero un módulo NO DEBE contar con ello. No puede reconocer una contraseña que se modificó, ni una que creó el módulo.

## module.yaml

Está en la carpeta del módulo, junto al programa. Un campo que no está aquí es un error.

| Campo | Qué es |
|---|---|
| `module` | Obligatorio. El nombre de la carpeta: letras, números, `-`, `_` y `.`, con una letra o un número primero, y hasta 64 |
| `run` | Obligatorio. El [programa](#el-programa), desde esta carpeta |
| `description` | Qué hace |
| `check` | `true` si el programa [respeta `check`](#--check). Sin él, `false` |
| `params` | Las opciones, por nombre: letras minúsculas, números y `_`, sin empezar con un número. Lo que va en cada una está en [la guía](modules.md#el-tipo-de-cada-opción) |
| `returns` | Lo que [devuelve](#devolver-algo): cada nombre, y qué es |
| `parts` | Las [partes](#partes), por nombre: una letra minúscula, y luego hasta 40 letras minúsculas, números, `-` o `_`. Cada una tiene `description`, `params` y `returns`. Con partes, `returns` va solo en ellas, y una opción no puede estar en el módulo y en la parte |
| `version` | Su versión, como `1.0.0`. Solo la necesita uno oficial |
| `needs` | El capiops más antiguo con el que funciona, como `v0.2.0`. capiops solo mira el de los módulos oficiales |

Un `default` se puede escribir con cualquier `type`, y gana a `required`. El único `${{ }}` que puede tener es un secreto de la caja fuerte.

## El programa

`run` es un solo archivo. DEBE empezar con `#!`, y terminar sus líneas como en Linux, o ser un programa compilado para Linux (ELF).

Uno compilado tiene un archivo para cada tipo de procesador. Con `run: mine`, son `mine-amd64` y `mine-arm64`, y capiops envía el del servidor. Si hay un archivo `mine`, ese vale para todos. Un programa compilado DEBERÍA no necesitar nada en el servidor, ni siquiera una biblioteca.

Se borra del servidor cuando termina. Solo se queda uno compilado con un archivo para cada procesador, en una carpeta privada de capiops, para no enviarlo otra vez. Después de una semana sin uso, se puede borrar.

## Límites

| Qué | Cuánto |
|---|---|
| Una opción | Menos de 128 KB, porque Linux no acepta más en una variable de entorno |
| La línea de la respuesta, con su `data` | 1 MB |
| La salida de un paso | Se guardan los últimos 256 KB |
| El progreso | Una línea con 200 letras, y 4 veces por segundo. El resto no se muestra |

## Qué puede cambiar

Dentro de la versión 1, solo se añaden cosas que nadie está obligado a conocer:

- Un campo opcional, en la petición, en la respuesta, en el progreso o en `module.yaml`.
- Una variable de entorno, con un nombre que empieza con `CAPIOPS_` o `host_`.
- Un `type` de opción, que solo llega a quien lo pide.

Hace falta una versión nueva para quitar un campo, darle otro significado u otro tipo, hacerlo obligatorio, cambiar cómo se escribe una opción, o enviar otro `method`.

- **Lo que promete capiops:** un módulo que estaba bien para la versión 1 funciona en todo capiops más nuevo, sin volver a compilarlo. Si un día hay una versión 2, solo la recibe un módulo que la pida.
- **Con lo que puede contar un módulo:** todo lo que está en esta página, y nada más. Lo que vio una vez y no está aquí puede cambiar.
- **Con un capiops más antiguo:** ignora un campo que no conoce en la respuesta, pero rechaza un `module.yaml` que tenga un campo así.

Lo que dice cada lado está escrito en `pkg/sdk/testdata`, y se prueba desde los dos lados. Lo que está ahí nunca cambia.

## Hacer un SDK

Un SDK tiene la forma que es natural en su lenguaje. Está bien cuando un módulo hecho con él sigue esta página, y hay una manera de probarlo que no depende del lenguaje.

1. Haz el módulo `example` con tu SDK, como lo describe `scripts/conformance/example/module.yaml`.
2. Pruébalo, con [Go](https://go.dev) instalado y en una copia del [repositorio](https://github.com/capikit/capiops). Lo que va al final es cómo empieza tu programa:

```bash
go run ./scripts/conformance ./my-example
go run ./scripts/conformance python3 my_example.py
```

Ejecuta el programa una vez por cada caso, dice `ok` o `failed` y por qué, y termina con `0` solo cuando todos están bien. Su carpeta también tiene el mismo módulo con `pkg/sdk`, en `example/go`, y sin ningún SDK, en `example/example.py`.

### El ejemplo

| Parte | Qué hace |
|---|---|
| `file` | Hace que el archivo `path` tenga exactamente `text` o, con `state: absent`, que no exista. Su mensaje es `created PATH`, `changed PATH`, `deleted PATH` o, cuando no había nada que hacer, vacío. Devuelve `path` |
| `options` | No cambia nada y devuelve sus opciones, cada una en su tipo: `number` como número, `flag` como `true` o `false`, `size` en bytes, y `list` y `map` solo con textos dentro. Una que llegó vacía no está en `data` |
| `talk` | Escribe `say` en stdout, tal cual, sin un salto de línea al final. Después dice el progreso `copying`, con 40 por ciento, y `almost done`, sin porcentaje. Al final, falla con el mensaje `fail`, si no está vacío |

- Todo error termina con el código `1`.
- Sin `part`, hace lo mismo que `file`. capiops nunca le hace eso a un módulo con partes: aquí es solo para probar una petición sin ella.

### Los casos

Están en `scripts/conformance/cases.json`, solo datos, para que las pruebas de un SDK también puedan leerlos. En todos los textos, `{dir}` es una carpeta nueva, y `{long}` es un texto con 100.000 veces la letra `x`.

| Campo | Qué es |
|---|---|
| `name` | De qué trata |
| `before` | Los archivos que están en `{dir}` antes, y lo que tienen. Sin él, ninguno |
| `stdin` | Lo que recibe el programa: un objeto va en una línea, y un texto va tal cual |
| `after` | Todos los archivos que tienen que estar en `{dir}` después |
| `output` | Líneas que tienen que estar en la salida |
| `progress` | El `params` de cada progreso, en orden. Sin él, ninguno |
| `result` | Lo que tiene que tener la respuesta. `message` o `data` vacíos son lo mismo que ninguno |
| `error` | Textos que tiene que tener el mensaje del error. Nunca puede estar vacío |
| `exit` | El código con el que termina el programa |

El `id` de la respuesta tiene que ser el de `stdin`, cuando es una petición. El programa también recibe las opciones en el entorno, como lo hace capiops.
