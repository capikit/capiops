# Problemas

## Ao conectar

**this host is not known yet, or its identity changed** (este servidor ainda não é conhecido, ou a identidade dele mudou)
Rode `cops host trust NAME`, ou aperte **See its identity** (ver a identidade dele) na página do servidor, e confirme. Se você já tinha se conectado a ele e não reinstalou o servidor, pare e descubra por que a identidade mudou.

**this server has another identity than the one that was known** (este servidor tem uma identidade diferente da que era conhecida)
É a mesma coisa: ele foi instalado de novo, ou não é o seu servidor. Se você tem certeza de que é o primeiro caso, rode o comando que a mensagem mostra, que esquece a antiga, e tente de novo.

**the host did not accept your SSH key or password** (o servidor não aceitou a sua chave SSH ou senha)
Tente `ssh user@address`. Se ele pedir uma senha, a sua chave ainda não está lá: `ssh-copy-id user@address` coloca. Se funciona lá e não aqui, confira `user`, `port` e `key` no `hosts.yaml`. Se a sua chave tem senha, use o `ssh-agent` ou o `key_password` [do cofre](projects/vault.md).

**address not found** (endereço não encontrado)
O `address` está errado, ou o nome não está no seu `~/.ssh/config`.

**the host did not answer in time** (o servidor não respondeu a tempo) ou **refused the connection on this port** (recusou a conexão nesta porta)
O servidor está desligado, há um firewall, uma VPN desconectada ou a porta está errada.

**um grupo novo, ou uma mudança no SSH do servidor, ainda não vale**
A conexão fica aberta por um minuto depois do último comando, e um usuário que foi colocado em um grupo só passa a fazer parte dele em uma conexão nova. Espere um minuto, ou desligue isso com `cops config edit ssh_seconds 0`.

## Com sudo

**sudo on this host asks for a password** (o sudo deste servidor pede uma senha)
Use `--ask-sudo` para digitá-la agora, ou guarde-a no cofre como `sudo_password`.

**the sudo password was not accepted** (a senha do sudo não foi aceita)
A senha está errada, ou o usuário não tem permissão para usar sudo.

## Com o cofre

