# Programación

Una programación ejecuta una tarea sola, a la hora que digas. Solo las tiene [un servidor](server.md), porque está siempre encendido. En tu ordenador, usa `cops run`, o [cron](#sin-un-servidor).

La tarea sigue siendo la misma de siempre. La programación no está en su archivo: está en el servidor, y una tarea puede tener todas las que quieras.

## Crea una

```bash
cops schedule create nightly --task backup --when "every day at 03:00"
```

Dice al momento cuándo es la próxima vez. En el navegador, es la página **Schedules** (programación).

La tarea se comprueba cuando creas la programación: si no existe, o si necesita una variable que no diste, se rechaza.

En un servidor protegido, no se ejecuta antes de que alguien la [apruebe](approvals.md).

| Quiero | Comando |
|---|---|
| Verlas, con la próxima vez y cómo terminó la última | `cops schedule list` |
| Ejecutarla solo en algunos servidores | `--on web` |
| Dar una variable a la tarea | `--var days=30` |
| Cambiar la hora | `cops schedule edit nightly --when "every sunday at 05:00"` |
| Pararla por un tiempo, y empezar otra vez | `cops schedule edit nightly --pause`, y luego `--resume` |
| Borrarla | `cops schedule delete nightly` |

No pongas una contraseña en `--var`, porque quien puede ver el proyecto puede leerla. Guárdala en la [caja fuerte](../projects/vault.md), y úsala en la tarea.

## La hora

| Escribe | Se ejecuta |
|---|---|
| `every day at 03:00` | Todos los días |
| `every weekday at 07:00` | De lunes a viernes |
| `every monday, friday at 08:30` | Esos días de la semana |
| `every month on day 1 at 04:00` | Ese día del mes. Un mes que no tiene ese día se salta |
| `every 15 minutes`, `every 2 hours` | Siempre, contando desde el principio de la hora o del día |
| `*/20 8-18 * * mon-fri` | Como en cron: minuto, hora, día del mes, mes y día de la semana |

Es **la hora del servidor**. Cuando la tuya es otra, la terminal y el navegador muestran la próxima vez en la tuya. Para ver o cambiar la del servidor: `timedatectl`, y luego `sudo cops server restart`. Con [Docker](docker.md), es `TZ` en `.env`.

## Qué pasa a esa hora

La ejecución está en el historial como cualquier otra, `by the schedule nightly`.

A veces no se ejecuta, y el historial dice por qué:

- **El servidor estaba cerrado a esa hora.** No se ejecuta después: espera a la próxima vez.
- **El servidor no podía guardar nada a esa hora,** por ejemplo con el disco lleno. También espera a la próxima vez.
- **La ejecución anterior no había terminado.** La misma programación nunca se ejecuta dos veces a la vez.
- **La tarea no se puede ejecutar,** por ejemplo porque se borró o tiene un error.

## Quién puede crear una

Solo un [admin](users.md) del proyecto crea, cambia y borra programaciones. Los demás las ven. Una programación es del proyecto y no de quien la creó, así que sigue cuando se borra ese usuario.

Un [agente de IA](../interfaces/ai.md) también puede crearlas, con `save_schedule`, si su clave llega hasta ahí.

## En una copia de seguridad

Van en la [copia de seguridad](../projects/backup.md) del servidor, y empiezan a funcionar donde la restauras. Si el servidor antiguo sigue encendido, ponlas en pausa en uno de los dos, o cada tarea se ejecuta dos veces.

## Sin un servidor

En tu ordenador lo hace `crontab -e`, mientras el ordenador está encendido:

```
0 3 * * * cd $HOME/shop && $HOME/.local/bin/cops run backup
```

Para programar algo dentro de los servidores, y no desde capiops, usa el módulo [`cron`](../tasks/builtin.md).
