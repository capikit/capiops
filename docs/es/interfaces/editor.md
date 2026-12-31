# Editor

capiops puede ayudar a tu editor mientras escribes los archivos de un proyecto: `hosts.yaml`, `config.yaml`, las tareas y los módulos. El editor completa nombres, explica las opciones y muestra los errores antes de que ejecutes nada.

## Configurar Neovim con LazyVim

Ejecuta esto una vez y vuelve a abrir Neovim:

```bash
cops lsp nvim > ~/.config/nvim/lua/plugins/capiops.lua
```

Después, abre cualquier archivo de un proyecto:

| Quiero | Cómo |
|---|---|
| Ver los errores | Aparecen en la línea mientras escribes |
| Completar un nombre | La lista se abre sola, o con `Ctrl+Space` |
| Saber qué es una opción, una variable o un servidor | Pulsa `K` con el cursor encima del nombre |
| Ir a un módulo, a un archivo o a un servidor | Pulsa `gd` con el cursor encima del nombre |

Si no pasa nada, comprueba que estás dentro de un proyecto. Neovim lo reconoce por la carpeta `.capiops`, o cuando `hosts.yaml` y `config.yaml` están juntos.

<details>
<summary><b>Qué cambia esto en Neovim</b></summary>

Dentro de un proyecto de capiops, la configuración desactiva el servidor general de YAML, que confunde las tareas con archivos de otra herramienta, y los fragmentos de YAML ya hechos, que no sirven para estos archivos. En todos los demás lugares no cambia nada.

</details>

## Configurar otro editor

Sirve cualquier editor que admita LSP (Language Server Protocol). Configura `cops lsp` como el comando para los archivos YAML. El propio editor lo inicia.

## Qué completa y qué comprueba

El editor conoce tus servidores, grupos, módulos y variables, los archivos de `files/` y los nombres de los secretos. Los valores de la caja fuerte nunca se muestran.

Para ver solo una parte de los módulos, escribe el principio del nombre: `core.` muestra los que vienen con capiops, y `module.` muestra los de tu proyecto.

Un módulo desactivado aparece como error, y uno [oficial](../tasks/official.md) que no está instalado también. El mensaje incluye el comando que lo resuelve. Para eso el editor nunca va a internet: usa la última lista que recibió `cops module`.

Las respuestas vienen del mismo programa que ejecuta las tareas, así que siempre son las correctas para la versión que tienes instalada.

## Abrir un archivo desde la terminal

```bash
cops task edit site
```

Esto abre una copia del archivo en el editor de la variable `EDITOR`. El archivo real solo cambia cuando guardas y cierras. `cops task create`, `cops host edit` y `cops config edit` funcionan igual.

## Buscar errores sin un editor

```bash
cops lint
```

Lee todos los archivos del proyecto, sin conectarse a ningún servidor, y muestra los mismos errores que mostraría el editor. Si encuentra alguno, termina con error, así que también sirve en un script.

| Quiero | Comando |
|---|---|
| Comprobar un solo archivo | `cops lint tasks/site.yaml` |
| Fallar también con los avisos, por ejemplo antes de un commit | `cops lint --strict` |

### Las reglas

La mayoría de los errores pararía la tarea. Las reglas de abajo encuentran otra cosa: una tarea que se ejecutaría, pero con un resultado que quizá no esperas. El nombre de la regla sale al final del mensaje, en la terminal, en el editor y en el panel web.

| Regla | Qué encuentra |
|---|---|
| `script` | Un `run` que el shell no puede leer, como un `if` sin su `fi`. Esta es un error, y las demás son avisos |
| `pipe` | Un programa antes de un `\|` que podría fallar sin que nadie se entere, como en `pg_dump app \| gzip > app.gz`. Pon `set -o pipefail` en la primera línea del script, y el paso también falla. Los scripts con `read_only` o `save_as` no se comprueban |
| `secret-file` | Un archivo con una contraseña de la caja fuerte que puede leer cualquier usuario del servidor |
| `writable` | Un archivo o carpeta que puede cambiar cualquier usuario del servidor, como `mode: "0777"` |
| `unused` | Una variable de la tarea que la tarea nunca usa |

Si alguna no tiene sentido en tu proyecto, desactívala en `config.yaml`:

```yaml
lint_ignore: [pipe, unused]
```
