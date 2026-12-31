# Aprobaciones

Con las aprobaciones, lo que toca un servidor importante, como los de producción, espera hasta que **otra persona** lo mira y lo aprueba. Es para [un servidor de capiops](server.md) que usa más de una persona, o una persona y un [agente de IA](../interfaces/ai.md). Está apagado hasta que un admin lo enciende.

## Enciéndelo

Di qué servidores o grupos del proyecto están protegidos:

```bash
cops config edit approval production
```

Más de uno va con comas: `production, db1`. Para apagarlo: `cops config reset approval`. En el navegador, está en **Settings** (ajustes), en el menú del proyecto.

En tu propio ordenador no hace nada, porque no hay nadie más para aprobar.

## Pedir, mirar y aprobar

João es operator, y Maria es admin. João ejecuta la tarea como siempre:

```bash
cops run site --reason "The new prices"
```

Todavía no se ejecuta nada. La respuesta tiene el número de la petición, y Maria lo usa:

```bash
cops approval list
cops approval show 7 --check
cops approval approve 7
```

El primero muestra lo que espera, el segundo lo que cambiaría en los servidores, sin cambiarlo, y el tercero lo ejecuta. En el navegador, es la página **Approvals** (aprobaciones), con un número en el menú cuando algo espera.

| Quiero | Comando |
|---|---|
| Ver solo lo que espera | `cops approval list --state waiting` |
| Rechazar, y decir por qué | `cops approval refuse 7 --reason "Not on a Friday"` |
| Retirar lo que pedí | `cops approval refuse 7` |
| Pedir, y quedarme ahí hasta que respondan | `cops run site --wait` |

En un script, un comando que espera termina con el código 3, y nada se queda colgado.

El historial dice quién pidió y quién aprobó, y la [auditoría](audit.md) tiene lo que se pidió, se aprobó, se rechazó y se retiró.

## Qué espera

- Una tarea, `cops exec` y `--failed`, desde la terminal, el navegador, la [API](../internals.md) y un agente de IA.
- La ejecución entera, si solo uno de sus servidores está protegido.
- Una [programación](schedules.md) que llega a un servidor protegido, cuando alguien la crea o la cambia.

`--check` no espera. Es para quien ya puede ejecutar la tarea.

## Quién aprueba

Un admin del proyecto, y nunca quien lo pidió. Hay dos excepciones:

- **El dueño del servidor de capiops** puede aprobar su propia petición, porque la máquina ya es suya.
- **Lo que pidió un agente de IA** lo puede aprobar la persona que lo dejó entrar, en el navegador o en la terminal. Ningún agente aprueba nada.

## Con un agente de IA

Ana trabaja sola con un agente, y quiere ver qué hace en producción. Enciende las aprobaciones, y deja entrar al agente [como operator](../interfaces/ai.md#cuánto-puede-hacer-allí-un-agente):

```bash
cops config edit approval production
cops config edit agents operator
```

El agente ejecuta lo que quiera en los otros servidores. En producción recibe un número y la dirección de la petición, y se para ahí. Ana la abre en el móvil, mira lo que cambiaría, y aprueba.

Para un agente, `--check` en un servidor protegido no ejecuta nada de la tarea: lo que depende de la respuesta de un comando aparece como desconocido.

Conecta el agente [al propio servidor de capiops](../interfaces/ai.md#con-un-servidor), con una clave solo suya. Uno que usa tu terminal, con tu `cops login`, puede hacerse pasar por ti.

## Qué se aprueba

Exactamente lo que se pidió: la tarea, los servidores, las variables, `--sudo`, y la versión de los archivos, de `hosts.yaml` para esos servidores, y de los módulos que no vienen incluidos. Si algo cambia antes de ejecutarse, no se ejecuta, y hay que pedirlo otra vez. Instalar, actualizar, desactivar o activar un [módulo](../tasks/official.md) que usa la tarea termina la petición en el momento.

- Se ejecuta una vez, y solo si alguien aprueba en 24 horas.
- Quien lo pidió tiene que poder ejecutarlo todavía en ese momento. Si su usuario se borró, o puede menos, no se ejecuta.
- Si el servidor de capiops se para en medio, no se ejecuta una segunda vez.
- Una petición que vino en una [copia de seguridad](../projects/backup.md) ya no vale.

Una programación aprobada se ejecuta cada vez sin pedir. Si su tarea o los servidores cambian, se para hasta que alguien la apruebe otra vez. Las que ya existían antes de encender las aprobaciones también esperan: abre cada una y pídelo.

## Las contraseñas

- **Las variables** que das se guardan cifradas con la [caja fuerte](../projects/vault.md). Quien aprueba ve sus nombres, no sus valores.
- **La contraseña de sudo** no se guarda, así que `--ask-sudo` se rechaza aquí. Guárdala en la caja fuerte, y usa `sudo_password` en `hosts.yaml`.
- **Un comando** de `cops exec` se guarda como lo escribes, y el motivo también. No pongas una contraseña ahí.

Si la caja fuerte está cerrada cuando alguien aprueba, no se ejecuta nada y la petición sigue esperando.

## Lo que no impide

Las aprobaciones evitan errores y sorpresas. No frenan a un admin que quiere rodearlas:

- **Un admin puede apagarlo,** o sacar el servidor del grupo. Eso queda en la auditoría, como `approval hosts`, con los servidores de antes y los de después. Da el rol de admin a pocas personas.
- **Quien entra en el servidor de otra forma** no pasa por capiops. También es quien puede usar SSH en el servidor de capiops.
- **Un paso con `here`** se ejecuta en el servidor de capiops, y desde ahí puede conectarse a cualquier cosa. Búscalo antes de aprobar.
- **`--check` de una persona** ejecuta lo que la tarea dice que solo lee, como `if` y `read_only`. Quien escribe la tarea puede decirlo de algo que cambia el servidor.
- **Otro proyecto** con el mismo servidor tiene su propio ajuste. Protégelo allí también.
- **Un valor cambiado en la caja fuerte,** y lo que un paso descarga o crea mientras se ejecuta, no se comparan.
