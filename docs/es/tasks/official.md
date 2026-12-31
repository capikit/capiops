# Módulos oficiales

Los hace y los firma capiops, como los [que ya vienen listos](builtin.md), pero no están dentro del programa. Instalas en el proyecto solo los que necesitas:

```bash
cops module list
cops module install firewall
```

Un paso los escribe con `module.` antes del nombre, como en `module.firewall:`, igual que los [tuyos](modules.md).

| Quiero | Comando |
|---|---|
| Ver todos los módulos: incluidos, oficiales y míos | `cops module list` |
| Solo los que están aquí | `cops module list --installed` |
| Solo los oficiales que aún puedo instalar | `cops module list --available` |
| Ver las opciones de uno | `cops module show module.firewall` |
| Instalar uno, o una versión de él | `cops module install firewall` o `cops module install firewall@1.0.0` |
| Traer los que usa este proyecto | `cops module install` |
| Actualizar todos, o solo uno | `cops module update` o `cops module update firewall` |
| No dejar que ninguna tarea use uno, y deshacerlo | `cops module disable firewall` y `cops module enable firewall` |
| Borrar uno del proyecto | `cops module delete firewall` |

Todo esto también está en la página **Modules** del [panel web](../interfaces/web.md). En un servidor central, solo un administrador del proyecto los cambia, y la [auditoría](../server/audit.md) muestra quién lo hizo.

Un módulo instalado queda en `modules/`, con el proyecto. Para ejecutar una tarea no se descarga nada, y la versión solo cambia cuando lo pides. Si cambiaste los archivos de uno, la actualización lo deja como está y dice cómo seguir.

Con un módulo desactivado, la tarea que lo usa se para antes de ejecutar nada. También una tarea que llama a esa, y una programada. Funciona igual con tus propios módulos.

## modules.yaml

Capiops escribe este archivo, en la carpeta del proyecto, con la versión exacta de cada módulo y el SHA-256 de sus archivos:

```yaml
modules:
  firewall:
    version: 1.0.0
    official: true
    sha256: 6b1f0c5d9e2a47b8c3d4e5f60718293a4b5c6d7e8f90a1b2c3d4e5f60718293a
```

Guárdalo en Git. ¿Y la carpeta `modules/firewall/`? Hay dos maneras, y capiops no elige por ti:

- **Guardarla también en Git**, que es lo que pasa si no haces nada. Quien clona el proyecto ya puede usarlo, sin internet. Cada versión suma algunos MB al repositorio.
- **Dejarla fuera**, con la línea `modules/firewall/` en `.gitignore`. Entonces quien clona el proyecto, o un CI, ejecuta `cops module install`, que trae exactamente las mismas versiones y las comprueba con `modules.yaml`. Sin eso, la ejecución se para y dice este comando.

Nunca dejes fuera tus propios módulos: nadie más los tiene.

## Quién los firma

GitHub los compila a partir del código, que es público. El dueño de capiops compila los mismos archivos, los compara y firma una lista con el SHA-256 de cada uno. El programa lleva dentro la clave pública, y nada cambia esa clave ni la dirección.

Capiops rechaza una lista con otra firma, una más antigua que la última que vio, un archivo que no es el de la lista, y un módulo que necesita un capiops más nuevo.

Si se encuentra un defecto grave en una versión, la lista lo dice: nadie más la instala, y `cops module list` avisa a quien la tiene. Nada se apaga solo.

## Sin internet

