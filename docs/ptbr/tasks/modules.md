# Seus próprios módulos

Um módulo é o que um passo usa para fazer alguma coisa, como `file` ou `package`. Quando nenhum dos que existem faz o que você precisa, você pode escrever o seu, em qualquer linguagem.

Antes, veja se existe um caminho mais curto:

- Para repetir os mesmos passos em várias tarefas, [use uma tarefa dentro de outra](tasks.md#uma-tarefa-dentro-de-outra).
- Para algo comum, procure nos [módulos prontos](builtin.md) e nos [oficiais](official.md), que você instala quando precisa.

Um módulo seu vale a pena quando é preciso conferir ou decidir alguma coisa no servidor antes de mudá-lo.

## O seu primeiro módulo

Este módulo garante que um arquivo tenha uma certa linha. Um módulo é uma pasta em `modules/`, com dois arquivos.

**1. Descreva o módulo** no `module.yaml`: o nome, as opções e qual programa rodar.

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

**2. Escreva o programa.** Este é um script de shell. Cada opção chega como uma variável, como `$file` e `$line`:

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

Primeiro ele olha: se a linha já está lá, responde que nada mudou e termina. Se não está, ele escreve a linha e responde que mudou algo. Com `--check`, ele dá a mesma resposta sem escrever.

**3. Use em uma tarefa**, com `module.` e o nome da pasta:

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

Depois, veja o que ele faria com `cops run example-setting --check`.

No `module.yaml` vai só o nome, sem `module.`. Pode até ser igual ao de um módulo pronto, porque `module.file:` é o seu e `file:` é o do capiops.

O programa roda **no servidor**, e não no seu computador. Ele é apagado de lá quando termina. Um [compilado](module-spec.md#o-programa) pode ficar por algum tempo, para não precisar ser enviado de novo.

Este guia tem o que a maioria dos módulos precisa. Para ver cada detalhe, ou para fazer um SDK para outra linguagem, veja [o protocolo](module-spec.md).

## O que ele recebe

O programa recebe as opções de duas formas. Use a que for mais fácil na sua linguagem.

**Como variáveis de ambiente**, que é o jeito mais fácil em um script. Além das opções, há as [variáveis do servidor](../projects/hosts.md#variáveis) e o que se [sabe sobre ele](tasks.md#sobre-o-servidor), com `_` no lugar do ponto: `$host_name`, `$host_os`.

**Como JSON**, em uma linha no stdin. O formato é o [JSON-RPC](https://www.jsonrpc.org/specification), um padrão simples para pedidos e respostas:

```json
{"jsonrpc":"2.0","id":1,"method":"run","params":{"check":false,"params":{"file":"/etc/hosts","line":"10.0.0.5 db"}}}
```

Nas duas formas, o valor de uma opção é sempre um texto. Uma lista ou um grupo chega como JSON.

O módulo não vê o que é da tarefa, como o `vars` dela ou o que um passo guardou com `save_as`. Passe isso em uma opção: `file: ${{ path }}`.

## O que ele responde

Quando termina, o programa escreve uma linha no stdout. `changed` diz se ele mudou algo, e `message` aparece ao lado do passo:

```json
{"jsonrpc":"2.0","id":1,"result":{"changed":true,"message":"new line"}}
```

Se algo deu errado, ele responde com um erro:

```json
{"jsonrpc":"2.0","id":1,"error":{"code":1,"message":"the file does not exist"}}
```

O passo também falha se o programa terminar com um código de saída diferente de zero.

Use `echo` e `print` à vontade, porque tudo o que não é uma mensagem como essas vira a saída do passo.

## `--check`

Com `cops run --check`, nada pode mudar no servidor. Por isso, o capiops só roda o seu programa se você escrever `check: true` no `module.yaml`.

Escreva isso só se o programa olha o `check` que chega no pedido e, quando ele é `true`, **não muda nada**. Se você escrever e o programa não olhar, um `--check` vai mudar os seus servidores.

## O tipo de cada opção

Em `params`, você pode dizer mais sobre cada opção. Assim, o capiops recusa um valor errado antes de rodar qualquer coisa, e o editor e o painel web oferecem a opção a quem escreve uma tarefa.

| Na opção | O que faz |
|---|---|
| `description` | Diz para que ela serve |
| `required: true` | Quem usa o módulo precisa informar |
| `default` | O valor quando nada é informado |
| `type` | O tipo do valor: `text`, se você não escrever nada, `number`, `bool` (`true` ou `false`), `size` (como `4GB`), `list` ou `map` |
| `values` | Os únicos valores que ela aceita, como `[present, absent]` |

O tipo serve só para conferir. O programa continua recebendo um texto: `4GB` chega como `4GB`.

## Devolver algo

Um módulo pode entregar valores para os próximos passos, como o caminho de um arquivo que ele criou. No `module.yaml`, coloque em `returns` o nome de cada valor e o que ele é. Na resposta, os valores vão em `data`:

```json
{"jsonrpc":"2.0","id":1,"result":{"changed":true,"message":"wrote index","data":{"path":"/srv/site/index.html"}}}
```

A tarefa guarda esses valores com [`save_as`](tasks.md#save_as). Com `save_as: page`, os próximos passos usam `${{ saved.page.path }}`. Um valor também pode ser um número, uma lista ou um grupo. Se uma tarefa usa um nome que não está em `returns`, o `cops lint` e o editor mostram o erro, e nada roda. Quando um valor pode não vir, use `default`, como em `${{ saved.page.path | default('') }}`.

Com `--check`, se o módulo fosse mudar algo, os valores ainda não existem. Os passos que precisam deles avisam.

## Dizer o que está fazendo

Se o módulo demora, ele pode dizer em que ponto está. Escreva uma linha como esta antes da resposta, quantas vezes quiser:

```json
{"jsonrpc":"2.0","method":"progress","params":{"message":"downloading","percent":40}}
```

Quem está acompanhando vê isso ao lado do passo, mas não fica guardado no histórico. O `percent` é opcional.

## Em Python

```python
#!/usr/bin/env python3
import json, sys

request = json.load(sys.stdin)
params = request["params"]["params"]

print("this shows up in the output of the step")
print(json.dumps({"jsonrpc": "2.0", "id": 1, "result": {"changed": False, "message": "all good"}}))
```

O servidor precisa ter Python, e muitos não têm. Confira com `cops exec all -- python3 --version`.

## Em Go, Rust e outras linguagens compiladas

Um programa compilado não precisa de nada instalado no servidor. Faça um arquivo para cada tipo de processador. Com `run: mine`, eles são `mine-amd64` e `mine-arm64`. Em Go:

```bash
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o modules/x/mine-amd64 .
```

## Partes

A maioria dos módulos faz uma coisa só e não precisa disto. Mas um módulo pode cuidar de várias coisas que andam juntas, como a pasta e as páginas de um site. Cada uma é uma **parte**, e o programa é o mesmo para todas.

As partes ficam em `parts`, cada uma com as suas opções. Os `params` de fora das partes valem para todas:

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

O programa sabe qual parte foi pedida pelo `$CAPIOPS_PART`. No JSON, ela está em `part`, ao lado do `check`:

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

Na tarefa, escreva `module.`, o módulo e a parte:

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

- Só existe um nível: nada pode vir depois de `module.site.page:`.
- As partes são instaladas, atualizadas e desativadas juntas, porque são um módulo só.
- `cops module show site` lista as partes, e `cops module show site.page` mostra as opções de uma.

## De outras pastas

Para usar o mesmo módulo em vários projetos sem copiá-lo, guarde o módulo em uma pasta e acrescente essa pasta em `module_dirs`:

```yaml
# config.yaml
module_dirs:
  - ~/shared/modules
```

Os passos usam esses módulos pelo nome, como os que estão em `modules/`. Se dois têm o mesmo nome, aparece um erro que diz onde eles estão.

O `cops module disable` desativa um módulo só neste projeto. O `cops module delete` não apaga os dessas pastas, porque outro projeto pode estar usando.
