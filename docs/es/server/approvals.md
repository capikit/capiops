# Aprobaciones

Con las aprobaciones, una tarea que afecta a un servidor importante, como los de producción, espera hasta que **otra persona** la mire y diga que sí. Son útiles cuando más de una persona usa el mismo [servidor de capiops](server.md), o cuando un [agente de IA](../interfaces/ai.md) trabaja para ti. Están desactivadas hasta que un admin las activa.

En tu propio ordenador este ajuste no hace nada, porque no hay nadie más que pueda aprobar.

## Actívalas

Di qué servidores o grupos del proyecto están protegidos:

```bash
cops config edit approval production
```

Si hay más de uno, sepáralos con comas: `production, db1`. En el navegador está en **Settings** (ajustes), en el menú del proyecto. Para desactivar las aprobaciones, ejecuta `cops config reset approval`.

Si más tarde uno de esos nombres desaparece de `hosts.yaml`, todos los servidores del proyecto quedan protegidos, porque capiops no puede saber cuáles querías. Corrige el ajuste y todo vuelve a la normalidad.

## Pide, mira y aprueba

En este ejemplo, João es operator y Maria es admin. João ejecuta la tarea como siempre, y puede decir el motivo:

```bash
cops run site --reason "The new prices"
```

Como la tarea afecta a un servidor protegido, todavía no se ejecuta nada. João recibe el número de la petición:

```
warning: nothing ran yet: it waits for approval, as the request 7, because it reaches a protected host: web1
An admin can approve it with `cops approval approve 7`, or in the browser. To follow it: `cops approval show 7`
```

Maria ve lo que está esperando, mira qué cambiaría en los servidores y aprueba. La tarea se ejecuta en ese momento:

```bash
cops approval list
cops approval show 7 --check
cops approval approve 7
```

En el navegador, todo esto está en la página **Approvals** (aprobaciones). El menú muestra un número cuando hay algo esperando.

| Quiero | Comando |
|---|---|
| Ver solo lo que está esperando | `cops approval list --state waiting` |
| Rechazar y decir por qué | `cops approval refuse 7 --reason "Not on a Friday"` |
| Retirar lo que pedí | `cops approval refuse 7` |
| Pedir y quedarme ahí hasta que alguien responda | `cops run site --wait` |

Sin `--wait`, el comando no bloquea la terminal: termina con el código 3, que un script puede comprobar.

## Quién puede aprobar

Cualquier admin del proyecto, menos quien hizo la petición. Hay dos excepciones:

- **El propietario del servidor de capiops** puede aprobar su propia petición, porque la máquina ya es suya.
- **Quien dejó entrar a un agente de IA** puede aprobar lo que pidió el agente, en el navegador o en la terminal. Un agente nunca aprueba nada.

## Con un agente de IA

Imagina que Ana trabaja a solas con un agente y quiere ver lo que hace en producción. Para eso protege los servidores y limita a los agentes al rol de [operator](../interfaces/ai.md#cuánto-puede-hacer-allí-un-agente):

```bash
cops config edit approval production
cops config edit agents operator
```

En los demás servidores, el agente ejecuta las tareas que quiera. En producción recibe el número y la dirección de la petición, y se detiene ahí. Ana abre la dirección en el móvil, mira qué cambiaría y aprueba.

**Conecta el agente [directamente al servidor de capiops](../interfaces/ai.md#con-un-servidor), con una clave propia.** Si usa tu terminal, donde hiciste `cops login`, el servidor no puede distinguirlo de ti.

Cuando un agente usa `--check` en un servidor protegido, capiops no ejecuta allí nada de la tarea. Lo que depende de la respuesta de un comando aparece como desconocido.

## Qué tiene que esperar

- Las tareas, `cops exec` y `--failed`, desde la terminal, el navegador, la [API](../internals.md) o un agente de IA. Si solo uno de los servidores está protegido, espera la ejecución entera.
- Una [programación](schedules.md) que afecta a un servidor protegido, cuando alguien la crea o la cambia.

`--check` no espera, porque está hecho para no cambiar nada. Solo puede usarlo quien ya puede ejecutar la tarea.

### Programaciones

Una vez aprobada, una programación se ejecuta todas las veces sin volver a pedirlo. Si cambian su tarea o sus servidores, se detiene hasta que alguien la apruebe otra vez.

**Las programaciones que ya afectaban a esos servidores antes de activar las aprobaciones también se detienen.** Para pedir la aprobación de cada una, ábrela y guárdala en el navegador, o ejecuta `cops schedule edit nightly --resume`.

## Hasta cuándo vale una aprobación

Alguien tiene que responder en 24 horas, y la aprobación vale para una ejecución. Se ejecuta exactamente lo que se pidió. Si antes cambia alguna de estas cosas, no se ejecuta nada y hay que volver a pedirlo:

- la tarea, los servidores, las variables y `--sudo`;
- los archivos de la tarea y lo que dice `hosts.yaml` de esos servidores;
- los [módulos](../tasks/official.md) que no vienen con capiops. Instalar, actualizar, desactivar o activar un módulo que usa la tarea termina la petición al momento.

La petición también termina si el usuario de quien la hizo se borró o ya no puede ejecutar esa tarea. Si el servidor de capiops se para a mitad de la ejecución, esta no se repite. Una petición que llegó en una [copia de seguridad](../projects/backup.md) no es válida.

El historial muestra quién pidió y quién aprobó. La [auditoría](audit.md) tiene además lo que se rechazó o se retiró.

## Las contraseñas

**No escribas una contraseña en `cops exec` ni en el motivo**, porque los dos se guardan tal como los escribes.

- **Las variables** se guardan cifradas en la [caja fuerte](../projects/vault.md). Quien aprueba ve sus nombres, pero no sus valores.
- **La contraseña de sudo** nunca se guarda, así que aquí se rechaza `--ask-sudo`. Guárdala en la caja fuerte y usa `sudo_password` en `hosts.yaml`.

Si la caja fuerte está cerrada cuando alguien aprueba, no se ejecuta nada y la petición sigue esperando.

## Qué no impiden

Las aprobaciones evitan errores y sorpresas. No detienen a un admin que quiera saltárselas, así que da ese rol a pocas personas.

- **Un admin puede desactivar las aprobaciones** o sacar un servidor del grupo. Eso queda en la auditoría, como `approval hosts`, con los servidores protegidos de antes y de después.
- **Quien entra en el servidor protegido por otro camino** no pasa por capiops. Lo mismo vale para quien puede usar SSH en el servidor de capiops.
- **Un paso con `here`** se ejecuta en el servidor de capiops y desde allí puede conectarse a cualquier cosa. Mira si hay alguno antes de aprobar.
- **El `--check` de una persona** ejecuta las partes que, según la tarea, solo leen, como `if` y `read_only`. Quien escribe la tarea puede decirlo, sin que sea verdad, de algo que cambia el servidor.
- **Otro proyecto con el mismo servidor** tiene su propio ajuste. Protege el servidor allí también.
- **Algunos cambios no se detectan**: un valor que se cambió en la caja fuerte, y lo que un paso descarga o crea mientras se ejecuta.
