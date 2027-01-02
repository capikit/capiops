# Por dentro

No necesitas leer esto para usar capiops.

## Qué pasa en un `cops run`

1. Lee los archivos YAML y arma el plan de cada servidor. Un error en los archivos aparece aquí, antes de conectarse.
2. Abre una conexión por servidor con el `ssh` de tu ordenador, hasta 50 a la vez, o usa la que dejó abierta el último comando.
3. Por ella inicia un pequeño programa en Go, el **ayudante** (*helper*). Solo lo envían la primera ejecución y la primera de una versión nueva: unos 3 MB por servidor.
4. Envía todos los pasos de una vez. El ayudante los ejecuta, y avisa cuando empieza cada uno y cómo terminó. Un paso que necesita un valor de `save_as` se arma en tu ordenador cuando llega su turno, con las mismas comprobaciones que los demás.
5. Un archivo va solo a los servidores donde es distinto, en trozos de 512 KB, directo del disco de un lado al disco del otro. Un archivo grande no ocupa más memoria que uno pequeño.
6. Cada respuesta se guarda en la base de datos, y la pantalla la muestra.
7. El ayudante termina. La conexión se cierra sola tras un minuto sin uso.

Si se cae la conexión, o con `Ctrl+C`, el ayudante para el script que se estaba ejecutando. La excepción es la instalación de un paquete, que termina antes: pararla a medias puede estropear el servidor. Solo la detiene un [`time_limit`](tasks/tasks.md#time_limit) de su paso.

Funciona en sistemas Linux actuales, en amd64 y arm64.

## El ayudante que se queda

El ayudante es un archivo, no un servicio: cuando capiops no está trabajando, no hay nada suyo en marcha en el servidor. El archivo se queda allí para no tener que enviarlo otra vez en la próxima ejecución.

Está en `/tmp/.capiops-UID`. Si no se pueden ejecutar programas en `/tmp`, va a `/var/tmp` o a la carpeta personal. Ocupa unos 8 MB por cada usuario que entra, y unos 3 MB más por cada [módulo oficial](tasks/official.md) usado en los últimos 7 días. Desaparece cuando el sistema limpia esa carpeta, cosa que muchos hacen al arrancar.

Nadie puede poner otro programa en su lugar:

- Antes de cada uso, el servidor calcula el SHA-256 del archivo y lo compara con el que envió tu ordenador.
- La carpeta tiene que ser del usuario que ejecuta el ayudante, estar cerrada para todos los demás y estar donde nadie pueda crear otra con el mismo nombre.
- Con `sudo`, root tiene su propio ayudante, que el usuario no puede cambiar.

Si algo de esto no está bien, el ayudante se envía otra vez. Si el servidor no tiene un lugar seguro donde guardarlo, se usa una vez y se borra.

Si prefieres no dejar nada en los servidores, cambia el [ajuste](projects/settings.md) `keep_helper` a `false`. El ayudante se borra entonces al final de cada ejecución, incluido el que ya estaba allí.

## La conexión que queda abierta

Abrir una conexión SSH lleva tiempo, por eso capiops mantiene cada una abierta durante un minuto después del último comando. Es el `ControlMaster` de `ssh`. El ajuste `ssh_seconds` cambia ese tiempo, y `0` lo desactiva.

Solo tu usuario tiene acceso a esa conexión. Pero, mientras está abierta, cualquier programa que se ejecuta con tu usuario puede entrar en ese servidor sin la contraseña, igual que con un `ssh-agent`.

Cada proyecto tiene sus propias conexiones, incluso al mismo servidor, y cada credencial de la caja fuerte también: después de cambiar una, la conexión de la antigua ya no se usa. Si tu `~/.ssh/config` tiene un `ControlPath` para el servidor, se usa ese, pero nunca cuando el servidor tiene `access`. Cuando una conexión abierta no responde en 10 segundos, capiops abre otra. `cops ssh` siempre abre una nueva.

## Qué hay en las carpetas

En `~/.local/share/capiops` están `projects/`, con los [proyectos](projects/projects.md) y los enlaces a los que están en otro lugar, y `.capiops/`, con la clave cerrada y, en un servidor de capiops, los usuarios (`home.db`), las identidades de los servidores que confirmaste (`known_hosts`) y el certificado. Los ajustes de todos los proyectos están en `~/.config/capiops/config.yaml`.

En la carpeta de un proyecto:

```
hosts.yaml          hosts, groups and variables
hosts/              more files with hosts, and the ones that a task creates
config.yaml         the settings, if you changed any
tasks/              the tasks, as many as you want in each file
templates/          your own starts for new tasks
files/              files that they send
modules/            your own modules
modules.yaml        the version of each installed module, and which are disabled
.capiops/           the SQLite database (secrets and history), outside Git
```

## La caja fuerte

Hay tres claves, una dentro de otra:

1. La contraseña maestra se convierte en una clave, con Argon2id (64 MiB, tres pasadas).
2. Esa clave abre una segunda, que es aleatoria y está en `home.db`.
3. La segunda abre la clave de cada proyecto, que también es aleatoria. Es la que cifra cada valor, con AES-256-GCM.

Por eso puedes cambiar la contraseña maestra sin tocar los proyectos. La salida de los comandos se cifra de la misma forma. Cuando solo un proyecto va en una copia de seguridad, su clave se vuelve a cifrar en el ordenador al que llega.

En [un servidor](projects/vault.md#en-un-servidor), nadie escribe una contraseña: en su lugar hay una clave aleatoria de ese ordenador (`internal/vault/server.go`), y `params` en `home.db` lo indica. La copia de `home.db` que va en una copia de seguridad se cifra con la contraseña de esa copia.

Lo que es secreto se cifra junto con su nombre y con lo que se sabe de él. Si alguien intercambia dos filas de la base de datos, ninguna se abre. El usuario, la clave pública, la descripción y las fechas no son secretos, y no se cifran.

### Cómo entra una credencial en un servidor

`ssh` nunca recibe una clave privada de la caja fuerte. Para cada conexión, capiops crea un pequeño agente (`internal/remote/keeper.go`) en una carpeta que solo puede abrir su usuario:

1. `ssh` recibe la clave pública y la ruta de un socket, y ninguna otra clave del ordenador.
2. Le pide al agente que firme la entrada. El agente acepta una conexión, solo de ese `ssh`, y no firma nada que no sea una entrada por SSH.
3. Cuando termina la conexión, se borran el socket y la carpeta. Lo que dejó un programa que se cayó se borra más tarde, y no tiene nada secreto.

Una contraseña sigue el mismo camino: `ssh` la pide por un socket como ese. Ningún secreto está en los argumentos ni en el entorno de un programa, y el agente nunca se reenvía al servidor.

## La API

La terminal, la API REST y los agentes de IA lo piden todo por una sola interfaz, `app.API`, y quien responde es el service que está detrás: comprueba el rol, aplica las reglas y solo entonces va a la base de datos. En tu ordenador, la terminal habla directamente con el service, sin abrir un puerto. Con un servidor usa la misma interfaz por la red, con la API REST. Desde fuera, esa API es la de [un servidor](server/server.md), y siempre pide una [clave](server/users.md#claves-para-programas). La dirección es el [ajuste](projects/settings.md) `listen`.

En el mismo puerto, este ordenador puede usar HTTP. A quien viene de fuera solo se le atiende por HTTPS.

```bash
curl -H "Authorization: Bearer $CAPIOPS_TOKEN" "https://infra.example.com/api/v1/reference?format=markdown"
```

Esa muestra todas las rutas: qué hace cada una y el rol que necesita. Sin `format=markdown` es JSON, y trae además los campos que recibe cada ruta y un ejemplo del cuerpo. `q=vault` muestra solo las que tratan de eso. `GET /api/v1` es la misma lista.

`GET /api/v1/health` dice si capiops está en marcha, sin token. Con uno, dice también la versión, que en las demás respuestas viene en la cabecera `X-Capiops-Version`.

Un error tiene un estado de 400 o más, y siempre la misma forma: el mensaje es para leer, y el código es para los programas.

```json
{"error": {"code": "not_found", "message": "tasks/site.yaml: not found"}}
```

Un navegador no guarda la clave: la cambia por una cookie, y cada petición que cambia algo envía también la cabecera `X-Requested-With: capiops`, cosa que otro sitio no puede hacer.

Ejecuta un comando y síguelo, con el `id` que responde la primera petición:

```bash
curl -H "Authorization: Bearer $CAPIOPS_TOKEN" -d '{"command": "uptime", "hosts": ["all"]}' https://infra.example.com/api/v1/projects/shop/runs
curl -N -H "Authorization: Bearer $CAPIOPS_TOKEN" https://infra.example.com/api/v1/projects/shop/runs/12/events
```

Las de todos los proyectos:

| Ruta, en `/api/v1` | Qué hace |
|---|---|
| `GET /reference` | La lista de todas las rutas |
| `GET /health` | Si está en marcha |
| `GET /status` | Dónde están el programa, los datos y los ajustes |
| `GET` y `POST /projects` | Los proyectos que puedes ver, y uno nuevo |
| `POST /backup`, `POST /restore` | Todos los proyectos en un archivo, o uno con `project`, y de vuelta |
| `GET /vault`, `POST /vault`, `POST /vault/open`, `POST /vault/close`, `PUT /vault/password`, `GET /vault/suggestion` | La contraseña maestra |
| `GET /vault/kinds` | Los [tipos](projects/vault.md#qué-puedes-guardar) de secretos, con los campos de cada uno |
| `GET /auth/me`, `POST /auth/login`, `POST /auth/logout` | Quién eres, y la sesión de un navegador |
| `GET` y `POST /setup`, `POST /auth/invitation`, `PUT /auth/password` | En un servidor, las contraseñas: registrar al administrador, aceptar una invitación y cambiar la tuya. Solo para la página del propio capiops, nunca con una clave |
| `/auth/passkey`, `/auth/passkeys`, `/auth/second-step`, `/auth/company` | Las [otras formas de entrar](server/sign-in.md), con el mismo cuidado |
| `GET` y `PUT /sign-in`, `GET`, `PUT` y `DELETE /domain` | Para un admin: la cuenta de una empresa, y el nombre del servidor. Ninguna respuesta tiene un secreto |
| `GET` y `POST /api-keys`, `DELETE /api-keys/{id}` | Tus [claves](server/users.md#claves-para-programas) |
| `GET /users`, `POST /users`, `PUT` y `DELETE /users/{name}`, `POST /users/{name}/invitation` | Los [usuarios](server/users.md) |
| `GET /settings`, `PUT /settings/{name}` | Los ajustes de todos los proyectos |
| `GET /audit` | La [auditoría](server/audit.md): quién cambió qué |

Las de un proyecto, en `/api/v1/projects/{project}`:

| Ruta | Qué hace |
|---|---|
| `GET /hosts`, `/tasks`, `/modules` | Lo que tiene el proyecto |
| `POST /modules`, `/modules/update`, `/modules/file`, `PUT` y `DELETE /modules/{name}` | Instala, actualiza, desactiva y borra [módulos](tasks/official.md). `GET /modules?available=true` tiene también los oficiales que no están aquí |
| `POST /hosts/identity`, `POST /hosts` | Quién es un servidor, y un servidor nuevo en `hosts.yaml` |
| `GET` y `PUT /hosts/{host}/identity` | Quién es un servidor de `hosts.yaml`, y que una persona confía en él |
| `GET /templates`, `/templates/{name}?as=NEW` | Las plantillas para tareas nuevas |
| `GET /files/{name}`, `PUT /files/{name}` | Lee y escribe `hosts.yaml`, `config.yaml` y las tareas |
| `GET /lint` | Los errores en los archivos del proyecto |
| `POST /editor/problems`, `/editor/complete`, `/editor/help` | Los errores, las sugerencias y la ayuda para un texto que aún no se guardó |
| `POST /plan` | Comprueba una petición sin conectarse a nada |
| `POST /runs` | Ejecuta `{"task": "site"}` o `{"command": "uptime", "hosts": ["web"]}` |
| `GET /runs`, `/runs/{id}` | Las ejecuciones |
| `GET /runs/{id}/events` | Los pasos, en vivo (eventos enviados por el servidor, *server-sent events*) |
| `POST /runs/{id}/cancel` | La para |
| `GET /approvals`, `/approvals/{id}`, `POST /approvals/{id}/check`, `/approve`, `/refuse` | Lo que espera a [otra persona](server/approvals.md). Al ejecutar, `POST /runs` responde 409 con el código `waits_for_approval` y el número, en `approval` |
| `GET /secrets`, `GET`, `PUT` y `DELETE /secrets/{name}` | Los secretos, sin los valores: lo que se sabe de cada uno y dónde se usa. `DELETE` responde con el error `used` cuando algo lo necesita, salvo con `?force=true`. `PUT` hace lo mismo, sin `force` en el cuerpo, cuando pondría otra clave privada en lugar de una que abre servidores |
| `POST /hosts/try` | Prueba una credencial en una dirección que todavía no es un servidor del proyecto. Solo para un admin |
| `GET /settings`, `PUT /settings/{name}` | Los ajustes del proyecto |

Como todo se lee de la misma base de datos, una ejecución aparece en vivo en todas partes, venga de donde venga.

## El código

| Carpeta | Papel |
|---|---|
| `cmd` | El inicio de cada programa, y nada más: `cmd/cops`, y `cmd/helper`, que capiops envía a los servidores |
| `internal/app/{api,rules,service}.go` | El punto de encuentro: la interfaz `API`, quién puede usar cada uno de sus métodos, y el service que responde |
| `internal/api` | La API REST: las rutas, su lista en `reference.go`, y `remote.go`, la misma interfaz para un servidor en la red |
| `internal/cli` | La terminal: lee las opciones, llama a `app.API` y muestra la respuesta. Todo comando nuevo va dentro de una de las partes de `tree.go` |
| `internal/cli/server.go`, `internal/service` | El [servidor de capiops](server/server.md): cómo se instala, y el servicio de systemd |
| `internal/cli/{contexts,dial,login}.go` | Un servidor de capiops, usado desde otro ordenador: los accesos guardados, el certificado que confirmó una persona, y la entrada por el navegador (`internal/api/terminal.go`) |
| `internal/api/signin.go`, `internal/app/{signin,passwords}.go` | Cómo entran las personas en un servidor: el código del administrador, las invitaciones, las contraseñas, los límites para quien lo intenta muchas veces, y en qué conexiones se acepta una contraseña. `internal/store/{codes,sessions}.go` guarda solo hashes. Una sesión es de un usuario, y no de una contraseña, así que puede haber otras formas de entrar: `internal/app/{passkeys,second,company,oidc}.go` |
| `internal/company` | Cómo preguntarle a una empresa quién es alguien, con OpenID Connect o LDAP. `internal/companytest` es una de mentira, para las pruebas |
| `internal/dnscert`, `internal/app/https.go` | El nombre de un servidor: el certificado que llega por DNS, y cuándo renovarlo |
| `internal/app/setup.go` | `setup.yaml`, y cómo empieza un servidor nuevo |
| `internal/steps` | Un trabajo que tarda un rato: qué hace ahora, una barra cuando se sabe el tamaño, y una línea con lo que terminó. Lo usan todos los comandos que hacen esperar a una persona, y en una tubería es texto simple |
| `internal/cli/{style,ask,live}.go` | Los colores, las preguntas y la vista en vivo, con las bibliotecas de [Charm](https://charm.land): Lip Gloss, Huh y Bubble Tea. Solo para una persona delante de una terminal |
| `internal/ui` | El panel web en Svelte, incluido dentro del programa. Solo usa la API |
| `internal/official`, `internal/app/modules.go` | La lista firmada de los módulos oficiales y sus archivos: cómo se descargan, se comprueban y se abren. `internal/project/installed.go` se ocupa de `modules.yaml` |
| `modules` | El código de los [módulos oficiales](tasks/official.md#hacer-un-módulo-oficial). No está en el programa |
| `pkg/sdk` | Lo que importa un módulo en Go, también en otro repositorio. En `pkg` solo está lo que otros pueden importar |
| `tools/conformance` | Los casos que muestran que un SDK, en cualquier lenguaje, sigue [el protocolo de los módulos](tasks/module-spec.md) |
| `tools/release` | Crea la clave, firma lo que se publica y trae los archivos firmados para la imagen. La mayor parte está en [capikit/release](https://github.com/capikit/release) |
| `tools/modules` | Compila, compara y publica los módulos oficiales |
| `tools/private` | Busca datos privados en lo que añade un cambio |
| `internal/app` | El lugar con todos los proyectos, un proyecto abierto y sus ejecuciones |
| `internal/app/schedules.go`, `internal/when` | Lo que un servidor ejecuta solo, y las frases que dicen la hora. `internal/store/schedules.go` lo guarda en la base de datos del proyecto |
| `internal/app/approvals.go` | Lo que espera a otra persona. Todo lo que se ejecuta pasa por `begin` en `runs.go`, que mira ahí. `internal/store/approvals.go` guarda las peticiones en la base de datos del proyecto |
| `internal/app/audit.go` | La auditoría. Lo que cambia algo pasa por `changing` o `changed`, y una prueba recorre todas las rutas. `internal/store/audit.go` lo guarda en la base de datos de todos los proyectos |
| `internal/config` | `config.yaml`, y quién avisa cuando cambia |
| `internal/files` | El bloqueo y la escritura de archivos |
| `internal/lan` | El puerto: HTTP para este ordenador, HTTPS para la red |
| `internal/helper/facts.go`, `internal/project/host.go` | Lo que se lee de cada servidor, y el nombre y la ayuda de cada valor |
| `internal/project` | Lee los archivos YAML y arma el plan |
| `internal/project/problems.go`, `quality.go` | Los errores de un archivo, para `lint`, los editores, el panel web y los agentes. Las reglas con nombre están en `quality.go` |
| `internal/lang`, `internal/lsp` | La ayuda para los editores. Las opciones salen de los mismos tipos que leen los archivos |
| `internal/api/agents.go`, `internal/app/agents.go` | Cómo entra un agente en un servidor por el navegador (OAuth 2.1 con PKCE), sus claves, y `/api/v1/mcp` |
| `internal/mcp`, `internal/cli/mcp.go` | Las herramientas para un [agente de IA](interfaces/ai.md), hechas de llamadas a `app.API`, y el comando que inicia. Los proyectos quedan abiertos entre una llamada y otra, para que siga lo que se está ejecutando |
| `internal/core` | El único lugar que ejecuta cosas en los servidores |
| `internal/remote` | La conexión SSH y el envío del ayudante. `keeper.go` entrega una credencial a `ssh` sin pasar por el disco |
| `internal/helper`, `cmd/helper` | Lo que se ejecuta en el servidor |
| `internal/proto` | Lo que se dicen los dos lados, en JSON-RPC |
| `internal/store` | La base de datos, con un archivo para cada tabla. El esquema está en `migrations/` |
| `internal/update`, `internal/cli/update.go` | `cops update`: busca una versión, comprueba quién la firmó y la pone en su lugar |
| `internal/vault` | La caja fuerte: las claves, y cómo se cifra cada secreto |
| `internal/secret` | Los tipos de secretos, sus campos, y lo que hace válido a uno. No sabe nada de archivos ni de servidores |
| `internal/app/secrets.go`, `internal/project/uses.go` | Las reglas de la caja fuerte, y dónde se usa cada secreto, que siempre se lee de los archivos |

Los colores del panel web están al principio de `internal/ui/web/src/routes/layout.css`. Ninguna pantalla tiene un color propio, y `test/colours.test.ts` lo revisa. El menú está en `src/lib/places.ts`, y lo que dicen Overview y la página de una ejecución está en `src/lib/overview.ts` y `src/lib/execution.ts`, aparte de la pantalla, con pruebas. Para ver en vivo los cambios que le hagas, deja un `cops server run` abierto y ejecuta `bun --bun run dev` en `internal/ui/web`.

`make check` ejecuta las pruebas, vet, la comprobación del formato y los tipos del panel web. Los ejemplos YAML de estas guías también se prueban.

## Versiones

Una versión es un pull request que solo cambia el archivo `VERSION`, por ejemplo a `0.1.0`. Después de juntarlo, GitHub compila los programas y publica una versión previa, que el instalador todavía no acepta. Entonces, quien es responsable del proyecto ejecuta en su propio ordenador:

```bash
make sign-release VERSION=v0.1.0
```

Pide la contraseña de la clave y hace el resto solo. Compila los mismos archivos, los compara con los publicados, firma sus sumas y marca la versión como la más reciente. Si un archivo es diferente, no se firma nada. Después, GitHub publica la [imagen de Docker](interfaces/docker.md) con esos mismos programas.

Hacen falta `git` y `gh`, ya con tu cuenta de GitHub. Para firmar sin teclear, ten la contraseña en `CAPIKIT_RELEASE_PASSWORD`.

### La clave

La clave es un archivo que demuestra quién hizo una versión. Se crea una sola vez, y es la misma para toda la familia:

```bash
make new-key
```

Pide una contraseña nueva, de al menos 16 caracteres, y deja dos mitades:

- **La privada** es el archivo `~/.config/capikit/release.key`, cerrado con esa contraseña. Nunca va a GitHub. `CAPIKIT_RELEASE_KEY` puede indicar otro archivo.
- **La pública** va en el instalador y en el programa, que comprueban las versiones con ella. No es un secreto: guarda los dos archivos en un commit.

Después, guarda una copia del archivo privado y de su contraseña fuera de este ordenador, por ejemplo en un gestor de contraseñas. Para firmar en otro ordenador, pon la copia en el mismo lugar.

Sin el archivo o sin su contraseña ya no se puede firmar nada, y nadie puede recuperarlos. Lo que está instalado sigue funcionando, pero solo acepta versiones de la clave que conoce. En ese caso, aparta el archivo antiguo, ejecuta `make new-key` otra vez, pon la mitad pública de la clave perdida en `former`, en `tools/modules/main.go`, publica una versión y avisa a la gente de que instale capiops una vez más con la línea del README.

## Publicar los módulos

No tienen nada que ver con la versión de capiops. Cuando un cambio en `modules/` llega a `main`, GitHub compila las versiones nuevas y pone sus archivos en una release llamada `modules-1`, `modules-2` y así, que nunca es la más reciente. Un archivo de allí nunca se reemplaza. Todavía no lo ve nadie: `cops` solo acepta lo que está en la lista firmada. Entonces, quien es responsable del proyecto ejecuta:

```bash
make sign-modules
```

Compila los mismos archivos, los compara, muestra qué cambia en la lista, pide la contraseña de la clave y publica la lista y `capiops-modules.tar.gz` en la release `modules`. La clave es la de las versiones, pero lo que se firma dice para qué sirve y cuándo se hizo: una lista nunca vale como versión, ni una lista antigua en el lugar de una nueva.
