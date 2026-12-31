# Con un agente de IA

Un agente de IA, como Claude Code, puede usar capiops por ti. Tú le pides algo con tus palabras, y el agente escribe las tareas, muestra qué cambiarían, las ejecuta y averigua por qué falló algo.

## Conéctalo

En Claude Code, ejecuta esto una vez:

```bash
claude mcp add --scope user capiops -- cops mcp
```

Después, abre Claude Code en la carpeta de un proyecto y pide lo que quieras, como "instala nginx en los servidores web, y muéstrame antes qué cambiaría".

En cualquier otro agente, añade un servidor MCP de tipo stdio, con el comando `cops` y el argumento `mcp`. MCP (Model Context Protocol) es la forma que tienen los agentes de usar otros programas. Muchos agentes lo guardan en un archivo como este:

```json
{"mcpServers": {"capiops": {"command": "cops", "args": ["mcp"]}}}
```

El agente trabaja en el proyecto de la carpeta donde está, como todos los comandos. Para elegir otro, añade `-p shop` después de `mcp`.

No tienes que dejar nada encendido. El agente inicia `cops mcp` cuando lo necesita, y lo cierra después.

## Tú decides qué hace solo

En tu ordenador, el agente puede hacer todo lo que puedes hacer tú. **Quien te pregunta antes de usar una herramienta es el agente, y no capiops**. Por eso, es en el agente donde eliges qué puede hacer sin preguntar.

Un buen comienzo es permitir las herramientas que solo leen, y también `preview_task`, que muestra qué cambiaría una tarea. Deja que te pregunte antes de usar `run_task` y `run_command`, que cambian los servidores. En Claude Code, eso va en `~/.claude/settings.json`:

```json
{"permissions": {
  "allow": ["mcp__capiops__guide", "mcp__capiops__get_*", "mcp__capiops__list_*", "mcp__capiops__lint_*", "mcp__capiops__preview_task"],
  "ask": ["mcp__capiops__run_*"]
}}
```

Si cierras el agente en medio de una ejecución, la ejecución se para, como con `Ctrl+C` en la terminal. En el historial, lo que ejecutó un agente aparece con `by an AI agent` (por un agente de IA).

## Contraseñas y claves SSH

El agente nunca recibe el valor de un secreto de la [caja fuerte](../projects/vault.md), y nunca pide la contraseña maestra. Para escribir una tarea o añadir un servidor, le basta con el nombre.

