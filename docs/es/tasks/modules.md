# Tus propios módulos

Para usar los mismos pasos en varias tareas no necesitas un módulo: [una tarea puede usar otra](tasks.md#una-tarea-dentro-de-otra).

Un módulo tuyo es un programa, en cualquier lenguaje. Es para cuando hay que pensar algo antes de cambiar el servidor, y los [que ya vienen listos](builtin.md) no bastan. Es una carpeta en `modules/`, con un `module.yaml` y el programa. Este se asegura de que un archivo tenga una línea:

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

Un paso lo usa con `module.` y el nombre de su carpeta: `module.setting:`. En `module.yaml` va solo el nombre, sin `module.`. Puede ser incluso el nombre de uno [que ya viene listo](builtin.md): `module.file:` es el tuyo, y `file:` es el de capiops.

El programa se ejecuta **en el servidor**. Desaparece de allí cuando termina, o algún tiempo después cuando es [compilado](module-spec.md#el-programa).

Esta guía tiene lo que necesita la mayoría de los módulos. [El protocolo](module-spec.md) tiene cada detalle, y cómo hacer un SDK para otro lenguaje.

### Qué recibe

- Cada parámetro, como variable de entorno (`$file`). También las [variables del servidor](../projects/hosts.md#variables) y lo que [se sabe de él](tasks.md#sobre-el-servidor), con `_` en lugar del punto: `$host_name`, `$host_os`. Lo que es de la tarea, como su `vars` y un `save_as`, hay que darlo en un parámetro: `file: ${{ path }}`.
- Una línea en stdin, en [JSON-RPC](https://www.jsonrpc.org/specification):

```json
{"jsonrpc":"2.0","id":1,"method":"run","params":{"check":false,"params":{"file":"/etc/hosts","line":"10.0.0.5 db"}}}
```

Los valores de los parámetros son texto. Una lista o un grupo llega como JSON.

### Qué responde

Una línea en stdout. `changed` dice si cambió algo; `message` se muestra al lado del paso:

```json
{"jsonrpc":"2.0","id":1,"result":{"changed":true,"message":"new line"}}
```

Si salió mal:

```json
{"jsonrpc":"2.0","id":1,"error":{"code":1,"message":"the file does not exist"}}
```

Todo lo que no es un mensaje como estos pasa a ser la salida del paso, así que usa `echo` y `print` con libertad. Un código de salida distinto de cero también es un fallo.

### `--check`

Sin `check: true` en `module.yaml`, el programa ni siquiera se ejecuta con `--check`. Escribe `check: true` solo si mira el `check` que recibe y, cuando es `true`, **no cambia nada**.

### El tipo de cada opción

En `params`, cada opción puede decir más, y capiops rechaza lo que está mal antes de ejecutar nada. El editor y la interfaz web también la ofrecen.

| En la opción | Qué hace |
|---|---|
| `description` | Para qué sirve |
| `required: true` | Quien usa el módulo tiene que darla |
| `default` | El valor cuando no se da ninguno |
| `type` | `text`, que es lo normal, `number`, `bool` (`true` o `false`), `size` (como `4GB`), `list` o `map` |
| `values` | Los únicos que acepta, como `[present, absent]` |

El programa sigue recibiendo texto: `4GB` llega como `4GB`.

### Devolver algo

Un módulo puede dar valores a los siguientes pasos, con [`save_as`](tasks.md#save_as). En `module.yaml`, `returns` tiene el nombre de cada uno y qué es. En la respuesta van en `data`:

```json
{"jsonrpc":"2.0","id":1,"result":{"changed":true,"message":"wrote index","data":{"path":"/srv/site/index.html"}}}
```

Con `save_as: page`, los siguientes pasos tienen `${{ saved.page.path }}`. Un valor también puede ser un número, una lista o un grupo. Con `--check`, lo que el módulo cambiaría todavía no se sabe, y los pasos que lo necesitan lo dicen.

### Decir qué está haciendo

Para algo que tarda, escribe una línea como esta antes de la respuesta, tantas veces como quieras. Quien está mirando la ve junto al paso, y no se guarda. `percent` es opcional:

```json
{"jsonrpc":"2.0","method":"progress","params":{"message":"downloading","percent":40}}
```

### Partes

Un módulo puede cuidar de más de una cosa, con un solo programa. Cada cosa es una parte, en `parts`, y un paso la usa con `module.`, el módulo y la parte: `module.site.page:`. Los `params` de fuera de las partes son de todas. Este es para un sitio de archivos simples:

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

- La parte llega en `$CAPIOPS_PART` y, en la petición, en `part`, junto a `check`.
- Solo hay un nivel: `module.site.page:`, y nada después.
- Se instalan, se actualizan y se desactivan juntas, porque son un solo módulo. `cops module show site` las lista, y `cops module show site.page` tiene las opciones de una.
- La mayoría de los módulos no necesita partes. Sin `parts`, nada cambia.

### En Python

```python
#!/usr/bin/env python3
import json, sys

request = json.load(sys.stdin)
params = request["params"]["params"]

print("this shows up in the output of the step")
print(json.dumps({"jsonrpc": "2.0", "id": 1, "result": {"changed": False, "message": "all good"}}))
```

El servidor debe tener Python. Muchos no lo tienen: compruébalo con `cops exec all -- python3 --version`.

### En Go, Rust y otros lenguajes compilados

No necesitan nada en el servidor. Con `run: mine`, pon un archivo para cada tipo de procesador: `mine-amd64` y `mine-arm64`. En Go:

```bash
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o modules/x/mine-amd64 .
```

### De otras carpetas

Para usar el mismo módulo en muchos proyectos, sin copiarlo, `module_dirs` tiene más carpetas, además de `modules/`:

```yaml
# config.yaml
module_dirs:
  - ~/shared/modules
```

Un paso los usa por el nombre, como los demás. Si un nombre está en dos lugares, es un error y capiops dice dónde están. `cops module disable` vale solo para este proyecto, y `cops module delete` no los borra, porque otro proyecto puede estar usándolos.
