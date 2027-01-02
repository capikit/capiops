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

Si la máquina está en más de una red, pregunta desde cuál vas a entrar. Elige la red privada o la VPN. Al final aparecen las dos cosas que necesitas ahora:

```
✓ The server is open, and comes back with this computer

1. Open this address in your browser:

  https://192.0.2.10:7070/

2. Type this code there, and choose your name and your password:

  ABCD-EFGH-JKMN-PQRS

The code is good for one hour, and only once. The browser warns that it does not know the
certificate: that is expected, because this server made it. To check it: `sudo cops server status`
```

**3. Registra al administrador.** Abre la dirección en el navegador de tu ordenador, escribe el código y rellena tu nombre completo, un nombre de usuario, el correo si quieres, y una contraseña. A partir de ahí, entras con el nombre de usuario o con el correo. Eres el propietario (*owner*) de este servidor, que puede hacerlo todo. Mientras nadie se registre, quien abra la página no puede hacer nada sin el código.

El navegador avisa de que no conoce el certificado, porque lo creó el propio servidor. Comprueba que la huella SHA-256 (*fingerprint*) es la que muestra `sudo cops server status` en el servidor y continúa. Para no volver a ver el aviso, [ponle un nombre al servidor](#un-nombre-sin-el-aviso) o [instala el certificado](../interfaces/web.md#el-aviso-de-la-primera-vez).

Si el código ya no funciona, pide otro con `sudo cops server setup`.

El servidor está listo. Ya puedes hacerlo todo desde el navegador, o conectar también tu terminal.

### Un nombre, sin el aviso

Con un nombre, como `my-home.duckdns.org`, los navegadores dejan de avisar, y puedes usar [passkeys](sign-in.md#passkey). Es gratis, y el servidor sigue cerrado a internet: el nombre lleva a su dirección privada.

**1.** Abre [duckdns.org](https://www.duckdns.org), entra y elige un nombre. El token está en la misma página.

**2.** En el panel web, abre **Configuración**, elige **Acceso al servidor**, pulsa **Darle un nombre** y escribe el nombre y el token. O hazlo en la terminal, que pide el token:

```bash
cops config edit domain my-home.duckdns.org
```

En uno o dos minutos llega el certificado, y a partir de ahí el servidor lo renueva solo. Es de Let's Encrypt, una autoridad pública: al seguir, aceptas sus condiciones, y el nombre entra en la lista pública de certificados. También sirve un nombre de [desec.io](https://desec.io).

Si el móvil o el ordenador no encuentra el nombre, el router está ocultando nombres que llevan a direcciones privadas. Permite este allí, en la protección contra DNS rebinding.

### Empieza con todo listo

Un archivo puede decir cómo empieza un servidor nuevo. Sirve para volver a hacer el mismo servidor, o para preparar uno para un equipo. Llámalo `setup.yaml`:

```yaml
domain: my-home.duckdns.org
projects:
  - {name: shop, from: "https://git.example.com/shop.git"}
  - name: site
users:
  - {name: ana, role: admin}
  - {name: maria, role: operator, projects: [shop], hosts: [web]}
```

```bash
sudo ~/.local/bin/cops server install --setup setup.yaml
```

Al final aparece un código para cada persona. El primer admin sin `projects` es el propietario.

| Campo | Qué hace |
|---|---|
| `domain` | [El nombre del servidor](#un-nombre-sin-el-aviso) |
| `projects` | Los proyectos. Con `from`, vienen de un repositorio de Git |
| `users` | Quién entra, con el [rol](users.md#qué-puede-hacer-cada-rol) y, si quieres, `full_name`, `email`, `projects`, `hosts`, `tasks` y `vault` |
| `sign_in` | [La cuenta de una empresa](sign-in.md#la-cuenta-de-una-empresa) |
| `restore` | La ruta de una [copia de seguridad](../projects/backup.md). Ya tiene los proyectos y los usuarios, así que el único otro campo que va con ella es `domain` |

**Ninguna contraseña ni token va en el archivo.** La terminal los pide. Para instalar sin preguntas, ponlos en estas variables, o pon la ruta de un archivo en el mismo nombre con `_FILE` al final:

| Variable | Qué es |
|---|---|
| `CAPIOPS_DNS_TOKEN` | El token del servicio de DNS, para `domain` |
| `CAPIOPS_GIT_TOKEN` | El token de repositorios privados, para `from` |
| `CAPIOPS_OIDC_SECRET` | El secreto del cliente, para `sign_in` |
| `CAPIOPS_LDAP_PASSWORD` | La contraseña de la cuenta del directorio, para `sign_in` |
| `CAPIOPS_MASTER_PASSWORD` | La contraseña de la copia, para `restore` |

El archivo se lee una sola vez, mientras el servidor está vacío. Después, cambia las cosas como siempre. Los ajustes siguen en `config.yaml`.

## Úsalo desde tu ordenador

**1. Inicia sesión.** En tu ordenador, donde capiops también tiene que estar instalado, usa la dirección de tu servidor y el nombre que quieras:

```bash
cops login 192.0.2.10:7070 --name office
```

Muestra la huella del certificado. Compárala con la que muestra `sudo cops server status` en el servidor y confirma. Solo lo pregunta una vez: a partir de ahí, capiops rechaza un servidor que muestre otra.

Después se abre el navegador. Entra con tu nombre y tu contraseña, si aún no lo has hecho, comprueba que el código es el mismo que en la terminal y pulsa **Permitir**.

**2. Crea un proyecto allí y elígelo:**

```bash
cops init shop
cops use shop
```

**3. Crea la clave que entra en las máquinas de las que va a cuidar.** La clave se queda en la caja fuerte del servidor de capiops, y una sola sirve para todas:

```bash
cops vault set production --kind ssh_key --user root --generate
```

La respuesta tiene un comando para pegar. Entra en la máquina con ese usuario, como ya lo haces, pégalo allí y pulsa Enter.

La página [Caja fuerte](../projects/vault.md#entrar-en-los-servidores-con-una-clave-ssh) lo explica, y también cómo escribir la clave una sola vez para todas. Si la máquina solo acepta contraseña, sáltate este paso y, en el siguiente, usa `--user root --ask-password` en lugar de `--access production`.

**4. Añade el servidor y mira si responde:**

```bash
cops host create web1 192.0.2.20 --access production
cops exec all -- uptime
```

El servidor de capiops también tiene una clave propia, que muestra `cops status`. Una máquina sin `access` usa esa clave, que es la misma para todos los proyectos y no va en la copia de seguridad. Si usas la caja fuerte, puedes ignorarla.

A partir de aquí trabajas igual que si no hubiera un servidor en medio. Los proyectos se quedan allí, y no se crea ninguna carpeta en tu ordenador. Antes de cambiar algo, cada comando dice dónde va a hacerlo:

```
→ office, project shop
```

Para abrir el panel web del servidor, usa la misma dirección en el navegador.

## Qué hacer ahora

- **Da acceso a otras personas.** Crea un [usuario](users.md) para cada una, en vez de compartir el tuyo, y elige qué pueden hacer.
- **Haz la entrada más fácil, o más segura**, con una passkey, un código del móvil o la cuenta de tu empresa: [Formas de entrar](sign-in.md).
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
| Ver si está en marcha, la dirección y el certificado | `sudo cops server status` |
| Seguir el registro en vivo | `sudo cops server logs -f` |
| Reiniciarlo | `sudo cops server restart` |
| Pedir un código para el propietario, que [perdió la contraseña](#si-el-propietario-pierde-la-contraseña) | `sudo cops server setup` |
| Cambiar su dirección | `sudo cops server install --listen 192.0.2.10:7070` |

- Actualizar y reiniciar interrumpen las tareas que se están ejecutando, así que mira antes si hay alguna. Si la versión nueva no arranca, vuelve la anterior.

### Si el propietario pierde la contraseña

Solo quien puede usar `sudo` en el servidor consigue otra, y nunca por la red. Ejecuta esto allí:

```bash
sudo cops server setup
```

Después abre la dirección en el navegador, elige **Tengo un código** y escribe tu nombre, el código y una contraseña nueva. El código vale una hora, y una sola vez. En tus navegadores tienes que entrar de nuevo, y tus passkeys, tu segundo paso y la conexión con una empresa dejan de valer: activa otra vez lo que quieras. Las claves de tus terminales y programas siguen funcionando.

Cualquier otra persona que haya perdido la contraseña le pide [otra invitación](users.md#quien-perdió-la-contraseña) a un admin.

### Si antes entrabas con un enlace

Las versiones anteriores no tenían contraseña: el propietario tenía un enlace con un token. Después de actualizar, ese enlace ya no funciona, ni los navegadores que entraron con él. La página te pide que registres al administrador. Pide el código con `sudo cops server setup` y elige tu nombre y tu contraseña, una sola vez.

Los proyectos, el historial y los usuarios quedan como están. Las claves de tus terminales y programas pasan a ser del propietario que registraste. Las demás personas siguen con sus terminales, y necesitan [una invitación](users.md#quien-perdió-la-contraseña) para entrar con el navegador.

### Detrás de un proxy

capiops solo acepta una contraseña en una conexión cifrada. Tiene su propio certificado, así que sin proxy no hay nada que hacer. Con uno delante, como Nginx o Caddy:

- **La dirección que abren las personas tiene que ser `https://`.**
- **Del proxy a capiops también es `https://`**, incluso en el mismo ordenador: `https://127.0.0.1:7070`. Dale al proxy el certificado de capiops, que está en `https://IP:7070/ca.crt`, para que confíe en la conexión.

No hay ningún ajuste para esto. Si falta algo, la página dice que la dirección no es segura y no muestra los campos.

### Copia de seguridad y cambio de servidor

`cops backup` se ejecuta en tu ordenador y guarda el archivo ahí. `cops restore` envía el archivo al servidor. La [copia de seguridad](../projects/backup.md) lo tiene todo, también los usuarios.

- **Para cambiar de servidor**, instala capiops en el nuevo, registra al administrador y restaura la copia. Los usuarios vienen con sus contraseñas. Si el propietario del servidor anterior tenía otro nombre, viene como admin de todos los proyectos. Las credenciales de la caja fuerte también vienen, así que las máquinas con `access` funcionan al momento. La clave del propio servidor no va en la copia: en las máquinas que la usan, pon la del servidor nuevo.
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

Cada terminal que inicia sesión recibe una clave propia. **Si se pierde un portátil, borra su clave** en **Configuración**, en el panel web: el nombre empieza por `terminal_`. Para eso no basta con `cops logout`, que solo hace que este ordenador olvide la clave.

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
| Quién se conecta a las máquinas | Tu ordenador, con una credencial de la caja fuerte o tu clave SSH | El servidor de capiops, con una credencial de la caja fuerte o una clave propia |
| Usuarios y permisos | No hay: solo estás tú | [Sí](users.md) |

En el servidor, capiops es un servicio de systemd que arranca junto con la máquina. Se ejecuta con un usuario propio, `capiops`, que no puede cambiar el sistema, y lo guarda todo en `/var/lib/capiops`.
