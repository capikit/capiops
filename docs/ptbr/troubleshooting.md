# Problemas

Procure um pedaço da mensagem que apareceu na sua tela, com `Ctrl+F`. Embaixo de cada mensagem está o motivo, e depois o que fazer.

Se a sua mensagem não está aqui, `cops status` mostra em qual projeto ou servidor os comandos estão valendo, e `cops lint` procura erros nos arquivos.

## Ao conectar

### `this host is not known yet, or its identity changed`

*Este servidor ainda não é conhecido, ou a identidade dele mudou.* Cada servidor tem uma identidade própria, que o capiops confere antes de se conectar. Ou ninguém confirmou ainda a identidade deste, ou ela não é mais a mesma.

- **Se é a primeira vez,** rode `cops host trust NAME` e confirme. No navegador, abra a página do servidor e clique em **See its identity** (ver a identidade), em **Details** (detalhes).
- **Se você já tinha se conectado a ele** e não reinstalou o servidor, pare. Descubra por que a identidade mudou antes de continuar, porque pode haver outro computador respondendo no lugar dele.

### `this server has another identity than the one that was known`

*Este servidor tem uma identidade diferente da que era conhecida.* O servidor foi reinstalado, ou outro computador está respondendo no lugar dele.

Se você tem certeza de que ele foi reinstalado, rode o comando que a mensagem mostra. O comando esquece a identidade antiga, e aí você pode tentar de novo. Se não tem certeza, não se conecte.

### `the host did not accept your SSH key or password`

*O servidor não aceitou a sua chave SSH ou senha.* O usuário, a chave ou a senha não é a certa para esse servidor. Para descobrir qual, tente sem o capiops: `ssh user@address`.

