# Sem instalar, com Docker

Com o Docker, você pode usar o `cops` sem instalar nada. É um bom jeito de experimentar o capiops, ou de usar em um computador que só tem o Docker. Para o dia a dia, [o programa instalado](../../../README.md#instalação) é mais simples e mais rápido. Para um servidor que fica ligado, só para você ou para uma equipe, veja [O servidor com Docker](../server/docker.md).

## Criar o comando

Cole esta linha no terminal, no bash ou no zsh. Ela cria uma função chamada `cops`, só nesse terminal. Se quiser, [leia a função](../../../deploy/docker.sh) antes:

```bash
source <(curl -fsSL https://raw.githubusercontent.com/capikit/capiops/main/deploy/docker.sh)
```

Depois, veja se funciona:

```bash
cops version
```

Cada vez que você digita `cops`, o Docker abre um contêiner, roda aquele comando na pasta em que você está e apaga o contêiner. A primeira vez demora mais, porque ele precisa baixar a imagem.

A função some quando você fecha o terminal. Para ficar com ela, copie a função [desse arquivo](../../../deploy/docker.sh) para o fim do seu `~/.zshrc` ou `~/.bashrc`.

Daqui em diante, siga [os primeiros cinco minutos](../../../README.md#os-primeiros-cinco-minutos). O painel web também funciona. Ele não abre o navegador sozinho, então abra o link que aparece:

```bash
cops ui
```

## O que a função faz

| Parte | Para que serve |
|---|---|
| `-v "$PWD:$PWD" -w "$PWD"` | O contêiner enxerga a pasta em que você está, e o seu projeto fica nela |
| `--mount` com `~/.ssh` e `readonly` | Ele usa as suas chaves SSH e o seu `~/.ssh/config`, sem poder mudar nada neles |
| `-v capiops-cli:/data` | O cofre e a lista de projetos ficam em um volume do Docker, de um comando para o outro |
| `--network host` | Ele alcança os mesmos servidores que o seu computador |
| `input` | Ele pode fazer perguntas no terminal, e também funciona em um pipe, como em `cops host list \| grep web` |
| `-e TERM -e COLORTERM` | Ele sabe quais cores o seu terminal tem |
| `--entrypoint cops` | Ele roda só o comando que você digitou. Sozinha, a imagem inicia um servidor |

## O que é diferente

- **Ele só enxerga a pasta em que você está.** Entre na pasta do projeto antes de cada comando, porque o `--project` não encontra um que está em outro lugar. O mesmo vale para as pastas de `task_dirs`, `host_dirs` e `module_dirs`.
- **O cofre não fica aberto.** O contêiner some depois de cada comando, então cada um que precisa de uma senha do cofre pede a senha mestra de novo.
- **`hosts: here` e `here` são o contêiner**, e não o seu computador.
- **O editor é o `vi`**, porque a imagem não tem o seu. Você também pode editar os arquivos do projeto como sempre, fora do contêiner.
- **Uma chave SSH com senha** precisa ter essa senha no cofre, em `key_password`, porque o contêiner não enxerga o seu `ssh-agent`.

É preciso ter Linux, e o seu usuário tem que ter o número 1000, que é o do primeiro usuário de um computador. Para ver o seu, rode `id -u`.

## Atualizar e remover

Para ter a versão mais nova:

```bash
docker pull ghcr.io/capikit/capiops:latest
```

Para remover o que ele guarda, feche o terminal com a função e apague o volume. **Isso apaga para sempre as senhas do cofre e a lista de projetos.** Os arquivos dos seus projetos continuam:

```bash
docker volume rm capiops-cli
```
