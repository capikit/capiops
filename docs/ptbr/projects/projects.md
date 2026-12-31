# Projetos

Um projeto é uma pasta com alguns servidores e o que você faz com eles. A maioria das pessoas precisa de um só. Crie outro quando as coisas não devem se misturar, como os servidores de cada cliente.

## Criar um projeto

```bash
cops init shop
cd shop
cops host create web1 192.0.2.10 --user root
cops exec all -- uptime
```

O primeiro comando cria a pasta `shop`. Os outros entram nela, adicionam um servidor e conferem se ele responde.

Há outros jeitos de começar:

| Você quer | Use |
|---|---|
| Usar a pasta em que está | `cops init` |
| Dar ao projeto um nome diferente do nome da pasta | `cops init ~/work/shop/servers --name shop` |
| Usar um projeto que veio do Git | `cops init`, dentro da pasta dele. Os arquivos ficam como estão, mas as senhas não vêm com o Git, então você precisa guardar de novo |
| Usar o navegador | **New project** (novo projeto). Se você não escolher uma pasta, o projeto vai para `~/.local/share/capiops/projects` |

Deixe nessa pasta só o que faz parte do projeto, porque o [backup](backup.md) salva tudo o que está nela.

## Escolher o projeto de um comando

Como no Git, um comando vale para o projeto da pasta em que você está. Para trabalhar em outro projeto, entre na pasta dele ou informe o nome:

```bash
cops run site --project shop
```

Se você estiver fora de qualquer projeto e não informar um nome, o comando para e avisa. O capiops não tenta adivinhar, porque uma tarefa poderia rodar nos servidores errados.

Alguns comandos valem para todos os projetos, então funcionam em qualquer pasta: `status`, `ui`, `backup`, `restore` e os da senha mestra.

## Onde fica cada coisa

Para ver onde estão os seus projetos e as configurações, use `cops status` ou abra **Settings** (configurações) no navegador. Cada pasta tem o seguinte:

```
shop/                             a project, where you want
  hosts.yaml                      its servers
  hosts/                          more servers, if you want more files
  tasks/                          its tasks
  files/                          what the tasks send
  config.yaml                     its settings
  .capiops/                       its history and its passwords, encrypted

~/.local/share/capiops/           what is of all of them
  .capiops/                       the key that the master password opens
  projects/                       the list: a link to each project

~/.config/capiops/config.yaml     the settings of all projects
```

## Mover, remover ou guardar no Git

**Para mover um projeto,** mova a pasta dele e rode `cops init` no lugar novo. Se você também mudou o nome da pasta, acrescente `--name` com o nome antigo, para o capiops saber que é o mesmo projeto.

**Para remover um projeto,** use `cops project delete shop`. Ele sai da lista, mas nenhum arquivo é apagado. Se você não quiser mais os arquivos, apague a pasta por conta própria, antes ou depois.

Um projeto que você criou no navegador sem escolher uma pasta, ou que voltou de um backup, só tem os arquivos que estão em `~/.local/share/capiops/projects/shop`. Para remover um projeto assim, apague essa pasta, e os arquivos vão junto.

**Para guardar um projeto no Git,** rode `git init` dentro dele. A pasta `.capiops/`, com o histórico e as senhas, já fica fora do Git.

## A senha mestra

A senha mestra protege as senhas que você guarda no capiops, em todos os projetos. Você escolhe uma vez só, quando há algo para proteger pela primeira vez.

O capiops sugere seis palavras, que são fáceis de digitar e difíceis de adivinhar. Você pode usar a sugestão ou escolher uma senha sua, com pelo menos 10 caracteres. Quanto maior, melhor.

**Guarde a senha mestra em um gerenciador de senhas.** O capiops não escreve essa senha em lugar nenhum, então ninguém consegue recuperar para você. Sem ela, as senhas guardadas se perdem.

Para trocar, use `cops vault password`, ou **Change password** (trocar a senha) na página do cofre. A troca vale para todos os projetos de uma vez, e você não precisa guardar as outras senhas de novo.

Você não precisa digitar a senha a cada comando, porque o cofre [fica aberto por um tempo](vault.md#por-quanto-tempo-ele-fica-aberto).

<details>
<summary><b>Como uma senha só abre todos os projetos</b></summary>

Cada projeto tem a própria chave, criada ao acaso, que criptografa as senhas dele. Uma outra chave tranca as chaves dos projetos, e a sua senha mestra tranca só essa última. Por isso trocar a senha é rápido: só uma chave precisa ser trancada de novo.

</details>

### Sem digitar

Um script não consegue digitar a senha, então ele lê de uma destas variáveis:

| Variável | O que colocar nela |
|---|---|
| `CAPIOPS_MASTER_PASSWORD_FILE` | O caminho de um arquivo com a senha. Prefira esta, e deixe só o seu usuário ler o arquivo, com `chmod 600` |
| `CAPIOPS_MASTER_PASSWORD` | A própria senha |

Quem consegue ler esse arquivo, ou as variáveis do programa, consegue abrir as senhas de todos os projetos. Por isso, quando é você que está usando o capiops, digitar a senha é mais seguro.

[Um servidor do capiops](vault.md#em-um-servidor) não precisa dessas variáveis, porque o cofre dele abre sozinho.

## Outro lugar para o que é de todos os projetos

Se você quer os dados e as configurações do capiops em outro lugar, defina a variável `CAPIOPS_HOME`, por exemplo `CAPIOPS_HOME=/srv/capiops`. Essa pasta passa a ter o que ficaria em `~/.local/share/capiops` e em `~/.config/capiops`. A [imagem do Docker](../server/docker.md) faz isso, com `/data`.

Quando você está dentro de uma pasta assim, o capiops a encontra mesmo sem a variável.

Se você não definir `CAPIOPS_HOME`, o capiops segue `XDG_DATA_HOME` e `XDG_CONFIG_HOME`, as variáveis que muitos programas do Linux usam para isso.
