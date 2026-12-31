# El servidor con Docker

Otra forma de tener [un servidor](server.md), en vez de `cops server install`. Para tu propio ordenador no lo necesitas: basta con [`cops ui`](../interfaces/web.md).

## Inícialo

En una carpeta nueva, copia [`compose.yaml`](../../../deploy/compose.yaml) y crea el archivo `.env`, con la dirección de este ordenador a la que llegan los demás:

```bash
echo "CAPIOPS_LISTEN=192.0.2.10:7070" > .env
docker compose up -d
```

Usa la dirección de una red privada o de una VPN: **el servidor abre todos tus servidores, y no puede estar abierto a internet.** Después, obtén el enlace para entrar, la línea para tu terminal y la clave SSH que hay que poner en los servidores:

```bash
docker exec capiops cops server link
```

A partir de aquí, todo es como en [En un servidor](server.md#úsalo-desde-tu-ordenador).

| Quiero | Comando |
|---|---|
| Ver lo que cuenta | `docker compose logs -f` |
| Pasar a una versión nueva | `docker compose pull`, y luego `docker compose up -d` |
| Pararlo | `docker compose down`. Los proyectos quedan como están |
| Volver a entrar, cuando se perdió el enlace | `docker exec capiops cops server link` |
| Decir su zona horaria, la que usa la [programación](schedules.md) | `TZ=America/Sao_Paulo` en `.env` |

Actualizar, reiniciar o parar interrumpe lo que se está ejecutando.

## Qué recibe

- **El volumen `capiops`**, con todo: los proyectos, las contraseñas, los usuarios, los ajustes y su clave SSH. Dentro del contenedor es `/data`. Para usar una carpeta en su lugar, escribe `CAPIOPS_DIR=/srv/capiops` en `.env`, y créala antes, a nombre del usuario 1000.
- **La red del ordenador.** Así llega él a los servidores y así llegas tú a él.

Se ejecuta sin root, con el usuario 1000, y no puede escribir en ningún otro lugar.

## Límites

- La [caja fuerte](../projects/vault.md#en-un-servidor) se abre sola, con una clave que está en el volumen. Quien tiene una copia del volumen entero tiene las contraseñas: para llevarte una copia, haz mejor una [copia de seguridad](../projects/backup.md).
- Docker en Mac y Windows no da la red del ordenador de la misma forma. Esto es para Linux.
- La imagen es para amd64.
