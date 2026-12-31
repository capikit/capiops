# Con un agente de IA

Un agente, como Claude Code, puede hacer en capiops lo que tú haces en la terminal: escribir tareas, ver qué cambiarían, ejecutarlas y averiguar por qué falló algo.

Usa el Model Context Protocol (MCP), y nada queda encendido: el agente inicia `cops mcp` cuando lo necesita, y lo termina después.

## Conéctalo

En Claude Code, ejecuta esto una vez:

```bash
claude mcp add --scope user capiops -- cops mcp
```

Abre Claude Code en la carpeta de un proyecto, y pide lo que quieras, como "instala nginx en los servidores web, y muéstrame antes qué cambiaría".

En cualquier otro agente, añade un servidor MCP de tipo stdio, con el comando `cops` y el argumento `mcp`. Muchos lo guardan en un archivo como este:

```json
{"mcpServers": {"capiops": {"command": "cops", "args": ["mcp"]}}}
```

El proyecto es el de la carpeta donde está el agente, como en todos los comandos. Para otro, añade `-p shop` después de `mcp`.

## Con un servidor

Si entraste en [un servidor](../server/server.md) con `cops login`, no necesitas nada más: fuera de un proyecto, el mismo `cops mcp` trabaja en ese servidor, en tu nombre.

Un agente en un ordenador sin capiops se conecta al propio servidor, en `/api/v1/mcp`:

```bash
claude mcp add --scope user --transport http capiops https://infra.example.com/api/v1/mcp
```

1. Pide al agente que inicie sesión. En Claude Code, es `/mcp`, luego **capiops** y **Authenticate** (autenticar).
2. El navegador se abre en el panel web del servidor. Mira el nombre del agente, elige **Read-only** (solo lectura) si es solo para mirar, y pulsa **Allow** (permitir).

Nadie copia una clave. El agente recibe una propia, que caduca en una hora, se renueva mientras el agente la usa, y abre solo esta dirección. Para retirarla, bórrala en **Settings** (ajustes), donde empieza por `agent_`.

El agente tiene que confiar en [el certificado que creó el servidor](web.md). Guarda el archivo `https://ADDRESS/ca.crt`, compara su huella con la que mostró la instalación, e inicia el agente con él: `NODE_EXTRA_CA_CERTS=capiops.crt claude`.

### Cuánto puede hacer allí un agente

Nunca hace más que la persona que lo dejó entrar, con su [rol](../server/users.md), sus servidores y sus tareas. El admin también puede poner un límite para todos los agentes:

```bash
cops config edit agents operator
```

| `agents` | Lo máximo que puede hacer un agente |
|---|---|
| `admin` | Todo lo que puede la persona. Es este si nadie lo cambia |
| `operator` | Ver, y ejecutar las tareas que existen |
| `viewer` | Solo ver |
| `off` | No entra ningún agente |

Vale al momento, también para los agentes que ya están dentro. El límite es de `/api/v1/mcp`: quien entró con `cops login` tiene una clave de persona, y un agente que usa esa terminal hace lo que puede la persona.

Para dejar que ejecute lo que quiera, pero mirar tú antes de que toque producción, usa las [aprobaciones](../server/approvals.md).

## Qué puede hacer

| Puede | Con |
|---|---|
| Aprender a escribir una tarea | `guide`, `list_modules`, `get_module` |
| Ver los [módulos oficiales](../tasks/official.md), instalarlos y actualizarlos | `list_modules`, `install_modules`, `update_modules`, `enable_module`, `delete_module` |
| Leer y escribir los archivos del proyecto | `list_tasks`, `get_file`, `lint_file`, `save_file`, `lint_project` |
| Empezar desde una plantilla | `list_templates`, `get_template` |
| Ver qué cambiaría una tarea | `preview_task` |
| Ejecutar una tarea o un comando | `run_task`, `run_command`, `stop_execution` |
| Ver por qué falló algo | `list_executions`, `get_execution` |
| Ver lo que espera a una persona, sin aprobarlo | `list_approvals`, `get_approval` |
| Hacer que una tarea se ejecute sola, en un servidor | `list_schedules`, `save_schedule`, `delete_schedule` |
| Ver los servidores, y añadir uno | `list_hosts`, `get_identity`, `add_host`, `trust_host` |
| Usar la caja fuerte, sin ver los valores | `list_secrets`, `set_secret`, `delete_secret` |
| Ver y cambiar los ajustes | `list_settings`, `change_setting` |
| Ver quién cambió qué, para un admin | `list_audit` |
| Ver los proyectos, y crear uno | `list_projects`, `create_project` |

Un archivo con un error no se guarda, y el agente recibe la línea y qué está mal. El historial dice qué ejecutó un agente: `by an AI agent`.

## Tú decides qué hace solo

En tu ordenador, el agente tiene el mismo poder que tú. **Es el agente quien te pregunta antes de usar una herramienta**, y ahí eliges cuáles no necesitan pregunta. Un buen comienzo es permitir las que solo leen y `preview_task`, y que te pregunte por `run_task` y `run_command`.

En Claude Code, eso está en `~/.claude/settings.json`:

```json
{"permissions": {
  "allow": ["mcp__capiops__guide", "mcp__capiops__get_*", "mcp__capiops__list_*", "mcp__capiops__lint_*", "mcp__capiops__preview_task"],
  "ask": ["mcp__capiops__run_*"]
}}
```

## Las contraseñas

- Ninguna herramienta da el valor de una contraseña, y ninguna recibe la contraseña maestra. Para escribir una tarea, el agente solo necesita el nombre.
- Cuando una tarea necesite la caja fuerte, ábrela para el agente en tu terminal: `cops vault open`. Se cierra tras unos minutos sin uso, o con `cops vault close`. En un servidor siempre está abierta.
- `set_secret` sin un valor crea una buena contraseña, que ni siquiera el agente ve. Una que ya tienes es mejor que la guardes tú, con `cops vault set db_password`: lo que escribes a un agente va a la empresa del agente.
- Un agente que ejecuta comandos puede leer los archivos de los servidores, y en alguno puede haber una contraseña.

## También conviene saber

- Lo que lee el agente, como las direcciones de los servidores y la salida de los pasos, va a la empresa del agente.
- Lo que ejecuta un agente depende de él: si cierras el agente a la mitad, la ejecución se para, como con `Ctrl+C` en la terminal.
- En un servidor es distinto: lo que ejecuta un agente sigue, aunque lo cierres.
