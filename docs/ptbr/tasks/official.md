# Módulos oficiais

Eles são feitos e assinados pelo capiops, como os [que já vêm prontos](builtin.md), mas não ficam dentro do programa. Você instala no projeto só os que precisar:

```bash
cops module list
cops module install firewall
```

Um passo os escreve com `module.` antes do nome, como em `module.firewall:`, igual aos [seus](modules.md).

| Eu quero | Comando |
|---|---|
| Ver todos os módulos: prontos, oficiais e meus | `cops module list` |
| Só os que estão aqui | `cops module list --installed` |
| Só os oficiais que ainda posso instalar | `cops module list --available` |
| Ver as opções de um | `cops module show module.firewall` |
| Instalar um, ou uma versão dele | `cops module install firewall` ou `cops module install firewall@1.0.0` |
| Trazer os que este projeto usa | `cops module install` |
| Atualizar todos, ou só um | `cops module update` ou `cops module update firewall` |
| Não deixar nenhuma tarefa usar um, e desfazer isso | `cops module disable firewall` e `cops module enable firewall` |
| Apagar um do projeto | `cops module delete firewall` |

Tudo isso também está na página **Modules** do [painel web](../interfaces/web.md). Em um servidor do capiops, só um administrador do projeto os muda, e a [auditoria](../server/audit.md) mostra quem fez.

Um módulo instalado fica em `modules/`, junto com o projeto. Para rodar uma tarefa nada é baixado, e a versão só muda quando você pede. Se você mudou os arquivos de um, a atualização o deixa como está e diz como continuar.

Com um módulo desativado, a tarefa que o usa para antes de executar qualquer coisa. O mesmo vale para uma tarefa que chama aquela, e para um agendamento. Funciona também com os seus próprios módulos.

## modules.yaml

O capiops escreve este arquivo, na pasta do projeto, com a versão exata de cada módulo e o SHA-256 dos arquivos dele:

```yaml
modules:
  firewall:
    version: 1.0.0
    official: true
    sha256: 6b1f0c5d9e2a47b8c3d4e5f60718293a4b5c6d7e8f90a1b2c3d4e5f60718293a
```

Guarde-o no Git. E a pasta `modules/firewall/`? Há dois jeitos, e o capiops não escolhe por você:

- **Guardar no Git também**, que é o que acontece se você não fizer nada. Quem clona o projeto já pode usar, sem internet. Cada versão soma alguns MB ao repositório.
- **Deixar de fora**, com a linha `modules/firewall/` no `.gitignore`. Então quem clona o projeto, ou um CI, roda `cops module install`, que traz exatamente as mesmas versões e as confere com o `modules.yaml`. Sem isso, a execução para e diz este comando.

Nunca deixe de fora os seus próprios módulos: mais ninguém os tem.

## Quem assina

O GitHub os compila a partir do código, que é público. O dono do capiops compila os mesmos arquivos, compara e assina uma lista com o SHA-256 de cada um. O programa tem a chave pública dentro dele, e nada muda essa chave nem o endereço.

O capiops recusa uma lista com outra assinatura, uma mais antiga do que a última que ele viu, um arquivo que não é o da lista, e um módulo que precisa de um capiops mais novo.

Se um defeito sério é encontrado em uma versão, a lista diz: ninguém mais a instala, e `cops module list` avisa quem a tem. Nada é desligado sozinho.

## Sem internet

