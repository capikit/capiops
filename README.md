<div align="center">

<img src="docs/images/logo.png" width="140" alt="capiops">

# capiops

### One binary. One capybara.

**Look after many Linux servers over SSH, from your own computer or from one server for everybody: terminal, YAML, web interface and API.**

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

> The first versions are out: capiops works and is tested, and anything can still change before v1.

### Why it exists

Looking after a few servers usually means a folder of scripts, some commands kept in a note
and a memory of what was done where. It works until a script runs twice, or until somebody
else has to do it. The tools made for this solve it, but they ask for a language to be
installed on every server, and for programming inside files that were meant to be simple.

capiops is one program on your computer. You write how things must be in short files, or
type a command, and it does that on every server at the same time over the SSH that you
already have. Nothing has to be installed on them. Run it again and it changes only what is not
right yet, and it always says what it changed.

It is one of a family, and each works alone. capiops looks after the servers from outside.
What runs all the time inside a server, like containers and workflows, is the job of
[capivaraflow](https://github.com/capikit/capivaraflow).

The project is capiops, and the command that you type is `cops`.

### What you can do with it

- **Commands on many servers:** one line, on all of them or on a group, with the answer of each one apart.
- **Tasks:** steps in a file that say how things must be, for [packages, services, files, users, schedules and more](docs/en/tasks/builtin.md). `--check` shows what would change before anything does.
- **Real shell when you need it:** a `run` step is a normal script, with conditions, loops and values passed from one step to the next. [Modules of your own](docs/en/tasks/modules.md) can be in any language.
- **Passwords in a vault:** encrypted, and one master password opens the ones of [all your projects](docs/en/projects/projects.md). A server [opens them by itself](docs/en/projects/vault.md#on-a-server). The files have only their names, and the screen and the history show `***`.
- **A web interface:** the same things on a computer or on a phone, live, with a history of who ran what. On a server, other people can have [a user and a role](docs/en/server/users.md).
- **Schedules:** a server [runs a task by itself](docs/en/server/schedules.md), every night or whenever you say.
- **Approvals:** what touches production can [wait until another person approves it](docs/en/server/approvals.md), also when an AI agent asks for it.
- **Audit:** [who changed what, when and from where](docs/en/server/audit.md), and which version of a task each execution ran.
- **Backup in one file:** all your projects, encrypted, and [one command to bring them back](docs/en/projects/backup.md).
- **An API:** everything above through REST, with keys for your programs.

![An execution: what was already right, and what changed on each server.](docs/images/execution.png)

*An execution: what was already right, and what changed on each server.*

![A task, with its steps and where it runs. It can be written here or in a file.](docs/images/task.png)

*A task, with its steps and where it runs. It can be written here or in a file.*

### Install

You need Linux with `ssh`. This puts one program in `~/.local/bin`, and nothing else:

```bash
curl -fsSL https://raw.githubusercontent.com/capikit/capiops/main/deploy/setup.sh | bash
```

It takes only releases that were signed. To go to a new version, run `cops update`.

To remove only the program, and keep your projects, passwords and settings:

```bash
curl -fsSL https://raw.githubusercontent.com/capikit/capiops/main/deploy/setup.sh | bash -s -- --uninstall
```

To leave nothing of capiops on this computer, with the history, the passwords and the settings. It shows what goes and asks first, and asks again for the folders of your projects:

```bash
curl -fsSL https://raw.githubusercontent.com/capikit/capiops/main/deploy/setup.sh | bash -s -- --purge
```

To build it yourself, use [Go](https://go.dev) 1.27 and [Bun](https://bun.sh) 1.5 or newer:

```bash
git clone https://github.com/capikit/capiops.git
cd capiops
make build
deploy/setup.sh --binary dist/cops
```

To let Tab complete commands, hosts and tasks, put this at the end of `~/.zshrc` (for bash and fish, see `cops completion`):

```bash
source <(cops completion zsh)
```

### Two ways to use it

| | On your computer | On a server |
|---|---|---|
| For | Looking after the servers alone | More people, more computers, or something always on |
| To start | `cops init shop` | `sudo cops server install` there, and `cops login` here |
| Where everything stays | In the directory of the project | In the server, and nothing in your computer |

The commands are the same in both. Start on your computer, as below: it needs no login, no user and no service. The rest of this page is about it. When you need the other one, read [On a server](docs/en/server/server.md).

### The first five minutes

**1. Open it in the browser.** It opens by itself:

```bash
cops ui
```

It asks for three things, one at a time: a **master password**, which protects the others (it gives you a strong one, to keep in a password manager), a name for your first **project**, and your first **server**, by a form. It shows who the server is, tests it, and it is ready.

**2. Or do the same in the terminal:**

```bash
cops init shop
cd shop
cops host create web1 192.0.2.10 --user root --group web
```

Add `--ask-password` if you get in with a password instead of an SSH key. A project is a directory, and the commands are about the one where you are. The servers are in its `hosts.yaml`, which you can also write by hand.

**3. Try a command that only looks:**

```bash
cops exec all -- uptime
```

**4. Write a task.** This one needs a file of yours, `files/site.conf`, in the directory of the project:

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

    - name: config
      copy:
        from: site.conf
        to: /etc/nginx/conf.d/site.conf

    - name: check the config
      run: nginx -t

    - name: reload nginx
      service:
        name: nginx
        state: reloaded
      if_changed: config
```

**5. See what it would change,** and then apply it:

```bash
cops run site --check
```

```bash
cops run site
```

There are tasks ready to copy in the [templates](docs/en/tasks/tasks.md#start-from-a-template) and in the [recipes](docs/en/tasks/recipes.md). Something went wrong? See [Troubleshooting](docs/en/troubleshooting.md).

### The commands

| I want to | Command |
|---|---|
| Run a command now | `cops exec web -- df -h` |
| Get into a host | `cops ssh web1` |
| See what a task would change | `cops run site --check` |
| Apply a task | `cops run site` |
| Apply it only on some hosts | `cops run site --on web1,web2` |
| See the output of each step | `cops run site -v` |
| See what is done behind each step | `cops run site -vv` |
| Run it again only where it failed | `cops run site --failed` |
| See what has run, or is running | `cops execution list` |
| Follow or review an execution | `cops execution show 12` (without a number, the last one) |
| Give what it shows to another program | `cops host list -o json` |
| Stop an execution | `Ctrl+C`, or `cops execution stop 12` from another terminal |
| Start a task in my editor | `cops task create site` |
| Start it from a ready one | `cops template list` and `cops task create shop --from nginx` |
| See where everything is | `cops status` |
| Create a project, or see all | `cops init shop` and `cops project list` |
| Change to another project | Go into its directory, or `--project shop` in any command |
| Use the capiops of [a server](docs/en/server/server.md) | `cops login 192.0.2.10:7070` |
| Add a host | `cops host create web1 192.0.2.10 --user root` |
| Change a task, or the hosts | `cops task edit site` and `cops host edit` |
| See the options of a module | `cops module show copy` |
| Save a password | `cops vault set db_password` |
| List hosts and tasks | `cops host list` and `cops task list` |
| Look for mistakes in the files | `cops lint` |
| Save all projects in one file | `cops backup` |
| Use the browser | `cops ui` |
| Open the vault for a while | `cops vault open` |
| Connect an AI agent | `cops mcp`, that [the agent starts](docs/en/interfaces/ai.md) |
| Change a setting | `cops config edit forks 20` |

The commands follow a single rule: **the part of the project and what to do with it**, like `cops task list`. The verbs repeat: `list`, `show`, `create`, `edit`, `delete`. What is about the whole project stands alone, like `run` and `lint`. The plural and `ls` work too: `hosts ls` is the same as `host list`.

You do not need to remember the names. Leave one out, like in `cops run`, and it shows a list to choose from. In a script it asks nothing, and the output is plain text. All of them have `--help`.

### In the browser

Do you prefer to click, or are you on your phone? The same things, with a screen, only for you and until you close it:

```bash
cops ui
```

On the phone, [point the camera at the QR code](docs/en/interfaces/web.md#use-it-on-your-phone).

### How it is built

One Go program, with the web interface (SvelteKit) and the small program that it sends to each server inside it. That one runs from a temporary directory and talks over the SSH connection. It is a file and not a service: nothing runs there afterwards. The history and the passwords of a project are in a SQLite file inside of it, so a project is only a directory. [Internals](docs/en/internals.md) tells the rest.

### Documentation

**Projects**

- [Projects](docs/en/projects/projects.md): where they are, and the password that opens them.
- [Hosts](docs/en/projects/hosts.md): addresses, groups, keys and variables.
- [Vault](docs/en/projects/vault.md): passwords, without repeating them or leaving them in files.
- [Settings](docs/en/projects/settings.md): the options and where they live.
- [Backup](docs/en/projects/backup.md): one encrypted file, and how to bring it back.

**Tasks**

- [Tasks](docs/en/tasks/tasks.md): the steps, the conditions and how to read the result.
- [Built-in modules](docs/en/tasks/builtin.md): packages, services, files, users and the rest.
- [Official modules](docs/en/tasks/official.md): the firewall and others, that you install only when you need them.
- [Your own modules](docs/en/tasks/modules.md): in any language.
- [The protocol of the modules](docs/en/tasks/module-spec.md): every detail, and how to make an SDK for another language.
- [Recipes](docs/en/tasks/recipes.md): examples ready to copy.

**Other ways to use it**

- [Web interface](docs/en/interfaces/web.md): from the browser and the phone.
- [Terminal](docs/en/interfaces/terminal.md): choose how the commands write, for you or for another program.
- [Editor](docs/en/interfaces/editor.md): errors and completion in Neovim and others.
- [With an AI agent](docs/en/interfaces/ai.md): it writes tasks and runs them, as you do.

**On a server**

- [On a server](docs/en/server/server.md): install it, and use it from any terminal.
- [Users](docs/en/server/users.md): who else can come in, and what each one can do.
- [Schedules](docs/en/server/schedules.md): tasks that it runs by itself.
- [Approvals](docs/en/server/approvals.md): another person looks before it runs in production.
- [Audit](docs/en/server/audit.md): who changed what, when and from where.
- [With Docker](docs/en/server/docker.md): the server in a container.

**When you need it**

- [Troubleshooting](docs/en/troubleshooting.md): what each error means.
- [Internals](docs/en/internals.md): how it works, the API and the code.

### License

[Apache 2.0](LICENSE). To report a security problem, see [SECURITY.md](SECURITY.md).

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

Esqueceu um nome? Digite só `cops run` e escolha em uma lista. Todos os comandos explicam o que fazem com `--help`.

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

**Cuida de muchos servidores Linux por SSH, desde tu propio ordenador o desde un servidor para todos: terminal, YAML, panel web y API.**

> Ya salieron las primeras versiones: capiops funciona y está probado, y todo puede cambiar antes de la v1.

### Por qué existe

Cuidar de unos cuantos servidores suele acabar en una carpeta de scripts, comandos guardados
en una nota y el recuerdo de lo que se hizo en cada uno. Funciona hasta que un script se
ejecuta dos veces, o hasta que tiene que hacerlo otra persona. Las herramientas hechas para
esto lo resuelven, pero piden un lenguaje instalado en cada servidor y programar dentro de
archivos que deberían ser simples.

capiops es un solo programa en tu ordenador. Escribes cómo deben estar las cosas en archivos
cortos, o tecleas un comando, y lo hace en todos los servidores a la vez, por el SSH que ya
tienes. No hace falta instalar nada en ellos. Ejecútalo otra vez y cambia solo lo que aún no está
bien, y siempre dice qué cambió.

Es parte de una familia, y cada uno funciona solo. capiops cuida de los servidores desde
fuera. Lo que está siempre en marcha dentro de un servidor, como contenedores y flujos, es
trabajo de [capivaraflow](https://github.com/capikit/capivaraflow).

El proyecto es capiops, y el comando que escribes es `cops`.

### Qué puedes hacer

- **Comandos en muchos servidores:** una línea, en todos o en un grupo, con la respuesta de cada uno por separado.
- **Tareas:** pasos en un archivo que dicen cómo deben estar las cosas, para [paquetes, servicios, archivos, usuarios, horarios y más](docs/es/tasks/builtin.md). `--check` muestra qué cambiaría antes de cambiarlo.
- **Shell de verdad cuando haga falta:** un paso `run` es un script normal, con condiciones, repeticiones y valores que pasan de un paso a otro. [Tus propios módulos](docs/es/tasks/modules.md) pueden estar en cualquier lenguaje.
- **Contraseñas en una caja fuerte:** cifradas, y una sola contraseña maestra abre las de [todos tus proyectos](docs/es/projects/projects.md). Un servidor [las abre solo](docs/es/projects/vault.md#en-un-servidor). Los archivos solo tienen sus nombres, y la pantalla y el historial muestran `***`.
- **Un panel web:** lo mismo en el ordenador o en el móvil, en vivo, con el historial de quién ejecutó qué. En un servidor, otras personas pueden tener [un usuario y un rol](docs/es/server/users.md).
- **Programación:** un servidor [ejecuta una tarea solo](docs/es/server/schedules.md), cada noche o cuando digas.
- **Aprobaciones:** lo que toca producción puede [esperar a que otra persona lo apruebe](docs/es/server/approvals.md), también cuando lo pide un agente de IA.
- **Auditoría:** [quién cambió qué, cuándo y desde dónde](docs/es/server/audit.md), y con qué versión de una tarea se hizo cada ejecución.
- **Copia de seguridad en un archivo:** todos tus proyectos, cifrados, y [un comando para recuperarlos](docs/es/projects/backup.md).
- **Una API:** todo lo anterior por REST, con claves para tus programas.

![Una ejecución: lo que ya estaba bien y lo que cambió en cada servidor.](docs/images/execution.png)

*Una ejecución: lo que ya estaba bien y lo que cambió en cada servidor.*

![Una tarea, con sus pasos y dónde se ejecuta. Se puede escribir aquí o en un archivo.](docs/images/task.png)

*Una tarea, con sus pasos y dónde se ejecuta. Se puede escribir aquí o en un archivo.*

### Instalación

Necesitas Linux con `ssh`. Esto pone un programa en `~/.local/bin`, y nada más:

```bash
curl -fsSL https://raw.githubusercontent.com/capikit/capiops/main/deploy/setup.sh | bash
```

Solo acepta versiones firmadas. Para pasar a una versión nueva, ejecuta `cops update`.

Para quitar solo el programa, y conservar tus proyectos, contraseñas y ajustes:

```bash
curl -fsSL https://raw.githubusercontent.com/capikit/capiops/main/deploy/setup.sh | bash -s -- --uninstall
```

Para no dejar nada de capiops en este ordenador, con el historial, las contraseñas y los ajustes. Muestra lo que se va y pregunta antes, y pregunta otra vez por las carpetas de tus proyectos:

```bash
curl -fsSL https://raw.githubusercontent.com/capikit/capiops/main/deploy/setup.sh | bash -s -- --purge
```

Para compilarlo tú mismo, usa [Go](https://go.dev) 1.27 y [Bun](https://bun.sh) 1.5 o más nuevos:

```bash
git clone https://github.com/capikit/capiops.git
cd capiops
make build
deploy/setup.sh --binary dist/cops
```

Para que Tab complete comandos, servidores y tareas, pon esto al final de `~/.zshrc` (para bash y fish, mira `cops completion`):

```bash
source <(cops completion zsh)
```

### Dos formas de usarlo

| | En tu ordenador | En un servidor |
|---|---|---|
| Para | Cuidar de los servidores a solas | Más personas, más ordenadores, o algo siempre encendido |
| Para empezar | `cops init shop` | `sudo cops server install` allí, y `cops login` aquí |
| Dónde queda todo | En la carpeta del proyecto | En el servidor, y nada en tu ordenador |

Los comandos son los mismos en las dos. Empieza en tu ordenador, como abajo: no necesita login, ni usuario, ni servicio. El resto de esta página trata de él. Cuando necesites la otra, lee [En un servidor](docs/es/server/server.md).

### Los primeros cinco minutos

**1. Ábrelo en el navegador.** Se abre solo:

```bash
cops ui
```

Pide tres cosas, una a la vez: una **contraseña maestra**, que protege las demás (te da una fuerte, para guardarla en un gestor de contraseñas), un nombre para tu primer **proyecto**, y tu primer **servidor**, con un formulario. Muestra quién es el servidor, lo prueba, y está listo.

**2. O haz lo mismo en el terminal:**

```bash
cops init shop
cd shop
cops host create web1 192.0.2.10 --user root --group web
```

Añade `--ask-password` si entras con contraseña, y no con una clave SSH. Un proyecto es una carpeta, y los comandos valen para aquel en el que estás. Los servidores están en su `hosts.yaml`, que también puedes escribir a mano.

**3. Prueba un comando que solo mira:**

```bash
cops exec all -- uptime
```

**4. Escribe una tarea.** Esta necesita un archivo tuyo, `files/site.conf`, en la carpeta del proyecto:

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

    - name: config
      copy:
        from: site.conf
        to: /etc/nginx/conf.d/site.conf

    - name: check the config
      run: nginx -t

    - name: reload nginx
      service:
        name: nginx
        state: reloaded
      if_changed: config
```

**5. Mira qué cambiaría** y luego aplícala:

```bash
cops run site --check
```

```bash
cops run site
```

Hay tareas listas para copiar en las [plantillas](docs/es/tasks/tasks.md#empezar-desde-una-plantilla) y en las [recetas](docs/es/tasks/recipes.md). ¿Algo salió mal? Mira [Problemas](docs/es/troubleshooting.md).

### Los comandos

| Quiero | Comando |
|---|---|
| Ejecutar un comando ahora | `cops exec web -- df -h` |
| Entrar en un servidor | `cops ssh web1` |
| Ver qué cambiaría una tarea | `cops run site --check` |
| Aplicar una tarea | `cops run site` |
| Aplicarla solo en algunos servidores | `cops run site --on web1,web2` |
| Ver la salida de cada paso | `cops run site -v` |
| Ver qué se hace detrás de cada paso | `cops run site -vv` |
| Ejecutarla otra vez solo donde falló | `cops run site --failed` |
| Ver qué se ejecutó, o se está ejecutando | `cops execution list` |
| Seguir o revisar una ejecución | `cops execution show 12` (sin número, la última) |
| Dar lo que muestra a otro programa | `cops host list -o json` |
| Parar una ejecución | `Ctrl+C`, o `cops execution stop 12` en otra terminal |
| Empezar una tarea en mi editor | `cops task create site` |
| Empezar desde una ya hecha | `cops template list` y `cops task create shop --from nginx` |
| Ver dónde está cada cosa | `cops status` |
| Crear un proyecto, o ver todos | `cops init shop` y `cops project list` |
| Cambiar de proyecto | Entra en su carpeta, o usa `--project shop` en cualquier comando |
| Usar el capiops de [un servidor](docs/es/server/server.md) | `cops login 192.0.2.10:7070` |
| Añadir un servidor | `cops host create web1 192.0.2.10 --user root` |
| Cambiar una tarea, o los servidores | `cops task edit site` y `cops host edit` |
| Ver las opciones de un módulo | `cops module show copy` |
| Guardar una contraseña | `cops vault set db_password` |
| Listar servidores y tareas | `cops host list` y `cops task list` |
| Buscar errores en los archivos | `cops lint` |
| Guardar todos los proyectos en un archivo | `cops backup` |
| Usar el navegador | `cops ui` |
| Abrir la caja fuerte por un tiempo | `cops vault open` |
| Conectar un agente de IA | `cops mcp`, que [el agente abre](docs/es/interfaces/ai.md) |
| Cambiar un ajuste | `cops config edit forks 20` |

Los comandos siguen una sola regla: **la parte del proyecto y qué hacer con ella**, como `cops task list`. Los verbos se repiten: `list`, `show`, `create`, `edit`, `delete`. Lo que es de todo el proyecto va solo, como `run` y `lint`. El plural y `ls` también funcionan: `hosts ls` es lo mismo que `host list`.

No hace falta recordar los nombres. Deja uno fuera, como en `cops run`, y muestra una lista para elegir. En un script no pregunta nada, y la salida es texto simple. Todos tienen `--help`.

### En el navegador

¿Prefieres hacer clic, o estás en el móvil? Lo mismo, con una pantalla, solo para ti y hasta que lo cierres:

```bash
cops ui
```

En el móvil, [apunta la cámara al código QR](docs/es/interfaces/web.md#úsalo-en-el-móvil).

### Cómo está hecho

Un programa en Go, con el panel web (SvelteKit) y el pequeño programa que envía a cada servidor dentro. Ese se ejecuta desde una carpeta temporal y habla por la conexión SSH. Es un archivo, y no un servicio: nada sigue ejecutándose allí después. El historial y las contraseñas de un proyecto están en un archivo SQLite dentro de él, así que un proyecto es solo una carpeta. [Por dentro](docs/es/internals.md) cuenta el resto.

### Documentación

**Proyectos**

- [Proyectos](docs/es/projects/projects.md): dónde están, y la contraseña que los abre.
- [Servidores](docs/es/projects/hosts.md): direcciones, grupos, claves y variables.
- [Caja fuerte](docs/es/projects/vault.md): contraseñas, sin repetirlas ni dejarlas en archivos.
- [Ajustes](docs/es/projects/settings.md): las opciones y dónde están.
- [Copia de seguridad](docs/es/projects/backup.md): un archivo cifrado, y cómo recuperarlo.

**Tareas**

- [Tareas](docs/es/tasks/tasks.md): los pasos, las condiciones y cómo leer el resultado.
- [Módulos incluidos](docs/es/tasks/builtin.md): paquetes, servicios, archivos, usuarios y el resto.
- [Módulos oficiales](docs/es/tasks/official.md): el firewall y otros, que instalas solo cuando los necesitas.
- [Tus propios módulos](docs/es/tasks/modules.md): en cualquier lenguaje.
- [El protocolo de los módulos](docs/es/tasks/module-spec.md): cada detalle, y cómo hacer un SDK para otro lenguaje.
- [Recetas](docs/es/tasks/recipes.md): ejemplos listos para copiar.

**Otras formas de usarlo**

- [Panel web](docs/es/interfaces/web.md): desde el navegador y el móvil.
- [Terminal](docs/es/interfaces/terminal.md): elige cómo escriben los comandos, para ti o para otro programa.
- [Editor](docs/es/interfaces/editor.md): errores y sugerencias en Neovim y otros.
- [Con un agente de IA](docs/es/interfaces/ai.md): escribe tareas y las ejecuta, como tú.

**En un servidor**

- [En un servidor](docs/es/server/server.md): instalarlo, y usarlo desde cualquier terminal.
- [Usuarios](docs/es/server/users.md): quién más puede entrar, y qué puede hacer cada uno.
- [Programación](docs/es/server/schedules.md): tareas que ejecuta solo.
- [Aprobaciones](docs/es/server/approvals.md): otra persona mira antes de que se ejecute en producción.
- [Auditoría](docs/es/server/audit.md): quién cambió qué, cuándo y desde dónde.
- [Con Docker](docs/es/server/docker.md): el servidor en un contenedor.

**Cuando lo necesites**

- [Problemas](docs/es/troubleshooting.md): qué significa cada error.
- [Por dentro](docs/es/internals.md): cómo funciona, la API y el código.

### Licencia

[Apache 2.0](LICENSE). Para avisar de un problema de seguridad, mira [SECURITY.md](SECURITY.md).
