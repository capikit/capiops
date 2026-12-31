# El servidor con Docker

Usa esta página para tener capiops [en un servidor](server.md) dentro de un contenedor, si prefieres Docker o si la máquina no tiene systemd. En tu propio ordenador no lo necesitas, porque basta con [`cops ui`](../interfaces/web.md).

Necesita Linux, en amd64. Docker en Mac y Windows no le da al contenedor la red del ordenador de la misma forma.

## Inícialo

**1.** Crea una carpeta nueva en el servidor y copia en ella [`compose.yaml`](../../../deploy/compose.yaml).

**2.** Construye la imagen. Todavía no hay una lista para descargar, así que la primera vez tarda unos minutos:

```bash
docker build -t ghcr.io/capikit/capiops:latest --build-arg VERSION=v0.1.6 https://github.com/capikit/capiops.git#v0.1.6
```

**3.** Crea el archivo `.env` con la dirección que usan los demás ordenadores para llegar a este, e inícialo:

```bash
echo "CAPIOPS_LISTEN=192.0.2.10:7070" > .env
docker compose up -d
```

**Usa la dirección de una red privada o de una VPN, y nunca una que esté abierta a internet**, porque este servidor puede entrar en todos los demás.

**4.** Pide lo que necesitas para entrar:

```bash
docker exec capiops cops server link
```

Muestra el enlace de propietario, el comando para tu terminal y la clave SSH que hay que poner en los servidores de los que capiops va a cuidar. No le des el enlace a nadie, porque quien lo tenga puede hacerlo todo.

A partir de aquí, sigue [los mismos pasos que en cualquier servidor](server.md#úsalo-desde-tu-ordenador).

## Cuida de él

| Quiero | Comando |
|---|---|
| Seguir el registro en vivo | `docker compose logs -f` |
| Pasar a una versión nueva | Constrúyela otra vez con el número de la versión nueva, como en el paso 2, y después ejecuta `docker compose up -d` |
| Pararlo. Los proyectos quedan como están | `docker compose down` |
| Pedir un enlace nuevo de propietario, si se perdió el primero | `docker exec capiops cops server link` |
| Elegir la zona horaria, la que usa la [programación](schedules.md) | `TZ=America/Sao_Paulo` en `.env` |

Actualizar, reiniciar o parar el contenedor interrumpe las tareas que se están ejecutando.

## Dónde están los datos

Todo está en el volumen `capiops`: los proyectos, las contraseñas, los usuarios, los ajustes y la clave SSH del servidor. Dentro del contenedor, es la carpeta `/data`.

**Quien copia el volumen entero tiene las contraseñas**, porque la clave que abre sola la [caja fuerte](../projects/vault.md#en-un-servidor) también está ahí. Cuando necesites una copia, haz una [copia de seguridad](../projects/backup.md), que está protegida con una contraseña.

Para guardar los datos en una carpeta, en vez del volumen, crea la carpeta con el usuario 1000 como propietario y escribe `CAPIOPS_DIR=/srv/capiops` en `.env`.

## Qué puede hacer el contenedor

Se ejecuta sin root, con el usuario 1000, y solo escribe en sus propios datos. Usa directamente la red del ordenador, porque así llega a los servidores y así llegas tú a él.
