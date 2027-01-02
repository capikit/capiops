# Usuarios

Cuando capiops está [en un servidor](server.md), crea un usuario para cada persona que lo vaya a usar, y elige qué proyectos ve y qué puede hacer en cada uno. En tu propio ordenador no hay usuarios, porque solo estás tú.

## Crea un usuario

Este comando permite que Maria ejecute las tareas del proyecto `shop` en los servidores del grupo `web`:

```bash
cops user create maria --full-name "Maria Silva" --email maria@example.com --project shop --role operator --on web
```

La respuesta trae la dirección del servidor y un código. Envíaselos de forma privada. Ella abre la dirección en el navegador, elige **Tengo un código** y escribe su nombre de usuario, el código y una contraseña que elige ella. **Nunca sabes la contraseña de otra persona.** El código vale 3 días y una sola vez, y no se vuelve a mostrar.

Una vez dentro, también puede conectar su terminal, con [`cops login`](server.md#úsalo-desde-tu-ordenador).

Tú no necesitas un usuario nuevo: quien [registró el servidor](server.md#instálalo) es el propietario, que lo hace todo y no se puede borrar. Para repartir ese trabajo, crea un admin de todos los proyectos:

```bash
cops user create joao --role admin --all-projects
```

En el panel web, todo esto está en **Usuarios**. Los comandos de esta página son para el servidor en uso, que es el que muestra `cops use`.

## El nombre, el nombre de usuario y el correo

| | Para qué sirve | ¿Se puede cambiar? |
|---|---|---|
| **Nombre completo** | Es como aparece la persona en las pantallas, como en Maria Silva. Sin él, aparece el nombre de usuario | Sí |
| **Nombre de usuario** | Para iniciar sesión, y para decir quién es la persona en los comandos y en la auditoría. Solo letras minúsculas, números y `_`, sin espacios ni acentos, hasta 40 | No |
| **Correo** | Opcional. Para iniciar sesión también con él, en lugar del nombre de usuario. Dos usuarios nunca tienen el mismo | Sí |

Cada persona cambia su propio nombre completo y su correo en **Configuración**, en **Editar tus datos**. Un admin de todos los proyectos cambia los de las demás personas en **Usuarios**, o en la terminal. Un correo vacío quita el que había:

```bash
cops user edit maria --full-name "Maria Souza" --email maria@example.com
cops user edit maria --email ""
```

capiops no envía mensajes al correo, ni comprueba que sea de la persona. Por eso nadie entra solo con él: siempre hace falta la contraseña.

## Qué puede hacer cada rol

| | viewer | operator | admin |
|---|---|---|---|
| Ver los servidores, las tareas, los archivos y lo que se ejecutó, con sus salidas | sí | sí | sí |
| Ejecutar las tareas que existen, en los servidores de `--on`: todas o [solo algunas](#solo-algunas-tareas) | | sí | sí |
| Parar una ejecución | | solo las suyas | sí |
| Ejecutar cualquier comando con `exec`, cambiar archivos y ajustes | | | sí |
| Guardar, cambiar y borrar lo que hay en la caja fuerte | [si lo permites](#cuidar-de-la-caja-fuerte) | [si lo permites](#cuidar-de-la-caja-fuerte) | sí |
| Añadir servidores | | | sí |

Un viewer ve la salida de todo lo que se ejecutó, en todos los servidores del proyecto. Tenlo en cuenta si alguna tarea muestra algo privado.

**Da el rol de admin solo a quien le confiarías el servidor entero, aunque sea en un solo proyecto.** El panel le muestra solo ese proyecto, pero una tarea puede [ejecutar comandos en el propio servidor de capiops](../tasks/tasks.md#here), donde están los demás proyectos. Para dar solo una parte, usa operator.

No hay un rol solo para editar tareas, porque quien escribe una tarea puede ejecutar cualquier cosa en los servidores.

Lo que es de todos los proyectos necesita un admin de todos ellos (`--all-projects`): crear proyectos, gestionar los usuarios y los ajustes generales, crear, abrir y cambiar la caja fuerte, y hacer la copia de seguridad de todo.

## En qué proyectos

Un usuario solo ve los [proyectos](../projects/projects.md) que le das, y el rol puede ser distinto en cada uno. Maria puede ejecutar tareas en `shop`, solo mirar `clinic` y ni siquiera saber que existe un tercer proyecto.

```bash
cops user edit maria --project clinic --role viewer
cops user edit maria --project clinic --no-access
```

El primer comando da acceso a `clinic`, y el segundo lo quita. Con `--all-projects`, la persona los recibe todos, también los que crees después.

## Solo algunas tareas

Un operator puede ejecutar todas las tareas del proyecto, también las que se creen después. Para permitir solo algunas, usa `--tasks`. Un equipo de soporte, por ejemplo, puede reiniciar el sitio y mirar el disco, pero no publicar una versión nueva:

```bash
cops user create maria --project shop --role operator --on web --tasks restart-nginx,check-disk
cops user edit maria --project shop --tasks restart-nginx,check-disk,clean-logs
cops user edit maria --project shop --tasks all
```

El último comando vuelve a permitir todas las tareas. Separa los nombres con comas y usa Tab para completarlos. En el panel web, elige las tareas en **Usuarios**, que también es el único lugar donde se puede elegir una tarea con una coma en el nombre.

La persona sigue viendo las demás tareas, pero no puede ejecutarlas de ninguna forma: ni en la terminal, ni en el navegador, ni por la API, ni con un agente de IA.

- **La lista guarda nombres.** Si una tarea cambia de nombre o se borra, el nombre antiguo se queda en la lista y no permite nada. Pero, si alguien crea otra tarea con ese nombre, queda permitida. Quita de la lista los nombres antiguos.
- **Una tarea que llama a otra**, con [`task:`](../tasks/tasks.md), se ejecuta entera, aunque la otra no esté en la lista.
- **`all` significa todas las tareas.** Si una de las tuyas se llama de verdad `all`, cámbiale el nombre antes de intentar dar solo esa.
- **Funciona en un proyecto cada vez.** Un operator de todos los proyectos ejecuta todas las tareas.
- **Las [programaciones](schedules.md) no miran esta lista**, porque solo las crea un admin.

Si quieres que alguien mire antes de que una tarea se ejecute en ciertos servidores, usa las [aprobaciones](approvals.md).

## Cuidar de la caja fuerte

Una persona puede cuidar de las claves SSH, las contraseñas y los tokens de un proyecto sin ser admin. Dale la marca `vault` a un viewer o a un operator. El segundo comando la quita:

```bash
cops user edit maria --project shop --vault
cops user edit maria --project shop --vault=false
```

También funciona en `cops user create`. Un admin no la necesita, porque ya cuida de la caja fuerte.

| Con la marca, puede | No puede |
|---|---|
| Crear un secreto de cualquier [tipo](../projects/vault.md#qué-puedes-guardar), también con `--generate` | Ver un valor, ni siquiera de lo que guardó |
| Cambiar, describir y borrar uno, y elegir cuándo caduca | Añadir un servidor, cambiar `hosts.yaml` o probar una credencial en un servidor: solo lo hace un admin |
| Ver dónde se usa cada uno, y las claves públicas | [Abrir a las tareas](../projects/vault.md#la-clave-privada-y-las-tareas) una clave privada que ya está en la caja fuerte. Solo puede con una clave que guarda en ese momento, desde un archivo suyo |

**Quien cambia o borra la clave de los servidores puede dejar a capiops fuera de todos.** Da la marca a alguien que lo sepa. La [auditoría](audit.md) dice quién cambió qué.

Un operator sin la marca usa los secretos a través de las tareas, y solo ve los nombres que están en los archivos.

## Qué puede cambiar un operator en una tarea

Un operator ejecuta la tarea tal como está escrita y solo rellena las variables que no tienen valor. Las que ya tienen uno no se pueden cambiar. Tampoco puede pedir `sudo` si la tarea no lo tiene, ni tomar un archivo del servidor de capiops que esté fuera del proyecto.

Una tarea puede usar lo que hay en la caja fuerte sin que el operator lo vea.

**Si escribes tareas para operators, piensa en las variables sin valor**, porque es el operator quien elige lo que va en ellas. En `run` y en `cron`, un valor nunca se convierte en un comando. Pero ten cuidado cuando la tarea usa el valor:

- como ruta, nombre de un paquete o nombre de otra tarea;
- dentro de un archivo que es un script;
- en un comando que lee otro shell, como `bash -c "..."` y `ssh host "..."`.

## El día a día

| Quiero | Comando |
|---|---|
| Ver quién tiene acceso y cuándo entró por última vez | `cops user list` |
| Cambiar el nombre completo o el correo | `cops user edit maria --full-name "Maria Souza"` |
| Cambiar dónde puede ejecutar tareas alguien | `cops user edit maria --project shop --on web,db` |
| Cambiar qué tareas puede ejecutar alguien | `cops user edit maria --project shop --tasks check-disk` |
| Dejar que alguien [cuide de la caja fuerte](#cuidar-de-la-caja-fuerte) | `cops user edit maria --project shop --vault` |
| Cambiar el rol | `cops user edit maria --project shop --role viewer` |
| Quitarle un proyecto a alguien | `cops user edit maria --project shop --no-access` |
| Invitar otra vez a quien perdió la contraseña o el código | `cops user invite maria` |
| Quitar a alguien | `cops user delete maria` |

Todo se aplica al momento.

Para ver quién ejecutó cada cosa, usa `cops execution list`. Si no aparece ningún nombre, fue en la terminal del propio servidor, o fue el propietario antes de tener un nombre. Quién cambió qué está en la [auditoría](audit.md). No lo busques en los registros de cada servidor: allí, todos entran con la misma clave SSH.

Estos usuarios son solo de capiops. Para crear un usuario de Linux dentro de los servidores, usa el módulo [`user`](../tasks/builtin.md) en una tarea.

## Contraseñas

Cada persona cambia su propia contraseña en **Configuración**, en el panel web, con **Cambiar contraseña**. Pide la actual, y en los demás navegadores de esa persona hay que entrar de nuevo. Las claves de las terminales y de los programas siguen funcionando.

Una contraseña tiene al menos 10 caracteres. Después de muchos intentos fallidos, la página pide esperar un poco. Eso no frena a quien ya había entrado antes en el mismo navegador.

### Quien perdió la contraseña

Envía otra invitación:

```bash
cops user invite maria
```

La contraseña que tenía deja de funcionar al momento, con todos sus navegadores, claves y passkeys y el segundo paso, y ella elige otra con el código nuevo. Usa el mismo comando si se perdió el código o si ya pasaron los 3 días.

No puedes invitarte a ti mismo. Si perdiste tu contraseña, lo hace otro admin. [El propietario](server.md#si-el-propietario-pierde-la-contraseña) pide un código en el propio servidor.

### Usuarios de antes de las contraseñas

Siguen pudiendo hacer lo mismo, y sus terminales siguen funcionando. Para entrar con el navegador necesitan una invitación, con este mismo comando. También anula el token del enlace que tenían. Hasta entonces, ese token todavía sirve como clave para programas, pero no abre el navegador.

## Claves para programas

Un script, u otro programa que usa la [API](../internals.md#la-api), necesita una clave. Crea una para cada programa, para poder anular solo esa:

```bash
cops key create capiflow --read-only
```

Con `--read-only`, la clave ve todo lo que ves tú y no cambia nada. Sin esa opción, hace todo lo que haces tú.

| Quiero | Comando |
|---|---|
| Crear una clave que hace todo lo que hago yo | `cops key create backup_script` |
| Ver mis claves y cuándo se usó cada una por última vez | `cops key list` |
| Anular una clave | `cops key delete capiflow` |

Puedes hacer lo mismo en **Configuración**, en el panel web. Cada persona ve solo sus propias claves, y una clave nunca puede más que su usuario.

El programa envía la clave en cada petición, en la cabecera `Authorization: Bearer cops_...`. Todas empiezan por `cops_`, para que una clave olvidada en un archivo o en un registro sea fácil de reconocer.

El servidor no guarda las contraseñas, los códigos ni las claves, solo un hash, un valor que basta para comprobarlos. Por eso no puede volver a mostrarlos.
