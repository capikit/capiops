# Usuários

Quando o capiops está [em um servidor](server.md), crie um usuário para cada pessoa que vai usar, e escolha quais projetos ela vê e o que pode fazer em cada um. No seu próprio computador não há usuários, porque só existe você.

## Criar um usuário

Este comando deixa a Maria rodar as tarefas do projeto `shop` nos servidores do grupo `web`:

```bash
cops user create maria --full-name "Maria Silva" --email maria@example.com --project shop --role operator --on web
```

A resposta traz o endereço do servidor e um código. Mande os dois para ela, de um jeito reservado. Ela abre o endereço no navegador, escolhe **Tenho um código** e digita o nome de usuário dela, o código e uma senha que ela mesma escolhe. **Você nunca fica sabendo a senha de outra pessoa.** O código vale por 3 dias e uma vez só, e não aparece de novo.

Depois de entrar, ela também pode conectar o terminal, com o [`cops login`](server.md#usar-do-seu-computador).

Você não precisa de um usuário novo: quem [cadastrou o servidor](server.md#instalar) é o dono, que faz tudo e não pode ser apagado. Para dividir esse trabalho, crie um admin de todos os projetos:

```bash
cops user create joao --role admin --all-projects
```

No painel web, tudo isto fica em **Usuários**. Os comandos desta página valem para o servidor em uso, que é o que o `cops use` mostra.

## O nome, o nome de usuário e o e-mail

| | Para que serve | Pode mudar? |
|---|---|---|
| **Nome completo** | É como a pessoa aparece nas telas, como em Maria Silva. Sem ele, aparece o nome de usuário | Sim |
| **Nome de usuário** | Para entrar, e para dizer quem é a pessoa nos comandos e na auditoria. Só letras minúsculas, números e `_`, sem espaços nem acentos, até 40 | Não |
| **E-mail** | Opcional. Para entrar com ele também, no lugar do nome de usuário. Dois usuários nunca têm o mesmo | Sim |

Cada pessoa muda o próprio nome completo e o e-mail em **Configurações**, em **Editar seus dados**. Um admin de todos os projetos muda os das outras pessoas em **Usuários**, ou no terminal. Um e-mail vazio tira o que estava lá:

```bash
cops user edit maria --full-name "Maria Souza" --email maria@example.com
cops user edit maria --email ""
```

O capiops não manda mensagem para o e-mail, nem confere se ele é mesmo da pessoa. Por isso ninguém entra só com ele: a senha é sempre necessária.

## O que cada papel pode fazer

| | viewer | operator | admin |
|---|---|---|---|
| Ver os servidores, as tarefas, os arquivos e o que rodou, com as saídas | sim | sim | sim |
| Rodar as tarefas que existem, nos servidores de `--on`: todas ou [só algumas](#só-algumas-tarefas) | | sim | sim |
| Parar uma execução | | só as próprias | sim |
| Rodar qualquer comando com `exec`, mudar arquivos e configurações | | | sim |
| Guardar, trocar e apagar o que está no cofre | [se você deixar](#cuidar-do-cofre) | [se você deixar](#cuidar-do-cofre) | sim |
| Adicionar servidores | | | sim |

Um viewer vê a saída de tudo o que rodou, em todos os servidores do projeto. Lembre-se disso se alguma tarefa mostra algo privado.

**Dê o papel de admin só a quem você confiaria o servidor inteiro, mesmo que seja em um projeto só.** O painel mostra apenas aquele projeto para essa pessoa, mas uma tarefa pode [rodar comandos no próprio servidor do capiops](../tasks/tasks.md#here), onde estão os outros projetos. Para dar só uma parte, use operator.

Não existe um papel só para editar tarefas, porque quem escreve uma tarefa pode rodar qualquer coisa nos servidores.

O que é de todos os projetos exige um admin de todos eles (`--all-projects`): criar projetos, cuidar dos usuários e das configurações gerais, criar, abrir e mudar o cofre, e fazer o backup de tudo.

## Em quais projetos

Um usuário só vê os [projetos](../projects/projects.md) que você liberar, e o papel pode ser diferente em cada um. A Maria pode rodar tarefas em `shop`, só olhar o `clinic` e nem saber que existe um terceiro projeto.

```bash
cops user edit maria --project clinic --role viewer
cops user edit maria --project clinic --no-access
```

O primeiro comando dá acesso ao `clinic`, e o segundo tira. Com `--all-projects`, a pessoa recebe todos, inclusive os que você criar depois.

## Só algumas tarefas

Um operator pode rodar todas as tarefas do projeto, inclusive as que forem criadas depois. Para liberar só algumas, use `--tasks`. Uma equipe de suporte, por exemplo, pode reiniciar o site e olhar o disco, mas não publicar uma versão nova:

```bash
cops user create maria --project shop --role operator --on web --tasks restart-nginx,check-disk
cops user edit maria --project shop --tasks restart-nginx,check-disk,clean-logs
cops user edit maria --project shop --tasks all
```

O último comando libera todas as tarefas de novo. Separe os nomes com vírgulas e use Tab para completar. No painel web, escolha as tarefas em **Usuários**, que também é o único lugar onde dá para escolher uma tarefa com vírgula no nome.

A pessoa continua vendo as outras tarefas, mas não consegue rodar nenhuma delas: nem no terminal, nem no navegador, nem pela API, nem com um agente de IA.

- **A lista guarda nomes.** Se uma tarefa muda de nome ou é apagada, o nome antigo fica na lista e não libera nada. Mas, se alguém criar outra tarefa com aquele nome, ela já nasce liberada. Tire da lista os nomes antigos.
- **Uma tarefa que chama outra**, com [`task:`](../tasks/tasks.md), roda inteira, mesmo que a outra não esteja na lista.
- **`all` quer dizer todas as tarefas.** Se uma das suas se chama mesmo `all`, mude o nome dela antes de tentar liberar só essa.
- **Funciona em um projeto de cada vez.** Um operator de todos os projetos roda todas as tarefas.
- **Os [agendamentos](schedules.md) não olham essa lista**, porque só um admin cria agendamentos.

Se você quer que alguém olhe antes de uma tarefa rodar em certos servidores, use as [aprovações](approvals.md).

## Cuidar do cofre

Uma pessoa pode cuidar das chaves SSH, das senhas e dos tokens de um projeto sem ser admin. Dê a marca `vault` a um viewer ou a um operator. O segundo comando tira:

```bash
cops user edit maria --project shop --vault
cops user edit maria --project shop --vault=false
```

Também funciona no `cops user create`. Um admin não precisa dela, porque já cuida do cofre.

| Com a marca, a pessoa pode | Não pode |
|---|---|
| Criar um segredo de qualquer [tipo](../projects/vault.md#o-que-dá-para-guardar), também com `--generate` | Ver um valor, nem o que ela mesma guardou |
| Trocar, descrever e apagar, e escolher quando vence | Adicionar um servidor, mudar o `hosts.yaml` ou testar uma credencial em um servidor: só um admin faz isso |
| Ver onde cada um é usado, e as chaves públicas | [Liberar para as tarefas](../projects/vault.md#a-chave-privada-e-as-tarefas) uma chave privada que já está no cofre. Só consegue com uma chave que está guardando agora, de um arquivo dela |

**Quem troca ou apaga a chave dos servidores pode deixar o capiops do lado de fora de todos.** Dê a marca a alguém que sabe disso. A [auditoria](audit.md) diz quem mudou o quê.

Um operator sem a marca usa os segredos por meio das tarefas, e vê só os nomes que estão nos arquivos.

## O que um operator pode mudar em uma tarefa

Um operator roda a tarefa como ela foi escrita e só preenche as variáveis que estão sem valor. As que já têm um valor não podem ser mudadas. Ele também não pode pedir `sudo` se a tarefa não tiver, nem pegar um arquivo do servidor do capiops que esteja fora do projeto.

Uma tarefa pode usar o que está no cofre sem que o operator veja.

**Se você escreve tarefas para operators, pense nas variáveis sem valor**, porque quem escolhe o que vai nelas é o operator. Em `run` e em `cron`, um valor nunca vira um comando. Mas tenha cuidado quando a tarefa usa o valor:

- como um caminho, o nome de um pacote ou o nome de outra tarefa;
- dentro de um arquivo que é um script;
- em um comando que outro shell vai ler, como `bash -c "..."` e `ssh host "..."`.

## No dia a dia

| Eu quero | Comando |
|---|---|
| Ver quem tem acesso e quando entrou pela última vez | `cops user list` |
| Mudar o nome completo ou o e-mail | `cops user edit maria --full-name "Maria Souza"` |
| Mudar onde alguém pode rodar tarefas | `cops user edit maria --project shop --on web,db` |
| Mudar quais tarefas alguém pode rodar | `cops user edit maria --project shop --tasks check-disk` |
| Deixar alguém [cuidar do cofre](#cuidar-do-cofre) | `cops user edit maria --project shop --vault` |
| Mudar o papel | `cops user edit maria --project shop --role viewer` |
| Tirar um projeto de alguém | `cops user edit maria --project shop --no-access` |
| Convidar de novo quem perdeu a senha ou o código | `cops user invite maria` |
| Remover alguém | `cops user delete maria` |

Tudo passa a valer na hora.

Para ver quem rodou cada coisa, use `cops execution list`. Quando não aparece nenhum nome, foi no terminal do próprio servidor, ou foi o dono antes de ter um nome. Quem mudou o quê está na [auditoria](audit.md). Não procure isso nos logs de cada servidor: lá, todos entram com a mesma chave SSH.

Estes usuários são só do capiops. Para criar um usuário do Linux dentro dos servidores, use o módulo [`user`](../tasks/builtin.md) em uma tarefa.

## Senhas

Cada pessoa muda a própria senha em **Configurações**, no painel web, com **Trocar a senha**. Ele pede a senha atual, e os outros navegadores daquela pessoa precisam entrar de novo. As chaves dos terminais e dos programas continuam valendo.

Uma senha tem pelo menos 10 caracteres. Depois de muitas tentativas erradas, a página pede para esperar um pouco. Isso não impede quem já tinha entrado antes no mesmo navegador.

### Quem perdeu a senha

Mande outro convite:

```bash
cops user invite maria
```

A senha que ela tinha para de funcionar na hora, junto com todos os navegadores, chaves e passkeys dela e a segunda etapa, e ela escolhe outra com o código novo. Use o mesmo comando se o código se perdeu ou se os 3 dias já passaram.

Você não pode convidar a si mesmo. Se perdeu a sua senha, outro admin faz isso. [O dono](server.md#se-o-dono-perder-a-senha) pede um código no próprio servidor.

### Usuários de antes das senhas

Eles continuam podendo fazer o que faziam, e os terminais deles continuam funcionando. Para entrar pelo navegador, precisam de um convite, com este mesmo comando. Ele também cancela o token do link que eles tinham. Até lá, esse token ainda serve como chave para programas, mas não abre o navegador.

## Chaves para programas

Um script, ou outro programa que usa a [API](../internals.md#a-api), precisa de uma chave. Crie uma para cada programa, para poder cancelar só aquela:

```bash
cops key create capiflow --read-only
```

Com `--read-only`, a chave vê tudo o que você vê e não muda nada. Sem essa opção, ela faz tudo o que você faz.

| Eu quero | Comando |
|---|---|
| Criar uma chave que faz tudo o que eu faço | `cops key create backup_script` |
| Ver as minhas chaves e quando cada uma foi usada pela última vez | `cops key list` |
| Cancelar uma chave | `cops key delete capiflow` |

Dá para fazer o mesmo em **Configurações**, no painel web. Cada pessoa só vê as próprias chaves, e uma chave nunca pode mais do que o usuário dela.

O programa envia a chave em cada pedido, no cabeçalho `Authorization: Bearer cops_...`. Todas começam com `cops_`, para que uma chave esquecida em um arquivo ou em um log seja fácil de reconhecer.

O servidor não guarda as senhas, os códigos e as chaves, só um hash, um código que basta para conferir cada um. É por isso que ele não consegue mostrar um deles de novo.
