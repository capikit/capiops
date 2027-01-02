# El servidor con Docker

Usa esta página para tener capiops [en un servidor](server.md) dentro de un contenedor, si prefieres Docker o si la máquina no tiene systemd. En tu propio ordenador no necesitas un servidor: usa [la terminal](../interfaces/terminal.md), o [el comando con Docker](../interfaces/docker.md) si no quieres instalar nada.

Necesita Linux, en amd64 o arm64. Docker en Mac y Windows no le da al contenedor la red del ordenador de la misma forma.

## Inícialo

**1.** Crea una carpeta nueva en el servidor y copia en ella [`compose.yaml`](../../../deploy/compose.yaml).

**2.** Crea el archivo `.env` con la dirección que usan los demás ordenadores para llegar a este, e inícialo:

```bash
echo "CAPIOPS_LISTEN=192.0.2.10:7070" > .env
docker compose up -d
```

**Usa la dirección de una red privada o de una VPN, y nunca una que esté abierta a internet**, porque este servidor puede entrar en todos los demás.

**3.** Pide el código para registrar al administrador:

```bash
docker exec capiops cops server setup
```

Muestra la dirección y un código, que vale una hora y una sola vez. Abre la dirección en el navegador, escribe el código y elige un nombre de usuario y una contraseña.

A partir de aquí, sigue [los mismos pasos que en cualquier servidor](server.md#úsalo-desde-tu-ordenador).

Para empezar con los proyectos y los usuarios listos, escribe un [`setup.yaml`](server.md#empieza-con-todo-listo) junto a `compose.yaml` y añade esto al servicio. Después, `docker compose up -d` hace lo que dice, solo la primera vez:

```yaml
    command: [server, run, --setup, /setup.yaml]
    volumes:
      - ${CAPIOPS_DIR:-capiops}:/data
      - ./setup.yaml:/setup.yaml:ro
```

Los códigos de los usuarios no van al registro. `docker exec capiops cops server setup` muestra el del propietario, que invita otra vez a los demás en **Usuarios**.

## Cuida de él

| Quiero | Comando |
|---|---|
| Seguir el registro en vivo | `docker compose logs -f` |
| Pasar a una versión nueva | `docker compose pull`, y después `docker compose up -d` |
| Pararlo. Los proyectos quedan como están | `docker compose down` |
| Pedir un código para el propietario, que [perdió la contraseña](server.md#si-el-propietario-pierde-la-contraseña) | `docker exec capiops cops server setup` |
| Elegir la zona horaria, la que usa la [programación](schedules.md) | `TZ=America/Sao_Paulo` en `.env` |

Actualizar, reiniciar o parar el contenedor interrumpe las tareas que se están ejecutando.

## Dónde están los datos

Todo está en el volumen `capiops`: los proyectos, las contraseñas, los usuarios, los ajustes y la clave SSH del servidor. Dentro del contenedor, es la carpeta `/data`.

**Quien copia el volumen entero tiene las contraseñas**, porque la clave que abre sola la [caja fuerte](../projects/vault.md#en-un-servidor) también está ahí. Cuando necesites una copia, haz una [copia de seguridad](../projects/backup.md), que está protegida con una contraseña.

Para guardar los datos en una carpeta, en vez del volumen, crea la carpeta con el usuario 1000 como propietario y escribe `CAPIOPS_DIR=/srv/capiops` en `.env`.

## Qué puede hacer el contenedor

Se ejecuta sin root, con el usuario 1000, y solo escribe en sus propios datos. Usa directamente la red del ordenador, porque así llega a los servidores y así llegas tú a él.
