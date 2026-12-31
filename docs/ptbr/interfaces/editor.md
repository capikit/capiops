# Editor

O capiops pode ajudar o seu editor enquanto você escreve os arquivos de um projeto: `hosts.yaml`, `config.yaml`, as tarefas e os módulos. O editor completa nomes, explica as opções e mostra os erros antes de você rodar qualquer coisa.

## Configurar o Neovim com LazyVim

Rode isto uma vez e abra o Neovim de novo:

```bash
cops lsp nvim > ~/.config/nvim/lua/plugins/capiops.lua
```

Depois, abra qualquer arquivo de um projeto:

| Eu quero | Como |
|---|---|
| Ver os erros | Eles aparecem na linha enquanto você digita |
| Completar um nome | A lista abre sozinha, ou com `Ctrl+Space` |
| Saber o que é uma opção, uma variável ou um servidor | Aperte `K` com o cursor em cima do nome |
| Ir para um módulo, um arquivo ou um servidor | Aperte `gd` com o cursor em cima do nome |

Se nada acontecer, confira se você está dentro de um projeto. O Neovim reconhece um projeto pela pasta `.capiops`, ou quando `hosts.yaml` e `config.yaml` estão juntos.

<details>
<summary><b>O que isso muda no Neovim</b></summary>

Dentro de um projeto do capiops, a configuração desliga o servidor geral de YAML, que confunde as tarefas com arquivos de outra ferramenta, e os trechos prontos de YAML, que não servem para esses arquivos. Em todos os outros lugares, nada muda.

</details>

## Configurar outro editor

Serve qualquer editor que aceite LSP (Language Server Protocol). Configure `cops lsp` como o comando para arquivos YAML. O próprio editor inicia o comando.

## O que ele completa e confere

O editor conhece os seus servidores, grupos, módulos e variáveis, os arquivos em `files/` e os nomes dos segredos. Os valores do cofre nunca são mostrados.

Para ver só uma parte dos módulos, digite o começo do nome: `core.` mostra os que vêm com o capiops, e `module.` mostra os do seu projeto.

Um módulo desativado aparece como erro, e um [oficial](../tasks/official.md) que não está instalado também. A mensagem traz o comando que resolve. O editor nunca vai à internet para isso: ele usa a última lista que o `cops module` recebeu.

As respostas vêm do mesmo programa que roda as tarefas, então estão sempre certas para a versão que você tem instalada.

## Abrir um arquivo pelo terminal

```bash
cops task edit site
```

Isso abre uma cópia do arquivo no editor da variável `EDITOR`. O arquivo de verdade só muda quando você salva e fecha. `cops task create`, `cops host edit` e `cops config edit` funcionam do mesmo jeito.

## Procurar erros sem um editor

```bash
cops lint
```

Ele lê todos os arquivos do projeto, sem se conectar a nenhum servidor, e mostra os mesmos erros que o editor mostraria. Se encontrar algum, termina com erro, então também serve para usar em um script.

| Eu quero | Comando |
|---|---|
| Conferir só um arquivo | `cops lint tasks/site.yaml` |
| Falhar também com avisos, por exemplo antes de um commit | `cops lint --strict` |

### As regras

A maioria dos erros faria a tarefa parar. As regras abaixo encontram outra coisa: uma tarefa que rodaria, mas com um resultado que talvez você não espere. O nome da regra aparece no fim da mensagem, no terminal, no editor e no painel web.

| Regra | O que ela encontra |
|---|---|
| `script` | Um `run` que o shell não consegue ler, como um `if` sem o `fi`. Esta é um erro, e as outras são avisos |
| `pipe` | Um programa antes de um `\|` que poderia falhar sem ninguém perceber, como em `pg_dump app \| gzip > app.gz`. Coloque `set -o pipefail` na primeira linha do script, e o passo também falha. Scripts com `read_only` ou `save_as` não são conferidos |
| `secret-file` | Um arquivo com uma senha do cofre que qualquer usuário do servidor pode ler |
| `writable` | Um arquivo ou pasta que qualquer usuário do servidor pode mudar, como `mode: "0777"` |
| `unused` | Uma variável da tarefa que a tarefa nunca usa |

Se alguma delas não fizer sentido no seu projeto, desligue no `config.yaml`:

```yaml
lint_ignore: [pipe, unused]
```
