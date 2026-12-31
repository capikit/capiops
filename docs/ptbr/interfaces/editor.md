# Editor

O capiops ajuda o seu editor a escrever os arquivos do projeto: `hosts.yaml`, `config.yaml`, as tarefas e os módulos.

As respostas vêm do próprio programa, com o mesmo código que executa as tarefas. Assim, o editor sempre conhece exatamente a versão que você tem instalada.

## Neovim com LazyVim

Rode isto uma vez e abra o Neovim de novo:

```bash
cops lsp nvim > ~/.config/nvim/lua/plugins/capiops.lua
```

| Eu quero | Como |
|---|---|
| Ver os erros | Eles aparecem na linha enquanto você digita |
| Completar | Aparece sozinho, ou com `Ctrl+Space` |
| Saber o que é uma opção, uma variável ou um servidor | `K` com o cursor em cima |
| Ir para o módulo, o arquivo ou o servidor | `gd` |

Digitar `core.` mostra só os módulos prontos, e `module.` só os do seu projeto. Um que está desativado, ou um [oficial](../tasks/official.md) que não está instalado, aparece como erro, com o comando que resolve. Para isso o editor usa a última lista que o `cops module` viu, e nunca a internet.

Ele conhece o seu projeto: servidores, grupos, módulos, arquivos em `files/`, variáveis e os nomes dos segredos. Os valores do cofre nunca são mostrados.

Dentro de um projeto do capiops, essa configuração desliga o servidor de YAML geral, que confunde estas tarefas com as do Ansible, e os trechos prontos para Kubernetes. Fora dele, nada muda.

O Neovim reconhece um projeto pela pasta `.capiops`, ou pelo par `hosts.yaml` e `config.yaml`.

## Outros editores

Serve qualquer editor que fale LSP. Configure o comando `cops lsp` para arquivos YAML.

## Abrir pelo terminal

```bash
cops task edit site
```

Ele abre uma cópia no editor da variável `EDITOR`, e só troca o arquivo quando você salva e fecha. `task create`, `host edit` e `config edit` funcionam do mesmo jeito.

## Sem um editor

Os mesmos erros, no terminal:

```bash
cops lint
```

Ele lê todos os arquivos do projeto, ou só os que você disser, como em `cops lint tasks/site.yaml`, sem conectar a nada, e termina com erro se achar um problema. Também é bom rodar antes de um commit: com `--strict`, um aviso também conta como erro.

### As regras

A maioria dos erros faria a tarefa parar, e não tem nome. Os que estão abaixo rodariam e mesmo assim seriam uma surpresa. O nome vem no fim da mensagem, e o editor e o painel web mostram o mesmo:

| Regra | O que ela encontra |
|---|---|
| `script` | Um `run` que o shell não consegue ler, como um `if` sem o `fi`. Este é um erro, e os outros são avisos |
| `pipe` | Um programa antes de um `\|` cuja falha ninguém veria, como em `pg_dump app \| gzip > app.gz`. Com `set -o pipefail` na primeira linha do script, o passo também falha. Um script com `read_only` ou `save_as` fica de fora |
| `secret-file` | Um arquivo com uma senha do cofre que todo usuário do servidor pode ler |
| `writable` | Um arquivo ou pasta que todo usuário do servidor pode mudar, como `mode: "0777"` |
| `unused` | Uma variável da tarefa que nada nela usa |

Um projeto que não quer uma delas diz isso no `config.yaml` dele:

```yaml
lint_ignore: [pipe, unused]
```