- **Cuando una tarea necesite la caja fuerte,** ábrela en tu terminal con `cops vault open`. Se cierra después de 15 minutos sin uso, salvo que hayas cambiado ese [ajuste](../projects/vault.md#cuánto-tiempo-queda-abierta), o cuando ejecutas `cops vault close`. En un servidor de capiops siempre está abierta.
- **Para crear una contraseña o una clave SSH nueva,** pídesela al agente. Nadie ve lo que se guarda, ni siquiera él. De una clave SSH recibe la parte pública, que va a los servidores.
- **Para guardar una que ya tienes,** ejecuta tú `cops vault set db_password`, y no la escribas en la conversación. Si un agente intenta enviar una clave privada, capiops la rechaza. Tampoco puede cambiar ni borrar la clave que abre tus servidores: eso solo lo hace una persona.
- **Para dejar que las tareas usen una clave privada,** hazlo tú también. Un agente no puede.

### Qué puede ver el agente

Lo que le escribes al agente, y todo lo que lee, va a la empresa que lo hace. Eso incluye las direcciones de tus servidores y la salida de los pasos.

Un agente que ejecuta comandos también puede leer archivos en los servidores, y en alguno puede haber una contraseña. Tenlo en cuenta si permites `run_command` sin preguntar.

## Con un servidor

Si usas capiops en [un servidor](../server/server.md) y ya entraste con `cops login`, no hay nada más que configurar. Fuera de la carpeta de un proyecto, el mismo `cops mcp` trabaja en ese servidor, en tu nombre.

Si el ordenador del agente no tiene capiops, conecta el agente a la dirección del servidor:

```bash
claude mcp add --scope user --transport http capiops https://infra.example.com/api/v1/mcp
```

1. Pide al agente que inicie sesión. En Claude Code, escribe `/mcp` y elige **capiops** y después **Authenticate** (autenticar).
2. El navegador se abre en el panel web del servidor. Comprueba el nombre del agente. Si no acabas de conectar ninguno, haz clic en **Refuse** (rechazar).
3. Marca **Read-only** (solo lectura) si el agente solo necesita mirar, y haz clic en **Allow** (permitir).

No copias ninguna clave. El agente recibe una propia, que solo funciona en esa dirección y caduca en una hora. Mientras está en uso, el propio agente la renueva.

Para quitarle el acceso, borra la clave en **Settings** (ajustes). Su nombre empieza por `agent_`.

En un servidor, lo que ejecuta el agente sigue aunque cierres el agente.

### Si el agente rechaza el certificado

El servidor de capiops crea su propio [certificado](web.md#el-aviso-de-la-primera-vez), y tienes que decirle al agente que confíe en él:

1. Abre la dirección del servidor en el navegador. En los detalles del certificado, comprueba que el SHA-256 es el que mostró la instalación. Si no lo guardaste, `sudo cops server setup` en el servidor lo muestra otra vez. También muestra un código, que no necesitas: si nadie lo usa, no cambia nada.
2. Descarga `https://ADDRESS/ca.crt` de esa misma dirección. El archivo se guarda como `capiops.crt`.
3. Inicia el agente con ese archivo:

```bash
NODE_EXTRA_CA_CERTS=capiops.crt claude
```

### Cuánto puede hacer allí un agente

Un agente nunca hace más que la persona que lo dejó entrar. Tiene el mismo [rol](../server/users.md), los mismos servidores y las mismas tareas. El admin también puede poner un límite para todos los agentes:

```bash
cops config edit agents operator
```

| `agents` | Lo máximo que puede hacer un agente |
|---|---|
| `admin` | Todo lo que puede la persona. Es el valor por defecto |
| `operator` | Ver, y ejecutar las tareas que ya existen |
| `viewer` | Solo ver |
| `off` | Nada: no entra ningún agente |

El límite vale al momento, también para los agentes que ya están conectados.

Con el límite `operator` o `viewer`, ningún agente cambia la caja fuerte, ni siquiera el de una persona que [cuida de ella](../server/users.md#cuidar-de-la-caja-fuerte).

**No vale para un agente que usa tu terminal.** Quien entró con `cops login` tiene una clave de persona, así que un agente en esa terminal puede hacer todo lo que puede la persona. El límite es solo para los agentes que se conectan a `/api/v1/mcp`.

Si quieres que el agente trabaje con libertad, pero prefieres mirar tú antes de que cambie algo en producción, usa las [aprobaciones](../server/approvals.md).

## Qué puede hacer

Estas son las herramientas que recibe el agente. No necesitas saber sus nombres para pedir algo, pero te ayudan a elegir qué puede hacer solo.

| Puede | Con |
|---|---|
| Aprender a escribir una tarea | `guide`, `list_modules`, `get_module` |
| Leer y escribir los archivos del proyecto | `list_tasks`, `get_file`, `lint_file`, `save_file`, `lint_project` |
| Empezar desde una plantilla | `list_templates`, `get_template` |
| Ver qué cambiaría una tarea | `preview_task` |
| Ejecutar una tarea o un comando, y pararlo | `run_task`, `run_command`, `stop_execution` |
| Ver por qué falló algo | `list_executions`, `get_execution` |
| Ver los servidores, y añadir uno | `list_hosts`, `get_identity`, `add_host`, `trust_host` |
| Usar la caja fuerte, sin ver los valores | `list_secrets`, `get_secret`, `set_secret`, `delete_secret` |
| Ver los [módulos oficiales](../tasks/official.md), instalarlos, actualizarlos, desactivarlos y borrarlos | `list_modules`, `install_modules`, `update_modules`, `enable_module`, `delete_module` |
| Ver y cambiar los ajustes | `list_settings`, `change_setting` |
| Ver los proyectos, y crear uno | `list_projects`, `create_project` |
| Programar una tarea, en un servidor de capiops | `list_schedules`, `save_schedule`, `delete_schedule` |
| Ver lo que espera a una persona, sin aprobarlo | `list_approvals`, `get_approval` |
| Ver quién cambió qué, para un admin | `list_audit` |

Cuando el agente escribe un archivo con un error, el archivo no se guarda. El agente recibe la línea y el problema, y puede corregirlo.
