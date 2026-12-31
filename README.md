<div align="center">

<img src="docs/images/logo.png" width="140" alt="capiops">

# capiops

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
already have. Nothing stays installed on them. Run it again and it changes only what is not
right yet, and it always says what it changed.

It is one of a family, and each works alone. capiops looks after the servers from outside.
What runs all the time inside a server, like containers and workflows, is the job of
[capivaraflow](https://github.com/capikit/capivaraflow).

The project is capiops, and the command that you type is `cops`.

### What you can do with it

- **Commands on many servers:** one line, on all of them or on a group, with the answer of each one apart.
- **Tasks:** steps in a file that say how things must be, for [packages, services, files, users, schedules and more](docs/builtin.md). `--check` shows what would change before anything does.
- **Real shell when you need it:** a `run` step is a normal script, with conditions, loops and values passed from one step to the next. [Modules of your own](docs/modules.md) can be in any language.
- **Passwords in a vault:** encrypted, and one master password opens the ones of [all your projects](docs/projects.md). A server [opens them by itself](docs/vault.md#on-a-server). The files have only their names, and the screen and the history show `***`.
- **A web interface:** the same things on a computer or on a phone, live, with a history of who ran what. On a server, other people can have [a user and a role](docs/users.md).
- **Schedules:** a server [runs a task by itself](docs/schedules.md), every night or whenever you say.
- **Backup in one file:** all your projects, encrypted, and [one command to bring them back](docs/backup.md).
- **An API:** everything above through REST, with keys for your programs.

![An execution: what was already right, and what changed on each server.](docs/images/execution.png)

*An execution: what was already right, and what changed on each server.*

![A task, with its steps and where it runs. It can be written here or in a file.](docs/images/task.png)

*A task, with its steps and where it runs. It can be written here or in a file.*

### Install

You need Linux with `ssh`. This puts one program in `~/.local/bin`, and nothing else:

```bash
curl -fsSL https://raw.githubusercontent.com/capikit/capiops/main/deploy/install.sh | sh
```

It takes only releases that were signed. To go to a new version, run `cops update`. To remove it, run the line above with `| sh -s -- --uninstall`: your projects stay.

To build it yourself, use [Go](https://go.dev) 1.27 and [Bun](https://bun.sh) 1.5 or newer:

```bash
git clone https://github.com/capikit/capiops.git
cd capiops
make build
sh deploy/install.sh --binary dist/cops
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

The commands are the same in both. Start on your computer, as below: it needs no login, no user and no service. The rest of this page is about it. When you need the other one, read [On a server](docs/server.md).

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

There are tasks ready to copy in the [templates](docs/tasks.md#start-from-a-template) and in the [recipes](docs/recipes.md). Something went wrong? See [Troubleshooting](docs/troubleshooting.md).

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
| See what has run, or is running | `cops execution list` |
| Follow or review an execution | `cops execution show 12` (without a number, the last one) |
| Stop an execution | `Ctrl+C`, or `cops execution stop 12` from another terminal |
| Start a task in my editor | `cops task create site` |
| Start it from a ready one | `cops template list` and `cops task create shop --from nginx` |
| See where everything is | `cops status` |
| Create a project, or see all | `cops init shop` and `cops project list` |
| Change to another project | Go into its directory, or `--project shop` in any command |
| Use the capiops of [a server](docs/server.md) | `cops login 192.0.2.10:7070` |
| Add a host | `cops host create web1 192.0.2.10 --user root` |
| Change a task, or the hosts | `cops task edit site` and `cops host edit` |
| See the options of a module | `cops module show copy` |
| Save a password | `cops vault set db_password` |
| List hosts and tasks | `cops host list` and `cops task list` |
| Look for mistakes in the files | `cops lint` |
| Save all projects in one file | `cops backup` |
| Use the browser | `cops ui` |
| Open the vault for a while | `cops vault open` |
| Connect an AI agent | `cops mcp`, that [the agent starts](docs/ai.md) |
| Change a setting | `cops config edit forks 20` |

The commands follow a single rule: **the part of the project and what to do with it**, like `cops task list`. The verbs repeat: `list`, `show`, `create`, `edit`, `delete`. What is about the whole project stands alone, like `run` and `lint`. The plural and `ls` work too: `hosts ls` is the same as `host list`.

You do not need to remember the names. Leave one out, like in `cops run`, and it shows a list to choose from. In a script it asks nothing, and the output is plain text. All of them have `--help`.

### In the browser

Do you prefer to click, or are you on your phone? The same things, with a screen, only for you and until you close it:

```bash
cops ui
```

On the phone, [point the camera at the QR code](docs/web.md#use-it-on-your-phone).

### How it is built

One Go program, with the web interface (SvelteKit) and the small program that it sends to each server inside it. That one runs from a temporary directory, talks over the SSH connection and is deleted at the end. The history and the passwords of a project are in a SQLite file inside of it, so a project is only a directory. [Internals](docs/internals.md) tells the rest.

### Documentation

1. [Projects](docs/projects.md): where they are, and the password that opens them.
2. [Hosts](docs/hosts.md): addresses, groups, keys and variables.
3. [Tasks](docs/tasks.md): the steps, the conditions and how to read the result.
4. [Built-in modules](docs/builtin.md): packages, services, files, users and the rest.
5. [Your own modules](docs/modules.md): in any language.
6. [Vault](docs/vault.md): passwords, without repeating them or leaving them in files.
7. [Web interface](docs/web.md): use it from the browser and the phone.
8. [Settings](docs/settings.md): the options and where they live.
9. [Backup](docs/backup.md): one encrypted file, and how to bring it back.
10. [Editor](docs/editor.md): errors and completion in Neovim and others.
11. [With an AI agent](docs/ai.md): it writes tasks and runs them, as you do.
12. [Recipes](docs/recipes.md): examples ready to copy.
13. [Troubleshooting](docs/troubleshooting.md): what each error means.
14. [Internals](docs/internals.md): how it works, the API and the code.

Only for a server:

1. [On a server](docs/server.md): install it, and use it from any terminal.
2. [Users](docs/users.md): who else can come in, and what each one can do.
3. [Schedules](docs/schedules.md): tasks that it runs by itself.
4. [With Docker](docs/docker.md): the server in a container.

### License

[Apache 2.0](LICENSE). To report a security problem, see [SECURITY.md](SECURITY.md).

---

<a name="português"></a>

## 🇧🇷 Português

**Cuide de vários servidores Linux por SSH, do seu próprio computador ou de um servidor para todo mundo: terminal, YAML, painel web e API.**

> As primeiras versões já saíram: o capiops funciona e é testado, e tudo ainda pode mudar antes da v1.

### Por que ele existe

Cuidar de alguns servidores costuma virar uma pasta de scripts, comandos guardados em uma
anotação e a memória do que foi feito em cada um. Funciona até um script rodar duas vezes,
ou até outra pessoa precisar fazer. As ferramentas feitas para isso resolvem, mas pedem uma
linguagem instalada em cada servidor e programação dentro de arquivos que deveriam ser
simples.

O capiops é um programa só, no seu computador. Você escreve como as coisas devem estar em
arquivos curtos, ou digita um comando, e ele faz isso em todos os servidores ao mesmo tempo,
pelo SSH que você já tem. Nada fica instalado neles. Rode de novo e ele muda só o que ainda
não está certo, e sempre diz o que mudou.

Ele faz parte de uma família, e cada um funciona sozinho. O capiops cuida dos servidores
por fora. O que roda o tempo todo dentro de um servidor, como containers e fluxos, é
trabalho do [capivaraflow](https://github.com/capikit/capivaraflow).

O projeto é o capiops, e o comando que você digita é `cops`.

### O que dá para fazer

- **Comandos em vários servidores:** uma linha, em todos ou em um grupo, com a resposta de cada um separada.
- **Tarefas:** passos em um arquivo que dizem como as coisas devem estar, para [pacotes, serviços, arquivos, usuários, agendamentos e mais](docs/builtin.md). O `--check` mostra o que mudaria antes de mudar.
- **Shell de verdade quando precisar:** um passo `run` é um script normal, com condições, repetições e valores que passam de um passo para outro. [Seus próprios módulos](docs/modules.md) podem ser em qualquer linguagem.
- **Senhas em um cofre:** cifradas, e uma senha mestra só abre as de [todos os seus projetos](docs/projects.md). Um servidor [as abre sozinho](docs/vault.md#on-a-server). Os arquivos têm só os nomes delas, e a tela e o histórico mostram `***`.
- **Um painel web:** as mesmas coisas no computador ou no celular, ao vivo, com o histórico de quem rodou o quê. Em um servidor, outras pessoas podem ter [um usuário e um papel](docs/users.md).
- **Agendamentos:** um servidor [roda uma tarefa sozinho](docs/schedules.md), toda noite ou quando você disser.
- **Backup em um arquivo:** todos os seus projetos, cifrados, e [um comando para trazer de volta](docs/backup.md).
- **Uma API:** tudo isso por REST, com chaves para os seus programas.

![Uma execução: o que já estava certo e o que mudou em cada servidor.](docs/images/execution.png)

*Uma execução: o que já estava certo e o que mudou em cada servidor.*

![Uma tarefa, com os passos e onde ela roda. Dá para escrever aqui ou em um arquivo.](docs/images/task.png)

*Uma tarefa, com os passos e onde ela roda. Dá para escrever aqui ou em um arquivo.*

### Instalação

Você precisa de Linux com `ssh`. Isto coloca um programa em `~/.local/bin`, e mais nada:

```bash
curl -fsSL https://raw.githubusercontent.com/capikit/capiops/main/deploy/install.sh | sh
```

Ele só aceita versões assinadas. Para ir para uma versão nova, rode `cops update`. Para remover, rode a linha acima com `| sh -s -- --uninstall`: os seus projetos ficam.

Para compilar você mesmo, use [Go](https://go.dev) 1.27 e [Bun](https://bun.sh) 1.5 ou mais novos:

```bash
git clone https://github.com/capikit/capiops.git
cd capiops
make build
sh deploy/install.sh --binary dist/cops
```

Para o Tab completar comandos, servidores e tarefas, coloque isto no fim do `~/.zshrc` (para bash e fish, veja `cops completion`):

```bash
source <(cops completion zsh)
```

### Dois jeitos de usar

| | No seu computador | Em um servidor |
|---|---|---|
| Para | Cuidar dos servidores sozinho | Mais pessoas, mais computadores, ou algo sempre ligado |
| Para começar | `cops init shop` | `sudo cops server install` lá, e `cops login` aqui |
| Onde fica tudo | Na pasta do projeto | No servidor, e nada no seu computador |

Os comandos são os mesmos nos dois. Comece no seu computador, como abaixo: não precisa de login, de usuário nem de serviço. O resto desta página é sobre ele. Quando precisar do outro, leia [Em um servidor](docs/server.md).

### Os primeiros cinco minutos

**1. Abra no navegador.** Ele abre sozinho:

```bash
cops ui
```

Ele pede três coisas, uma de cada vez: uma **senha mestra**, que protege as outras (ele dá uma forte, para guardar em um gerenciador de senhas), um nome para o seu primeiro **projeto**, e o seu primeiro **servidor**, por um formulário. Ele mostra quem é o servidor, testa, e está pronto.

**2. Ou faça o mesmo no terminal:**

```bash
cops init shop
cd shop
cops host create web1 192.0.2.10 --user root --group web
```

Use também `--ask-password` se você entra com senha, e não com uma chave SSH. Um projeto é uma pasta, e os comandos valem para aquele em que você está. Os servidores ficam no `hosts.yaml` dele, que você também pode escrever à mão.

**3. Teste um comando que só olha:**

```bash
cops exec all -- uptime
```

**4. Escreva uma tarefa.** Esta precisa de um arquivo seu, `files/site.conf`, na pasta do projeto:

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

**5. Veja o que mudaria** e depois aplique:

```bash
cops run site --check
```

```bash
cops run site
```

Há tarefas prontas para copiar nos [modelos](docs/tasks.md#start-from-a-template) e nas [receitas](docs/recipes.md). Algo deu errado? Veja [Troubleshooting](docs/troubleshooting.md).

### Os comandos

| Eu quero | Comando |
|---|---|
| Rodar um comando agora | `cops exec web -- df -h` |
| Entrar em um servidor | `cops ssh web1` |
| Ver o que uma tarefa mudaria | `cops run site --check` |
| Aplicar uma tarefa | `cops run site` |
| Aplicar só em alguns servidores | `cops run site --on web1,web2` |
| Ver a saída de cada passo | `cops run site -v` |
| Ver o que é feito por trás de cada passo | `cops run site -vv` |
| Ver o que rodou, ou está rodando | `cops execution list` |
| Acompanhar ou rever uma execução | `cops execution show 12` (sem número, a última) |
| Parar uma execução | `Ctrl+C`, ou `cops execution stop 12` em outro terminal |
| Começar uma tarefa no meu editor | `cops task create site` |
| Começar de uma pronta | `cops template list` e `cops task create shop --from nginx` |
| Ver onde está cada coisa | `cops status` |
| Criar um projeto, ou ver todos | `cops init shop` e `cops project list` |
| Mudar de projeto | Entre na pasta dele, ou use `--project shop` em qualquer comando |
| Usar o capiops de [um servidor](docs/server.md) | `cops login 192.0.2.10:7070` |
| Adicionar um servidor | `cops host create web1 192.0.2.10 --user root` |
| Mudar uma tarefa, ou os servidores | `cops task edit site` e `cops host edit` |
| Ver as opções de um módulo | `cops module show copy` |
| Guardar uma senha | `cops vault set db_password` |
| Listar servidores e tarefas | `cops host list` e `cops task list` |
| Procurar erros nos arquivos | `cops lint` |
| Guardar todos os projetos em um arquivo | `cops backup` |
| Usar o navegador | `cops ui` |
| Abrir o cofre por um tempo | `cops vault open` |
| Conectar um agente de IA | `cops mcp`, que [o agente abre](docs/ai.md) |
| Mudar uma configuração | `cops config edit forks 20` |

Os comandos seguem uma regra só: **a parte do projeto e o que fazer com ela**, como `cops task list`. Os verbos se repetem: `list`, `show`, `create`, `edit`, `delete`. O que é do projeto inteiro fica sozinho, como `run` e `lint`. O plural e o `ls` também funcionam: `hosts ls` é o mesmo que `host list`.

Você não precisa decorar os nomes. Deixe um de fora, como em `cops run`, e ele mostra uma lista para escolher. Em um script ele não pergunta nada, e a saída é texto simples. Todos têm `--help`.

### No navegador

Prefere clicar, ou está no celular? As mesmas coisas, com uma tela, só para você e até você fechar:

```bash
cops ui
```

No celular, [aponte a câmera para o QR code](docs/web.md#use-it-on-your-phone).

### Como é feito

Um programa em Go, com o painel web (SvelteKit) e o pequeno programa que ele envia a cada servidor dentro dele. Esse roda de uma pasta temporária, conversa pela conexão SSH e é apagado no final. O histórico e as senhas de um projeto ficam em um arquivo SQLite dentro dele, então um projeto é só uma pasta. [Internals](docs/internals.md) conta o resto.

### Documentação

Os guias estão em inglês.

1. [Projetos](docs/projects.md): onde ficam, e a senha que os abre.
2. [Servidores](docs/hosts.md): endereços, grupos, chaves e variáveis.
3. [Tarefas](docs/tasks.md): os passos, as condições e como ler o resultado.
4. [Módulos prontos](docs/builtin.md): pacotes, serviços, arquivos, usuários e o resto.
5. [Seus módulos](docs/modules.md): em qualquer linguagem.
6. [Cofre](docs/vault.md): senhas, sem repetir e sem deixar em arquivos.
7. [Painel web](docs/web.md): usar pelo navegador e pelo celular.
8. [Configurações](docs/settings.md): as opções e onde elas ficam.
9. [Backup](docs/backup.md): um arquivo cifrado, e como trazer de volta.
10. [Editor](docs/editor.md): erros e sugestões no Neovim e em outros.
11. [Com um agente de IA](docs/ai.md): ele escreve e executa tarefas, como você.
12. [Receitas](docs/recipes.md): exemplos prontos para copiar.
13. [Problemas](docs/troubleshooting.md): o que cada erro quer dizer.
14. [Por dentro](docs/internals.md): como funciona, a API e o código.

Só para um servidor:

1. [Em um servidor](docs/server.md): instalar, e usar de qualquer terminal.
2. [Usuários](docs/users.md): quem mais pode entrar, e o que cada um pode fazer.
3. [Agendamentos](docs/schedules.md): tarefas que ele roda sozinho.
4. [Com Docker](docs/docker.md): o servidor em um contêiner.

### Licença

[Apache 2.0](LICENSE). Para avisar sobre um problema de segurança, veja [SECURITY.md](SECURITY.md).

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
tienes. Nada queda instalado en ellos. Ejecútalo otra vez y cambia solo lo que aún no está
bien, y siempre dice qué cambió.

Es parte de una familia, y cada uno funciona solo. capiops cuida de los servidores desde
fuera. Lo que está siempre en marcha dentro de un servidor, como contenedores y flujos, es
trabajo de [capivaraflow](https://github.com/capikit/capivaraflow).

El proyecto es capiops, y el comando que escribes es `cops`.

### Qué puedes hacer

- **Comandos en muchos servidores:** una línea, en todos o en un grupo, con la respuesta de cada uno por separado.
- **Tareas:** pasos en un archivo que dicen cómo deben estar las cosas, para [paquetes, servicios, archivos, usuarios, horarios y más](docs/builtin.md). `--check` muestra qué cambiaría antes de cambiarlo.
- **Shell de verdad cuando haga falta:** un paso `run` es un script normal, con condiciones, repeticiones y valores que pasan de un paso a otro. [Tus propios módulos](docs/modules.md) pueden estar en cualquier lenguaje.
- **Contraseñas en una caja fuerte:** cifradas, y una sola contraseña maestra abre las de [todos tus proyectos](docs/projects.md). Un servidor [las abre solo](docs/vault.md#on-a-server). Los archivos solo tienen sus nombres, y la pantalla y el historial muestran `***`.
- **Un panel web:** lo mismo en el ordenador o en el móvil, en vivo, con el historial de quién ejecutó qué. En un servidor, otras personas pueden tener [un usuario y un rol](docs/users.md).
- **Programación:** un servidor [ejecuta una tarea solo](docs/schedules.md), cada noche o cuando digas.
- **Copia de seguridad en un archivo:** todos tus proyectos, cifrados, y [un comando para recuperarlos](docs/backup.md).
- **Una API:** todo lo anterior por REST, con claves para tus programas.

![Una ejecución: lo que ya estaba bien y lo que cambió en cada servidor.](docs/images/execution.png)

*Una ejecución: lo que ya estaba bien y lo que cambió en cada servidor.*

![Una tarea, con sus pasos y dónde se ejecuta. Se puede escribir aquí o en un archivo.](docs/images/task.png)

*Una tarea, con sus pasos y dónde se ejecuta. Se puede escribir aquí o en un archivo.*

### Instalación

Necesitas Linux con `ssh`. Esto pone un programa en `~/.local/bin`, y nada más:

```bash
curl -fsSL https://raw.githubusercontent.com/capikit/capiops/main/deploy/install.sh | sh
```

Solo acepta versiones firmadas. Para pasar a una versión nueva, ejecuta `cops update`. Para quitarlo, ejecuta la línea de arriba con `| sh -s -- --uninstall`: tus proyectos se quedan.

Para compilarlo tú mismo, usa [Go](https://go.dev) 1.27 y [Bun](https://bun.sh) 1.5 o más nuevos:

```bash
git clone https://github.com/capikit/capiops.git
cd capiops
make build
sh deploy/install.sh --binary dist/cops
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

Los comandos son los mismos en las dos. Empieza en tu ordenador, como abajo: no necesita login, ni usuario, ni servicio. El resto de esta página trata de él. Cuando necesites la otra, lee [En un servidor](docs/server.md).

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

Hay tareas listas para copiar en las [plantillas](docs/tasks.md#start-from-a-template) y en las [recetas](docs/recipes.md). ¿Algo salió mal? Mira [Troubleshooting](docs/troubleshooting.md).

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
| Ver qué se ejecutó, o se está ejecutando | `cops execution list` |
| Seguir o revisar una ejecución | `cops execution show 12` (sin número, la última) |
| Parar una ejecución | `Ctrl+C`, o `cops execution stop 12` en otra terminal |
| Empezar una tarea en mi editor | `cops task create site` |
| Empezar desde una ya hecha | `cops template list` y `cops task create shop --from nginx` |
| Ver dónde está cada cosa | `cops status` |
| Crear un proyecto, o ver todos | `cops init shop` y `cops project list` |
| Cambiar de proyecto | Entra en su carpeta, o usa `--project shop` en cualquier comando |
| Usar el capiops de [un servidor](docs/server.md) | `cops login 192.0.2.10:7070` |
| Añadir un servidor | `cops host create web1 192.0.2.10 --user root` |
| Cambiar una tarea, o los servidores | `cops task edit site` y `cops host edit` |
| Ver las opciones de un módulo | `cops module show copy` |
| Guardar una contraseña | `cops vault set db_password` |
| Listar servidores y tareas | `cops host list` y `cops task list` |
| Buscar errores en los archivos | `cops lint` |
| Guardar todos los proyectos en un archivo | `cops backup` |
| Usar el navegador | `cops ui` |
| Abrir la caja fuerte por un tiempo | `cops vault open` |
| Conectar un agente de IA | `cops mcp`, que [el agente abre](docs/ai.md) |
| Cambiar un ajuste | `cops config edit forks 20` |

Los comandos siguen una sola regla: **la parte del proyecto y qué hacer con ella**, como `cops task list`. Los verbos se repiten: `list`, `show`, `create`, `edit`, `delete`. Lo que es de todo el proyecto va solo, como `run` y `lint`. El plural y `ls` también funcionan: `hosts ls` es lo mismo que `host list`.

No hace falta recordar los nombres. Deja uno fuera, como en `cops run`, y muestra una lista para elegir. En un script no pregunta nada, y la salida es texto simple. Todos tienen `--help`.

### En el navegador

¿Prefieres hacer clic, o estás en el móvil? Lo mismo, con una pantalla, solo para ti y hasta que lo cierres:

```bash
cops ui
```

En el móvil, [apunta la cámara al código QR](docs/web.md#use-it-on-your-phone).

### Cómo está hecho

Un programa en Go, con el panel web (SvelteKit) y el pequeño programa que envía a cada servidor dentro. Ese se ejecuta desde una carpeta temporal, habla por la conexión SSH y se borra al final. El historial y las contraseñas de un proyecto están en un archivo SQLite dentro de él, así que un proyecto es solo una carpeta. [Internals](docs/internals.md) cuenta el resto.

### Documentación

Las guías están en inglés.

1. [Proyectos](docs/projects.md): dónde están, y la contraseña que los abre.
2. [Servidores](docs/hosts.md): direcciones, grupos, claves y variables.
3. [Tareas](docs/tasks.md): los pasos, las condiciones y cómo leer el resultado.
4. [Módulos incluidos](docs/builtin.md): paquetes, servicios, archivos, usuarios y el resto.
5. [Tus módulos](docs/modules.md): en cualquier lenguaje.
6. [Caja fuerte](docs/vault.md): contraseñas, sin repetirlas ni dejarlas en archivos.
7. [Panel web](docs/web.md): úsalo desde el navegador y el móvil.
8. [Ajustes](docs/settings.md): las opciones y dónde están.
9. [Copia de seguridad](docs/backup.md): un archivo cifrado, y cómo recuperarlo.
10. [Editor](docs/editor.md): errores y sugerencias en Neovim y otros.
11. [Con un agente de IA](docs/ai.md): él escribe y ejecuta tareas, como tú.
12. [Recetas](docs/recipes.md): ejemplos listos para copiar.
13. [Problemas](docs/troubleshooting.md): qué significa cada error.
14. [Por dentro](docs/internals.md): cómo funciona, la API y el código.

Solo para un servidor:

1. [En un servidor](docs/server.md): instalarlo, y usarlo desde cualquier terminal.
2. [Usuarios](docs/users.md): quién más puede entrar, y qué puede hacer cada uno.
3. [Programación](docs/schedules.md): tareas que ejecuta solo.
4. [Con Docker](docs/docker.md): el servidor en un contenedor.

### Licencia

[Apache 2.0](LICENSE). Para avisar de un problema de seguridad, mira [SECURITY.md](SECURITY.md).
