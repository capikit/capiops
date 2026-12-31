# En un servidor

Instala capiops en un servidor cuando lo vaya a usar más de una persona, cuando trabajes desde varios ordenadores o cuando una tarea tenga que ejecutarse con tu ordenador apagado. Si trabajas a solas y desde un solo ordenador, no necesitas nada de esto: un [proyecto](../projects/projects.md) es solo una carpeta, y puedes empezar con `cops init`. Al final de la página hay una [comparación de las dos formas](#tu-ordenador-o-un-servidor).

## Instálalo

Necesitas un servidor Linux al que llegues por una red privada o una VPN, y que use systemd, como casi todos. Si prefieres contenedores, o si no hay systemd, instálalo con [Docker](docker.md) y vuelve a [la siguiente parte](#úsalo-desde-tu-ordenador).

**Este servidor puede entrar en todos los demás, así que cuídalo como el más importante.** Nunca dejes su puerto (7070) abierto a internet.

**1. Instala el programa.** Ejecuta esto en el servidor. Es el mismo [instalador](../../../README.md#instalación) que usas en tu ordenador:

```bash
curl -fsSL https://raw.githubusercontent.com/capikit/capiops/main/deploy/setup.sh | bash
```

**2. Conviértelo en servidor:**

```bash
sudo ~/.local/bin/cops server install
```

Si la máquina está en más de una red, pregunta desde cuál vas a entrar. Elige la red privada o la VPN. Al final aparece lo que vas a usar en los siguientes pasos:

```
✓ The server is open, and comes back with this computer

Come in as the owner with this link, and do not give it to anybody.

On the network, encrypted:

  https://192.0.2.10:7070/#token=...

The first time, the browser and the terminal warn that they do not know this certificate. Its fingerprint (SHA-256) is:

  9f2c...

From the terminal of your computer:

  cops login 192.0.2.10:7070

The server gets in the hosts with its own SSH key. Put this line in the ~/.ssh/authorized_keys of each one:

  ssh-ed25519 AAAA... capiops@office
```

**3. Abre el enlace en el navegador de tu ordenador.** Entras como propietario (*owner*), que puede hacerlo todo. No le mandes este enlace a nadie, porque quien lo tenga también entra como propietario.

El navegador avisa de que no conoce el certificado, porque lo creó el propio servidor. Comprueba que la huella (*fingerprint*) es la que mostró la instalación y continúa. Para no volver a ver el aviso, [instala el certificado](../interfaces/web.md#el-aviso-de-la-primera-vez).

El servidor está listo. Ya puedes hacerlo todo desde el navegador, o conectar también tu terminal.

## Úsalo desde tu ordenador

**1. Inicia sesión.** En tu ordenador, donde capiops también tiene que estar instalado, usa la dirección de tu servidor y el nombre que quieras:

```bash
cops login 192.0.2.10:7070 --name office
```

Muestra la huella del certificado. Compárala con la de la instalación y confirma. Solo lo pregunta una vez: a partir de ahí, capiops rechaza un servidor que muestre otra.

Después se abre el navegador. Comprueba que el código es el mismo que en la terminal y pulsa **Allow** (permitir).

**2. Crea un proyecto allí y elígelo:**

```bash
cops init shop
cops use shop
```

**3. Deja que el servidor de capiops entre en los demás.** Se conecta con una clave SSH propia, y no con la tuya. En cada servidor del que vaya a cuidar, pega la línea que empieza por `ssh-ed25519`, la que mostró la instalación, al final del archivo `~/.ssh/authorized_keys` del usuario que capiops va a usar allí. `cops status` vuelve a mostrar esa línea.

Si el servidor acepta contraseña, puedes saltarte este paso y añadir `--ask-password` al siguiente comando.

**4. Añade el servidor y mira si responde:**

```bash
cops host create web1 192.0.2.20 --user root
cops exec all -- uptime
```

A partir de aquí trabajas igual que si no hubiera un servidor en medio. Los proyectos se quedan allí, y no se crea ninguna carpeta en tu ordenador. Antes de cambiar algo, cada comando dice dónde va a hacerlo:

```
→ office, project shop
```

Para abrir el panel web con la sesión ya iniciada, ejecuta `cops ui`.

## Qué hacer ahora

- **Da acceso a otras personas.** Crea un [usuario](users.md) para cada una, en vez de compartir el tuyo, y elige qué pueden hacer.
- **Ejecuta una tarea cada noche**, o a cualquier otra hora, con una [programación](schedules.md).
- **Pide que otra persona mire** antes de que algo se ejecute en producción, con las [aprobaciones](approvals.md).
- **Deja entrar a un agente de IA**, con un límite que elige el admin: [Con un agente de IA](../interfaces/ai.md#con-un-servidor).
- **Haz una copia de seguridad** de vez en cuando y guárdala en otro ordenador. [Mira cómo](#copia-de-seguridad-y-cambio-de-servidor).

## Con proyectos también en tu ordenador

Puedes usar un servidor y seguir teniendo proyectos en tu ordenador. **Dentro de la carpeta de un proyecto, los comandos son para ese proyecto. En cualquier otro lugar, son para el servidor de capiops.**

| Quiero | Comando |
|---|---|
| Ver en qué servidores inicié sesión y cuál está en uso | `cops use` |
| Elegir un proyecto del servidor | `cops use shop` |
| Ir a otro servidor y a uno de sus proyectos | `cops use home/blog` |
| Elegir el servidor y el proyecto en un solo comando | `--context office --project shop`, en cualquier comando |
| Crear un proyecto en mi ordenador mientras hay un servidor en uso | `cops init shop --context local` |
| Cerrar la sesión | `cops logout office` |

## Qué es distinto allí

Los comandos son los mismos, con estas diferencias:

- **`cops ssh` solo funciona con los proyectos de tu ordenador**, porque ninguna clave ni contraseña sale del servidor de capiops. Para entrar en una máquina que está en un proyecto de allí, abre una [terminal en el navegador](../interfaces/web.md#una-terminal-en-el-navegador).
- **Si se corta tu conexión mientras se ejecuta una tarea, la tarea sigue.** Para volver a verla, ejecuta `cops execution show`.
- **La [caja fuerte](../projects/vault.md#en-un-servidor) está siempre abierta allí**, sin contraseña maestra.
- **Una tarea con `hosts: here` no se ejecuta**, porque "here" (aquí) es el propio servidor de capiops, donde están los proyectos de todos. Para permitirlo, ejecuta `cops config edit run_here true`. Un paso con `here` funciona siempre, diga lo que diga este ajuste.
- **Una máquina que está detrás de otra** (`ProxyJump` en SSH) tiene que estar en la configuración de SSH del servidor de capiops, en `/var/lib/capiops/.ssh/config`. Después, confirma una vez su identidad en el propio servidor: `sudo -Hu capiops ssh NAME`.

## Cuida del servidor

Ejecuta estos comandos en el propio servidor de capiops:

| Quiero | Comando |
|---|---|
| Actualizarlo | `sudo cops update` |
| Ver si está en marcha | `cops server status` |
| Seguir el registro en vivo | `sudo cops server logs -f` |
| Reiniciarlo | `sudo cops server restart` |
| Pedir un enlace nuevo de propietario, si se perdió el primero | `sudo cops server link` |
| Cambiar su dirección | `sudo cops server install --listen 192.0.2.10:7070` |

- Actualizar y reiniciar interrumpen las tareas que se están ejecutando, así que mira antes si hay alguna. Si la versión nueva no arranca, vuelve la anterior.
- Cuando pides un enlace nuevo de propietario, el anterior deja de funcionar, y se cierra la sesión de los navegadores que entraron con él.

### Copia de seguridad y cambio de servidor

`cops backup` se ejecuta en tu ordenador y guarda el archivo ahí. `cops restore` envía el archivo al servidor. La [copia de seguridad](../projects/backup.md) lo tiene todo, también los usuarios.

- **Para cambiar de servidor**, instala capiops en el nuevo y restaura la copia. La clave SSH no va en la copia, así que pon la clave del servidor nuevo en cada máquina de la que cuida.
- **Para llevar los proyectos que tienes en tu ordenador**, haz una copia de ellos con `cops backup shop.age --context local` y envíala con `cops restore shop.age`.

### Quítalo

Esto para el servidor y quita el servicio. Los datos se quedan en `/var/lib/capiops`:

```bash
sudo cops server uninstall
```

Para borrar también los datos, ejecuta esto después. **Se pierden los proyectos, las contraseñas y el historial del servidor**, así que haz antes una copia de seguridad si es posible que los necesites:

```bash
curl -fsSL https://raw.githubusercontent.com/capikit/capiops/main/deploy/setup.sh | sudo bash -s -- --purge
```

## Cuando algo se atasca o se llena el disco

**Un paso que nunca termina.** Un paso que espera algo que nunca llega se queda ahí, a no ser que tenga un límite de tiempo. Busca el número de la ejecución con `cops execution list` y párala con `cops execution stop 42`, o usa el botón del navegador. Si un comando se puede colgar, ponle un [`time_limit`](../tasks/tasks.md#time_limit) al paso.

**Un corte de red.** Si una máquina pierde la conexión con el servidor de capiops, lo nota y para el paso en unos 2 minutos.

**Poca memoria.** Una copia de seguridad necesita unos 450 MB libres mientras se hace o se restaura, por la forma en que se protege su contraseña. Si el servidor tiene menos de 1 GB, hazla cuando no se esté ejecutando nada más. Si dos personas la piden a la vez, la segunda espera.

**El disco lleno.** Nada nuevo empieza y nada se puede cambiar hasta que haya espacio. Quien ya había entrado sigue viendo el historial y puede parar lo que se está ejecutando, pero nadie más puede entrar por el navegador. Cuando vuelve a haber espacio, se guarda el resultado de las tareas que se estaban ejecutando, pero no lo que mostró cada paso mientras tanto, y la ejecución lo avisa.

Si le quitas el acceso a alguien con el disco lleno, lo pierde al momento, pero la respuesta dice que el cambio no se pudo guardar. **Libera espacio y quítale el acceso otra vez**; si no, volverá a funcionar cuando se reinicie el servidor.

## La clave de la terminal

Cada terminal que inicia sesión recibe una clave propia. **Si se pierde un portátil, borra su clave** en **Settings** (ajustes), en el panel web: el nombre empieza por `terminal_`. Para eso no basta con `cops logout`, que solo hace que este ordenador olvide la clave.

La clave está en `~/.config/capiops/ctl.yaml`. Solo tú puedes leer ese archivo, y la clave solo se envía a la dirección donde iniciaste sesión, siempre cifrada.

## En un script

Un script no inicia sesión. Indica la dirección y una [clave](users.md#claves-para-programas) en estas variables, y di siempre el proyecto:

```bash
export CAPIOPS_SERVER=https://infra.example.com
export CAPIOPS_TOKEN=cops_...
cops run site --project shop
```

Mientras las variables estén definidas, los comandos son para ese servidor, aunque estés en la carpeta de un proyecto o hayas elegido otra cosa con `cops use`.

Si el ordenador no conoce el certificado del servidor, inicia sesión en él una vez con la clave: `cops login ADDRESS --trust FINGERPRINT --with-token < key`.

## Tu ordenador o un servidor

| | En tu ordenador | En un servidor |
|---|---|---|
| Bueno para | Una persona, desde un solo ordenador | Más personas, más ordenadores o tareas que se ejecutan solas |
| Para empezar | `cops init shop` | `sudo cops server install` en el servidor y `cops login` en tu ordenador |
| Dónde están los proyectos, las contraseñas y el historial | En tu ordenador | En el servidor. Nada llega a tu ordenador |
| Quién se conecta a las máquinas | Tu ordenador, con tu clave SSH | El servidor de capiops, con una clave propia |
| Usuarios y permisos | No hay: solo estás tú | [Sí](users.md) |

En el servidor, capiops es un servicio de systemd que arranca junto con la máquina. Se ejecuta con un usuario propio, `capiops`, que no puede cambiar el sistema, y lo guarda todo en `/var/lib/capiops`.
