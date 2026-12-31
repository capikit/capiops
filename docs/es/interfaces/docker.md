# Sin instalar, con Docker

Con Docker, puedes usar `cops` sin instalar nada. Es una buena forma de probar capiops, o de usarlo en un ordenador que solo tiene Docker. Para el día a día, [el programa instalado](../../../README.md#instalación) es más sencillo y más rápido. Para un servidor que siempre está encendido, solo para ti o para un equipo, mira [El servidor con Docker](../server/docker.md).

## Crea el comando

Pega esta línea en la terminal, en bash o en zsh. Crea una función llamada `cops`, solo en esa terminal. Si quieres, [lee la función](../../../deploy/docker.sh) antes:

```bash
source <(curl -fsSL https://raw.githubusercontent.com/capikit/capiops/main/deploy/docker.sh)
```

Después, mira si funciona:

```bash
cops version
```

Cada vez que escribes `cops`, Docker abre un contenedor, ejecuta ese comando en la carpeta en la que estás y borra el contenedor. La primera vez tarda más, porque tiene que descargar la imagen.

La función desaparece cuando cierras la terminal. Para conservarla, copia la función [de ese archivo](../../../deploy/docker.sh) al final de tu `~/.zshrc` o `~/.bashrc`.

A partir de aquí, sigue [los primeros cinco minutos](../../../README.md#los-primeros-cinco-minutos). El panel web también funciona. No abre el navegador solo, así que abre el enlace que aparece:

```bash
cops ui
```

## Qué hace la función

| Parte | Para qué sirve |
|---|---|
| `-v "$PWD:$PWD" -w "$PWD"` | El contenedor ve la carpeta en la que estás, y tu proyecto queda en ella |
| `--mount` con `~/.ssh` y `readonly` | Usa tus claves SSH y tu `~/.ssh/config`, sin poder cambiarlos |
| `-v capiops-cli:/data` | La caja fuerte y la lista de proyectos quedan en un volumen de Docker, de un comando a otro |
| `--network host` | Llega a los mismos servidores que tu ordenador |
| `input` | Puede hacer preguntas en la terminal, y también funciona en una tubería, como en `cops host list \| grep web` |
| `-e TERM -e COLORTERM` | Sabe qué colores tiene tu terminal |
| `--entrypoint cops` | Ejecuta solo el comando que escribiste. La imagen sola inicia un servidor |

## Qué es diferente

- **Solo ve la carpeta en la que estás.** Entra en la carpeta del proyecto antes de cada comando, porque `--project` no encuentra uno que está en otro lugar. Lo mismo pasa con las carpetas de `task_dirs`, `host_dirs` y `module_dirs`.
- **La caja fuerte no queda abierta.** El contenedor desaparece después de cada comando, así que cada uno que necesita una contraseña guardada vuelve a pedir la contraseña maestra.
- **`hosts: here` y `here` son el contenedor**, y no tu ordenador.
- **El editor es `vi`**, porque la imagen no tiene el tuyo. También puedes editar los archivos del proyecto como siempre, fuera del contenedor.
- **Una clave SSH con contraseña** necesita tenerla en la caja fuerte, en `key_password`, porque el contenedor no ve tu `ssh-agent`.

Necesita Linux, y tu usuario tiene que tener el número 1000, que es el del primer usuario de un ordenador. Para ver el tuyo, ejecuta `id -u`.

## Actualizar y quitar

Para tener la versión más nueva:

```bash
docker pull ghcr.io/capikit/capiops:latest
```

Para quitar lo que guarda, cierra la terminal con la función y borra el volumen. **Esto borra para siempre las contraseñas de la caja fuerte y la lista de proyectos.** Los archivos de tus proyectos se quedan:

```bash
docker volume rm capiops-cli
```
