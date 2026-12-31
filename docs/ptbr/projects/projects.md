# Projetos

Um projeto é uma pasta com alguns servidores e o que você faz com eles. A maioria das pessoas precisa de um só. Crie outro quando as coisas não devem se misturar, como os servidores de cada cliente.

**Você está no projeto da pasta em que você está**, como no Git. Os comandos valem para ele:

```bash
cops init shop
cd shop
cops host create web1 192.0.2.10 --user root
cops exec all -- uptime
```

Para trabalhar em outro, entre na pasta dele. Sem sair de onde você está, use o nome: `cops run site --project shop`. Em qualquer outro lugar, um comando que precisa de um projeto para e avisa. Ele nunca adivinha, para uma tarefa não rodar no lugar errado.

O que é de todos os projetos funciona em qualquer pasta: `status`, `ui`, `backup`, `restore` e a senha mestra.

## Criar um

| Eu quero | Comando |
|---|---|
| Uma pasta nova | `cops init shop` |
| A pasta em que estou | `cops init` |
| Um nome diferente do nome da pasta | `cops init ~/work/shop/servers --name shop` |
| Um que veio do Git | `cops init`, dentro dele. Os arquivos ficam como estão. As senhas não vêm com o Git: guarde de novo |

No navegador, é **New project** (novo projeto). Ali, se você não escolher uma pasta, ele vai para `~/.local/share/capiops/projects`.

Use uma pasta só para o projeto: o [backup](backup.md) leva tudo o que está nela.

## Onde fica cada coisa

`cops status` mostra, e **Settings** (configurações), no navegador, também.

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

- **Para mudar um projeto de lugar**, mova a pasta dele e rode `cops init` no lugar novo. Se a pasta agora tem outro nome, use `--name` com o que ela tinha.
- **Para tirar um**, use `cops project delete shop`. Ele sai da lista, e nenhum arquivo é apagado: apague você a pasta se não a quer mais, antes ou depois. Um que foi criado no navegador sem escolher a pasta tem os arquivos em `projects/`: apague `projects/shop` lá.
- **Para guardar um no Git**, use `git init` dentro dele: `.capiops/` já fica de fora sozinha.

## A senha mestra

Você escolhe uma vez só, na primeira vez em que há algo para proteger. O capiops sugere seis palavras, fáceis de digitar e difíceis de adivinhar: use essas, ou qualquer senha sua com 10 caracteres ou mais. Quanto maior, melhor.

- **Guarde em um gerenciador de senhas.** O capiops não a escreve em lugar nenhum, então ninguém pode recuperá-la para você, e sem ela as senhas guardadas se perdem.
- **Para trocar:** `cops vault password`, ou **Change password** (trocar a senha) no cofre. Vale para todos os projetos de uma vez, e você não precisa guardar nada de novo.
- **O que fica aberto, e por quanto tempo,** está em [Cofre](vault.md#por-quanto-tempo-ele-fica-aberto).

Funciona como um cofre com a chave dentro de outro cofre. Cada projeto tem a própria chave, criada ao acaso. Essas chaves ficam trancadas por mais uma chave, e só essa última é trancada com a sua senha. Assim, trocar a senha tranca de novo uma coisa só, e não tudo.

### Sem digitar

Para scripts, uma destas variáveis abre todos os projetos:

| Variável | O que ela tem |
|---|---|
| `CAPIOPS_MASTER_PASSWORD_FILE` | O caminho de um arquivo com a senha, que só você pode ler (`chmod 600`). Prefira esta |
| `CAPIOPS_MASTER_PASSWORD` | A senha |

[Um servidor](vault.md#em-um-servidor) não precisa delas. Quem consegue ler esse arquivo, ou as variáveis do programa, consegue abrir tudo. No seu próprio computador, digitar é mais seguro.

## Outro lugar para o que é de todos

`CAPIOPS_HOME=/srv/capiops` coloca nessa pasta o que ficaria em `~/.local/share/capiops` e em `~/.config/capiops`. A [imagem do Docker](../server/docker.md) faz isso, com `/data`. Dentro de uma pasta assim, o capiops a encontra sozinho.

Sem ela, valem `XDG_DATA_HOME` e `XDG_CONFIG_HOME`, se você usa.
