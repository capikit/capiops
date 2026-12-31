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

El programa se ejecuta **en el servidor** y desaparece de allí cuando termina.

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

Todo lo que no es la respuesta pasa a ser la salida del paso, así que usa `echo` y `print` con libertad. Un código de salida distinto de cero también es un fallo.

### `--check`

Sin `check: true` en `module.yaml`, el programa ni siquiera se ejecuta con `--check`. Escribe `check: true` solo si mira el `check` que recibe y, cuando es `true`, **no cambia nada**.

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
