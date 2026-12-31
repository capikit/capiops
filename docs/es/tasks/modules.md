# Tus propios módulos

Un módulo es lo que usa un paso para hacer algo, como `file` o `package`. Cuando ninguno de los que existen hace lo que necesitas, puedes escribir el tuyo, en cualquier lenguaje.

Antes, mira si hay un camino más corto:

- Para repetir los mismos pasos en varias tareas, [usa una tarea dentro de otra](tasks.md#una-tarea-dentro-de-otra).
- Para algo común, busca en los [módulos incluidos](builtin.md) y en los [oficiales](official.md), que instalas cuando los necesitas.

Un módulo tuyo vale la pena cuando hay que comprobar o decidir algo en el servidor antes de cambiarlo.

## Tu primer módulo

Este módulo se asegura de que un archivo tenga cierta línea. Un módulo es una carpeta en `modules/`, con dos archivos.

**1. Describe el módulo** en `module.yaml`: su nombre, sus opciones y qué programa ejecutar.

```yaml
# modules/setting/module.yaml
module: setting
description: Makes sure that a file has a setting
params:
  file: { required: true }
  line: { required: true }
run: setting.sh
check: true
```

**2. Escribe el programa.** Este es un script de shell. Cada opción llega como una variable, como `$file` y `$line`:

```bash
#!/bin/bash
# modules/setting/setting.sh
answer() { echo "{\"jsonrpc\":\"2.0\",\"id\":1,\"result\":{\"changed\":$1,\"message\":\"$2\"}}"; }

if grep -qxF -- "$line" "$file" 2>/dev/null; then
  answer false "already there"
  exit
fi
if ! grep -q '"check":true'; then
  echo "$line" >> "$file" || exit
fi
answer true "new line"
```

Primero mira: si la línea ya está, responde que nada cambió y termina. Si no está, escribe la línea y responde que cambió algo. Con `--check`, da la misma respuesta sin escribir.

**3. Úsalo en una tarea**, con `module.` y el nombre de la carpeta:

```yaml
# tasks/example-setting.yaml
- name: example-setting
  hosts: web
  sudo: true
  steps:
    - name: name of the database
      module.setting:
        file: /etc/hosts
        line: "10.0.0.5 db"
```

Después, mira qué haría con `cops run example-setting --check`.

En `module.yaml` va solo el nombre, sin `module.`. Puede ser incluso igual al de un módulo incluido, porque `module.file:` es el tuyo y `file:` es el de capiops.

El programa se ejecuta **en el servidor**, y no en tu ordenador. Se borra de allí cuando termina. Uno [compilado](module-spec.md#el-programa) puede quedarse algún tiempo, para no tener que enviarlo otra vez.

Esta guía tiene lo que necesita la mayoría de los módulos. Para ver cada detalle, o para hacer un SDK para otro lenguaje, mira [el protocolo](module-spec.md).

## Qué recibe

El programa recibe sus opciones de dos formas. Usa la que sea más fácil en tu lenguaje.

**Como variables de entorno**, que es lo más fácil en un script. Además de las opciones, están las [variables del servidor](../projects/hosts.md#variables) y lo que [se sabe de él](tasks.md#sobre-el-servidor), con `_` en lugar del punto: `$host_name`, `$host_os`.

**Como JSON**, en una línea en stdin. El formato es [JSON-RPC](https://www.jsonrpc.org/specification), un estándar sencillo para peticiones y respuestas:

```json
{"jsonrpc":"2.0","id":1,"method":"run","params":{"check":false,"params":{"file":"/etc/hosts","line":"10.0.0.5 db"}}}
```

En las dos formas, el valor de una opción es siempre un texto. Una lista o un grupo llega como JSON.

El módulo no ve lo que es de la tarea, como su `vars` o lo que un paso guardó con `save_as`. Dáselo en una opción: `file: ${{ path }}`.

## Qué responde

Cuando termina, el programa escribe una línea en stdout. `changed` dice si cambió algo, y `message` aparece al lado del paso:

```json
{"jsonrpc":"2.0","id":1,"result":{"changed":true,"message":"new line"}}
```

Si algo salió mal, responde con un error:

```json
{"jsonrpc":"2.0","id":1,"error":{"code":1,"message":"the file does not exist"}}
```

El paso también falla si el programa termina con un código de salida distinto de cero.

Usa `echo` y `print` con libertad, porque todo lo que no es un mensaje como estos pasa a ser la salida del paso.

## `--check`

Con `cops run --check`, nada puede cambiar en el servidor. Por eso, capiops solo ejecuta tu programa si escribes `check: true` en `module.yaml`.

Escríbelo solo si el programa mira el `check` que llega en la petición y, cuando es `true`, **no cambia nada**. Si lo escribes y el programa no lo mira, un `--check` cambiará tus servidores.

## El tipo de cada opción

En `params` puedes decir más sobre cada opción. Así, capiops rechaza un valor equivocado antes de ejecutar nada, y el editor y la interfaz web ofrecen la opción a quien escribe una tarea.

| En la opción | Qué hace |
|---|---|
| `description` | Dice para qué sirve |
| `required: true` | Quien usa el módulo tiene que darla |
| `default` | El valor cuando no se da ninguno |
| `type` | El tipo del valor: `text`, si no escribes nada, `number`, `bool` (`true` o `false`), `size` (como `4GB`), `list` o `map` |
| `values` | Los únicos valores que acepta, como `[present, absent]` |

El tipo sirve solo para comprobar. El programa sigue recibiendo un texto: `4GB` llega como `4GB`.

## Devolver algo

Un módulo puede dar valores a los siguientes pasos, como la ruta de un archivo que creó. En `module.yaml`, pon en `returns` el nombre de cada valor y qué es. En la respuesta, los valores van en `data`:

```json
{"jsonrpc":"2.0","id":1,"result":{"changed":true,"message":"wrote index","data":{"path":"/srv/site/index.html"}}}
```

La tarea los guarda con [`save_as`](tasks.md#save_as). Con `save_as: page`, los siguientes pasos usan `${{ saved.page.path }}`. Un valor también puede ser un número, una lista o un grupo. Si una tarea usa un nombre que no está en `returns`, `cops lint` y el editor muestran el error, y no se ejecuta nada. Cuando un valor puede no venir, usa `default`, como en `${{ saved.page.path | default('') }}`.

Con `--check`, si el módulo fuera a cambiar algo, los valores todavía no existen. Los pasos que los necesitan lo dicen.

## Decir qué está haciendo

Si el módulo tarda, puede decir por dónde va. Escribe una línea como esta antes de la respuesta, tantas veces como quieras:

```json
{"jsonrpc":"2.0","method":"progress","params":{"message":"downloading","percent":40}}
```

Quien está mirando lo ve al lado del paso, pero no se guarda en el historial. `percent` es opcional.

## En Python

```python
#!/usr/bin/env python3
import json, sys

request = json.load(sys.stdin)
params = request["params"]["params"]

print("this shows up in the output of the step")
print(json.dumps({"jsonrpc": "2.0", "id": 1, "result": {"changed": False, "message": "all good"}}))
```

El servidor debe tener Python, y muchos no lo tienen. Compruébalo con `cops exec all -- python3 --version`.

## En Go, Rust y otros lenguajes compilados

Un programa compilado no necesita nada instalado en el servidor. Haz un archivo para cada tipo de procesador. Con `run: mine`, son `mine-amd64` y `mine-arm64`. En Go:

```bash
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o modules/x/mine-amd64 .
```

## Partes

La mayoría de los módulos hace una sola cosa y no necesita esto. Pero un módulo puede ocuparse de varias cosas que van juntas, como la carpeta y las páginas de un sitio. Cada una es una **parte**, y el programa es el mismo para todas.

Las partes van en `parts`, cada una con sus propias opciones. Los `params` de fuera de las partes valen para todas:

```yaml
# modules/site/module.yaml
module: site
description: Looks after a site of plain files
params:
  root: { default: /srv/site, description: Where the site is }
parts:
  folder:
    description: The folder of the site
    params:
      state: { values: [present, absent], default: present }
  page:
    description: One page
    params:
      name: { required: true }
      text: { required: true }
    returns:
      path: The file of the page
run: site.sh
check: true
```

El programa sabe qué parte se pidió por `$CAPIOPS_PART`. En el JSON está en `part`, al lado de `check`:

```bash
#!/bin/bash
# modules/site/site.sh
answer() { echo "{\"jsonrpc\":\"2.0\",\"id\":1,\"result\":{\"changed\":$1,\"message\":\"$2\",\"data\":{\"path\":\"$3\"}}}"; }
change() { [ -n "$check" ] || "$@"; }
check=$(grep -o '"check":true')

case "$CAPIOPS_PART" in
folder)
  now=absent; [ -d "$root" ] && now=present
  [ "$now" = "$state" ] && { answer false "" "$root"; exit; }
  if [ "$state" = present ]; then change mkdir -p "$root" || exit; else change rmdir "$root" || exit; fi
  answer true "the folder is $state" "$root"
  ;;
page)
  file="$root/$name.html"
  [ "$(cat "$file" 2>/dev/null)" = "$text" ] && { answer false "" "$file"; exit; }
  write() { echo "$text" > "$file"; }
  change write || exit
  answer true "wrote $name" "$file"
  ;;
esac
```

En la tarea, escribe `module.`, el módulo y la parte:

```yaml
# tasks/example-site.yaml
- name: example-site
  hosts: web
  sudo: true
  steps:
    - name: the folder
      module.site.folder:
        state: present
    - name: first page
      module.site.page:
        name: index
        text: Hello
      save_as: page
    - name: where it is
      run: ls -l ${{ saved.page.path }}
```

- Solo hay un nivel: nada puede ir después de `module.site.page:`.
- Las partes se instalan, se actualizan y se desactivan juntas, porque son un solo módulo.
- `cops module show site` lista las partes, y `cops module show site.page` muestra las opciones de una.

## De otras carpetas

Para usar el mismo módulo en varios proyectos sin copiarlo, guárdalo en una carpeta y añade esa carpeta a `module_dirs`:

```yaml
# config.yaml
module_dirs:
  - ~/shared/modules
```

Los pasos usan estos módulos por el nombre, como los que están en `modules/`. Si dos tienen el mismo nombre, aparece un error que dice dónde están.

`cops module disable` desactiva un módulo solo en este proyecto. `cops module delete` no borra los de esas carpetas, porque otro proyecto puede estar usándolos.
