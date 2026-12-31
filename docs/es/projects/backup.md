# Copia de seguridad

Una copia de seguridad guarda todos tus proyectos en un archivo cifrado. Con ella puedes recuperarlo todo en este ordenador o en otro.

## Hacer una copia

```bash
cops backup
```

capiops pide la contraseña maestra y deja un archivo como `capiops-2026-01-31-0900.tar.gz.age` en la carpeta donde estás. Antes de decir que la copia está lista, abre el archivo y lo lee hasta el final, para asegurarse de que funciona. Mientras tanto, las ejecuciones pueden seguir.

| Para | Usa |
|---|---|
| Guardarla en otro lugar | `cops backup /mnt/disk/`, con una carpeta o el nombre de un archivo |
| Guardar un solo proyecto | `cops backup --project shop`, o el botón en los ajustes del proyecto |
| Usar el navegador | **Settings** (ajustes) y después **Download a backup** (descargar una copia de seguridad) |

### Qué hay en ella

| Qué va | Detalles |
|---|---|
| Los proyectos | Todo lo que hay en la carpeta de cada uno, [esté donde esté](projects.md#dónde-está-cada-cosa): servidores, tareas, archivos, plantillas y módulos |
| El historial y la [caja fuerte](vault.md) | Las contraseñas, las claves SSH y los tokens que guardaste siguen cifrados |
| Los ajustes | También las identidades de los servidores que confirmaste y el certificado del [panel web](../interfaces/web.md) |
| Los usuarios, sus claves y la [auditoría](../server/audit.md) | Las claves siguen funcionando. La copia de un solo proyecto no tiene esta parte |

**Las claves SSH de `~/.ssh` no van en la copia**, porque no están en los proyectos. Si tus servidores usan una de ellas, ten una copia en otro lugar, o [guárdala en la caja fuerte](vault.md#guardar-uno-que-ya-tienes). Sin ella, quizá no puedas entrar en los servidores.

Hay dos cosas más que quedan fuera. Si un proyecto tiene un enlace a un archivo que está fuera de él, solo se guarda el enlace, y no el archivo. Las copias anteriores que estén dentro de un proyecto tampoco se guardan.

## Recupérala

```bash
cops restore capiops-2026-01-31-0900.tar.gz.age
```

capiops pide la contraseña y pone los proyectos en `~/.local/share/capiops/projects`. Después puedes mover cada uno a donde quieras y ejecutar `cops init` allí.

Para traer un solo proyecto, añade `--project shop`. En el navegador, usa **Restore a backup** (restaurar una copia de seguridad), en la página de los proyectos.

### En un ordenador nuevo

Si capiops todavía no se usó allí, vienen también los usuarios, los ajustes y la contraseña maestra, y todo queda como estaba. Si el ordenador nuevo es un servidor de capiops, mantiene los ajustes que ya tiene, como su dirección. Si tus servidores usan una clave de `~/.ssh`, vuelve a ponerla también.

### Donde ya usas capiops

Los proyectos entran y pasan a usar la contraseña maestra que tienes allí. Tus usuarios, tus ajustes y tu auditoría no cambian.

**Una copia de seguridad nunca reemplaza un proyecto.** Si ya hay uno con el mismo nombre, no se restaura nada. Puedes traer solo otro proyecto, con `--project`, o hacerle sitio a este:

- Si el proyecto está en una carpeta que elegiste tú, usa `cops project delete shop`. Sale de la lista, y sus archivos se quedan donde están.
- Si está en `~/.local/share/capiops/projects`, cambia allí el nombre de su carpeta.

Si algo sale mal a mitad de camino, capiops deshace lo que empezó, y no queda nada a medias.

## La contraseña

Una copia de seguridad se abre con la **contraseña maestra que tenías el día en que la hiciste**. Si cambias la contraseña después, las copias anteriores siguen necesitando la antigua. Si todavía no tienes contraseña maestra, capiops te pide que elijas una para el archivo.

**Sin la contraseña, nadie puede abrir la copia, ni siquiera tú.** Guárdala en un gestor de contraseñas, y no en el mismo lugar que la copia.

## Todos los días, sin hacer nada

Un comando programado no puede responder preguntas, así que lee la contraseña de [un archivo que solo tú puedes leer](projects.md#sin-teclearla). Ejecuta `crontab -e` y añade esta línea, que hace una copia todos los días a las 3 de la mañana:

```
0 3 * * * CAPIOPS_MASTER_PASSWORD_FILE=$HOME/.capiops-password $HOME/.local/bin/cops backup /mnt/disk/
```

Lleva las copias también a otro ordenador, porque una copia en el mismo disco se pierde si el disco se estropea.

De vez en cuando, prueba que puedes recuperar una. Para hacerlo sin tocar tus proyectos, usa `cops restore` con la variable `CAPIOPS_HOME` apuntando a una carpeta vacía.

## De un servidor

Si usas un [servidor de capiops](../server/server.md), los comandos son los mismos: `cops backup` guarda el archivo en tu ordenador, y `cops restore` lo envía al servidor. También puedes usar el navegador.

Lo que cambia es la contraseña. Un servidor no tiene contraseña maestra, así que **eliges una para cada copia de seguridad**, de al menos 10 caracteres. Solo abre ese archivo.

Lo que pasa con la caja fuerte depende de dónde restauras la copia:

- **En otro servidor de capiops,** queda protegida por la clave de ese servidor.
- **En tu ordenador,** si capiops todavía no se usó allí, la contraseña de la copia se convierte en tu contraseña maestra.

Los servidores con [`access`](hosts.md#cómo-entra-capiops) funcionan al momento, porque su credencial viene con la caja fuerte. La copia no tiene la clave que abre la caja fuerte del servidor de capiops, ni la clave SSH del propio servidor.

## Sin capiops

La copia es un archivo `.tar.gz` común, cifrado con [age](https://age-encryption.org), que es un formato conocido. En una emergencia, puedes abrirla sin capiops: `age -d FILE | tar xz`.
