# Copia de seguridad

Todos tus proyectos van en un solo archivo cifrado, y vuelven en este ordenador o en otro.

## Haz una

```bash
cops backup
```

Pide la contraseña maestra (en [un servidor](#de-un-servidor), una que eliges tú) y deja un archivo como `capiops-2026-01-31-0900.tar.gz.age` en la carpeta donde estás. Para ponerlo en otro lugar, di la carpeta o el nombre: `cops backup /mnt/disk/`. En el navegador, está en **Settings** (ajustes), **Download a backup** (descargar una copia de seguridad).

¿Solo un proyecto? `cops backup --project shop`, o el botón en los ajustes del proyecto.

Cada copia de seguridad se abre y se lee hasta el final antes de que capiops diga que está lista. Mientras tanto, las ejecuciones pueden seguir.

| Tiene | No tiene |
|---|---|
| Todo lo que hay en la carpeta de cada proyecto, [esté donde esté](projects.md#dónde-está-cada-cosa): servidores, tareas, archivos, plantillas y módulos | Tus claves SSH y `~/.ssh`, que no están en los proyectos |
| El historial y las contraseñas guardadas | Aquello a lo que apunta un enlace dentro de un proyecto: solo va el enlace |
| Los ajustes, las identidades de los servidores que confirmaste, y el certificado del [panel web](../interfaces/web.md) | Copias de seguridad anteriores que están dentro de un proyecto |
| Los usuarios y sus claves, que siguen funcionando. No en la copia de un solo proyecto | |
| La [auditoría](../server/audit.md). No en la copia de un solo proyecto | |

## Recupérala

```bash
cops restore capiops-2026-01-31-0900.tar.gz.age
```

En el navegador, es **Restore a backup** (restaurar una copia de seguridad), en la página de los proyectos. Añade `--project shop` para traer solo uno.

**Nunca escribe encima de un proyecto.** Si ya hay uno con el mismo nombre, no se restaura nada: cambia antes el nombre de la carpeta del antiguo, o trae solo otro. Si algo sale mal a medias, no queda nada a medio hacer. Los ajustes que un servidor nuevo ya tiene, como su dirección, se quedan. Los proyectos vuelven a `~/.local/share/capiops/projects`: muévelos a donde quieras, y ejecuta `cops init` allí.

- **En un ordenador donde capiops todavía no se usó,** vienen también los usuarios, los ajustes y la contraseña maestra. Todo queda como estaba. Vuelve a poner también tu clave SSH.
- **Donde ya se usaba,** los proyectos entran bajo la contraseña maestra que usas allí. Los usuarios y los ajustes siguen siendo los que tienes. La auditoría también.

## La contraseña

- Una copia de seguridad se abre con la **contraseña maestra que tenías ese día**. Si la cambias después, las copias anteriores siguen necesitando la antigua.
- Si todavía no tienes contraseña maestra, te pide que elijas una para el archivo.
- Sin la contraseña, nadie abre la copia de seguridad, y tú tampoco. Guárdala en un gestor de contraseñas, **no junto a la copia**.

## Todos los días, sola

Algo programado no puede responder preguntas, así que lee la contraseña de [un archivo](projects.md#sin-teclearla). Una línea para `crontab -e`:

```
0 3 * * * CAPIOPS_MASTER_PASSWORD_FILE=$HOME/.capiops-password $HOME/.local/bin/cops backup /mnt/disk/
```

Lleva las copias a otro ordenador: una copia en el mismo disco se pierde con él. Y prueba a recuperar una de vez en cuando, con `CAPIOPS_HOME` en una carpeta vacía.

## De un servidor

Con el [servidor central](../server/server.md) en uso, valen los mismos comandos: `cops backup` deja el archivo en tu ordenador, y `cops restore` lo envía. El navegador también lo hace.

Un servidor no tiene contraseña maestra, así que **eliges una para cada copia de seguridad**, de al menos 10 caracteres. Abre ese archivo, y nada más. En otro servidor, las contraseñas quedan bajo la clave de ese servidor. En tu ordenador, si capiops todavía no se usó allí, se convierte en tu contraseña maestra.

La clave del servidor y su clave SSH no están en la copia de seguridad.

## Sin capiops

El archivo es un `.tar.gz` común dentro de [age](https://age-encryption.org), un formato conocido. En una emergencia, `age -d FILE | tar xz` lo abre.