En un ordenador que tenga, descarga `capiops-modules.tar.gz` de la [página de los módulos](https://github.com/capikit/capiops/releases/tag/modules). Tiene la lista firmada y la última versión de todos:

```bash
cops module install firewall --from capiops-modules.tar.gz
cops module update --from capiops-modules.tar.gz
```

## Un módulo que no es oficial

Alguien te dio un módulo en `.tar.gz` o `.zip`:

```bash
cops module install ./mine.zip
```

Nadie lo firmó, así que capiops muestra lo que hay dentro antes de preguntar: los archivos, sus tamaños y el programa que se ejecuta en los servidores. Con `sudo: true` ese programa puede hacer cualquier cosa allí. Instálalo solo si sabes quién lo hizo. En un script, `--yes` responde a la pregunta.

## firewall

Abre y cierra puertos con el firewall del servidor: `ufw`, de Debian y Ubuntu, o `firewalld`, de Rocky y otros parecidos. Necesita `sudo: true`.

```yaml
# tasks/firewall.yaml
- name: firewall
  hosts: web
  sudo: true
  steps:
    - name: the site
      module.firewall:
        port: [80, 443]
        state: open
    - name: the database, only for the network of the office
      module.firewall:
        port: 5432
        from: 10.0.0.0/8
        state: open
    - name: turn it on
      module.firewall:
        enabled: true
```

| Opción | Qué es |
|---|---|
| `port` | Uno, un rango como `8000-8010`, o una lista |
| `state` | `open` (abierto) o `closed` (cerrado). Obligatoria con `port` |
| `protocol` | `tcp`, que es lo normal, o `udp` |
| `from` | Solo desde esta dirección o red. Sin ella, desde cualquier lugar |
| `enabled` | `true` enciende el firewall, ahora y cuando arranca el servidor |

**Nunca te quedas fuera.** Antes de encender el firewall, abre el puerto donde está SSH: el de tu conexión, los de la configuración de `sshd` y los que systemd escucha por él. Se niega a cerrar cualquiera de ellos. Si no puede encontrar ese puerto, o una regla que ya existe podría cerrarlo, no cambia nada y dice por qué.

- Si el servidor no tiene un programa de firewall, el paso falla y lo dice. Instala uno antes, con un paso [`package`](builtin.md#package).
- Sin `enabled: true`, los puertos se escriben, pero un firewall apagado sigue apagado. El paso lo avisa.
- `closed` quita una apertura. Lo que se abrió con `from` se cierra con el mismo `from`. Si otra regla también abre el puerto, no cambia nada y dice cuál es.
- Con `firewalld`, cambia la zona por defecto.
- Los puertos que publica Docker no pasan por `ufw`: ciérralos en Docker.

## libvirt

Crea, cambia y borra máquinas virtuales y sus redes en un ordenador Linux con [libvirt](https://libvirt.org). Con [`hosts: here`](tasks.md#la-tarea-entera), es en tu propio ordenador. Con un servidor, es en él.

```yaml
# tasks/lab.yaml
- name: lab-create
  hosts: here
  steps:
    - name: network
      module.libvirt.network:
        name: lab
        cidr: 192.168.150.0/24
        state: present
    - name: machine
      module.libvirt.vm:
        name: k3s-01
        network: lab
        ip: 192.168.150.10
        image: noble-server-cloudimg-amd64.img
        cpus: 4
        memory: 4GB
        disk: 60GB
        ssh_key: ~/.ssh/id_ed25519.pub
        state: running
      save_as: vm
    - name: SSH answers
      wait:
        port: 22
        address: ${{ saved.vm.ip }}
        timeout: 180
    - name: it is a host of the project
      host:
        name: k3s-01
        address: ${{ saved.vm.ip }}
        user: ubuntu
        groups: [k3s]
        trust: true
        state: present

- name: lab-delete
  hosts: here
  steps:
    - name: machine
      module.libvirt.vm:
        name: k3s-01
        state: absent
    - name: not a host anymore
      host:
        name: k3s-01
        state: absent
    - name: network
      module.libvirt.network:
        name: lab
        state: absent
```

Después de `cops run lab-create`, la máquina ya es un servidor más: `cops exec k3s-01 -- uptime`. Eso es el paso [`host`](builtin.md#host), que sirve para una máquina hecha por cualquier cosa.

Necesita `virsh`, y un usuario del grupo `libvirt` o `sudo: true`. La imagen es una imagen de nube de cualquier sistema que tenga cloud-init, como las de [Ubuntu](https://cloud-images.ubuntu.com), en un pool de libvirt. Solo se lee, así que muchas máquinas pueden usar la misma. Tiene que ser del mismo procesador que el ordenador, amd64 o arm64.

**`module.libvirt.network`** es una red que sale a internet por este ordenador:

| Opción | Qué es |
|---|---|
| `name` | El nombre. Obligatoria |
| `cidr` | Sus direcciones, como `192.168.150.0/24`. La primera es de este ordenador. Obligatoria para crearla |
| `mode` | `nat`, que es lo normal, o `isolated`, sin internet |
| `state` | `present`, que es lo normal, o `absent` |

Devuelve `name`, `cidr` y `gateway`. No reparte direcciones por sí sola, así que cada máquina dice su `ip`.

**`module.libvirt.vm`** es una máquina, con su disco:

| Opción | Qué es |
|---|---|
| `name` | El nombre, que también es el hostname. Obligatoria |
| `image` | La imagen de nube: el nombre de un volumen del pool, o una ruta. Obligatoria para crearla |
| `ssh_key` | La clave pública que entra en ella, como archivo o como texto, o una lista de ellas. Obligatoria para crearla |
| `network` | Su red. Sin ella, una nueva queda en `default` |
| `ip` | Su dirección, siempre la misma. Sin ella, la red da una, como hace `default` |
| `cpus`, `memory`, `disk` | Su tamaño. Sin ellas, una nueva tiene 2, `2GB` y `10GB` |
| `state` | `running` (encendida), que es lo normal, `stopped` (apagada) o `absent` (borrada) |
| `autostart` | `true` la enciende junto con el ordenador |
| `rebuild` | `true` permite borrarla y crearla de nuevo, cuando un cambio lo necesita |
| `pool` | El pool de su disco. Sin ella, `default` |

Devuelve `name`, `ip` e `id`. Las dos partes también aceptan `uri`, para usar otro libvirt.

- **Solo lo que hizo él.** Cada máquina y cada red tiene una marca. Una sin la marca nunca se cambia ni se borra: el paso falla y lo dice.
- **Sin el paso, la máquina sigue.** Para borrarla, con su disco, usa `state: absent`.
- `cpus` y `memory` pueden cambiar, y la máquina se reinicia para eso. Si no se apaga sola, nada cambia: nunca se apaga a la fuerza. `disk` puede crecer mientras está encendida.
- Otra `image`, `network`, `ip` o `ssh_key`, o un `disk` más pequeño, necesita un disco nuevo. El paso falla, salvo que tenga `rebuild: true`. Entonces **se pierde todo lo que hay en la máquina**. Quita esa opción después.
- Si algo sale mal mientras se crea, lo que ya estaba hecho se borra.

## Hacer un módulo oficial

Cualquiera puede proponer uno, en un pull request en [el repositorio](https://github.com/capikit/capiops). Siempre es en Go, y pequeño. Allí solo va el código: lo compila GitHub.

| En `modules/NAME/` | Qué tiene |
|---|---|
| `module.yaml` | Como en los [tuyos](modules.md), con `version`, `description`, `check: true` y una descripción para cada opción. `run` es el nombre del módulo |
| `main.go` y otros | Las reglas del módulo. El resto viene de `pkg/sdk`, y solo usa eso y la biblioteca estándar |
| Archivos que terminan en `_test.go` | Sus pruebas |

```go
package main

import (
	"os"

	"github.com/capikit/capiops/pkg/sdk"
)

func main() { sdk.Main(run) }

func run(r *sdk.Request) error {
	path := r.Text("path")
	if _, err := os.Stat(path); err == nil {
		return nil // it is already right
	}
	return r.Change("created "+path, func() error { return os.WriteFile(path, nil, 0o644) })
}
```

Todo lo que cambia el servidor va dentro de `Change`: con `--check` solo se dice, y no se hace. Un módulo tuyo puede usar el mismo paquete, en su propio repositorio.

Para algo que existe o no, como un usuario, una red o una página, `Keep` hace el resto: mira, compara, hace solo lo que falta y dice qué era diferente. El módulo dice cómo encontrarlo, crearlo, cambiarlo y borrarlo. Un número que puede aumentar y nunca bajar, como el tamaño de un disco, es `grows`. Lo que es `fixed` es un error, salvo que el paso permita hacerlo de nuevo, con `Rebuild`:

```go
type page struct {
	Title string   `sdk:"title"`
	Limit sdk.Size `sdk:"limit"`
	Kind  string   `sdk:"kind,fixed"` // it cannot change while the page exists
}

func main() { sdk.Main(sdk.Parts{"page": keepPage}) }

func keepPage(r *sdk.Request) error {
	want := &page{}
	if err := r.Options(want); err != nil {
		return err
	}
	if r.Text("state") == "absent" {
		want = nil
	}
	return sdk.Keep(r, sdk.Resource[page]{
		Name:   "the page " + r.Text("name"),
		Want:   want,
		Find:   func() (*page, error) { /* how it is now, or nil */ },
		Create: func() error { /* make it */ },
		Change: func(now *page, names []string) error { /* correct these */ },
		Delete: func(now *page) error { /* end it */ },
	})
}
```

Nada se guarda entre dos ejecuciones: lo que existe se mira otra vez cada vez. También están `Return`, para `save_as`, y `Progress`, para lo que tarda.

Todo esto es solo una forma más corta de escribir [lo que cualquier módulo puede hacer](modules.md), en cualquier lenguaje. Capiops no tiene ninguna regla sobre un módulo, y no sabe cuál es oficial al ejecutarlo.

1. Escríbelo, con una parte sobre él en esta página, en los tres idiomas.
2. Pruébalo con `make try-modules`: prepara un capiops que ve los módulos de tu copia, solo en tu ordenador.
3. Ejecuta `make check-modules`. Lo que cambió necesita una versión nueva en su `module.yaml`, también cuando el cambio fue en `pkg/sdk` o en la versión de Go. `make raise-modules` sube la de todos.
4. Después del merge, GitHub lo compila, y el dueño lo firma con `make sign-modules`. Una versión con un defecto grave va en `modules/defects.yaml`, como `NAME: { 1.0.0: the reason }`.
