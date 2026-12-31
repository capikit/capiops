# Módulos oficiales

Estos módulos los hace y los firma capiops, pero no vienen dentro del programa como los [módulos incluidos](builtin.md). Instalas en cada proyecto solo los que necesitas.

| Quiero | Módulo |
|---|---|
| Abrir y cerrar puertos, con `ufw` o `firewalld` | [firewall](#firewall) |
| Crear máquinas virtuales y sus redes | [libvirt](#libvirt) |

Para instalar uno, entra en la carpeta del proyecto y ejecuta:

```bash
cops module install firewall
```

En un paso, su nombre lleva `module.` delante, como en `module.firewall:`. Es igual para [tus propios módulos](modules.md).

## firewall

Úsalo para elegir qué puertos de un servidor están abiertos. Funciona con el firewall que el servidor ya tiene: `ufw`, de Debian y Ubuntu, o `firewalld`, de Rocky y otros parecidos. La tarea necesita `sudo: true`.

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
| `port` | Un puerto, un rango como `8000-8010` o una lista |
| `state` | `open` (abierto) o `closed` (cerrado). Obligatoria con `port` |
| `protocol` | `tcp` o `udp`. Sin esta opción, es `tcp` |
| `from` | Abre el puerto solo para esta dirección o red. Sin esta opción, queda abierto para todos |
| `enabled` | `true` enciende el firewall, ahora y cada vez que arranque el servidor |

**No te quedas fuera del servidor.** Antes de encender el firewall, el módulo abre el puerto que usa SSH. Mira el puerto de tu conexión, la configuración de `sshd` y los puertos en los que systemd escucha por SSH, y se niega a cerrar cualquiera de ellos. Si no encuentra el puerto de SSH, o si una regla que ya existe podría cerrarlo, no cambia nada y dice por qué.

- Si el servidor no tiene un programa de firewall, el paso falla. Instala uno antes, con un paso [package](builtin.md#package).
- Sin `enabled: true`, los puertos se configuran, pero un firewall apagado sigue apagado. El paso te avisa cuando esto pasa.
- Para cerrar un puerto que se abrió con `from`, usa el mismo `from`. Si otra regla también abre ese puerto, el paso no cambia nada y dice qué regla es.
- Con `firewalld`, los cambios se hacen en la zona por defecto.
- Los puertos que publica Docker no pasan por `ufw`, así que este módulo no puede cerrarlos. Ciérralos en Docker.

## libvirt

Úsalo para crear máquinas virtuales, y las redes en las que están, en un ordenador Linux que tiene [libvirt](https://libvirt.org). Puede ser tu propio ordenador, con [`hosts: here`](tasks.md#la-tarea-entera), o uno de tus servidores.

Antes de empezar, ese ordenador necesita:

- El programa `virsh`, y un usuario del grupo `libvirt`. Sin ese grupo, usa `sudo: true`.
- Una imagen de nube, que es un disco con el sistema ya instalado. Sirve la de cualquier sistema que tenga cloud-init, como las de [Ubuntu](https://cloud-images.ubuntu.com). Pon el archivo en un pool de libvirt, que es una carpeta donde guarda los discos. La imagen tiene que ser para el procesador del ordenador, amd64 o arm64.

Esta tarea crea una red y una máquina, espera a que responda su SSH y la añade a los servidores del proyecto:

```yaml
# tasks/lab-create.yaml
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
```

Después de `cops run lab-create`, ya puedes usar la máquina como cualquier otro servidor. De eso se encarga el paso [host](builtin.md#host), que también funciona con máquinas creadas de cualquier otra forma:

```bash
cops exec k3s-01 -- uptime
```

Cuando ya no necesites la máquina, esta otra tarea lo borra todo:

```yaml
# tasks/lab-delete.yaml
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

El módulo tiene dos partes, una para las redes y otra para las máquinas. Las dos aceptan también la opción `uri`, para cuando usas un libvirt que no es el del sistema.

### module.libvirt.network

Una red para las máquinas, que sale a internet por el ordenador en el que están.

| Opción | Qué es |
|---|---|
| `name` | El nombre de la red. Obligatoria |
| `cidr` | Sus direcciones, como `192.168.150.0/24`. La primera es del propio ordenador. Obligatoria para crear la red |
| `mode` | `nat`, con internet, o `isolated`, sin internet. Sin esta opción, una red nueva es `nat` |
| `state` | `present` (existe) o `absent` (no existe). Sin esta opción, es `present` |

Esta red no reparte direcciones a las máquinas, así que cada una tiene que decir su `ip`.

Con `save_as`, recibes `name`, `cidr` y `gateway`, que es la dirección del ordenador en esta red.

### module.libvirt.vm

Una máquina virtual, con su disco.

| Opción | Qué es |
|---|---|
| `name` | El nombre de la máquina, que también es su hostname. Obligatoria |
| `image` | La imagen de nube: su nombre en el pool, o su ruta. La imagen solo se lee, así que muchas máquinas pueden usar la misma. Obligatoria para crear la máquina |
| `ssh_key` | La clave pública que entra en la máquina: un archivo, el texto de la clave o una lista. Obligatoria para crear la máquina |
| `network` | La red en la que está. Sin esta opción, una máquina nueva queda en `default` |
| `ip` | Su dirección, siempre la misma. Sin esta opción, la red tiene que dar una, como hace `default` |
| `cpus`, `memory`, `disk` | Su tamaño. Sin ellas, una máquina nueva tiene 2 procesadores, `2GB` de memoria y `10GB` de disco |
| `state` | `running` (encendida), `stopped` (apagada) o `absent` (no existe). Sin esta opción, es `running` |
| `autostart` | `true` enciende la máquina junto con el ordenador |
| `rebuild` | `true` permite borrar la máquina y crearla de nuevo, cuando un cambio lo necesita. Lee abajo antes de usarla |
| `pool` | El pool en el que está su disco. Sin esta opción, es `default` |

Con `save_as`, recibes `name`, `ip` e `id`.

**Cambiar una máquina.** Puedes cambiar `cpus` y `memory` cuando quieras, y la máquina se reinicia para eso. Si no se apaga cuando se le pide, no cambia nada, porque nunca se apaga a la fuerza. El `disk` puede crecer con la máquina encendida.

**Cambios que lo borran todo.** Otra `image`, `network`, `ip`, `ssh_key` u otro `pool`, o un `disk` más pequeño, necesita un disco nuevo. El paso falla, salvo que tenga `rebuild: true`. En ese caso, la máquina se crea de nuevo y **se pierde todo lo que había en ella**. Después, quita `rebuild` de la tarea.

**Borrar una máquina.** Si solo quitas el paso de la tarea, la máquina sigue allí. Para borrarla junto con su disco, usa `state: absent`.

El módulo pone una marca en cada máquina y en cada red que crea, y nunca cambia ni borra una que no tenga esa marca: el paso falla y lo dice. Si algo sale mal mientras se crea una máquina, lo que ya estaba hecho se borra.

## Instalar, actualizar y borrar

| Quiero | Comando |
|---|---|
| Ver todos los módulos: incluidos, oficiales y míos | `cops module list` |
| Ver solo los que están aquí | `cops module list --installed` |
| Ver solo los oficiales que aún puedo instalar | `cops module list --available` |
| Ver las opciones de uno | `cops module show module.firewall` |
| Instalar uno | `cops module install firewall` |
| Instalar una versión concreta | `cops module install firewall@1.0.0` |
| Instalar los que usa este proyecto, después de clonarlo | `cops module install` |
| Actualizarlos todos | `cops module update` |
| Actualizar solo uno | `cops module update firewall` |
| Impedir que las tareas usen uno | `cops module disable firewall` |
| Dejar que las tareas lo usen otra vez | `cops module enable firewall` |
| Borrar uno del proyecto | `cops module delete firewall` |

También puedes hacer todo esto en la página **Modules** (módulos) del [panel web](../interfaces/web.md). En un servidor de capiops, solo un administrador del proyecto puede cambiar los módulos, y la [auditoría](../server/audit.md) muestra quién lo hizo.

Un módulo instalado está en la carpeta `modules/` del proyecto. No se descarga nada cuando se ejecuta una tarea, y la versión solo cambia cuando lo pides. Si cambiaste los archivos de un módulo, la actualización lo deja como está y dice cómo seguir.

Cuando un módulo está desactivado, una tarea que lo usa se para antes de ejecutar nada. Lo mismo pasa con una tarea programada, y con otra tarea que llame a esa. También puedes desactivar tus propios módulos.

## modules.yaml

Capiops escribe este archivo en la carpeta del proyecto. Tiene la versión exacta de cada módulo y el SHA-256 de sus archivos:

```yaml
modules:
  firewall:
    version: 1.0.0
    official: true
    sha256: 6b1f0c5d9e2a47b8c3d4e5f60718293a4b5c6d7e8f90a1b2c3d4e5f60718293a
```

Guarda este archivo en Git. Para la carpeta del módulo, `modules/firewall/`, puedes elegir:

- **Guardarla también en Git.** Quien clona el proyecto ya puede usar el módulo, sin internet, pero cada versión nueva suma algunos MB al repositorio. Es lo que pasa si no haces nada.
- **Dejarla fuera**, con la línea `modules/firewall/` en `.gitignore`. Entonces quien clona el proyecto, o un CI, tiene que ejecutar `cops module install`. Ese comando trae exactamente las mismas versiones y las comprueba con `modules.yaml`. Sin eso, la ejecución se para y te pide que uses ese comando.

Guarda siempre en Git tus propios módulos, porque nadie más los tiene.

## Sin internet

En un ordenador con internet, descarga `capiops-modules.tar.gz` de la [página de los módulos](https://github.com/capikit/capiops/releases/tag/modules). Tiene la última versión de todos los módulos oficiales y su lista firmada. Después, lleva el archivo al otro ordenador y úsalo con `--from`:

```bash
cops module install firewall --from capiops-modules.tar.gz
cops module update --from capiops-modules.tar.gz
```

## Un módulo que no es oficial

Si alguien te dio un módulo en `.tar.gz` o `.zip`, instálalo desde el archivo:

```bash
cops module install ./mine.zip
```

Nadie firmó ese módulo, así que capiops primero muestra lo que hay dentro: los archivos, sus tamaños y el programa que se ejecuta en los servidores. Solo después pregunta si quieres instalarlo.

Di que sí solo si sabes quién lo hizo, porque con `sudo: true` ese programa puede hacer cualquier cosa en tus servidores. En un script, `--yes` responde a la pregunta.

## Quién los firma

No tienes que hacer nada con esto: capiops comprueba los módulos oficiales por sí solo. Funciona así.

GitHub compila los módulos a partir del código, que es público. El dueño de capiops compila los mismos archivos, los compara y firma una lista con el SHA-256 de cada uno. La clave pública que comprueba esa firma está dentro del programa, y ningún ajuste cambia la clave ni la dirección de la lista.

Capiops rechaza:

- una lista con otra firma, o más antigua que la última que vio;
- un archivo que no es el de la lista;
- un módulo que necesita un capiops más nuevo.

Si se encuentra un defecto grave en una versión, la lista lo dice. A partir de ahí nadie puede instalar esa versión, y `cops module list` avisa a quien ya la tiene. Nada se apaga solo.

## Hacer un módulo oficial

Esta parte es para quien quiere contribuir a capiops. Cualquiera puede proponer un módulo, con un pull request en [el repositorio](https://github.com/capikit/capiops). Tiene que ser pequeño y estar escrito en Go. Envía solo el código, porque quien lo compila es GitHub.

| En `modules/NAME/` | Qué tiene |
|---|---|
| `module.yaml` | Lo mismo que en [tus propios módulos](modules.md), con `version`, `description`, `check: true` y una descripción para cada opción. `run` es el nombre del módulo |
| `main.go` y otros | Las reglas del módulo. Solo pueden usar `pkg/sdk`, que hace el resto, y la biblioteca estándar |
| Archivos que terminan en `_test.go` | Sus pruebas |

Este es un módulo entero, que crea un archivo vacío:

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

Todo lo que cambia el servidor va dentro de `Change`. Con `--check`, lo que hay ahí solo se anuncia, y no se hace.

### Cuando algo existe o no

Un usuario, una red o una página de un sitio existe o no existe. Para cosas así, usa `Keep`. Tú dices cómo encontrar, crear, cambiar y borrar la cosa, y `Keep` mira cómo está ahora, hace solo lo que falta y dice qué era diferente:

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

En las opciones del ejemplo, `fixed` marca lo que no puede cambiar mientras la cosa existe. Cambiarlo es un error, salvo que el paso permita hacerla de nuevo, con `Rebuild`. También existe `grows`, para un número que puede subir y nunca bajar, como el tamaño de un disco.

No se guarda nada entre dos ejecuciones, así que `Find` mira el servidor cada vez. El paquete también tiene `Return`, que entrega valores a `save_as`, y `Progress`, para decir qué está pasando cuando algo tarda.

El paquete `pkg/sdk` es solo una forma más corta de escribir [lo que cualquier módulo puede hacer](modules.md), en cualquier lenguaje. También puedes usarlo en un módulo tuyo, en otro repositorio. Capiops no tiene ninguna regla especial para un módulo oficial, y ni siquiera sabe cuál es oficial al ejecutarlo.

### Enviar tu módulo

1. Escribe el módulo, y una parte sobre él en esta página, en los tres idiomas.
2. Pruébalo con `make try-modules`. Compila un capiops que ve los módulos de tu copia, solo en tu ordenador.
3. Ejecuta `make check-modules`. Cada módulo que cambió necesita una versión nueva en su `module.yaml`, aunque el cambio haya sido en `pkg/sdk` o en la versión de Go. Para subir la versión de todos ellos, usa `make raise-modules`.
4. Después del merge, GitHub compila el módulo, y el dueño de capiops lo firma con `make sign-modules`.

Si una versión tiene un defecto grave, va en `modules/defects.yaml`, como `NAME: { 1.0.0: the reason }`.
