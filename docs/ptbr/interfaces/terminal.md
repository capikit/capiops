# No terminal

Todo comando escreve a resposta no formato que você escolher, com `-o`:

```bash
cops host list -o json
cops exec all -o text -- uptime
cops run site -o yaml > result.yaml
```

| Formato | O que é |
|---|---|
| `pretty` | Cores, molduras e um resumo, para você ler. É o normal no terminal |
| `text` | Colunas simples, uma linha para cada coisa. É o normal em um pipe ou em um arquivo |
| `json` | Todos os dados, para outro programa |
| `yaml` | Os mesmos dados do `json`, mais fáceis de ler |
| `jsonpath='...'` | Só a parte que você pedir, uma em cada linha |

No `cops exec`, o `-o` vem antes do `--`: o que está depois vai para o servidor.

O que muda algo também responde, sempre com `kind`, `name` e `result`, que é uma ou duas palavras, como `created`, `deleted` ou `unchanged`:

```bash
cops host create web1 192.0.2.10 --yes -o json
cops vault set db_password -o jsonpath='$.result' < password.txt
```

Só alguns não aceitam `-o`: os que ficam abertos, como `cops ui` e `cops ssh`, os do computador de um servidor (`cops server`), os que mostram uma chave nova, e o `cops approval approve`, que é só para uma pessoa.

## Com grep e awk

Você não precisa escolher nada: em um pipe o texto já é simples. Cada linha começa com o nome, e tudo o que deu errado diz `failed`:

```bash
cops run site | grep failed
cops host list | awk 'NR>1 {print $1}'
```

Os erros do próprio `cops`, os avisos, o que ele está fazendo e as perguntas de senha, não ficam nesse texto: eles vão para a saída de erro.

## Só uma parte

O `jsonpath` tira só o que você quer, sem precisar de outro programa. Os textos saem sem aspas:

```bash
cops host list -o jsonpath='$[*].name'
cops exec all -o jsonpath='$.results[*].result.output' -- hostname
cops execution list -o jsonpath='$[?@.state=="running"].id'
```

`$` são todos os dados, `[*]` é cada um de uma lista, e `[?...]` escolhe alguns. Para descobrir os nomes, veja o mesmo comando com `-o json`: são os da [API](../internals.md). Ele também aceita o jeito do `kubectl`, como `jsonpath='{[*].name}'`.

## Em um script

`cops run` e `cops exec` terminam com erro quando um servidor falha, em qualquer formato. Com `json`, `yaml` e `jsonpath`, tudo vem de uma vez, no fim. Os valores do cofre, e as suas chaves de acesso, nunca estão nos dados. O que um comando respondeu está, então cuide de onde você guarda.
