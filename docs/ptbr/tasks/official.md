# Módulos oficiais

Estes módulos são feitos e assinados pelo capiops, mas não vêm dentro do programa como os [módulos prontos](builtin.md). Você instala em cada projeto só os que precisar.

| Eu quero | Módulo |
|---|---|
| Abrir e fechar portas, com `ufw` ou `firewalld` | [firewall](#firewall) |
| Criar máquinas virtuais e as redes delas | [libvirt](#libvirt) |

Para instalar um, entre na pasta do projeto e rode:

```bash
cops module install firewall
```

Em um passo, o nome dele leva `module.` antes, como em `module.firewall:`. É igual para os [seus próprios módulos](modules.md).

## firewall

Use para escolher quais portas de um servidor ficam abertas. Funciona com o firewall que o servidor já tem: o `ufw`, do Debian e do Ubuntu, ou o `firewalld`, do Rocky e de outros parecidos. A tarefa precisa de `sudo: true`.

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

| Opção | O que é |
|---|---|
| `port` | Uma porta, um intervalo como `8000-8010` ou uma lista |
| `state` | `open` (aberta) ou `closed` (fechada). Obrigatória com `port` |
| `protocol` | `tcp` ou `udp`. Sem esta opção, é `tcp` |
| `from` | Abre a porta só para este endereço ou rede. Sem esta opção, fica aberta para todos |
| `enabled` | `true` liga o firewall, agora e toda vez que o servidor iniciar |

**Você não fica trancado do lado de fora.** Antes de ligar o firewall, o módulo abre a porta que o SSH usa. Ele olha a porta da sua conexão, a configuração do `sshd` e as portas em que o systemd escuta pelo SSH, e se recusa a fechar qualquer uma delas. Se não encontra a porta do SSH, ou se uma regra que já existe poderia fechar essa porta, não muda nada e diz o motivo.

- Se o servidor não tem um programa de firewall, o passo falha. Instale um antes, com um passo [package](builtin.md#package).
- Sem `enabled: true`, as portas são configuradas, mas um firewall desligado continua desligado. O passo avisa quando isso acontece.
- Para fechar uma porta que foi aberta com `from`, use o mesmo `from`. Se outra regra também abre essa porta, o passo não muda nada e diz qual é a regra.
- Com o `firewalld`, as mudanças são feitas na zona padrão.
- As portas que o Docker publica não passam pelo `ufw`, então este módulo não consegue fechar essas portas. Feche no Docker.

## libvirt

Use para criar máquinas virtuais, e as redes em que elas ficam, em um computador Linux que tem o [libvirt](https://libvirt.org). Pode ser o seu próprio computador, com [`hosts: here`](tasks.md#a-tarefa-inteira), ou um dos seus servidores.

Antes de começar, esse computador precisa de:

- O programa `virsh`, e um usuário do grupo `libvirt`. Sem esse grupo, use `sudo: true`.
- Uma imagem de nuvem, que é um disco com o sistema já instalado. Serve a de qualquer sistema que tenha cloud-init, como as do [Ubuntu](https://cloud-images.ubuntu.com). Coloque o arquivo em um pool do libvirt, que é uma pasta onde ele guarda discos. A imagem tem que ser para o processador do computador, amd64 ou arm64.

Esta tarefa cria uma rede e uma máquina, espera o SSH responder e adiciona a máquina aos servidores do projeto:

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

Depois de `cops run lab-create`, você já pode usar a máquina como qualquer outro servidor. Quem faz isso é o passo [host](builtin.md#host), que também funciona com máquinas criadas de qualquer outro jeito:

```bash
cops exec k3s-01 -- uptime
```

Quando você não precisar mais da máquina, esta outra tarefa apaga tudo:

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

O módulo tem duas partes, uma para as redes e outra para as máquinas. As duas também aceitam a opção `uri`, para quando você usa um libvirt que não é o do sistema.

### module.libvirt.network

Uma rede para as máquinas, que sai para a internet pelo computador onde elas estão.

| Opção | O que é |
|---|---|
| `name` | O nome da rede. Obrigatória |
| `cidr` | Os endereços da rede, como `192.168.150.0/24`. O primeiro é do próprio computador. Obrigatória para criar a rede |
| `mode` | `nat`, com internet, ou `isolated`, sem internet. Sem esta opção, uma rede nova é `nat` |
| `state` | `present` (existe) ou `absent` (não existe). Sem esta opção, é `present` |

Esta rede não distribui endereços para as máquinas, então cada uma precisa dizer o seu `ip`.

Com `save_as`, você recebe `name`, `cidr` e `gateway`, que é o endereço do computador nesta rede.

### module.libvirt.vm

Uma máquina virtual, com o disco dela.

| Opção | O que é |
|---|---|
| `name` | O nome da máquina, que também é o hostname dela. Obrigatória |
| `image` | A imagem de nuvem: o nome dela no pool, ou o caminho. A imagem só é lida, então muitas máquinas podem usar a mesma. Obrigatória para criar a máquina |
| `ssh_key` | A chave pública que entra na máquina: um arquivo, o texto da chave ou uma lista. Obrigatória para criar a máquina |
| `network` | A rede em que a máquina fica. Sem esta opção, uma máquina nova fica na `default` |
| `ip` | O endereço da máquina, sempre o mesmo. Sem esta opção, a rede precisa dar um, como a `default` faz |
| `cpus`, `memory`, `disk` | O tamanho da máquina. Sem elas, uma máquina nova tem 2 processadores, `2GB` de memória e `10GB` de disco |
| `state` | `running` (ligada), `stopped` (desligada) ou `absent` (não existe). Sem esta opção, é `running` |
| `autostart` | `true` liga a máquina junto com o computador |
| `rebuild` | `true` permite apagar a máquina e criar de novo, quando uma mudança precisa disso. Leia abaixo antes de usar |
| `pool` | O pool em que fica o disco. Sem esta opção, é o `default` |

Com `save_as`, você recebe `name`, `ip` e `id`.

**Mudar uma máquina.** Você pode mudar `cpus` e `memory` quando quiser, e a máquina reinicia para isso. Se ela não desligar quando for pedido, nada muda, porque a máquina nunca é desligada à força. O `disk` pode crescer com a máquina ligada.

**Mudanças que apagam tudo.** Outra `image`, `network`, `ip`, `ssh_key` ou `pool`, ou um `disk` menor, precisa de um disco novo. O passo falha, a não ser que tenha `rebuild: true`. Nesse caso, a máquina é criada de novo e **tudo o que estava nela se perde**. Depois disso, tire o `rebuild` da tarefa.

**Apagar uma máquina.** Se você só tirar o passo da tarefa, a máquina continua lá. Para apagar a máquina e o disco dela, use `state: absent`.

O módulo coloca uma marca em cada máquina e em cada rede que cria, e nunca muda nem apaga uma que não tenha essa marca: o passo falha e avisa. Se algo der errado durante a criação de uma máquina, o que já tinha sido feito é apagado.

## Instalar, atualizar e apagar

| Eu quero | Comando |
|---|---|
| Ver todos os módulos: prontos, oficiais e meus | `cops module list` |
| Ver só os que estão aqui | `cops module list --installed` |
| Ver só os oficiais que ainda posso instalar | `cops module list --available` |
| Ver as opções de um | `cops module show module.firewall` |
| Instalar um | `cops module install firewall` |
| Instalar uma versão dele | `cops module install firewall@1.0.0` |
| Instalar os que este projeto usa, depois de clonar | `cops module install` |
| Atualizar todos | `cops module update` |
| Atualizar só um | `cops module update firewall` |
| Impedir que as tarefas usem um | `cops module disable firewall` |
| Deixar as tarefas usarem de novo | `cops module enable firewall` |
| Apagar um do projeto | `cops module delete firewall` |

Você pode fazer tudo isso também na página **Modules** (módulos) do [painel web](../interfaces/web.md). Em um servidor do capiops, só um administrador do projeto pode mudar os módulos, e a [auditoria](../server/audit.md) mostra quem mudou.

Um módulo instalado fica na pasta `modules/` do projeto. Nada é baixado quando uma tarefa roda, e a versão só muda quando você pede. Se você mudou os arquivos de um módulo, a atualização deixa tudo como está e diz como continuar.

Quando um módulo está desativado, a tarefa que usa esse módulo não roda nada. O mesmo acontece com um agendamento, e com uma tarefa que chama essa outra. Você também pode desativar os seus próprios módulos.

## modules.yaml

O capiops escreve este arquivo na pasta do projeto. Ele tem a versão exata de cada módulo e o SHA-256 dos arquivos:

```yaml
modules:
  firewall:
    version: 1.0.0
    official: true
    sha256: 6b1f0c5d9e2a47b8c3d4e5f60718293a4b5c6d7e8f90a1b2c3d4e5f60718293a
```

Guarde este arquivo no Git. Já para a pasta do módulo, `modules/firewall/`, você pode escolher:

- **Guardar no Git também.** Quem clona o projeto já pode usar o módulo, sem internet, mas cada versão nova soma alguns MB ao repositório. É o que acontece se você não fizer nada.
- **Deixar de fora**, com a linha `modules/firewall/` no `.gitignore`. Aí quem clona o projeto, ou um CI, precisa rodar `cops module install`. Esse comando traz exatamente as mesmas versões e confere com o `modules.yaml`. Sem isso, a execução para e pede que você use esse comando.

Os seus próprios módulos devem ficar sempre no Git, porque ninguém mais tem uma cópia deles.

## Sem internet

Em um computador com internet, baixe o `capiops-modules.tar.gz` na [página dos módulos](https://github.com/capikit/capiops/releases/tag/modules). Ele tem a última versão de todos os módulos oficiais e a lista assinada deles. Depois, leve o arquivo para o outro computador e use com `--from`:

```bash
cops module install firewall --from capiops-modules.tar.gz
cops module update --from capiops-modules.tar.gz
```

## Um módulo que não é oficial

Se alguém passou para você um módulo em `.tar.gz` ou `.zip`, instale a partir do arquivo:

```bash
cops module install ./mine.zip
```

Ninguém assinou esse módulo, então o capiops primeiro mostra o que há dentro: os arquivos, os tamanhos e o programa que roda nos servidores. Só depois pergunta se você quer instalar.

Diga sim só se você sabe quem fez o módulo, porque com `sudo: true` esse programa pode fazer qualquer coisa nos seus servidores. Em um script, `--yes` responde à pergunta.

## Quem assina

Você não precisa fazer nada a respeito disso: o capiops confere os módulos oficiais sozinho. Funciona assim.

O GitHub compila os módulos a partir do código, que é público. O dono do capiops compila os mesmos arquivos, compara e assina uma lista com o SHA-256 de cada um. A chave pública que confere essa assinatura está dentro do programa, e nenhuma configuração muda a chave nem o endereço da lista.

O capiops recusa:

- uma lista com outra assinatura, ou mais antiga do que a última que ele viu;
- um arquivo que não é o da lista;
- um módulo que precisa de um capiops mais novo.

Se um defeito sério é encontrado em uma versão, a lista avisa. A partir daí ninguém mais consegue instalar essa versão, e o `cops module list` avisa quem já tem. Nada é desligado sozinho.

## Fazer um módulo oficial

Esta parte é para quem quer contribuir com o capiops. Qualquer pessoa pode propor um módulo, com um pull request no [repositório](https://github.com/capikit/capiops). Ele tem que ser pequeno e escrito em Go. Envie só o código, porque quem compila é o GitHub.

| Em `modules/NAME/` | O que tem |
|---|---|
| `module.yaml` | O mesmo que nos [seus próprios módulos](modules.md), com `version`, `description`, `check: true` e uma descrição para cada opção. `run` é o nome do módulo |
| `main.go` e outros | As regras do módulo. Eles só podem usar o `pkg/sdk`, que faz o resto, e a biblioteca padrão |
| Arquivos que terminam em `_test.go` | Os testes do módulo |

Este é um módulo inteiro, que cria um arquivo vazio:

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

Tudo o que muda o servidor vai dentro de `Change`. Com `--check`, o que está ali é só anunciado, e não é feito.

### Quando algo existe ou não

Um usuário, uma rede ou uma página de um site existe ou não existe. Para coisas assim, use o `Keep`. Você diz como encontrar, criar, mudar e apagar a coisa, e o `Keep` olha como ela está agora, faz só o que falta e diz o que estava diferente:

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

Nas opções do exemplo, `fixed` marca o que não pode mudar enquanto a coisa existe. Mudar isso é um erro, a não ser que o passo permita fazer tudo de novo, com `Rebuild`. Existe também o `grows`, para um número que pode subir e nunca descer, como o tamanho de um disco.

Nada fica guardado entre duas execuções, então o `Find` olha o servidor toda vez. O pacote também tem o `Return`, que entrega valores ao `save_as`, e o `Progress`, para dizer o que está acontecendo quando algo demora.

O pacote `pkg/sdk` é só um jeito mais curto de escrever [o que qualquer módulo pode fazer](modules.md), em qualquer linguagem. Você também pode usar o pacote em um módulo seu, em outro repositório. O capiops não tem nenhuma regra especial para um módulo oficial, e nem sabe qual é oficial na hora de rodar.

### Enviar o seu módulo

1. Escreva o módulo, e uma parte sobre ele nesta página, nas três línguas.
2. Experimente com `make try-modules`. Ele compila um capiops que enxerga os módulos da sua cópia, só no seu computador.
3. Rode `make check-modules`. Cada módulo que mudou precisa de uma versão nova no `module.yaml`, mesmo que a mudança tenha sido no `pkg/sdk` ou na versão do Go. Para subir a versão de todos eles, use `make raise-modules`.
4. Depois do merge, o GitHub compila o módulo, e o dono do capiops assina com `make sign-modules`.

Se uma versão tem um defeito sério, ela vai em `modules/defects.yaml`, como `NAME: { 1.0.0: the reason }`.
