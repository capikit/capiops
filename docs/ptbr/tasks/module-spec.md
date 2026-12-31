# O protocolo dos módulos

Esta página descreve tudo o que o capiops e um [módulo](modules.md) dizem um ao outro. Com ela, qualquer pessoa pode escrever um módulo sem ajuda, ou um SDK que facilite isso em alguma linguagem. O `pkg/sdk`, para Go, é o que o capiops mantém, e a referência para os outros.

Esta é a **versão 1** do protocolo. As mensagens não trazem esse número: o `2.0` que aparece nelas é a versão do [JSON-RPC](https://www.jsonrpc.org/specification).

**DEVE** e **NÃO DEVE** marcam aquilo com que o outro lado conta. **DEVERIA** marca o que é melhor, a não ser que haja um bom motivo para fazer diferente. **PODE** marca uma escolha livre.

## Como ele roda

- Um módulo é um programa só. O capiops o inicia no servidor, sem argumentos, uma vez para cada passo e cada servidor.
- Ele recebe um [pedido](#o-pedido) no stdin, que em seguida é fechado, e dá uma [resposta](#a-resposta) no stdout. Depois ele DEVE terminar.
- Ele roda como o usuário da tarefa: o do SSH, ou root com `sudo: true`.
- Nada fica guardado de uma execução para outra. Um módulo DEVE olhar como o servidor está agora, e DEVE responder `changed: false` quando não há nada a fazer.
- Ele NÃO DEVE contar com a pasta em que começa, com o nome do próprio arquivo, nem com qualquer outro arquivo da pasta dele no projeto: só o programa vai para o servidor.
- Não há limite de tempo, a não ser que o passo tenha um [`time_limit`](tasks.md#time_limit). Quando ele acaba, o programa e tudo o que ele iniciou recebem um SIGTERM e, 5 segundos depois, são encerrados à força. Quando alguém para a tarefa, ou a conexão cai, o programa e tudo o que ele iniciou são encerrados sem aviso. Então a próxima execução DEVE conseguir continuar um trabalho que ficou pela metade.
- Ele NÃO DEVE perguntar nada: não há ninguém na frente dele.

## O pedido

Uma linha de JSON, em UTF-8:

```json
{"jsonrpc":"2.0","id":1,"method":"run","params":{"check":false,"part":"page","params":{"name":"index","text":"Hello"}}}
```

| Campo | O que é |
|---|---|
| `jsonrpc` | Sempre `"2.0"` |
| `id` | Sempre `1` nesta versão. Um SDK DEVE repetir o que veio, seja qual for. Um script pequeno PODE escrever `1` |
| `method` | Sempre `"run"`. Um SDK DEVERIA responder a qualquer outro com um [erro](#erros) que tenha o nome dele, sem fazer nada. Um script pequeno PODE não olhar para isto |
| `params.check` | `true` quando [nada pode mudar](#--check). Está sempre lá |
| `params.part` | A [parte](#partes) que o passo usa. Não aparece em um módulo sem partes |
| `params.params` | As [opções](#as-opções) do passo, por nome. Está sempre lá, mesmo quando vazio |

Os campos podem vir em qualquer ordem, e qualquer letra pode vir escrita como um escape, como `\u003c` no lugar de `<`. Então um módulo DEVERIA ler o pedido com um leitor de JSON de verdade. Ele DEVE ignorar os campos que não conhece.

## As opções

Todas as opções do `module.yaml` estão sempre no pedido, e cada valor é **sempre um texto**. Uma opção que não foi informada chega com o seu `default` ou, se não tiver um, vazia: `""`. Para um módulo, vazia e não informada são a mesma coisa.

O capiops confere o `type` antes de rodar qualquer coisa. Isto é o que chega no texto:

| `type` | O que chega |
|---|---|
| `text`, ou nenhum | O que foi escrito. Uma lista ou um grupo que alguém escreveu ali chega como JSON |
| `number` | Dígitos, talvez com `-` antes e decimais depois de um ponto: `-3`, `1.50` |
| `bool` | `true` ou `false` |
| `size` | Um número, talvez com decimais, e a unidade, em maiúsculas ou minúsculas: `512MB`, `1.5gb`, `4 GiB`, `4G`. As unidades são `K`, `M`, `G` e `T`, sozinhas ou com `B` ou `iB`, e 1 KB é sempre 1024 bytes |
| `list` | Uma lista JSON, como `[80,"443"]`, ou o texto que foi escrito: um valor só, ou vários com vírgulas, como `80, 443` |
| `map` | Um objeto JSON, como `{"a":1.10}` |

- Dentro de uma lista ou de um grupo, um número fica como foi escrito. Um SDK DEVERIA entregá-lo como o texto `1.10`, e não como o número 1.1, e NÃO DEVE perder dígitos de um número longo.
- `null` ali DEVERIA ser o mesmo que um texto vazio.
- Os valores ali são simples: um texto, um número, `true`, `false` ou `null`. O capiops não procura outra lista ou outro grupo lá dentro, então um SDK DEVERIA recusar isso com um erro.
- Se a opção tem `values`, o que chega é um deles, ou nada. Em uma lista, isso vale para cada item, e um texto com vírgulas é recusado.
- Se uma opção está errada por um motivo que só o módulo conhece, a resposta é um [erro](#erros), antes de qualquer mudança. O erro DEVERIA ter o nome da opção, e todas as erradas de uma vez.

### No ambiente

Para facilitar os scripts, as mesmas opções também são variáveis de ambiente, com os mesmos nomes: `$name`. `$CAPIOPS_PART` é a parte. Há também as [variáveis do servidor](../projects/hosts.md#variáveis) e o que se [sabe sobre ele](tasks.md#sobre-o-servidor), com `_` no lugar do ponto, como `$host_os`. Se uma opção tem o mesmo nome de uma dessas, vale o valor da opção.

Uma variável do servidor que tem um segredo, ou mais de 64 KB, não aparece. Um SDK DEVERIA ler as opções do pedido, e não daqui. O resto do ambiente muda de um servidor para outro.

## A resposta

Uma linha de JSON, em UTF-8:

```json
{"jsonrpc":"2.0","id":1,"result":{"changed":true,"message":"wrote index","data":{"path":"/srv/site/index.html"}}}
```

| Campo | O que é |
|---|---|
| `jsonrpc` | DEVE ser `"2.0"` |
| `id` | DEVE ser o do pedido |
| `result.changed` | DEVE ser `true` se ele mudou algo no servidor, ou `false` |
| `result.message` | Um texto curto ao lado do passo, como o que mudou. PODE ser vazio ou não existir |
| `result.data` | O que ele [devolve](#devolver-algo): um objeto. PODE não existir |

- DEVE haver exatamente uma resposta, com `result` ou com `error`, e nunca os dois.
- Ela DEVE estar em uma linha só dela, que começa com `{`. O que foi escrito antes sem uma quebra de linha ficaria grudado nela, então um SDK DEVERIA escrever uma quebra de linha primeiro.
- Depois dela, o programa DEVE terminar com o código `0`. Com outro código, o passo falha mesmo com uma resposta boa.

### Erros

```json
{"jsonrpc":"2.0","id":1,"error":{"code":1,"message":"the disk is full"}}
```

- `message` é o que a pessoa lê. NÃO DEVE ser vazia, e DEVERIA dizer o que fazer.
- `code` DEVE ser um número inteiro. É `1` quando não há nada melhor: o capiops não olha para ele.
- Depois de um erro, o programa DEVERIA terminar com o código `1`. O passo falha com qualquer código, e um SDK NÃO DEVE terminar com `0`.
- Se o programa termina com outro código e sem resposta, o passo também falha, e a mensagem tem só o código. Se termina com `0` e sem resposta, o passo falha com `the module ended without an answer`.
- Um SDK DEVE responder com um erro quando o módulo diz que algo deu errado, e também quando não consegue ler o pedido, porque não é JSON. Ele DEVERIA fazer o mesmo, sem rodar o módulo, com um JSON que não tem `method` ou não tem `params`. E também com o que ninguém esperava, como uma exceção.

### Todo o resto da saída

Qualquer outra linha do stdout, e todo o stderr, é a saída do passo, mesmo quando é JSON sem `"jsonrpc":"2.0"`. Um módulo PODE escrever ali à vontade, mas NÃO DEVE escrever linhas com `"jsonrpc":"2.0"` que não estejam nesta página.

Ele NÃO DEVE deixar um programa rodando com o stdout ou o stderr dele aberto.

## Dizer o que está fazendo

Antes da resposta, um módulo PODE dizer o que está fazendo agora, quantas vezes quiser:

```json
{"jsonrpc":"2.0","method":"progress","params":{"message":"downloading","percent":40}}
```

Essa mensagem não tem `id`, e não há resposta para ela. `message` é um texto de uma linha. `percent` é opcional, e DEVE ser um número inteiro de 0 a 100. Um SDK DEVE enviar a mensagem na hora, e não guardá-la até o fim. Só quem está acompanhando a vê, então nada importante pode estar só ali.

## `--check`

Com `cops run --check`, alguém quer saber o que mudaria:

- Sem `check: true` no `module.yaml`, o programa não roda.
- Com ele, o pedido tem `check: true`, e o módulo NÃO DEVE mudar nada no servidor. Ele responde como se tivesse mudado: o mesmo `changed`, e a mesma `message`.
- Mesmo assim, o capiops PODE escolher não rodá-lo. Um módulo NÃO DEVE contar com um `--check` que veio antes.

Um SDK DEVERIA ter um lugar só em que as coisas mudam, e esse lugar olha o `check` sozinho, para que quem escreve um módulo não precise fazer isso.

## Devolver algo

`data` tem o que um passo guarda com [`save_as`](tasks.md#save_as). Ele tem nomes, e o valor de cada um é um texto, um número, `true` ou `false`, uma lista ou um grupo. Cada nome DEVE estar em `returns`, no `module.yaml`: um passo não pode usar `save_as` com um módulo que não tem `returns`. Um módulo DEVERIA dar os mesmos nomes quando nada mudou.

Um número chega aos próximos passos como foi escrito. Com `--check` e `changed: true`, o `data` não é guardado, porque ainda não existe.

## Partes

Um módulo que cuida de [mais de uma coisa](modules.md#partes) tem `parts` no `module.yaml`, e sempre recebe uma delas em `part`. As opções do módulo e as da parte vêm juntas, em `params.params`. Uma parte que o programa não conhece DEVE ser um erro.

## Segredos

- Uma opção pode ter uma senha do cofre. Ela chega em texto puro, como qualquer outra, e nada no pedido diz que é um segredo.
- Um módulo NÃO DEVE escrevê-la em lugar nenhum: nem em uma resposta, um erro, um progresso ou na saída, nem nos argumentos de outro programa, que todo usuário do servidor consegue ver.
- O capiops esconde os valores do cofre que encontra, mas um módulo NÃO DEVE contar com isso. Ele não tem como reconhecer uma senha que foi alterada, ou uma que o módulo criou.

## module.yaml

Fica na pasta do módulo, ao lado do programa. Um campo que não está aqui é um erro.

| Campo | O que é |
|---|---|
| `module` | Obrigatório. O nome da pasta: letras, números, `-`, `_` e `.`, com uma letra ou um número primeiro, e até 64 |
| `run` | Obrigatório. O [programa](#o-programa), a partir desta pasta |
| `description` | O que ele faz |
| `check` | `true` se o programa [respeita o `check`](#--check). Sem ele, `false` |
| `params` | As opções, por nome: letras minúsculas, números e `_`, sem começar com número. O que vai em cada uma está no [guia](modules.md#o-tipo-de-cada-opção) |
| `returns` | O que ele [devolve](#devolver-algo): cada nome, e o que é |
| `parts` | As [partes](#partes), por nome: uma letra minúscula, e depois até 40 letras minúsculas, números, `-` ou `_`. Cada uma tem `description`, `params` e `returns`. Com partes, `returns` fica só nelas, e uma opção não pode estar no módulo e na parte |
| `version` | A versão dele, como `1.0.0`. Só um oficial precisa |
| `needs` | O capiops mais antigo com que ele funciona, como `v0.2.0`. O capiops só olha o dos módulos oficiais |

Um `default` pode ser escrito com qualquer `type`, e vence o `required`. O único `${{ }}` que ele pode ter é um segredo do cofre.

## O programa

`run` é um arquivo só. Ele DEVE começar com `#!`, e terminar as linhas como no Linux, ou ser um programa compilado para Linux (ELF).

Um compilado tem um arquivo para cada tipo de processador. Com `run: mine`, eles são `mine-amd64` e `mine-arm64`, e o capiops envia o do servidor. Se existe um arquivo `mine`, é ele que vale para todos. Um programa compilado DEVERIA não precisar de nada no servidor, nem de uma biblioteca.

Ele é apagado do servidor quando termina. Só um compilado com um arquivo para cada processador fica, em uma pasta privada do capiops, para não ser enviado de novo. Depois de uma semana sem uso, ele pode ser apagado.

## Limites

| O quê | Quanto |
|---|---|
| Uma opção | Menos de 128 KB, porque o Linux não aceita mais em uma variável de ambiente |
| A linha da resposta, com o `data` | 1 MB |
| A saída de um passo | Os últimos 256 KB são guardados |
| O progresso | Uma linha com 200 letras, e 4 vezes por segundo. O resto não aparece |

## O que pode mudar

Dentro da versão 1, só entram coisas que ninguém é obrigado a conhecer:

- Um campo opcional, no pedido, na resposta, no progresso ou no `module.yaml`.
- Uma variável de ambiente, com um nome que começa com `CAPIOPS_` ou `host_`.
- Um `type` de opção, que só chega para quem o pede.

É preciso uma versão nova para tirar um campo, dar a ele outro significado ou outro tipo, torná-lo obrigatório, mudar como uma opção é escrita, ou enviar outro `method`.

- **O que o capiops promete:** um módulo que estava certo para a versão 1 funciona em todo capiops mais novo, sem ser compilado de novo. Se um dia houver uma versão 2, só a recebe um módulo que a pedir.
- **Com o que um módulo pode contar:** tudo o que está nesta página, e nada mais. O que ele viu uma vez e não está aqui pode mudar.
- **Com um capiops mais antigo:** ele ignora um campo que não conhece na resposta, mas recusa um `module.yaml` que tenha um campo assim.

O que cada lado diz está escrito em `pkg/sdk/testdata`, e é testado dos dois lados. O que está lá nunca muda.

## Fazer um SDK

Um SDK tem a forma que é natural na linguagem dele. Ele está certo quando um módulo feito com ele segue esta página, e há como provar isso, sem depender da linguagem.

1. Faça o módulo `example` com o seu SDK, como o `scripts/conformance/example/module.yaml` o descreve.
2. Teste, com o [Go](https://go.dev) instalado e em uma cópia do [repositório](https://github.com/capikit/capiops). O que vem no final é como o seu programa começa:

```bash
go run ./scripts/conformance ./my-example
go run ./scripts/conformance python3 my_example.py
```

Ele roda o programa uma vez para cada caso, diz `ok` ou `failed` e o motivo, e termina com `0` só quando todos estão certos. A pasta dele também tem o mesmo módulo com o `pkg/sdk`, em `example/go`, e sem nenhum SDK, em `example/example.py`.

### O exemplo

| Parte | O que faz |
|---|---|
| `file` | Faz o arquivo `path` ter exatamente `text` ou, com `state: absent`, não existir. A mensagem é `created PATH`, `changed PATH`, `deleted PATH` ou, quando não havia nada a fazer, vazia. Ela devolve `path` |
| `options` | Não muda nada e devolve as suas opções, cada uma no seu tipo: `number` como número, `flag` como `true` ou `false`, `size` em bytes, e `list` e `map` só com textos dentro. Uma que veio vazia não está em `data` |
| `talk` | Escreve `say` no stdout, como está, sem uma quebra de linha no final. Depois diz o progresso `copying`, com 40 por cento, e `almost done`, sem porcentagem. No fim, falha com a mensagem `fail`, se ela não for vazia |

- Todo erro termina com o código `1`.
- Sem `part`, ele faz o mesmo que `file`. O capiops nunca faz isso com um módulo com partes: aqui é só para testar um pedido sem ela.

### Os casos

Eles estão em `scripts/conformance/cases.json`, só dados, para que os testes de um SDK também possam lê-los. Em todos os textos, `{dir}` é uma pasta nova, e `{long}` é um texto com 100.000 vezes a letra `x`.

| Campo | O que é |
|---|---|
| `name` | Do que ele trata |
| `before` | Os arquivos que estão em `{dir}` antes, e o que eles têm. Sem ele, nenhum |
| `stdin` | O que o programa recebe: um objeto vai em uma linha, e um texto vai como está |
| `after` | Todos os arquivos que precisam estar em `{dir}` depois |
| `output` | Linhas que precisam estar na saída |
| `progress` | O `params` de cada progresso, em ordem. Sem ele, nenhum |
| `result` | O que a resposta precisa ter. `message` ou `data` vazios são o mesmo que nenhum |
| `error` | Textos que a mensagem do erro precisa ter. Ela nunca pode ser vazia |
| `exit` | O código com que o programa termina |

O `id` da resposta precisa ser o do `stdin`, quando ele é um pedido. O programa também recebe as opções no ambiente, como o capiops faz.