- **Se ele pedir uma senha,** a sua chave ainda não está lá. Rode `ssh-copy-id user@address` para colocar.
- **Se o servidor tem [`access`](projects/hosts.md#como-o-capiops-entra),** a chave é a do cofre, e não a sua. Veja a parte pública e o usuário dela com `cops vault show NAME`, e [coloque no servidor](projects/vault.md#entrar-nos-servidores-com-uma-chave-ssh). Se alguém trocou essa chave com `--force`, os servidores ainda têm a antiga.
- **Se você usa um [servidor do capiops](server/server.md) e não há `access`,** a chave é a desse servidor. Um administrador vê essa chave com `cops status`. Coloque essa linha no fim do arquivo `~/.ssh/authorized_keys` do servidor que recusou, ou passe a usar uma [chave do cofre](projects/vault.md#entrar-nos-servidores-com-uma-chave-ssh).
- **Se funcionar assim e não no capiops,** confira `user`, `port`, `key` e `access` no `hosts.yaml`, também em `defaults`. Um `user` escrito ali vale mais que o da credencial.
- **Se a sua chave tem senha,** use o `ssh-agent`, ou guarde a chave com a senha dela no [cofre](projects/vault.md#guardar-o-que-você-já-tem) e use em `access`.

### `address not found`

*Endereço não encontrado.* O `address` no `hosts.yaml` está errado, ou é um nome que não está no seu `~/.ssh/config`. Corrija com `cops host edit`.

### `the host did not answer in time`

*O servidor não respondeu a tempo.* O servidor está desligado, ou algo no caminho impede a conexão. Confira se ele está ligado, se a sua VPN está conectada e se não há um firewall bloqueando.

### `the host refused the connection on this port`

*O servidor recusou a conexão nesta porta.* Existe um computador nesse endereço, mas o SSH não responde nessa porta. Confira a `port` no `hosts.yaml`, se o SSH está rodando lá, e o firewall.

### Um grupo novo, ou uma mudança no SSH do servidor, ainda não vale

O capiops mantém a conexão aberta por um minuto depois do último comando, e a mudança só vale em uma conexão nova. Por exemplo, um usuário que você colocou em um grupo só faz parte dele na próxima vez que entrar.

Espere um minuto e tente de novo. Se isso acontece sempre, desligue com `cops config edit ssh_seconds 0`. Aí cada comando se conecta de novo, e fica um pouco mais lento.

## Com sudo

### `sudo on this host asks for a password`

*O sudo deste servidor pede uma senha.* A tarefa ou o comando precisa de root, e o usuário desse servidor tem que digitar uma senha para isso. Use `--ask-sudo` para digitar agora, ou guarde a senha [no cofre](projects/vault.md) como `sudo_password`, para não precisar digitar de novo.

### `the sudo password was not accepted`

*A senha do sudo não foi aceita.* A senha está errada, ou o usuário não tem permissão para usar sudo. Entre com `cops ssh NAME` e teste `sudo -v` lá.

### `sudo: cops: command not found`

*Comando não encontrado.* Alguns sistemas, como Rocky e Fedora, não procuram em `/usr/local/bin` quando você usa sudo. Escreva o caminho completo: `sudo /usr/local/bin/cops server setup`.

## Com o cofre

### `the vault is closed: the master password is missing`

*O cofre está fechado: falta a senha mestra.* Algo precisa do cofre, e ninguém pôde digitar a senha mestra. Em um terminal, o capiops pede a senha. Em um script, passe a senha com [uma variável](projects/projects.md#sem-digitar).

### `that is not the master password of this vault`

*Essa não é a senha mestra deste cofre.* A senha está errada. Existe uma só, para todos os projetos. Quando você restaura um backup, a certa é a que você tinha no dia em que o backup foi feito.

### `only the server opens this vault`

*Só o servidor abre este cofre.* Você rodou o comando dentro do computador do servidor do capiops, mas só o próprio servidor tem a chave desse cofre. Use [do seu computador](server/server.md#usar-do-seu-computador), com `cops login`, ou no navegador.

### `the key of this server is not the one of its vault`

*A chave deste servidor não é a do cofre dele.* Os dados foram copiados de outro servidor, ou a chave se perdeu. Sem essa chave, não dá para abrir o cofre.

1. Mova `/var/lib/capiops` para outro lugar, sem apagar.
2. Instale o servidor de novo.
3. [Traga um backup de volta](projects/backup.md#trazer-de-volta).

### `the secret "x" is not in the vault`

*O segredo "x" não está no cofre.* Um arquivo usa um nome que não foi guardado, que foi guardado de outro jeito ou que foi apagado. Veja os nomes com `cops vault list`. Se estiver faltando, guarde com `cops vault set x`. Quando o nome está em `access`, ele precisa ser uma chave SSH ou um login: `cops vault set x --kind ssh_key --generate`.

### `the secret "x" has more than one field, so say which one`

*O segredo "x" tem mais de um campo, então diga qual.* Ele tem partes, como um usuário e uma senha. Escreva a que você quer, como em `${{ vault.x.password }}`. A mensagem mostra as que existem.

### `private_key of the secret "x" is not for tasks`

*A private_key do segredo "x" não é para tarefas.* Esta chave SSH só entra nos servidores, com `access`. Uma tarefa não consegue ler a chave, para ninguém mostrar na saída. Se a tarefa precisa mesmo de uma chave privada, veja [A chave privada e as tarefas](projects/vault.md#a-chave-privada-e-as-tarefas).

## Nos arquivos

### `something was not closed or separated`

*Algo não foi fechado ou separado.* Quase sempre é um `${{ ... }}` dentro de `{ }` sem aspas. Coloque as aspas: `{ to: "${{ dir }}/x" }`.

### `invalid YAML near here`

*YAML inválido perto daqui.* O erro está nessa linha ou logo depois dela. Procure um espaço a mais ou a menos no começo da linha, ou um `:` no meio de um texto. Um texto com `:` precisa de aspas em volta.

### `unknown module "x"`

*Módulo desconhecido.* O nome está escrito errado, ou o módulo não está no projeto. Veja os que você pode usar com `cops module list`. Se for `module.x`, o projeto precisa da pasta `modules/x/` com um `module.yaml` dentro.

### `"module.x" is an official module that is not in this project`

*É um módulo oficial que não está neste projeto.* Os módulos oficiais não vêm dentro do capiops: cada projeto instala os que usa. Rode `cops module install x`. Veja [Módulos oficiais](tasks/official.md).

Se você acabou de clonar o projeto, `cops module install` sem um nome traz tudo o que está no `modules.yaml` dele.

### `the module "module.x" is disabled in this project`

*O módulo está desativado neste projeto.* Alguém desativou com `cops module disable x`. Se ele já pode ser usado de novo, rode `cops module enable x`.

### `"x" is a module of this project: write module.x`

*É um módulo deste projeto: escreva module.x.* Os [módulos do projeto](tasks/modules.md) sempre têm `module.` antes do nome, para não serem confundidos com os que vêm com o capiops. Escreva `module.x` no passo.

### `unknown option "x"`

*Opção desconhecida.* A opção está escrita errado, ou no lugar errado, como dentro do módulo quando deveria estar ao lado dele. Veja as opções de um módulo com `cops module show copy`, ou em [Módulos prontos](tasks/builtin.md).

## Projetos e servidores

### Onde estão os meus arquivos?

Rode `cops status`. Ele mostra onde está cada coisa.

### `There is no project yet`

*Ainda não há nenhum projeto.* O capiops precisa de um projeto para saber de quais servidores cuidar. Crie um com `cops init shop`.

### `there is no project here`

*Não há nenhum projeto aqui.* Os comandos valem para o projeto da pasta em que você está, e esta pasta não faz parte de um. Entre na pasta do projeto, ou diga o nome dele com `--project shop`. Para ver onde está cada projeto, rode `cops project list`.

### `is not in your list yet`

*Ainda não está na sua lista.* Você está na pasta de um projeto que o capiops não conhece, por exemplo um que você acabou de clonar com o Git. Rode `cops init` ali. Os arquivos continuam como estão.

### `the project "shop" is not in ... anymore`

*O projeto não está mais nesse lugar.* A pasta do projeto foi movida ou apagada.

- **Se você moveu a pasta,** rode `cops init --name shop` no lugar novo.
- **Se você apagou a pasta,** tire o projeto da lista com `cops project delete shop`.

### Um comando mostra servidores diferentes dos que eu esperava

Na pasta de um projeto, os comandos valem para esse projeto. Em qualquer outro lugar, valem para o [servidor do capiops](server/server.md) em que você entrou. Rode `cops status` para ver qual é agora.

### `is only for a capiops installed on a server`

*É só para um capiops instalado em um servidor.* Alguns comandos, como os de usuários e chaves, não fazem sentido no seu próprio computador, porque ali só há você. Para usar esses comandos, instale o capiops [em um servidor](server/server.md).

### `no project was chosen`

*Nenhum projeto foi escolhido.* Em um servidor do capiops não há uma pasta que diga qual projeto você quer. Escolha um com `cops use NAME`.

### `the certificate of the server is not the one that you confirmed`

*O certificado do servidor não é o que você confirmou.* O capiops foi reinstalado nesse servidor ou os dados dele são novos, ou então há alguém entre você e o servidor.

- **Se ele foi reinstalado,** rode `cops login` mais uma vez, e compare a impressão digital com a que o servidor mostra.
- **Se nada mudou lá,** não continue, e descubra o que está respondendo no lugar dele.

### `does not accept this key anymore`

*Não aceita mais esta chave.* A chave deste terminal foi apagada no servidor, ou o seu usuário foi. Rode `cops login` de novo. Se não conseguir entrar, fale com o admin.

## Durante a execução

### A tarefa parou no meio

Um passo falhou. Procure por `✗ failed`: logo abaixo está a saída do comando. Corrija o problema e rode a tarefa de novo.

Você pode repetir sem medo os passos que já estavam certos, porque eles aparecem como `ok` e não são refeitos. A exceção é um `run` sem `creates`, que roda todas as vezes.

### `the output is kept in the vault, which is closed`

*A saída está guardada no cofre, que está fechado.* A saída dos comandos é guardada com criptografia, porque pode ter algo particular. Abra o cofre com `cops vault open` e olhe de novo.

### `there was output, but it was not kept`

*Houve saída, mas ela não foi guardada.* O cofre não estava aberto quando o comando rodou, então não deu para guardar a saída, e não há como recuperar. Para as próximas vezes, crie o cofre com `cops vault init` e deixe aberto enquanto algo roda. Em um script, [passe a senha mestra](projects/projects.md#sem-digitar).

### `the task x needs root`

*A tarefa x precisa de root.* A tarefa que você rodou usa outra que tem `sudo: true`, mas ela própria não tem. Escreva `sudo: true` na tarefa que você roda.

### `this host does not have the program that runs the module`

*Este servidor não tem o programa que roda o módulo.* O módulo foi escrito em uma linguagem que o servidor não tem, como Python. Instale essa linguagem antes, com um passo `package`, ou escreva o módulo em shell.

### `the module ended without an answer`

*O módulo terminou sem uma resposta.* Um módulo precisa escrever a [resposta](tasks/modules.md#o-que-ele-responde) em uma única linha, e este não escreveu. Se o módulo é seu, confira se ele sempre chega até essa linha.

### `no directory on this host allows running programs`

*Nenhuma pasta deste servidor permite rodar programas.* O capiops precisa rodar um programa pequeno no servidor. `/tmp`, `/var/tmp` e a pasta pessoal do usuário estão todas montadas com `noexec`, que não deixa nenhum programa rodar ali. Tire o `noexec` de uma delas.

### `the program that was running this stopped without notice`

*O programa que rodava isto parou sem aviso.* O terminal ou o programa que rodava a tarefa foi encerrado à força. Os passos que terminaram continuam valendo, então rode a tarefa de novo.

## Antes de pedir ajuda

Rode estes dois comandos e envie o que eles mostrarem:

```bash
cops version
cops exec web1 -- uname -a
```

O primeiro mostra a sua versão, com o commit e o dia do código. O segundo mostra se a conexão funciona. Tire os nomes ou endereços que você não quer compartilhar.
