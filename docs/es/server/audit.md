# Auditoría

La auditoría es el registro de quién cambió qué en capiops, cuándo y desde dónde. Se escribe sola, igual para la terminal, el navegador, la [API](../internals.md) y un [agente de IA](../interfaces/ai.md).

```bash
cops audit list
```

En el navegador, es la página **Audit** (auditoría). También funciona en tu propio ordenador, donde todo es tuyo.

| Quiero | Comando |
|---|---|
| Solo un proyecto | `cops audit list --project shop` |
| Solo una persona | `--user maria`, o `--user owner` para el dueño |
| Solo desde un momento | `--since 7d`, `--since 12h` o `--since 2026-12-01` |
| Solo hasta un momento | `--until 2026-12-31`. El día cuenta entero |
| Más líneas que las últimas 20 | `--limit 200`, hasta 500 |
| Los datos, para otro programa | `-o json` |

## Qué hay en ella

- **Personas:** usuarios, lo que puede hacer cada uno, antes y después, tokens y claves nuevos, y cada terminal o agente de IA que alguien dejó entrar.
- **Contraseñas:** la bóveda, la contraseña maestra y los nombres de lo que se guarda allí. Nunca un valor, una clave ni un token.
- **Proyectos:** los nuevos, los servidores y las identidades en las que se confió, la programación, y una ejecución que se detuvo.
- **Aprobaciones:** lo que se [pidió, aprobó, rechazó y retiró](approvals.md), y cuándo cambian los servidores protegidos. Una petición que nadie respondió a tiempo solo está en `cops approval list`.
- **Archivos:** el nombre, y la huella de la versión de antes y de la de después. El texto, no.
- **Módulos:** cada uno instalado, actualizado, desactivado, activado o borrado, con su versión.
- **Ajustes:** el valor de antes y el de después.
- **Copias de seguridad:** cada una que se hizo o se restauró.

Lo que solo lee no está allí, ni la entrada con un navegador. Lo que se ejecutó en los servidores está en el historial: `cops execution list`.

## Qué versión se ejecutó

Cada ejecución guarda la huella de los archivos de los que se hizo: las tareas, y [tus propios módulos](../tasks/modules.md). Es la misma de la auditoría, así que encuentras quién escribió esa versión:

```bash
cops execution show 12
cops audit list --project shop
sha256sum tasks/site.yaml
```

Los dos primeros muestran solo su comienzo, y `-o json` la muestra entera. `hosts.yaml`, las variables y los archivos que envía la tarea no están en ella.

## Quién la ve

El dueño y los admins de todos los proyectos lo ven todo. El admin de un proyecto ve solo lo que es de ese proyecto. Los demás no ven nada.

Nadie puede cambiar ni borrar una línea, ni siquiera el dueño. Las antiguas se van solas después de un año. Para guardarlas más tiempo, o menos, a partir de 30 días:

```bash
cops config edit audit_days 730
```

## Desde dónde vino

La dirección es la de la conexión. Detrás de un proxy, es la dirección del proxy: lo que él dice sobre la persona podría inventarlo cualquiera. Un agente de IA aparece marcado cuando usa el MCP de capiops.

## Cuando no se puede escribir

- **Usuarios, claves y la contraseña maestra:** no cambia nada. Una copia de seguridad no se entrega, y un agente de IA no entra.
- **El resto,** como un archivo o un ajuste: el cambio ya se hizo, y se queda. La respuesta es un error que lo dice, `not_recorded`, y la línea va al registro de capiops.

## Lo que no demuestra

- Un archivo que alguien edita **directamente en el servidor** no está en la auditoría. Solo cambia la huella de la próxima ejecución.
- Quien es root en el servidor puede cambiar la base de datos. También puede un admin, si ese servidor es además uno de los servidores de un proyecto.

Para tener una prueba, envía el registro a otro ordenador, donde esas personas no tengan acceso. Cada cambio también es una línea allí, `msg=change`, con cualquier `log_level`:

```bash
sudo cops server logs
```

Lo que haces en la terminal del propio servidor, como `sudo cops server link`, está en la auditoría, pero no en ese registro.

## En una copia de seguridad

La [copia de seguridad](../projects/backup.md) de todo tiene la auditoría. Solo vuelve donde capiops todavía no se usó, con los usuarios de los que habla. La copia de un solo proyecto no la tiene.
