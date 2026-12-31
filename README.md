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
pelo SSH que você já tem. Não precisa instalar nada neles. Rode de novo e ele muda só o que ainda
não está certo, e sempre diz o que mudou.

Ele faz parte de uma família, e cada um funciona sozinho. O capiops cuida dos servidores
por fora. O que roda o tempo todo dentro de um servidor, como containers e fluxos, é
trabalho do [capivaraflow](https://github.com/capikit/capivaraflow).

O projeto é o capiops, e o comando que você digita é `cops`.

### O que dá para fazer

- **Comandos em vários servidores:** uma linha, em todos ou em um grupo, com a resposta de cada um separada.
- **Tarefas:** passos em um arquivo que dizem como as coisas devem estar, para [pacotes, serviços, arquivos, usuários, agendamentos e mais](docs/ptbr/tasks/builtin.md). O `--check` mostra o que mudaria antes de mudar.
- **Shell de verdade quando precisar:** um passo `run` é um script normal, com condições, repetições e valores que passam de um passo para outro. [Seus próprios módulos](docs/ptbr/tasks/modules.md) podem ser em qualquer linguagem.
- **Senhas em um cofre:** cifradas, e uma senha mestra só abre as de [todos os seus projetos](docs/ptbr/projects/projects.md). Um servidor [as abre sozinho](docs/ptbr/projects/vault.md#em-um-servidor). Os arquivos têm só os nomes delas, e a tela e o histórico mostram `***`.
- **Um painel web:** as mesmas coisas no computador ou no celular, ao vivo, com o histórico de quem rodou o quê. Em um servidor, outras pessoas podem ter [um usuário e um papel](docs/ptbr/server/users.md).
- **Agendamentos:** um servidor [roda uma tarefa sozinho](docs/ptbr/server/schedules.md), toda noite ou quando você disser.
- **Aprovações:** o que mexe em produção pode [esperar outra pessoa aprovar](docs/ptbr/server/approvals.md), também quando é um agente de IA que pede.
- **Auditoria:** [quem mudou o quê, quando e de onde](docs/ptbr/server/audit.md), e qual versão de uma tarefa cada execução rodou.
- **Backup em um arquivo:** todos os seus projetos, cifrados, e [um comando para trazer de volta](docs/ptbr/projects/backup.md).
- **Uma API:** tudo isso por REST, com chaves para os seus programas.

![Uma execução: o que já estava certo e o que mudou em cada servidor.](docs/images/execution.png)

*Uma execução: o que já estava certo e o que mudou em cada servidor.*

![Uma tarefa, com os passos e onde ela roda. Dá para escrever aqui ou em um arquivo.](docs/images/task.png)

*Uma tarefa, com os passos e onde ela roda. Dá para escrever aqui ou em um arquivo.*

### Instalação

Você precisa de Linux com `ssh`. Isto coloca um programa em `~/.local/bin`, e mais nada:

```bash
curl -fsSL https://raw.githubusercontent.com/capikit/capiops/main/deploy/setup.sh | bash
```

Ele só aceita versões assinadas. Para ir para uma versão nova, rode `cops update`.

Para remover só o programa, e manter os seus projetos, senhas e configurações:

```bash
curl -fsSL https://raw.githubusercontent.com/capikit/capiops/main/deploy/setup.sh | bash -s -- --uninstall
```

Para não deixar nada do capiops neste computador, com o histórico, as senhas e as configurações. Ele mostra o que vai sair e pergunta antes, e pergunta de novo sobre as pastas dos seus projetos:

```bash
curl -fsSL https://raw.githubusercontent.com/capikit/capiops/main/deploy/setup.sh | bash -s -- --purge
```

Para compilar você mesmo, use [Go](https://go.dev) 1.27 e [Bun](https://bun.sh) 1.5 ou mais novos:

```bash
git clone https://github.com/capikit/capiops.git
cd capiops
make build
deploy/setup.sh --binary dist/cops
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

Os comandos são os mesmos nos dois. Comece no seu computador, como abaixo: não precisa de login, de usuário nem de serviço. O resto desta página é sobre ele. Quando precisar do outro, leia [Em um servidor](docs/ptbr/server/server.md).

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

Há tarefas prontas para copiar nos [modelos](docs/ptbr/tasks/tasks.md#começar-de-um-modelo) e nas [receitas](docs/ptbr/tasks/recipes.md). Algo deu errado? Veja [Problemas](docs/ptbr/troubleshooting.md).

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
| Rodar de novo só onde falhou | `cops run site --failed` |
| Ver o que rodou, ou está rodando | `cops execution list` |
| Acompanhar ou rever uma execução | `cops execution show 12` (sem número, a última) |
| Dar o que ele mostra a outro programa | `cops host list -o json` |
| Parar uma execução | `Ctrl+C`, ou `cops execution stop 12` em outro terminal |
| Começar uma tarefa no meu editor | `cops task create site` |
| Começar de uma pronta | `cops template list` e `cops task create shop --from nginx` |
| Ver onde está cada coisa | `cops status` |
| Criar um projeto, ou ver todos | `cops init shop` e `cops project list` |
| Mudar de projeto | Entre na pasta dele, ou use `--project shop` em qualquer comando |
| Usar o capiops de [um servidor](docs/ptbr/server/server.md) | `cops login 192.0.2.10:7070` |
| Adicionar um servidor | `cops host create web1 192.0.2.10 --user root` |
| Mudar uma tarefa, ou os servidores | `cops task edit site` e `cops host edit` |
| Ver as opções de um módulo | `cops module show copy` |
| Guardar uma senha | `cops vault set db_password` |
| Listar servidores e tarefas | `cops host list` e `cops task list` |
| Procurar erros nos arquivos | `cops lint` |
| Guardar todos os projetos em um arquivo | `cops backup` |
| Usar o navegador | `cops ui` |
| Abrir o cofre por um tempo | `cops vault open` |
| Conectar um agente de IA | `cops mcp`, que [o agente abre](docs/ptbr/interfaces/ai.md) |
| Mudar uma configuração | `cops config edit forks 20` |

Os comandos seguem uma regra só: **a parte do projeto e o que fazer com ela**, como `cops task list`. Os verbos se repetem: `list`, `show`, `create`, `edit`, `delete`. O que é do projeto inteiro fica sozinho, como `run` e `lint`. O plural e o `ls` também funcionam: `hosts ls` é o mesmo que `host list`.

Você não precisa decorar os nomes. Deixe um de fora, como em `cops run`, e ele mostra uma lista para escolher. Em um script ele não pergunta nada, e a saída é texto simples. Todos têm `--help`.

### No navegador

Prefere clicar, ou está no celular? As mesmas coisas, com uma tela, só para você e até você fechar:

```bash
cops ui
```

No celular, [aponte a câmera para o QR code](docs/ptbr/interfaces/web.md#usar-no-celular).

### Como é feito

Um programa em Go, com o painel web (SvelteKit) e o pequeno programa que ele envia a cada servidor dentro dele. Esse roda de uma pasta temporária e conversa pela conexão SSH. É um arquivo, e não um serviço: nada continua rodando lá depois. O histórico e as senhas de um projeto ficam em um arquivo SQLite dentro dele, então um projeto é só uma pasta. [Por dentro](docs/ptbr/internals.md) conta o resto.

### Documentação

**Projetos**

- [Projetos](docs/ptbr/projects/projects.md): onde ficam, e a senha que os abre.
- [Servidores](docs/ptbr/projects/hosts.md): endereços, grupos, chaves e variáveis.
- [Cofre](docs/ptbr/projects/vault.md): senhas, sem repetir e sem deixar em arquivos.
- [Configurações](docs/ptbr/projects/settings.md): as opções e onde elas ficam.
- [Backup](docs/ptbr/projects/backup.md): um arquivo cifrado, e como trazer de volta.

**Tarefas**

- [Tarefas](docs/ptbr/tasks/tasks.md): os passos, as condições e como ler o resultado.
- [Módulos prontos](docs/ptbr/tasks/builtin.md): pacotes, serviços, arquivos, usuários e o resto.
- [Módulos oficiais](docs/ptbr/tasks/official.md): o firewall e outros, que você só instala quando precisa.
- [Seus próprios módulos](docs/ptbr/tasks/modules.md): em qualquer linguagem.
- [O protocolo dos módulos](docs/ptbr/tasks/module-spec.md): cada detalhe, e como fazer um SDK para outra linguagem.
- [Receitas](docs/ptbr/tasks/recipes.md): exemplos prontos para copiar.

**Outros jeitos de usar**

- [Painel web](docs/ptbr/interfaces/web.md): pelo navegador e pelo celular.
- [Terminal](docs/ptbr/interfaces/terminal.md): escolha como os comandos escrevem, para você ou para outro programa.
- [Editor](docs/ptbr/interfaces/editor.md): erros e sugestões no Neovim e em outros.
- [Com um agente de IA](docs/ptbr/interfaces/ai.md): ele escreve e executa tarefas, como você.

**Em um servidor**

- [Em um servidor](docs/ptbr/server/server.md): instalar, e usar de qualquer terminal.
- [Usuários](docs/ptbr/server/users.md): quem mais pode entrar, e o que cada um pode fazer.
- [Agendamentos](docs/ptbr/server/schedules.md): tarefas que ele roda sozinho.
- [Aprovações](docs/ptbr/server/approvals.md): outra pessoa olha antes de rodar em produção.
- [Auditoria](docs/ptbr/server/audit.md): quem mudou o quê, quando e de onde.
- [Com Docker](docs/ptbr/server/docker.md): o servidor em um contêiner.

**Quando precisar**

- [Problemas](docs/ptbr/troubleshooting.md): o que cada erro quer dizer.
- [Por dentro](docs/ptbr/internals.md): como funciona, a API e o código.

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
