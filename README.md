<div align="center">

<img src="docs/images/logo.png" width="140" alt="capiops">

# capiops

### One binary. One capybara.

**Look after many Linux servers at once, with nothing installed on them.**

[![License: Apache 2.0](https://img.shields.io/badge/License-Apache%202.0-blue.svg)](LICENSE)
[![CI](https://github.com/capikit/capiops/actions/workflows/ci.yml/badge.svg)](https://github.com/capikit/capiops/actions/workflows/ci.yml)
[![Security](https://github.com/capikit/capiops/actions/workflows/security.yml/badge.svg)](https://github.com/capikit/capiops/actions/workflows/security.yml)
[![Go](https://img.shields.io/badge/Go-single%20binary-00ADD8.svg)](https://go.dev/)
[![Platform](https://img.shields.io/badge/Platform-Linux-lightgrey.svg)](https://kernel.org/)

[English](#english) · [Português](#português) · [Español](#español)

![capiops](docs/images/overview.png)

</div>

---

<a name="english"></a>

## 🇺🇸 English

**Look after many Linux servers at once, with nothing installed on them.**

You describe in a file how the servers should be, and capiops goes in over SSH and makes them so. If you would rather click, the web interface does the same things.

> capiops works, and every change is tested. But it is still new: until v1, some things may change from one version to the next.

### Why it exists

If you look after a few servers, you know the story: a folder of scripts, some commands in a note, and your memory of what was done on each machine. It works, until the day a script runs twice or somebody else has to take over.

capiops replaces that with short files that anyone on the team can read. You can run the same task as often as you like: it checks each server, changes only what is missing, and shows what changed.

### An example

This file installs nginx and publishes a page:

```yaml
# tasks/site.yaml
- name: site
  hosts: web
  sudo: true
  steps:
    - name: install nginx
      package:
        name: nginx
        state: installed

    - name: page
      copy:
        from: index.html
        to: /var/www/html/index.html

    - name: start nginx
      service:
        name: nginx
        state: running
```

With `cops run site`, it runs on every server of the `web` group at the same time:

```
web2           changed  package    install nginx (installed nginx) 7.1s
web2           changed  copy       page (created it)
web2           changed  service    start nginx (started it)
web1           changed  package    install nginx (installed nginx) 8.0s
web1           changed  copy       page (created it)
web1           changed  service    start nginx (started it)

HOST  OK  CHANGED  RAN  SKIPPED  RESULT  TIME
web1  0   3        0    0        ok      8.3s
web2  0   3        0    0        ok      7.3s
```

The second time, everything shows as `ok`, because there is nothing left to change.

### What you can do with it

- **Run a command on every server** and compare the answers.
- **Automate with tasks**: packages, services, files, users [and much more](docs/en/tasks/builtin.md). You can see what would change before you apply it.
- **Use the web interface**, on a computer or a phone, and follow everything live.
- **Keep passwords in an encrypted vault**. They are never in your files. [How it works](docs/en/projects/vault.md)
- **Write your own modules**, in any language you want. [See how](docs/en/tasks/modules.md)
- **Work as a team**: install capiops on a server and you also get [users](docs/en/server/users.md), [schedules](docs/en/server/schedules.md), [approvals](docs/en/server/approvals.md) and a [record of who changed what](docs/en/server/audit.md).
- **Connect other programs**, through the API, or [an AI agent](docs/en/interfaces/ai.md).

![An execution in the web interface: what was already right, and what changed on each server.](docs/images/execution.png)

*An execution in the web interface: what was already right, and what changed on each server.*

### Install

capiops runs on Linux and only needs `ssh`. To install it:

```bash
curl -fsSL https://raw.githubusercontent.com/capikit/capiops/main/deploy/setup.sh | bash
```

The program is called capiops, but the command is shorter: `cops`. It goes in `~/.local/bin`, and the installer only accepts signed releases.

When there is a new version, update with `cops update`.

**Would you rather try it without installing?** If you have Docker, paste this in your terminal. From then on, `cops` works as if it were installed, in the directory where you are:

```bash
cops() {
  local tty=-i
  [ -t 0 ] && [ -t 1 ] && tty=-it
  docker run --rm $tty --network host \
    -v capiops-cli:/data -v "$PWD:$PWD" -w "$PWD" \
    --mount type=bind,src="$HOME/.ssh",dst=/data/.ssh,readonly \
    ghcr.io/capikit/capiops:latest "$@"
}
```

It uses your SSH key, only to read it, and is gone when you close the terminal. [More about it](docs/en/interfaces/docker.md)

<details>
<summary><b>Completion with Tab, building it yourself, or uninstalling</b></summary>

**Completion with Tab.** In zsh, put this line at the end of `~/.zshrc`. For bash and fish, see `cops completion --help`.

```bash
source <(cops completion zsh)
```

**Building it yourself.** You need [Go](https://go.dev) 1.27 and [Bun](https://bun.sh) 1.5, or newer:

```bash
git clone https://github.com/capikit/capiops.git
cd capiops
make build
deploy/setup.sh --binary dist/cops
```

**Uninstalling.** This removes only the program. Your projects, passwords and settings stay on the computer:

```bash
curl -fsSL https://raw.githubusercontent.com/capikit/capiops/main/deploy/setup.sh | bash -s -- --uninstall
```

This also deletes the history, the passwords and the settings. First, it shows the list of what will go and asks you to confirm:

```bash
curl -fsSL https://raw.githubusercontent.com/capikit/capiops/main/deploy/setup.sh | bash -s -- --purge
```

</details>

### The first five minutes

Would you rather click? Run `cops ui`. The web interface opens in your browser and helps you to create your first project and add your first server.

In the terminal, there are four steps:

**1. Create a project.** A project is an ordinary folder, with your servers and your tasks:

```bash
cops init shop
cd shop
```

**2. Add a server.** Use the address of yours:

```bash
cops host create web1 192.0.2.10 --user root --group web
```

If you log in to it with a password, and not with an SSH key, add `--ask-password`.

**3. See if it answers:**

```bash
cops exec all -- uptime
```

**4. Run your first task.** Save the example above as `tasks/site.yaml`, and put any page in `files/index.html`. First, see what would change:

```bash
cops run site --check
```

If it looks right, apply it:

```bash
cops run site
```

From here, you can copy one of the [recipes](docs/en/tasks/recipes.md) or learn more about [tasks](docs/en/tasks/tasks.md). If something went wrong, see [Troubleshooting](docs/en/troubleshooting.md).

### Everyday commands

| To | Use |
|---|---|
| Run a command on a group of servers | `cops exec web -- df -h` |
| Log in to a server | `cops ssh web1` |
| See what a task would change | `cops run site --check` |
| Apply a task | `cops run site` |
| Try again only where it failed | `cops run site --failed` |
| Look at the last execution again | `cops execution show` |
| Keep a password in the vault | `cops vault set db_password` |
| Look for mistakes in the files | `cops lint` |
| Open the web interface | `cops ui` |

Forgot a name? Type only `cops run` and choose from a list. Every command explains what it does with `--help`. Here are [all the commands](docs/en/interfaces/terminal.md#all-the-commands).

### Alone or as a team

Start on your own computer: you need no login, and nothing has to stay on.

When more people need it, or a task has to run in the middle of the night, install capiops on a server. The commands stay the same. [See how](docs/en/server/server.md)

### Documentation

- **To start:** [projects](docs/en/projects/projects.md), [servers](docs/en/projects/hosts.md), [tasks](docs/en/tasks/tasks.md) and [ready-made recipes](docs/en/tasks/recipes.md)
- **To look things up:** [modules](docs/en/tasks/builtin.md), [settings](docs/en/projects/settings.md) and [common problems](docs/en/troubleshooting.md)
- **To contribute:** [how capiops works inside](docs/en/internals.md)

The full list is in the [index of the guides](docs/en/README.md).

### License

[Apache 2.0](LICENSE). Found a security problem? [SECURITY.md](SECURITY.md) says how to report it.

---

<a name="português"></a>

## 🇧🇷 Português

**Cuide de vários servidores Linux de uma vez, sem instalar nada neles.**

Você descreve em um arquivo como os servidores devem ficar, e o capiops entra por SSH e deixa todos assim. Se preferir clicar, o painel web faz as mesmas coisas.

> O capiops já funciona e é testado a cada mudança. Mas ainda é novo: até a v1, alguma coisa pode mudar de uma versão para outra.

### Por que ele existe

Quem cuida de alguns servidores conhece a história: uma pasta de scripts, uns comandos anotados e a memória do que foi feito em cada máquina. Funciona, até o dia em que um script roda duas vezes ou outra pessoa precisa assumir.

O capiops troca isso por arquivos curtos, que qualquer pessoa da equipe consegue ler. Você pode rodar a mesma tarefa quantas vezes quiser: ele confere cada servidor, muda só o que falta e mostra o que mudou.

### Um exemplo

Este arquivo instala o nginx e publica uma página:

```yaml
# tasks/site.yaml
- name: site
  hosts: web
  sudo: true
  steps:
    - name: install nginx
      package:
        name: nginx
        state: installed

    - name: page
      copy:
        from: index.html
        to: /var/www/html/index.html

    - name: start nginx
      service:
        name: nginx
        state: running
```

Com `cops run site`, ele roda em todos os servidores do grupo `web` ao mesmo tempo:

```
web2           changed  package    install nginx (installed nginx) 7.1s
web2           changed  copy       page (created it)
web2           changed  service    start nginx (started it)
web1           changed  package    install nginx (installed nginx) 8.0s
web1           changed  copy       page (created it)
web1           changed  service    start nginx (started it)

HOST  OK  CHANGED  RAN  SKIPPED  RESULT  TIME
web1  0   3        0    0        ok      8.3s
web2  0   3        0    0        ok      7.3s
```

Na segunda vez, tudo aparece como `ok`, porque não há mais nada para mudar.

### O que dá para fazer

- **Rodar um comando em todos os servidores** e comparar as respostas.
- **Automatizar com tarefas**: pacotes, serviços, arquivos, usuários [e muito mais](docs/ptbr/tasks/builtin.md). Dá para ver o que mudaria antes de aplicar.
- **Usar o painel web**, no computador ou no celular, e acompanhar tudo ao vivo.
- **Guardar senhas em um cofre** protegido por criptografia. Elas nunca ficam nos seus arquivos. [Como funciona](docs/ptbr/projects/vault.md)
- **Criar os seus próprios módulos**, na linguagem que quiser. [Veja como](docs/ptbr/tasks/modules.md)
- **Trabalhar em equipe**: instale o capiops em um servidor e ganhe [usuários](docs/ptbr/server/users.md), [agendamentos](docs/ptbr/server/schedules.md), [aprovações](docs/ptbr/server/approvals.md) e o [registro de quem mudou o quê](docs/ptbr/server/audit.md).
- **Conectar outros programas**, pela API, ou [um agente de IA](docs/ptbr/interfaces/ai.md).

![Uma execução no painel: o que já estava certo e o que mudou em cada servidor.](docs/images/execution.png)

*Uma execução no painel: o que já estava certo e o que mudou em cada servidor.*

### Instalação

O capiops roda no Linux e só precisa do `ssh`. Para instalar:

```bash
curl -fsSL https://raw.githubusercontent.com/capikit/capiops/main/deploy/setup.sh | bash
```

O programa se chama capiops, mas o comando é mais curto: `cops`. Ele fica em `~/.local/bin`, e o instalador só aceita versões assinadas.

Quando sair uma versão nova, atualize com `cops update`.

**Quer experimentar sem instalar?** Se você tem o Docker, cole isto no terminal. A partir daí, o `cops` funciona como se estivesse instalado, na pasta em que você está:

```bash
cops() {
  local tty=-i
  [ -t 0 ] && [ -t 1 ] && tty=-it
  docker run --rm $tty --network host \
    -v capiops-cli:/data -v "$PWD:$PWD" -w "$PWD" \
    --mount type=bind,src="$HOME/.ssh",dst=/data/.ssh,readonly \
    ghcr.io/capikit/capiops:latest "$@"
}
```

Ele usa a sua chave SSH, só para leitura, e some quando você fecha o terminal. [Saiba mais](docs/ptbr/interfaces/docker.md)

<details>
<summary><b>Completar com Tab, compilar ou desinstalar</b></summary>

**Completar com Tab.** No zsh, coloque esta linha no fim do `~/.zshrc`. Para bash e fish, veja `cops completion --help`.

```bash
source <(cops completion zsh)
```

**Compilar você mesmo.** Precisa do [Go](https://go.dev) 1.27 e do [Bun](https://bun.sh) 1.5, ou mais novos:

```bash
git clone https://github.com/capikit/capiops.git
cd capiops
make build
deploy/setup.sh --binary dist/cops
```

**Desinstalar.** Isto remove só o programa. Projetos, senhas e configurações continuam no computador:

```bash
curl -fsSL https://raw.githubusercontent.com/capikit/capiops/main/deploy/setup.sh | bash -s -- --uninstall
```

Isto apaga também o histórico, as senhas e as configurações. Antes, ele mostra a lista do que vai sair e pede a sua confirmação:

```bash
curl -fsSL https://raw.githubusercontent.com/capikit/capiops/main/deploy/setup.sh | bash -s -- --purge
```

</details>

### Os primeiros cinco minutos

Prefere clicar? Rode `cops ui`. O painel abre no navegador e ajuda você a criar o primeiro projeto e a adicionar o primeiro servidor.

No terminal, são quatro passos:

**1. Crie um projeto.** Um projeto é uma pasta comum, com os servidores e as tarefas:

```bash
cops init shop
cd shop
```

**2. Adicione um servidor.** Troque o endereço pelo do seu:

```bash
cops host create web1 192.0.2.10 --user root --group web
```

Se você entra nele com senha, e não com uma chave SSH, acrescente `--ask-password`.

**3. Veja se ele responde:**

```bash
cops exec all -- uptime
```

**4. Rode a sua primeira tarefa.** Salve o exemplo lá de cima em `tasks/site.yaml` e coloque uma página qualquer em `files/index.html`. Primeiro, veja o que mudaria:

```bash
cops run site --check
```

Se estiver tudo certo, aplique:

```bash
cops run site
```

Daqui, você pode copiar uma das [receitas](docs/ptbr/tasks/recipes.md) ou aprender mais sobre [tarefas](docs/ptbr/tasks/tasks.md). Se algo deu errado, veja [Problemas](docs/ptbr/troubleshooting.md).

### Comandos do dia a dia

| Para | Use |
|---|---|
| Rodar um comando em um grupo de servidores | `cops exec web -- df -h` |
| Entrar em um servidor | `cops ssh web1` |
| Ver o que uma tarefa mudaria | `cops run site --check` |
| Aplicar uma tarefa | `cops run site` |
| Tentar de novo só onde falhou | `cops run site --failed` |
| Rever a última execução | `cops execution show` |
| Guardar uma senha no cofre | `cops vault set db_password` |
| Procurar erros nos arquivos | `cops lint` |
| Abrir o painel web | `cops ui` |

Esqueceu um nome? Digite só `cops run` e escolha em uma lista. Todos os comandos explicam o que fazem com `--help`. Aqui estão [todos os comandos](docs/ptbr/interfaces/terminal.md#todos-os-comandos).

### Sozinho ou em equipe

Comece no seu computador: não precisa de login nem de deixar nada ligado.

Quando mais gente for usar, ou quando uma tarefa tiver que rodar de madrugada, instale o capiops em um servidor. Os comandos continuam os mesmos. [Veja como](docs/ptbr/server/server.md)

### Documentação

- **Para começar:** [projetos](docs/ptbr/projects/projects.md), [servidores](docs/ptbr/projects/hosts.md), [tarefas](docs/ptbr/tasks/tasks.md) e [receitas prontas](docs/ptbr/tasks/recipes.md)
- **Para consultar:** [módulos](docs/ptbr/tasks/builtin.md), [configurações](docs/ptbr/projects/settings.md) e [problemas comuns](docs/ptbr/troubleshooting.md)
- **Para contribuir:** [como o capiops funciona por dentro](docs/ptbr/internals.md)

A lista completa está no [índice dos guias](docs/ptbr/README.md).

### Licença

[Apache 2.0](LICENSE). Encontrou um problema de segurança? Veja como avisar em [SECURITY.md](SECURITY.md).

---

<a name="español"></a>

## 🇪🇸 Español

**Cuida de muchos servidores Linux a la vez, sin instalar nada en ellos.**

Describes en un archivo cómo deben quedar los servidores, y capiops entra por SSH y los deja así. Si prefieres hacer clic, el panel web hace lo mismo.

> capiops ya funciona y cada cambio se prueba. Pero todavía es nuevo: hasta la v1, algunas cosas pueden cambiar de una versión a otra.

### Por qué existe

Si cuidas de unos cuantos servidores, conoces la historia: una carpeta de scripts, algunos comandos anotados y la memoria de lo que se hizo en cada máquina. Funciona, hasta el día en que un script se ejecuta dos veces o le toca a otra persona.

capiops cambia todo eso por archivos cortos que cualquiera del equipo puede leer. Puedes ejecutar la misma tarea cuantas veces quieras: revisa cada servidor, cambia solo lo que falta y muestra lo que cambió.

### Un ejemplo

Este archivo instala nginx y publica una página:

```yaml
# tasks/site.yaml
- name: site
  hosts: web
  sudo: true
  steps:
    - name: install nginx
      package:
        name: nginx
        state: installed

    - name: page
      copy:
        from: index.html
        to: /var/www/html/index.html

    - name: start nginx
      service:
        name: nginx
        state: running
```

Con `cops run site`, se ejecuta en todos los servidores del grupo `web` al mismo tiempo:

```
web2           changed  package    install nginx (installed nginx) 7.1s
web2           changed  copy       page (created it)
web2           changed  service    start nginx (started it)
web1           changed  package    install nginx (installed nginx) 8.0s
web1           changed  copy       page (created it)
web1           changed  service    start nginx (started it)

HOST  OK  CHANGED  RAN  SKIPPED  RESULT  TIME
web1  0   3        0    0        ok      8.3s
web2  0   3        0    0        ok      7.3s
```

La segunda vez, todo aparece como `ok`, porque ya no queda nada por cambiar.

### Qué puedes hacer

- **Ejecutar un comando en todos los servidores** y comparar las respuestas.
- **Automatizar con tareas**: paquetes, servicios, archivos, usuarios [y mucho más](docs/es/tasks/builtin.md). Puedes ver qué cambiaría antes de aplicarlo.
- **Usar el panel web**, en el ordenador o en el móvil, y seguir todo en vivo.
- **Guardar contraseñas en una caja fuerte** cifrada. Nunca quedan en tus archivos. [Cómo funciona](docs/es/projects/vault.md)
- **Crear tus propios módulos**, en el lenguaje que quieras. [Mira cómo](docs/es/tasks/modules.md)
- **Trabajar en equipo**: instala capiops en un servidor y tendrás también [usuarios](docs/es/server/users.md), [tareas programadas](docs/es/server/schedules.md), [aprobaciones](docs/es/server/approvals.md) y el [registro de quién cambió qué](docs/es/server/audit.md).
- **Conectar otros programas**, por la API, o [un agente de IA](docs/es/interfaces/ai.md).

![Una ejecución en el panel: lo que ya estaba bien y lo que cambió en cada servidor.](docs/images/execution.png)

*Una ejecución en el panel: lo que ya estaba bien y lo que cambió en cada servidor.*

### Instalación

capiops funciona en Linux y solo necesita `ssh`. Para instalarlo:

```bash
curl -fsSL https://raw.githubusercontent.com/capikit/capiops/main/deploy/setup.sh | bash
```

El programa se llama capiops, pero el comando es más corto: `cops`. Queda en `~/.local/bin`, y el instalador solo acepta versiones firmadas.

Cuando salga una versión nueva, actualiza con `cops update`.

**¿Quieres probarlo sin instalar nada?** Si tienes Docker, pega esto en la terminal. A partir de ahí, `cops` funciona como si estuviera instalado, en la carpeta en la que estás:

```bash
cops() {
  local tty=-i
  [ -t 0 ] && [ -t 1 ] && tty=-it
  docker run --rm $tty --network host \
    -v capiops-cli:/data -v "$PWD:$PWD" -w "$PWD" \
    --mount type=bind,src="$HOME/.ssh",dst=/data/.ssh,readonly \
    ghcr.io/capikit/capiops:latest "$@"
}
```

Usa tu clave SSH, solo para leerla, y desaparece cuando cierras la terminal. [Más información](docs/es/interfaces/docker.md)

<details>
<summary><b>Completar con Tab, compilar o desinstalar</b></summary>

**Completar con Tab.** En zsh, pon esta línea al final de `~/.zshrc`. Para bash y fish, mira `cops completion --help`.

```bash
source <(cops completion zsh)
```

**Compilarlo tú mismo.** Necesitas [Go](https://go.dev) 1.27 y [Bun](https://bun.sh) 1.5, o más nuevos:

```bash
git clone https://github.com/capikit/capiops.git
cd capiops
make build
deploy/setup.sh --binary dist/cops
```

**Desinstalar.** Esto quita solo el programa. Tus proyectos, contraseñas y ajustes siguen en el ordenador:

```bash
curl -fsSL https://raw.githubusercontent.com/capikit/capiops/main/deploy/setup.sh | bash -s -- --uninstall
```

Esto borra también el historial, las contraseñas y los ajustes. Antes muestra la lista de lo que se va a borrar y te pide confirmación:

```bash
curl -fsSL https://raw.githubusercontent.com/capikit/capiops/main/deploy/setup.sh | bash -s -- --purge
```

</details>

### Los primeros cinco minutos

¿Prefieres hacer clic? Ejecuta `cops ui`. El panel se abre en el navegador y te ayuda a crear el primer proyecto y a añadir el primer servidor.

En la terminal, son cuatro pasos:

**1. Crea un proyecto.** Un proyecto es una carpeta normal, con tus servidores y tus tareas:

```bash
cops init shop
cd shop
```

**2. Añade un servidor.** Cambia la dirección por la del tuyo:

```bash
cops host create web1 192.0.2.10 --user root --group web
```

Si entras en él con contraseña, y no con una clave SSH, añade `--ask-password`.

**3. Mira si responde:**

```bash
cops exec all -- uptime
```

**4. Ejecuta tu primera tarea.** Guarda el ejemplo de arriba en `tasks/site.yaml` y pon una página cualquiera en `files/index.html`. Primero, mira qué cambiaría:

```bash
cops run site --check
```

Si todo está bien, aplícalo:

```bash
cops run site
```

A partir de aquí, puedes copiar una de las [recetas](docs/es/tasks/recipes.md) o aprender más sobre [tareas](docs/es/tasks/tasks.md). Si algo salió mal, mira [Problemas](docs/es/troubleshooting.md).

### Comandos del día a día

| Para | Usa |
|---|---|
| Ejecutar un comando en un grupo de servidores | `cops exec web -- df -h` |
| Entrar en un servidor | `cops ssh web1` |
| Ver qué cambiaría una tarea | `cops run site --check` |
| Aplicar una tarea | `cops run site` |
| Intentar de nuevo solo donde falló | `cops run site --failed` |
| Volver a ver la última ejecución | `cops execution show` |
| Guardar una contraseña en la caja fuerte | `cops vault set db_password` |
| Buscar errores en los archivos | `cops lint` |
| Abrir el panel web | `cops ui` |

¿Olvidaste un nombre? Escribe solo `cops run` y elige de una lista. Todos los comandos explican lo que hacen con `--help`. Aquí están [todos los comandos](docs/es/interfaces/terminal.md#todos-los-comandos).

### Tú solo o en equipo

Empieza en tu ordenador: no necesitas iniciar sesión ni dejar nada encendido.

Cuando lo vaya a usar más gente, o una tarea tenga que ejecutarse de madrugada, instala capiops en un servidor. Los comandos siguen siendo los mismos. [Mira cómo](docs/es/server/server.md)

### Documentación

- **Para empezar:** [proyectos](docs/es/projects/projects.md), [servidores](docs/es/projects/hosts.md), [tareas](docs/es/tasks/tasks.md) y [recetas listas](docs/es/tasks/recipes.md)
- **Para consultar:** [módulos](docs/es/tasks/builtin.md), [ajustes](docs/es/projects/settings.md) y [problemas comunes](docs/es/troubleshooting.md)
- **Para contribuir:** [cómo funciona capiops por dentro](docs/es/internals.md)

La lista completa está en el [índice de las guías](docs/es/README.md).

### Licencia

[Apache 2.0](LICENSE). ¿Encontraste un problema de seguridad? En [SECURITY.md](SECURITY.md) se explica cómo avisar.
