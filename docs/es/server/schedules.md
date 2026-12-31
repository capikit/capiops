# Programación

Una programación ejecuta una tarea sola, a la hora que elijas, como una copia de seguridad cada noche. Para eso, capiops tiene que estar [en un servidor](server.md), que está siempre encendido. En tu ordenador puedes usar [cron](#sin-un-servidor).

## Crea una

```bash
cops schedule create nightly --task backup --when "every day at 03:00"
```

La respuesta muestra la próxima vez, para que compruebes que se entendió la hora:

```
✓ Schedule nightly saved
It runs backup every day at 03:00. The next time: 2026-12-31 03:00
```

En el navegador, es la página **Schedules** (programación). La tarea en sí no cambia, y puede tener todas las programaciones que quieras.

Si la tarea no existe, o necesita una variable que no indicaste, la programación se rechaza al momento. Si afecta a un servidor protegido, solo empieza a funcionar cuando alguien la [aprueba](approvals.md).

## Elige la hora

| Escribe | Se ejecuta |
|---|---|
| `every day at 03:00` | Todos los días |
| `every weekday at 07:00` | De lunes a viernes |
| `every monday, friday at 08:30` | Esos días de la semana |
| `every month on day 1 at 04:00` | Ese día del mes. Si un mes no tiene ese día, se salta |
| `every 15 minutes`, `every 2 hours` | Muchas veces, contando desde el principio de la hora o del día |
| `*/20 8-18 * * mon-fri` | Como en cron: minuto, hora, día del mes, mes y día de la semana |

**Cuenta la hora del servidor de capiops, y no la tuya.** Si son distintas, la terminal y el navegador muestran la próxima vez en tu hora. Para ver la zona horaria del servidor, ejecuta `timedatectl` en él. Si la cambias, reinicia capiops con `sudo cops server restart`. Con [Docker](docker.md), es la opción `TZ` en `.env`.

## Cámbiala, ponla en pausa o bórrala

| Quiero | Comando |
|---|---|
| Verlas todas, con la próxima vez y cómo terminó la última | `cops schedule list` |
| Cambiar la hora | `cops schedule edit nightly --when "every sunday at 05:00"` |
| Pararla por un tiempo | `cops schedule edit nightly --pause` |
| Ponerla en marcha otra vez | `cops schedule edit nightly --resume` |
| Borrarla | `cops schedule delete nightly` |

Dos opciones sirven tanto en `create` como en `edit`: `--on web` ejecuta la tarea solo en algunos servidores, y `--var days=30` le pasa una variable.

No pongas una contraseña en `--var`, porque puede leerla cualquiera que vea el proyecto. Guárdala en la [caja fuerte](../projects/vault.md) y úsala en la tarea.

## Si no se ejecutó

Lo que ejecuta una programación aparece en el historial, como todo lo demás, con la marca `by the schedule nightly`. Cuando no se pudo ejecutar, el historial dice por qué:

- **El servidor de capiops estaba apagado a esa hora.** La tarea no se ejecuta más tarde: espera a la próxima vez.
- **El servidor de capiops no podía guardar nada**, por ejemplo porque el disco estaba lleno. También espera a la próxima vez.
- **La vez anterior aún no había terminado.** La misma programación nunca se ejecuta dos veces a la vez.
- **La tarea no se puede ejecutar**, por ejemplo porque se borró o tiene un error.

## Quién puede crear una

Solo un [admin](users.md) del proyecto crea, cambia y borra programaciones, y las demás personas pueden verlas. La programación es del proyecto, así que sigue funcionando aunque se borre el usuario que la creó.

Un [agente de IA](../interfaces/ai.md) también puede crearlas, con la herramienta `save_schedule`, si su clave lo permite.

## Al cambiar de servidor

Las programaciones van en la [copia de seguridad](../projects/backup.md) del servidor y empiezan a funcionar en cuanto la restauras. **Si el servidor antiguo sigue encendido, ponlas en pausa en uno de los dos**; si no, cada tarea se ejecutará dos veces.

## Sin un servidor

En tu ordenador, usa el cron de Linux, que funciona mientras el ordenador está encendido. Ejecuta `crontab -e` y añade una línea como esta:

```
0 3 * * * cd $HOME/shop && $HOME/.local/bin/cops run backup
```

Si quieres que el propio servidor ejecute algo a cierta hora, sin depender de capiops, usa el módulo [`cron`](../tasks/builtin.md) en una tarea.
