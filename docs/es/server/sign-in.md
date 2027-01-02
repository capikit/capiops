# Formas de entrar

Todos empiezan con un nombre de usuario, o un correo, y una contraseña. En [un servidor](server.md), cada persona puede añadir una passkey o un segundo paso, y una empresa puede usar las cuentas que ya tiene.

| | Para | Quién lo activa |
|---|---|---|
| [Passkey](#passkey) | Entrar con el dedo, la cara o el PIN del dispositivo | Cada persona |
| [Segundo paso](#segundo-paso) | Pedir un código del móvil después de la contraseña | Cada persona |
| [OpenID Connect](#openid-connect) | Entrar con Keycloak, Entra ID, Authentik y otros | Un admin |
| [Directorio (LDAP)](#directorio-ldap) | Entrar con Active Directory, OpenLDAP y otros | Un admin |

La contraseña sigue funcionando, también cuando tienes una passkey. No se puede entrar con redes sociales.

## Passkey

En el panel web, abre **Configuración** y pulsa **Añadir una passkey**. Escribe tu contraseña, y el dispositivo pide el dedo, la cara o su PIN. A partir de ahí, la página de entrada tiene el botón **Iniciar sesión con una passkey**, que no pide nombre ni contraseña.

Añade una por cada dispositivo. Si pierdes uno, entra de otra forma y borra su passkey en el mismo lugar.

**Una passkey solo funciona cuando el servidor tiene un nombre**, porque los navegadores no la aceptan en una dirección hecha de números. Antes, [ponle un nombre](server.md#un-nombre-sin-el-aviso). La passkey pertenece a ese nombre: si cambia, añádela otra vez.

## Segundo paso

En **Configuración**, pulsa **Activar** junto a **Segundo paso**. Lee la imagen con una aplicación de códigos, como Google Authenticator, Aegis o Bitwarden, y escribe el código que muestre.

Después la página muestra 10 códigos de reserva, una sola vez. Cada uno vale una vez, para cuando no tengas el móvil. **Guárdalos fuera del móvil.**

A quien entra con una passkey no se le pide el código, porque el dispositivo ya comprobó quién es.

Si perdiste el móvil y los códigos de reserva, pide [otra invitación](users.md#quien-perdió-la-contraseña) a un admin. El propietario [pide un código en el servidor](server.md#si-el-propietario-pierde-la-contraseña).

## La cuenta de una empresa

Con ella, nadie necesita otra contraseña, y los grupos de la empresa dicen qué puede hacer cada persona. Puedes usar OpenID Connect, un directorio, o los dos.

Un admin de todos los proyectos lo configura en **Configuración**, en **Acceso al servidor**, **Inicio de sesión de una empresa**, o en la terminal:

```bash
cops config edit sign_in
```

El comando abre un ejemplo en tu editor. Cuando guardas, capiops pide el secreto, lo prueba todo y solo entonces lo conserva. Si algo está mal, nada cambia.

### OpenID Connect

**1.** En el proveedor, crea un cliente para capiops. Pide la dirección de vuelta, que es la de tu servidor con `/auth/callback` al final:

```
https://my-home.duckdns.org:7070/auth/callback
```

Si las personas abren el servidor por más de una dirección, añade una línea para cada una.

**2.** Dile a capiops dónde está el proveedor:

```yaml
oidc:
  title: My company
  issuer: https://keycloak.example.com/realms/company
  client: capiops
```

La página de entrada tiene ahora el botón **Sign in with My company** (entrar con My company).

Otros dos campos son solo para quien los necesita. `groups_claim` es el nombre del campo donde el proveedor envía los grupos, cuando no es `groups`. `ca` es el certificado de la empresa, en PEM, cuando el proveedor usa uno firmado por la propia empresa.

### Directorio (LDAP)

Las personas escriben el nombre y la contraseña de la empresa en la misma página de siempre. La primera vez, el nombre completo y el correo vienen de la empresa, y se pueden cambiar aquí después.

```yaml
ldap:
  address: ldaps://ldap.example.com
  account: cn=reader,dc=example,dc=com
  base: dc=example,dc=com
  login: uid
```

| Campo | Qué es |
|---|---|
| `address` | El directorio. Con `ldap://`, capiops solo sigue si el directorio acepta cifrar la conexión (StartTLS) |
| `account` | Una cuenta que puede buscar. Solo necesita leer, y ver `entryUUID` o, en Active Directory, `objectGUID`: así conoce capiops a cada persona, y no por el nombre |
| `base` | Dónde están las personas y los grupos |
| `login` | El atributo con el nombre que escriben las personas. Es `uid` si no lo dices, y `sAMAccountName` en Active Directory |
| `ca` | El certificado de la empresa, en PEM, cuando firma los suyos |

Quien tiene una contraseña de capiops entra solo con ella, y nunca con la del directorio.

### Qué puede hacer cada grupo

```yaml
groups:
  - group: infra
    role: admin
  - group: support
    role: operator
    projects: [shop]
    tasks: [restart-nginx]
```

Los [roles](users.md#qué-puede-hacer-cada-rol) son los de cualquier usuario. Sin `projects`, el grupo vale para todos los proyectos. En un directorio, un grupo es `support` o el nombre entero, como `cn=support,ou=groups,dc=example,dc=com`. **Un grupo que da el rol `admin` o la caja fuerte necesita el nombre entero**, porque otro grupo del directorio puede tener el mismo nombre corto.

- **Quien no está en ningún grupo de la lista no entra.**
- **Si dos grupos hablan del mismo proyecto, vale el primero de la lista.**
- **Los grupos se leen cada vez que la persona entra**, y sustituyen lo que cambiaste para ella en **Usuarios**.
- **Sin `groups`, cualquiera de la empresa puede entrar**, y no puede hacer nada hasta que un admin lo diga en **Usuarios**.

### Quien ya tiene un usuario

capiops nunca entrega un usuario a alguien de la empresa solo porque el nombre es igual. Si tu usuario ya existe, entra con tu contraseña, abre **Configuración** y pulsa **Conectar** junto a **Inicio de sesión de tu empresa**. Con un directorio no hay nada que conectar: sigues con tu contraseña de capiops.

Los grupos no cambian nada para quien conectó su cuenta así. Sigue con lo que le dio un admin.

### Cuando alguien deja la empresa

Ya no puede entrar. Lo que dejó abierto termina solo:

| | Termina en |
|---|---|
| Los navegadores | 12 horas como máximo |
| Las claves de sus terminales, programas y agentes de IA | 7 días como máximo después de la última vez que entró |

Para terminar todo en el momento, borra el usuario:

```bash
cops user delete maria
```

Quien sigue en la empresa y usa solo la terminal tiene que entrar con el navegador una vez por semana. Después, la misma clave vuelve a funcionar.

Cuando cambias los grupos, los nuevos valen en el momento para todos. Cuando quitas la cuenta de la empresa, o la cambias por otro proveedor, quien entró con ella sale en el momento.

### Muchas contraseñas incorrectas

Muchos directorios bloquean la cuenta de una persona después de algunas contraseñas incorrectas. Por eso, capiops deja de preguntar al directorio después de 3, hasta que pase una hora sin otra. En un navegador donde la persona ya entró antes, hay un intento más.

Para que la cuenta no se bloquee, el directorio tiene que aceptar al menos 5 contraseñas incorrectas y contarlas durante una hora o menos.

### Si la cuenta de la empresa deja de funcionar

Quien tiene una contraseña de capiops, como el propietario, entra como siempre. El registro del servidor dice qué está mal: `sudo cops server logs`.

Para desactivarla, pulsa **Quitar** en **Configuración**, en **Acceso al servidor**, o ejecuta `cops config reset sign_in`.
