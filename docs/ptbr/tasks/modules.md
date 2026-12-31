# Seus próprios módulos

Para usar os mesmos passos em várias tarefas, você não precisa de um módulo: [uma tarefa pode usar outra](tasks.md#uma-tarefa-dentro-de-outra).

Um módulo seu é um programa, em qualquer linguagem. Ele serve para quando é preciso pensar em algo antes de mudar o servidor, e os [que já vêm prontos](builtin.md) não bastam. É uma pasta em `modules/`, com um `module.yaml` e o programa. Este garante que um arquivo tenha uma linha:

```yaml
# modules/setting/module.yaml
module: setting
description: Makes sure that a file has a setting
params:
  file: { required: true }
  line: { required: true }
run: setting.sh
check: true
```

```bash
#!/bin/bash
# modules/setting/setting.sh
answer() { echo "{\"jsonrpc\":\"2.0\",\"id\":1,\"result\":{\"changed\":$1,\"message\":\"$2\"}}"; }

if grep -qxF -- "$line" "$file" 2>/dev/null; then
  answer false "already there"
  exit
fi
if ! grep -q '"check":true'; then
  echo "$line" >> "$file" || exit
fi
answer true "new line"
```

```yaml
# tasks/example-setting.yaml
- name: example-setting
  hosts: web
  sudo: true
  steps:
    - name: name of the database
      module.setting:
        file: /etc/hosts
        line: "10.0.0.5 db"
```

Um passo o usa com `module.` e o nome da pasta: `module.setting:`. No `module.yaml` vai só o nome, sem `module.`. Pode até ser o nome de um [que já vem pronto](builtin.md): `module.file:` é o seu, e `file:` é o do capiops.

O programa roda **no servidor**. Ele some de lá quando termina, ou algum tempo depois quando é [compilado](module-spec.md#o-programa).

Este guia tem o que a maioria dos módulos precisa. [O protocolo](module-spec.md) tem cada detalhe, e como fazer um SDK para outra linguagem.

### O que ele recebe

- Cada parâmetro, como uma variável de ambiente (`$file`). As [variáveis do servidor](../projects/hosts.md#variáveis) também, e o que se [sabe sobre ele](tasks.md#sobre-o-servidor), com `_` no lugar do ponto: `$host_name`, `$host_os`. O que é da tarefa, como o `vars` dela e um `save_as`, precisa ser passado em um parâmetro: `file: ${{ path }}`.
- Uma linha no stdin, em [JSON-RPC](https://www.jsonrpc.org/specification):

```json
{"jsonrpc":"2.0","id":1,"method":"run","params":{"check":false,"params":{"file":"/etc/hosts","line":"10.0.0.5 db"}}}
```

Os valores dos parâmetros são texto. Uma lista ou um grupo chega como JSON.

### O que ele responde

Uma linha no stdout. `changed` diz se ele mudou algo; `message` aparece ao lado do passo:

```json
{"jsonrpc":"2.0","id":1,"result":{"changed":true,"message":"new line"}}
```

Se deu errado:

```json
{"jsonrpc":"2.0","id":1,"error":{"code":1,"message":"the file does not exist"}}
```

Tudo o que não é uma mensagem como essas vira a saída do passo, então use `echo` e `print` à vontade. Um código de saída diferente de zero também é uma falha.

### `--check`

Sem `check: true` no `module.yaml`, o programa nem roda com `--check`. Só escreva `check: true` se ele olha o `check` que recebe e, quando é `true`, **não muda nada**.

### O tipo de cada opção

Em `params`, cada opção pode dizer mais, e o capiops recusa o que está errado antes de rodar qualquer coisa. O editor e a interface web também a oferecem.

| Na opção | O que faz |
|---|---|
| `description` | Para que serve |
| `required: true` | Quem usa o módulo precisa informar |
| `default` | O valor quando nada é informado |
| `type` | `text`, que é o normal, `number`, `bool` (`true` ou `false`), `size` (como `4GB`), `list` ou `map` |
| `values` | Os únicos que ela aceita, como `[present, absent]` |

O programa continua recebendo texto: `4GB` chega como `4GB`.

### Devolver algo

Um módulo pode dar valores para os próximos passos, com [`save_as`](tasks.md#save_as). No `module.yaml`, `returns` tem o nome de cada um e o que ele é. Na resposta, eles vão em `data`:

```json
{"jsonrpc":"2.0","id":1,"result":{"changed":true,"message":"wrote index","data":{"path":"/srv/site/index.html"}}}
```

Com `save_as: page`, os próximos passos têm `${{ saved.page.path }}`. Um valor também pode ser um número, uma lista ou um grupo. Com `--check`, o que o módulo mudaria ainda não é conhecido, e os passos que precisam disso avisam.

### Dizer o que está fazendo

Para algo que demora, escreva uma linha como esta antes da resposta, quantas vezes quiser. Quem está acompanhando a vê ao lado do passo, e ela não fica guardada. O `percent` é opcional:

```json
{"jsonrpc":"2.0","method":"progress","params":{"message":"downloading","percent":40}}
```

### Partes

Um módulo pode cuidar de mais de uma coisa, com um programa só. Cada coisa é uma parte, em `parts`, e um passo a usa com `module.`, o módulo e a parte: `module.site.page:`. Os `params` de fora das partes valem para todas. Este é para um site de arquivos simples:

```yaml
# modules/site/module.yaml
module: site
description: Looks after a site of plain files
params:
  root: { default: /srv/site, description: Where the site is }
parts:
  folder:
    description: The folder of the site
    params:
      state: { values: [present, absent], default: present }
  page:
    description: One page
    params:
      name: { required: true }
      text: { required: true }
    returns:
      path: The file of the page
run: site.sh
check: true
```

```bash
#!/bin/bash
# modules/site/site.sh
answer() { echo "{\"jsonrpc\":\"2.0\",\"id\":1,\"result\":{\"changed\":$1,\"message\":\"$2\",\"data\":{\"path\":\"$3\"}}}"; }
change() { [ -n "$check" ] || "$@"; }
check=$(grep -o '"check":true')

case "$CAPIOPS_PART" in
folder)
  now=absent; [ -d "$root" ] && now=present
  [ "$now" = "$state" ] && { answer false "" "$root"; exit; }
  if [ "$state" = present ]; then change mkdir -p "$root" || exit; else change rmdir "$root" || exit; fi
  answer true "the folder is $state" "$root"
  ;;
page)
  file="$root/$name.html"
  [ "$(cat "$file" 2>/dev/null)" = "$text" ] && { answer false "" "$file"; exit; }
  write() { echo "$text" > "$file"; }
  change write || exit
  answer true "wrote $name" "$file"
  ;;
esac
```

```yaml
# tasks/example-site.yaml
- name: example-site
  hosts: web
  sudo: true
  steps:
    - name: the folder
      module.site.folder:
        state: present
    - name: first page
      module.site.page:
        name: index
        text: Hello
      save_as: page
    - name: where it is
      run: ls -l ${{ saved.page.path }}
```

- A parte chega em `$CAPIOPS_PART` e, no pedido, em `part`, ao lado do `check`.
- Só existe um nível: `module.site.page:`, e nada depois.
- Elas são instaladas, atualizadas e desativadas juntas, porque são um módulo só. `cops module show site` lista as partes, e `cops module show site.page` tem as opções de uma.
- A maioria dos módulos não precisa de partes. Sem `parts`, nada muda.

### Em Python

```python
#!/usr/bin/env python3
import json, sys

request = json.load(sys.stdin)
params = request["params"]["params"]

print("this shows up in the output of the step")
print(json.dumps({"jsonrpc": "2.0", "id": 1, "result": {"changed": False, "message": "all good"}}))
```

O servidor precisa ter Python. Muitos não têm: confira com `cops exec all -- python3 --version`.

### Em Go, Rust e outras linguagens compiladas

Elas não precisam de nada no servidor. Com `run: mine`, coloque um arquivo para cada tipo de processador: `mine-amd64` e `mine-arm64`. Em Go:

```bash
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o modules/x/mine-amd64 .
```

### De outras pastas

Para usar o mesmo módulo em muitos projetos, sem copiá-lo, `module_dirs` tem mais pastas, além de `modules/`:

```yaml
# config.yaml
module_dirs:
  - ~/shared/modules
```

Um passo os usa pelo nome, como os outros. Se um nome está em dois lugares, é um erro e o capiops diz onde estão. `cops module disable` vale só para este projeto, e `cops module delete` não os apaga, porque outro projeto pode estar usando.
