# Editor

capiops ayuda a tu editor a escribir los archivos del proyecto: `hosts.yaml`, `config.yaml`, las tareas y los módulos.

Las respuestas vienen del propio programa, con el mismo código que ejecuta las tareas. Así, el editor siempre conoce exactamente la versión que tienes instalada.

## Neovim con LazyVim

Ejecuta esto una vez y vuelve a abrir Neovim:

```bash
cops lsp nvim > ~/.config/nvim/lua/plugins/capiops.lua
```

| Quiero | Cómo |
|---|---|
| Ver los errores | Aparecen en la línea mientras escribes |
| Completar | Aparece solo, o con `Ctrl+Space` |
| Saber qué es una opción, una variable o un servidor | `K` con el cursor encima |
| Ir al módulo, al archivo o al servidor | `gd` |

Al escribir `core.` aparecen solo los módulos incluidos, y con `module.` solo los de tu proyecto. Uno que está desactivado, o uno [oficial](../tasks/official.md) que no está instalado, aparece como error, con el comando que lo resuelve. Para eso el editor usa la última lista que vio `cops module`, y nunca internet.

Conoce tu proyecto: servidores, grupos, módulos, archivos en `files/`, variables y los nombres de los secretos. Los valores de la caja fuerte nunca se muestran.

Dentro de un proyecto de capiops, esta configuración desactiva el servidor general de YAML, que confunde estas tareas con las de Ansible, y los fragmentos listos para Kubernetes. Fuera de él, no cambia nada.

Neovim reconoce un proyecto por la carpeta `.capiops`, o por la pareja `hosts.yaml` y `config.yaml`.

## Otros editores

Sirve cualquier editor que hable LSP. Configura el comando `cops lsp` para los archivos YAML.

## Ábrelo desde la terminal

```bash
cops task edit site
```

Abre una copia en el editor de la variable `EDITOR`, y solo reemplaza el archivo cuando guardas y cierras. `task create`, `host edit` y `config edit` funcionan igual.

## Sin editor

Los mismos errores, en la terminal:

```bash
cops lint
```

Lee todos los archivos del proyecto, o solo los que digas, como en `cops lint tasks/site.yaml`, sin conectarse a nada, y termina con un error si encuentra un problema. También conviene ejecutarlo antes de un commit: con `--strict`, un aviso cuenta también como error.

### Las reglas

La mayoría de los errores pararía la tarea, y no tiene nombre. Los de abajo se ejecutarían y aun así darían una sorpresa. El nombre sale al final del mensaje, y el editor y el panel web muestran lo mismo:

| Regla | Qué encuentra |
|---|---|
| `script` | Un `run` que el shell no puede leer, como un `if` sin su `fi`. Es un error, y las demás son avisos |
| `pipe` | Un programa antes de un `\|` cuyo fallo no vería nadie, como en `pg_dump app \| gzip > app.gz`. Con `set -o pipefail` en la primera línea del script, el paso también falla. Un script con `read_only` o `save_as` queda fuera |
| `secret-file` | Un archivo con una contraseña de la caja fuerte que puede leer cualquier usuario del servidor |
| `writable` | Un archivo o carpeta que puede cambiar cualquier usuario del servidor, como `mode: "0777"` |
| `unused` | Una variable de la tarea que nada en ella usa |

Un proyecto que no quiere alguna de ellas lo dice en su `config.yaml`:

```yaml
lint_ignore: [pipe, unused]
```
