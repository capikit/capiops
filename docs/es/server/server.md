# En un servidor

Hay dos formas de usar capiops, y los comandos son los mismos en las dos:

| | En tu ordenador | En un servidor |
|---|---|---|
| Para | Quien cuida de los servidores a solas, desde un ordenador | Más personas, más ordenadores, o algo siempre encendido |
| Para empezar | `cops init shop` | `sudo cops server install`, allí, y `cops login`, aquí |
| Los proyectos, las contraseñas y el historial | En tu ordenador | En el servidor. Nada llega a tu ordenador |
| Quién se conecta a los servidores | Tu ordenador, con tu clave SSH | El servidor central, con una clave propia |
| Usuarios y permisos | Ninguno: solo estás tú | [Sí](users.md) |

No necesitas esta página para usarlo en tu ordenador: allí, un [proyecto](../projects/projects.md) es solo una carpeta.

## Instálalo

En el servidor, [instala el programa](../../../README.md#instalación) y luego:

```bash
sudo ~/.local/bin/cops server install
```

Pregunta desde qué red llegas a él, si hay más de una, y muestra tres cosas:

1. **Un enlace**, para entrar como responsable con el navegador. Tiene la clave de todo, así que no se lo des a nadie.
2. **La línea para tu terminal**, para el siguiente paso.
3. **La clave SSH del servidor.** Pon esa línea en el `~/.ssh/authorized_keys` de cada servidor del que vaya a cuidar.

Es un servicio de systemd que vuelve cuando arranca el servidor. Se ejecuta con un usuario propio, `capiops`, que no puede cambiar el sistema, y guarda todo en `/var/lib/capiops`. Sin systemd, o si prefieres contenedores, usa [Docker](docker.md).

**Este servidor abre todos los demás, así que cuídalo como el más importante.** Nunca dejes su puerto abierto a internet: usa una red privada o una VPN.

## Úsalo desde tu ordenador

```bash
cops login 192.0.2.10:7070 --name office
```

1. Si tu ordenador no conoce el certificado, muestra la huella. Compárala con la que mostró la instalación. Solo pregunta una vez, y a partir de ahí rechaza cualquier otra.
2. Se abre el navegador. Comprueba que el código es el mismo que en la terminal, y pulsa **Allow** (permitir).

Después crea un proyecto allí, elígelo, y trabaja como siempre:

```bash
cops init shop
cops use shop
cops host create web1 192.0.2.20 --user root
cops exec all -- uptime
```

No se crea ninguna carpeta en tu ordenador. Cada comando que cambia algo dice primero dónde está:

```
→ office, project shop
```

Para verlo en el navegador, con la sesión ya iniciada: `cops ui`.

## Con proyectos también en tu ordenador

Una regla: **en la carpeta de un proyecto, los comandos tratan de ese proyecto. Fuera de ella, tratan del servidor central.**

| Quiero | Comando |
|---|---|
| Ver los servidores donde inicié sesión, y el que está en uso | `cops use` |
| Elegir un proyecto del servidor | `cops use shop` |
| Ir a otro servidor, y a uno de sus proyectos | `cops use home/blog` |
| Decirlo solo en un comando | `--context office --project shop`, en cualquier comando |
| Crear un proyecto en mi ordenador mientras hay un servidor en uso | `cops init shop --context local` |
| Salir | `cops logout office` |

## Qué es distinto allí

- `cops ssh` funciona solo con los proyectos de tu ordenador, porque ninguna clave ni contraseña sale del servidor. Para un servidor de allí, abre una [terminal en el navegador](../interfaces/web.md#una-terminal-en-el-navegador).
- Un servidor detrás de otro (`ProxyJump`) necesita el `~/.ssh/config` del servidor central, en `/var/lib/capiops/.ssh/config`, y que lo confirmes una vez allí: `sudo -Hu capiops ssh NAME`.
- `cops backup` guarda el archivo en tu ordenador, y `cops restore` lo envía.
- La [caja fuerte](../projects/vault.md#en-un-servidor) siempre está abierta allí, sin contraseña maestra.
- Una tarea con `hosts: here` se ejecuta en el propio servidor central, así que allí viene desactivada. Para permitirla: `cops config edit run_here true`. Un paso con `here` no cambia con esto.
- Si se cae tu conexión mientras se ejecuta una tarea, la tarea sigue. Para volver a verla: `cops execution show`.

Puedes hacer lo que puede hacer tu [usuario](users.md). Para dar acceso a otra persona, crea un usuario para ella en vez de compartir el tuyo.

## Cuida del servidor

En el propio servidor:

| Quiero | Comando |
|---|---|
| Actualizarlo. Lo que se está ejecutando se para, y si la versión nueva no se abre, vuelve la anterior | `sudo cops update` |
| Ver si está abierto | `cops server status` |
| Ver lo que cuenta | `sudo cops server logs -f` |
| Reiniciarlo. Lo que se está ejecutando se para | `sudo cops server restart` |
| Volver a entrar, cuando se perdió el enlace | `sudo cops server link`. El anterior deja de funcionar |
| Cambiar la dirección en la que está | `sudo cops server install --listen 192.0.2.10:7070` |
| Quitarlo. Los datos se quedan | `sudo cops server uninstall` |
| Quitarlo con todo, los datos también | La línea de arriba, y después `curl -fsSL https://raw.githubusercontent.com/capikit/capiops/main/deploy/setup.sh \| sudo bash -s -- --purge` |

Haz una [copia de seguridad](../projects/backup.md) de vez en cuando, en otro ordenador. En un servidor nuevo, instálalo y restaura la copia: vuelve todo, también los usuarios. La clave SSH no va en la copia, así que el servidor nuevo muestra la suya.

Para llevar los proyectos que tienes en tu ordenador, haz aquí una copia de seguridad de ellos, y restáurala allí: `cops backup shop.age --context local` y `cops restore shop.age`.

### Memoria, disco y tiempo

- **Memoria.** Una copia de seguridad necesita unos 450 MB libres mientras se hace o se restaura, por la forma en que se protege su contraseña. Solo se hace una a la vez, y las otras esperan. En un servidor con menos de 1 GB, hazla cuando no se ejecute nada más.
- **Un disco lleno.** Nada nuevo empieza y nada se cambia, porque no se podría guardar. Quien ya entró todavía ve el historial y para lo que se está ejecutando, en el navegador y en la terminal, pero nadie nuevo entra por el navegador. Cómo terminó una tarea se guarda cuando vuelve a haber espacio, pero no lo que dijo cada paso mientras tanto, y la ejecución lo avisa. Si le quitas el acceso a alguien, termina en el momento, pero la respuesta dice que no se pudo guardar: libera espacio y hazlo otra vez, porque después de reiniciar ese acceso funcionaría.
- **Tiempo.** Un paso no tiene límite de tiempo, así que uno que espera algo que nunca llega se queda ahí. Para parar la ejecución: `cops execution stop 42`, con su número en `cops execution list`, o el botón en el navegador. Para un comando que se puede colgar, pon el límite en él: `timeout 10m ./deploy.sh`.
- **Una red cortada.** El host nota que el servidor ya no está, y para el paso en unos 2 minutos.

## Ejecuta tareas sin nadie delante

Está siempre encendido, así que puede ejecutar una tarea cada noche: [Programación](schedules.md).

Para que otra persona mire antes de que algo se ejecute en producción: [Aprobaciones](approvals.md).

## La clave de la terminal

Cada terminal recibe una clave propia, que empieza por `terminal_` en **Settings** (ajustes). Bórrala allí para retirar el acceso, por ejemplo el de un portátil que se perdió. `cops logout` solo hace que este ordenador la olvide.

Está en `~/.config/capiops/ctl.yaml`, que solo tú puedes leer, y va solo a la dirección donde iniciaste sesión, siempre cifrada.

## Un agente de IA

También puede entrar, con un límite que elige el admin: [Con un agente de IA](../interfaces/ai.md#con-un-servidor).

## En un script

No inicies sesión: da la dirección y una [clave](users.md#claves-para-programas), y di siempre el proyecto.

```bash
export CAPIOPS_SERVER=https://infra.example.com
export CAPIOPS_TOKEN=cops_...
cops run site --project shop
```

Ganan a la carpeta y a lo que eligió `cops use`. Con un certificado que el ordenador no conoce, inicia sesión una vez con una clave: `cops login ADDRESS --trust FINGERPRINT --with-token < key`.
