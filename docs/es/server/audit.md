# Auditoría

La auditoría muestra quién cambió qué en capiops, cuándo y desde dónde. Úsala cuando algo está distinto y quieres saber quién lo cambió. No hay que activar nada: todos los cambios quedan registrados, vengan de la terminal, del navegador, de la [API](../internals.md) o de un [agente de IA](../interfaces/ai.md).

```bash
cops audit list
```

Los cambios más recientes aparecen primero:

```
WHEN              WHO        FROM        PROJECT  WHAT               CHANGE
2026-12-30 14:10  ana        192.0.2.50  shop     config edit forks  7 → 8
2026-12-30 14:02  ana        192.0.2.50           user create maria  shop: viewer
```

En el navegador, es la página **Audit** (auditoría). También funciona en tu propio ordenador, donde todos los cambios son tuyos.

La auditoría trata del propio capiops. Para ver lo que se ejecutó en los servidores, usa el historial: `cops execution list`.

## Encuentra un cambio

Puedes combinar varias de estas opciones:

| Quiero ver | Opción |
|---|---|
| Solo un proyecto | `--project shop` |
| Solo una persona | `--user maria`, o `--user owner` para el propietario |
| Solo desde una fecha | `--since 7d`, `--since 12h` o `--since 2026-12-01` |
| Solo hasta una fecha | `--until 2026-12-31`. Cuenta el día entero |
| Más de las últimas 20 líneas | `--limit 200`, hasta 500 |
| Los datos, para otro programa | `-o json` |

## Qué queda registrado

| Sobre | Qué encuentras |
|---|---|
| Personas | Quién registró el servidor, usuarios nuevos, lo que cada uno podía hacer antes y después, invitaciones, cambios de contraseña, claves nuevas, y cada terminal o agente de IA que alguien dejó entrar |
| Entradas | Quién entró con el navegador, y quién lo intentó con una contraseña o un código equivocado. De muchos intentos seguidos, solo se escribe una parte |
| La caja fuerte | Lo que se creó, cambió o borró, por su nombre, y qué partes cambiaron. También cuándo se abrió o cerró una clave privada a las tareas, cuándo se probó una credencial, y los cambios de la contraseña maestra. Nunca un valor, una contraseña, un código o una clave |
| Proyectos | Proyectos y servidores nuevos, las identidades de servidores en las que alguien confió, programaciones y ejecuciones que alguien paró |
| Aprobaciones | Lo que se [pidió, se aprobó, se rechazó y se retiró](approvals.md), y los cambios en los servidores protegidos. Una petición que nadie respondió a tiempo solo aparece en `cops approval list` |
| Archivos | El nombre y la huella del archivo antes y después, pero no el texto |
| Módulos | Cada uno que se instaló, actualizó, desactivó, activó o borró, con su versión |
| Ajustes | El valor de antes y el de después |
| Copias de seguridad | Cada una que se hizo o se restauró |

Lo que solo lee no queda registrado.

Un cambio en la [caja fuerte](../projects/vault.md) se ve así:

```
WHAT                    CHANGE
vault set production    new, ssh_key
vault set production    changed: private_key (generated)
vault allow production  the tasks cannot use the private key → the tasks can use the private key
```

Quién **usó** un secreto no está aquí, sino en el historial: `cops execution show 12` dice los nombres de los que usó la ejecución.

## Quién puede verla

El propietario y los admins de todos los proyectos lo ven todo. El admin de un proyecto ve solo lo de ese proyecto, y las demás personas no ven nada.

Nadie puede cambiar ni borrar una línea desde capiops, ni siquiera el propietario. Las líneas se borran solas después de un año. Para elegir otro plazo, a partir de 30 días:

```bash
cops config edit audit_days 730
```

## Descubre quién escribió la versión que se ejecutó

Una huella es un código corto que cambia cuando cambia el texto de un archivo. Cada ejecución guarda las huellas de sus tareas y de [tus propios módulos](../tasks/modules.md), y la auditoría tiene las mismas. Así puedes compararlas:

```bash
cops execution show 12
cops audit list --project shop
sha256sum tasks/site.yaml
```

El primer comando muestra lo que se ejecutó, el segundo muestra quién guardó esa versión, y el tercero da la huella de un archivo que tienes. Los dos primeros muestran solo el principio del código, y con `-o json` aparece entero.

Las huellas no incluyen `hosts.yaml`, las variables ni los archivos que envía la tarea.

## Hasta dónde puedes confiar en ella

La auditoría basta para entender qué pasó, pero no es una prueba contra alguien que controla el servidor de capiops:

- **Un archivo editado directamente en el servidor de capiops** no aparece en la auditoría. Solo se nota que la huella de la siguiente ejecución es otra.
- **Quien es root en el servidor de capiops** puede cambiar la base de datos. También puede un admin, si esa máquina está además entre los servidores de un proyecto.
- **La dirección es la de la conexión.** Si hay un proxy delante de capiops, ves la dirección del proxy, porque lo que este dice sobre la persona podría ser inventado.
- **Un agente de IA solo aparece marcado** cuando usa el MCP de capiops, y no cuando usa la terminal de una persona.

Si necesitas una prueba, envía el registro (*log*) a otro ordenador, donde esas personas no tengan acceso. Cada cambio es también una línea allí, con `msg=change`, sea cual sea el `log_level`:

```bash
sudo cops server logs
```

Lo que haces en la terminal del propio servidor, como `sudo cops server setup`, está en la auditoría, pero no en ese registro.

## Si un cambio no se puede registrar

Puede pasar, por ejemplo, con el disco lleno. Lo que hace capiops depende del cambio:

- **Los usuarios, las claves y la contraseña maestra** no se cambian. Tampoco se entrega una copia de seguridad ni entra un agente de IA.
- **Lo demás**, como un archivo o un ajuste, ya se cambió y se queda así. La respuesta es el error `not_recorded`, que lo avisa, y la línea va al registro de capiops.

## En una copia de seguridad

La [copia de seguridad](../projects/backup.md) de todo incluye la auditoría, y la de un solo proyecto no. Al restaurarla, la auditoría solo vuelve si capiops todavía no se había usado allí, junto con los usuarios.
