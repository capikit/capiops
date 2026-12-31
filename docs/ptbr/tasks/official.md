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

1. Escreva o módulo, com uma parte sobre ele nesta página, nas três línguas.
2. Experimente com `make try-modules`: ele monta um capiops que vê os módulos da sua cópia, só no seu computador.
3. Rode `make check-modules`. O que mudou precisa de uma versão nova no `module.yaml`, também quando a mudança foi em `pkg/sdk` ou na versão do Go. `make raise-modules` sobe a versão de todos.
4. Depois do merge, o GitHub o compila, e o dono assina com `make sign-modules`. Uma versão com um defeito sério vai em `modules/defects.yaml`, como `NAME: { 1.0.0: the reason }`.