**the vault is closed: the master password is missing** (o cofre está fechado: falta a senha mestra)
Em um terminal, ele pede a senha. Um script precisa de [uma variável](projects/projects.md#sem-digitar).

**that is not the master password of this vault** (essa não é a senha mestra deste cofre)
Ela é a mesma para todos os projetos. Para um backup, é a que você tinha no dia em que ele foi feito.

**only the server opens this vault** (só o servidor abre este cofre)
O comando foi rodado no computador do servidor do capiops, mas não por ele. Use-o [de outro computador](server/server.md#usar-do-seu-computador), ou no navegador.

**the key of this server is not the one of its vault** (a chave deste servidor não é a do cofre dele)
Os dados foram copiados de outro servidor, ou a chave se perdeu. Sem ela, as senhas não abrem: mova `/var/lib/capiops` para outro lugar, instale o servidor de novo e [traga um backup de volta](projects/backup.md#trazer-de-volta).

**the secret "x" is not in the vault** (o segredo "x" não está no cofre)
Guarde-o com `cops vault set x`, ou confira o nome em `cops vault list`.

## Nos arquivos

**something was not closed or separated** (algo não foi fechado ou separado)
Faltam aspas em volta de um `${{ ... }}` dentro de `{ }`. Escreva `{ to: "${{ dir }}/x" }`.

**invalid YAML near here** (YAML inválido perto daqui)
O erro está nessa linha ou logo depois dela. Quase sempre é um espaço a mais ou a menos no começo, ou um `:` no meio de um texto sem aspas.

**unknown module "x"** (módulo desconhecido)
O nome está escrito errado. Se for `module.x`, falta a pasta `modules/x/` com o seu `module.yaml`.

**"module.x" is an official module that is not in this project** ("module.x" é um módulo oficial que não está neste projeto)
Instale com `cops module install x`. Se ele está no `modules.yaml` e os arquivos não estão aqui, como em um clone novo, `cops module install` traz tudo o que o projeto usa. Veja [Módulos oficiais](tasks/official.md).

**the module "module.x" is disabled in this project** ("module.x" está desativado neste projeto)
Alguém o desativou com `cops module disable x`. Para usar de novo: `cops module enable x`.

**"x" is a module of this project: write module.x** ("x" é um módulo deste projeto: escreva module.x)
Os [módulos do projeto](tasks/modules.md) sempre se escrevem com `module.`, e os que vêm com o capiops, não.

**unknown option "x"** (opção desconhecida)
O nome está escrito errado, ou no lugar errado. Veja as de cada módulo com `cops module show copy`, ou em [Módulos prontos](tasks/builtin.md).

**There is no project yet** (ainda não há nenhum projeto)
Crie um com `cops init shop`, ou no navegador com `cops ui`.

**there is no project here** (não há nenhum projeto aqui)
Os comandos valem para o projeto da pasta em que você está. Entre nela, ou diga o nome dele: `--project shop`. `cops project list` mostra onde está cada um.

**is not in your list yet** (ainda não está na sua lista)
Você está em um projeto que o capiops não conhece, como um que veio do Git. Rode `cops init`.

**is not in ... anymore** (não está mais em ...)
A pasta desse projeto foi movida ou apagada. Se você a moveu, rode `cops init` no lugar novo. Se a apagou, tire-o da lista: `cops project delete shop`.

**Um comando mostra servidores diferentes dos que eu esperava**
Na pasta de um projeto, os comandos valem para ele. Fora dela, valem para o [servidor do capiops](server/server.md) em que você entrou. `cops status` diz qual é agora.

**is only for a capiops installed on a server** (é só para um capiops instalado em um servidor)
Usuários e chaves não existem no seu próprio computador, porque ali só há você. Veja [Em um servidor](server/server.md).

**sudo: cops: command not found** (comando não encontrado)
Alguns sistemas, como Rocky e Fedora, não procuram em `/usr/local/bin` com sudo. Diga o caminho completo: `sudo /usr/local/bin/cops server link`.

**no project was chosen** (nenhum projeto foi escolhido)
Em um servidor do capiops não há uma pasta que diga qual é: escolha com `cops use NAME`.

**the certificate of the server is not the one that you confirmed** (o certificado do servidor não é o que você confirmou)
Se o capiops foi instalado de novo lá, ou se os dados dele são novos, rode `cops login` de novo e compare a impressão digital. Se nada mudou lá, não continue: pode haver alguém no meio do caminho.

**does not accept this key anymore** (não aceita mais esta chave)
Ela foi apagada lá, ou o usuário foi. Rode `cops login` de novo.

**Onde estão os meus arquivos?** `cops status` mostra.

## Durante a execução

**A tarefa parou no meio.** O passo com `✗ failed` mostra a saída do comando. Corrija e rode de novo: o que já estava certo aparece como `ok` e não é refeito. Cada `run` sem `creates` roda mais uma vez.

**the output is kept in the vault, which is closed** (a saída está guardada no cofre, que está fechado)
A saída dos comandos só é guardada cifrada. Abra o cofre com `cops vault open` e olhe de novo.

**there was output, but it was not kept** (houve saída, mas ela não foi guardada)
O cofre não estava aberto quando rodou, então nada foi salvo, e não dá mais para ver. Para as próximas, crie o cofre com `cops vault init` e mantenha a senha mestra definida.

**the task x needs root** (a tarefa x precisa de root)
Uma tarefa que tem `sudo: true` foi usada por outra que não tem. Escreva `sudo: true` na que você executa.

**this host does not have the program that runs the module** (este servidor não tem o programa que roda o módulo)
O módulo está em Python ou em outra linguagem que o servidor não tem. Instale-a antes, com um passo `package`, ou escreva o módulo em shell.

**the module ended without an answer** (o módulo terminou sem uma resposta)
Ele precisa escrever a [resposta](tasks/modules.md#o-que-ele-responde) em uma única linha.

**no directory on this host allows running programs** (nenhuma pasta deste servidor permite rodar programas)
`/tmp`, `/var/tmp` e a pasta pessoal do usuário estão montadas com `noexec`. O capiops precisa de uma delas.

**stopped without notice** (parou sem aviso)
O terminal que a rodava foi morto. Os passos já feitos valem; rode a tarefa de novo.

## Antes de pedir ajuda

```bash
cops version
cops exec web1 -- uname -a
```

O primeiro diz a sua versão, com o commit e o dia do código dela, e o segundo, se a conexão funciona.