Em um computador que tenha, baixe `capiops-modules.tar.gz` na [página dos módulos](https://github.com/capikit/capiops/releases/tag/modules). Ele tem a lista assinada e a última versão de todos:

```bash
cops module install firewall --from capiops-modules.tar.gz
cops module update --from capiops-modules.tar.gz
```

## Um módulo que não é oficial

Alguém deu a você um módulo em `.tar.gz` ou `.zip`:

```bash
cops module install ./mine.zip
```

Ninguém o assinou, então o capiops mostra o que há dentro antes de perguntar: os arquivos, os tamanhos e o programa que roda nos servidores. Com `sudo: true` esse programa pode fazer qualquer coisa lá. Instale só se você sabe quem o fez. Em um script, `--yes` responde à pergunta.

## firewall

Abre e fecha portas com o firewall do servidor: o `ufw`, do Debian e do Ubuntu, ou o `firewalld`, do Rocky e parecidos. Precisa de `sudo: true`.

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
| `port` | Uma, um intervalo como `8000-8010`, ou uma lista |
| `state` | `open` (aberta) ou `closed` (fechada). Obrigatória com `port` |
| `protocol` | `tcp`, que é o normal, ou `udp` |
| `from` | Só deste endereço ou rede. Sem ela, de qualquer lugar |
| `enabled` | `true` liga o firewall, agora e quando o servidor inicia |

**Você nunca fica trancado do lado de fora.** Antes de ligar o firewall, ele abre a porta onde o SSH está: a da sua conexão, as da configuração do `sshd` e as em que o systemd escuta por ele. Ele se recusa a fechar qualquer uma delas. Se não consegue achar essa porta, ou se uma regra que já existe poderia fechá-la, não muda nada e diz o motivo.

- Se o servidor não tem um programa de firewall, o passo falha e diz isso. Instale um antes, com um passo [`package`](builtin.md#package).
- Sem `enabled: true`, as portas são escritas, mas um firewall desligado continua desligado. O passo avisa.
- `closed` tira uma abertura. O que foi aberto com `from` se fecha com o mesmo `from`. Se outra regra também abre a porta, ele não muda nada e diz qual é.
- Com o `firewalld`, ele muda a zona padrão.
- As portas que o Docker publica não passam pelo `ufw`: feche-as no Docker.

## libvirt

Cria, muda e apaga máquinas virtuais e as redes delas em um computador Linux com [libvirt](https://libvirt.org). Com [`hosts: here`](tasks.md#a-tarefa-inteira), é no seu próprio computador. Com um servidor, é nele.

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

Depois de `cops run lab-create`, a máquina já é mais um servidor: `cops exec k3s-01 -- uptime`. Isso é o passo [`host`](builtin.md#host), que serve para uma máquina feita por qualquer coisa.

Precisa do `virsh`, e de um usuário do grupo `libvirt` ou de `sudo: true`. A imagem é uma imagem de nuvem de qualquer sistema que tenha cloud-init, como as do [Ubuntu](https://cloud-images.ubuntu.com), em um pool do libvirt. Ela só é lida, então muitas máquinas podem usar a mesma. Ela tem que ser do mesmo processador do computador, amd64 ou arm64.

**`module.libvirt.network`** é uma rede que sai para a internet por este computador:

| Opção | O que é |
|---|---|
| `name` | O nome. Obrigatória |
| `cidr` | Os endereços dela, como `192.168.150.0/24`. O primeiro é deste computador. Obrigatória para criar |
| `mode` | `nat`, que é o normal, ou `isolated`, sem internet |
| `state` | `present`, que é o normal, ou `absent` |

Devolve `name`, `cidr` e `gateway`. Ela não distribui endereços sozinha, então cada máquina diz o seu `ip`.

**`module.libvirt.vm`** é uma máquina, com o disco dela:

| Opção | O que é |
|---|---|
| `name` | O nome, que também é o hostname. Obrigatória |
| `image` | A imagem de nuvem: o nome de um volume do pool, ou um caminho. Obrigatória para criar |
| `ssh_key` | A chave pública que entra nela, como arquivo ou como texto, ou uma lista delas. Obrigatória para criar |
| `network` | A rede dela. Sem ela, uma nova fica na `default` |
| `ip` | O endereço dela, sempre o mesmo. Sem ela, a rede dá um, como a `default` faz |
| `cpus`, `memory`, `disk` | O tamanho dela. Sem elas, uma nova tem 2, `2GB` e `10GB` |
| `state` | `running` (ligada), que é o normal, `stopped` (desligada) ou `absent` (apagada) |
| `autostart` | `true` liga a máquina junto com o computador |
| `rebuild` | `true` permite apagar e criar de novo, quando uma mudança precisa disso |
| `pool` | O pool do disco dela. Sem ela, `default` |

Devolve `name`, `ip` e `id`. As duas partes também aceitam `uri`, para usar outro libvirt.

- **Só o que ele fez.** Cada máquina e cada rede tem uma marca. Uma sem a marca nunca é mudada nem apagada: o passo falha e diz isso.
- **Sem o passo, a máquina continua.** Para apagar, com o disco, use `state: absent`.
- `cpus` e `memory` podem mudar, e a máquina reinicia para isso. Se ela não desligar sozinha, nada muda: ela nunca é desligada à força. O `disk` pode crescer com ela ligada.
- Outra `image`, `network`, `ip` ou `ssh_key`, ou um `disk` menor, precisa de um disco novo. O passo falha, a não ser que tenha `rebuild: true`. Aí **tudo o que está na máquina se perde**. Tire essa opção depois.
- Se algo der errado durante a criação, o que já tinha sido feito é apagado.

## Fazer um módulo oficial

Qualquer pessoa pode propor um, em um pull request no [repositório](https://github.com/capikit/capiops). Ele é sempre em Go, e pequeno. Só o código vai para lá: quem compila é o GitHub.

| Em `modules/NAME/` | O que tem |
|---|---|
| `module.yaml` | Como nos [seus](modules.md), com `version`, `description`, `check: true` e uma descrição para cada opção. `run` é o nome do módulo |
| `main.go` e outros | As regras do módulo. O resto vem de `pkg/sdk`, e ele só usa isso e a biblioteca padrão |
| Arquivos que terminam em `_test.go` | Os testes dele |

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

Tudo o que muda o servidor vai dentro de `Change`: com `--check` isso só é dito, e não feito. Um módulo seu pode usar o mesmo pacote, no repositório dele.

Para algo que existe ou não, como um usuário, uma rede ou uma página, o `Keep` faz o resto: olha, compara, faz só o que falta e diz o que estava diferente. O módulo diz como achar, criar, mudar e apagar. Um número que pode aumentar e nunca diminuir, como o tamanho de um disco, é `grows`. O que é `fixed` vira um erro, a não ser que o passo permita refazer tudo, com `Rebuild`:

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

Nada fica guardado entre duas execuções: o que existe é olhado de novo a cada vez. Existem também o `Return`, para o `save_as`, e o `Progress`, para o que demora.

Tudo isso é só um jeito mais curto de escrever [o que qualquer módulo pode fazer](modules.md), em qualquer linguagem. O capiops não tem nenhuma regra sobre um módulo, e não sabe qual é oficial na hora de rodar.

1. Escreva o módulo, com uma parte sobre ele nesta página, nas três línguas.
2. Experimente com `make try-modules`: ele monta um capiops que vê os módulos da sua cópia, só no seu computador.
3. Rode `make check-modules`. O que mudou precisa de uma versão nova no `module.yaml`, também quando a mudança foi em `pkg/sdk` ou na versão do Go. `make raise-modules` sobe a versão de todos.
4. Depois do merge, o GitHub o compila, e o dono assina com `make sign-modules`. Uma versão com um defeito sério vai em `modules/defects.yaml`, como `NAME: { 1.0.0: the reason }`.
