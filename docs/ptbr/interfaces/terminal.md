# No terminal

Tudo no capiops pode ser feito com o comando `cops`. Aqui estão a lista de comandos e as formas de receber as respostas em um formato que um script ou outro programa consiga ler.

## Todos os comandos

Você não precisa decorar os nomes. Se deixar um de fora, como em `cops run`, aparece uma lista para escolher. E todo comando explica o que faz com `--help`.

### Rodar algo nos servidores

| Eu quero | Comando |
|---|---|
| Rodar um comando agora | `cops exec web -- df -h` |
| Entrar em um servidor | `cops ssh web1` |
| Ver o que uma tarefa mudaria | `cops run site --check` |
| Aplicar uma tarefa | `cops run site` |
| Aplicar só em alguns servidores | `cops run site --on web1,web2` |
| Rodar de novo só onde falhou | `cops run site --failed` |
| Ver a saída de cada passo | `cops run site -v` |
| Ver o que é feito por trás de cada passo | `cops run site -vv` |
| Ver o que rodou, ou está rodando | `cops execution list` |
| Acompanhar ou rever uma execução | `cops execution show 12` (sem número, a última) |
| Parar uma execução | `Ctrl+C`, ou `cops execution stop 12` em outro terminal |

### Mexer no projeto

| Eu quero | Comando |
|---|---|
| Listar os servidores e as tarefas | `cops host list` e `cops task list` |
| Adicionar um servidor | `cops host create web1 192.0.2.10 --user root` |
| Começar uma tarefa no meu editor | `cops task create site` |
| Começar de uma pronta | `cops template list` e `cops task create shop --from nginx` |
| Mudar uma tarefa, ou os servidores | `cops task edit site` e `cops host edit` |
| Ver as opções de um módulo | `cops module show copy` |
| Procurar erros nos arquivos | `cops lint` |
| Guardar uma senha | `cops vault set db_password` |
| Abrir o cofre por um tempo | `cops vault open` |

### Cuidar do resto

| Eu quero | Comando |
|---|---|
| Ver onde está cada coisa | `cops status` |
| Criar um projeto, ou ver todos | `cops init shop` e `cops project list` |
| Mudar de projeto | Entre na pasta dele, ou use `--project shop` em qualquer comando |
| Guardar todos os projetos em um arquivo | `cops backup` |
| Mudar uma configuração | `cops config edit forks 20` |
| Passar uma resposta para outro programa | `cops host list -o json` |
| Usar o navegador | `cops ui` |
| Conectar um agente de IA | `cops mcp`, que [o próprio agente inicia](ai.md) |
| Usar o capiops de [um servidor](../server/server.md) | `cops login 192.0.2.10:7070` |

### Como os nomes funcionam

A maioria dos comandos diz **a parte do projeto e o que fazer com ela**, como `cops task list`. Os verbos são sempre os mesmos: `list`, `show`, `create`, `edit` e `delete`. Um comando que vale para o projeto inteiro tem uma palavra só, como `run` ou `lint`.

O plural e o `ls` também funcionam, então `hosts ls` faz a mesma coisa que `cops host list`.

## Escolher o formato da resposta

No terminal, a resposta vem com cores e molduras, para uma pessoa ler. Quando você manda a saída para um arquivo ou para outro programa, ela vira texto simples. Para escolher outro formato, use `-o`:

```bash
cops host list -o json
cops exec all -o text -- uptime
cops run site -o yaml > result.yaml
```

| Formato | O que é |
|---|---|
| `pretty` | Cores, molduras e um resumo. É o normal no terminal |
| `text` | Colunas simples, com uma linha para cada coisa. É o normal em um pipe ou em um arquivo |
| `json` | Todos os dados, para outro programa |
| `yaml` | Os mesmos dados do `json`, mais fáceis de ler |
| `jsonpath='...'` | Só a parte que você pedir, com um valor em cada linha |

No `cops exec`, escreva o `-o` antes do `--`, porque tudo o que vem depois faz parte do comando que vai para o servidor.

## Filtrar com grep e awk

Em um pipe o texto já é simples, então você não precisa de nenhuma opção. Cada linha começa com o nome, e tudo o que deu errado tem a palavra `failed`:

```bash
cops run site | grep failed
cops host list | awk 'NR>1 {print $1}'
```

Só a resposta passa pelo pipe. Os erros e avisos do `cops`, o andamento e os pedidos de senha vão para a saída de erro (stderr), e assim não se misturam com ela.

## Pegar só uma parte dos dados

Com o `jsonpath` você pega só os valores que quer, sem instalar outro programa. Os textos saem sem aspas:

```bash
cops host list -o jsonpath='$[*].name'
cops exec all -o jsonpath='$.results[*].result.output' -- hostname
cops execution list -o jsonpath='$[?@.state=="running"].id'
```

| Parte | O que quer dizer |
|---|---|
| `$` | Todos os dados |
| `[*]` | Cada item de uma lista |
| `[?...]` | Só os itens que atendem a uma condição |

Para descobrir os nomes dos campos, rode o mesmo comando com `-o json`. São os mesmos da [API](../internals.md). A forma com chaves e sem o `$` também funciona, como em `jsonpath='{[*].name}'`.

## Usar em um script

`cops run` e `cops exec` terminam com erro quando um servidor falha, seja qual for o formato, e assim o script pode parar ali. Em um script, o `cops` não abre listas para escolher.

Com `json`, `yaml` e `jsonpath`, a resposta inteira vem de uma vez, quando o comando termina.

Os comandos que mudam alguma coisa também respondem com dados. Sempre há `kind`, `name` e `result`, e o resultado é uma ou duas palavras, como `created`, `deleted` ou `unchanged`:

```bash
cops host create web1 192.0.2.10 --yes -o json
cops vault set db_password -o jsonpath='$.result' < password.txt
```

No primeiro exemplo, o `--yes` confia no servidor sem que ninguém compare a identidade dele. Use só para um servidor que você acabou de criar, ou em uma rede em que você confia.

**Cuidado com o lugar onde você salva essas respostas.** Os valores do cofre e as suas chaves de acesso nunca aparecem nelas, mas o que um comando escreveu no servidor aparece, e ali pode haver algo particular.

<details>
<summary><b>Os comandos que não aceitam <code>-o</code></b></summary>

- Os que ficam abertos ou conversam com outro programa: `cops ui`, `cops ssh`, `cops mcp`, `cops lsp` e `cops completion`.
- Os que são usados no próprio computador do servidor do capiops: `cops server`.
- Os que mostram uma chave ou um código novo: `cops key create`, `cops user create` e `cops user invite`.
- `cops approval approve`, porque só uma pessoa pode aprovar.

</details>
