# Aprovações

Com as aprovações, uma tarefa que mexe em um servidor importante, como os de produção, espera até **outra pessoa** olhar e dizer sim. Elas são úteis quando mais de uma pessoa usa o mesmo [servidor do capiops](server.md), ou quando um [agente de IA](../interfaces/ai.md) trabalha para você. Ficam desligadas até um admin ligar.

No seu próprio computador essa configuração não faz nada, porque não há mais ninguém para aprovar.

## Ligar

Diga quais servidores ou grupos do projeto são protegidos:

```bash
cops config edit approval production
```

Se for mais de um, separe com vírgulas: `production, db1`. No navegador, fica em **Settings** (configurações), no menu do projeto. Para desligar as aprovações, rode `cops config reset approval`.

Se um desses nomes sair do `hosts.yaml` mais tarde, todos os servidores do projeto passam a ser protegidos, porque o capiops não tem como saber quais você queria. Corrija a configuração e tudo volta ao normal.

## Pedir, olhar e aprovar

Neste exemplo, João é operator e Maria é admin. João roda a tarefa como sempre, e pode dizer o motivo:

```bash
cops run site --reason "The new prices"
```

Como a tarefa mexe em um servidor protegido, nada roda ainda. João recebe o número do pedido:

```
warning: nothing ran yet: it waits for approval, as the request 7, because it reaches a protected host: web1
An admin can approve it with `cops approval approve 7`, or in the browser. To follow it: `cops approval show 7`
```

Maria vê o que está esperando, olha o que mudaria nos servidores e aprova. A tarefa roda nesse momento:

```bash
cops approval list
cops approval show 7 --check
cops approval approve 7
```

No navegador, tudo isso fica na página **Approvals** (aprovações). O menu mostra um número quando há algo esperando.

| Eu quero | Comando |
|---|---|
| Ver só o que está esperando | `cops approval list --state waiting` |
| Recusar e dizer por quê | `cops approval refuse 7 --reason "Not on a Friday"` |
| Desistir do que eu pedi | `cops approval refuse 7` |
| Pedir e ficar ali até alguém responder | `cops run site --wait` |

Sem o `--wait`, o comando não prende o terminal: ele termina com o código 3, que um script pode conferir.

## Quem pode aprovar

Qualquer admin do projeto, menos quem pediu. Há duas exceções:

- **O dono do servidor do capiops** pode aprovar o próprio pedido, porque a máquina já é dele.
- **Quem deixou um agente de IA entrar** pode aprovar o que o agente pediu, no navegador ou no terminal. Um agente nunca aprova nada.

## Com um agente de IA

Imagine que Ana trabalha sozinha com um agente e quer ver o que ele faz em produção. Ela protege os servidores e limita os agentes ao papel de [operator](../interfaces/ai.md#o-quanto-um-agente-pode-fazer-lá):

```bash
cops config edit approval production
cops config edit agents operator
```

Nos outros servidores, o agente roda as tarefas que quiser. Em produção, ele recebe o número e o endereço do pedido, e para ali. Ana abre o endereço no celular, olha o que mudaria e aprova.

**Conecte o agente [direto ao servidor do capiops](../interfaces/ai.md#com-um-servidor), com uma chave só dele.** Se ele usar o seu terminal, onde você fez `cops login`, o servidor não tem como saber que não é você.

Quando um agente usa `--check` em um servidor protegido, o capiops não roda nada da tarefa ali. O que depende da resposta de um comando aparece como desconhecido.

## O que precisa esperar

- Tarefas, `cops exec` e `--failed`, pelo terminal, pelo navegador, pela [API](../internals.md) ou por um agente de IA. Se só um dos servidores for protegido, a execução inteira espera.
- Um [agendamento](schedules.md) que mexe em um servidor protegido, quando alguém cria ou muda esse agendamento.

O `--check` não espera, porque é feito para não mudar nada. Só pode usar quem já pode rodar a tarefa.

### Agendamentos

Depois de aprovado, um agendamento roda todas as vezes sem pedir de novo. Se a tarefa ou os servidores dele mudarem, ele para até alguém aprovar outra vez.

**Os agendamentos que já mexiam nesses servidores antes de você ligar as aprovações também param.** Para pedir a aprovação de cada um, abra e salve o agendamento no navegador, ou rode `cops schedule edit nightly --resume`.

## Até quando vale uma aprovação

Alguém precisa responder em 24 horas, e a aprovação vale para uma execução. O que roda é exatamente o que foi pedido. Se alguma destas coisas mudar antes, nada roda e é preciso pedir de novo:

- a tarefa, os servidores, as variáveis e o `--sudo`;
- os arquivos da tarefa e o que o `hosts.yaml` diz desses servidores;
- os [módulos](../tasks/official.md) que não vêm com o capiops. Instalar, atualizar, desativar ou ativar um módulo que a tarefa usa encerra o pedido na hora.

O pedido também acaba se o usuário de quem pediu foi apagado ou não pode mais rodar aquela tarefa. Se o servidor do capiops parar no meio da execução, ela não roda uma segunda vez. Um pedido que veio em um [backup](../projects/backup.md) não vale.

O histórico mostra quem pediu e quem aprovou. A [auditoria](audit.md) tem também o que foi recusado e as desistências.

## As senhas

**Não escreva uma senha no `cops exec` nem no motivo**, porque os dois ficam guardados como você escreveu.

- **As variáveis** ficam criptografadas no [cofre](../projects/vault.md). Quem aprova vê os nomes delas, mas não os valores.
- **A senha do sudo** nunca é guardada, então `--ask-sudo` é recusado aqui. Guarde a senha no cofre e use `sudo_password` no `hosts.yaml`.

Se o cofre estiver fechado quando alguém aprovar, nada roda e o pedido continua esperando.

## O que elas não impedem

As aprovações evitam enganos e surpresas. Elas não seguram um admin que queira passar por cima delas, então dê esse papel a poucas pessoas.

- **Um admin pode desligar as aprovações** ou tirar um servidor do grupo. Isso fica na auditoria, como `approval hosts`, com os servidores protegidos de antes e de depois.
- **Quem entra no servidor protegido por outro caminho** não passa pelo capiops. O mesmo vale para quem pode usar SSH no servidor do capiops.
- **Um passo com `here`** roda no servidor do capiops e, de lá, pode se conectar a qualquer coisa. Veja se há algum antes de aprovar.
- **O `--check` de uma pessoa** roda as partes que a tarefa diz que só leem, como `if` e `read_only`. Quem escreve a tarefa pode dizer isso, sem ser verdade, de algo que muda o servidor.
- **Outro projeto com o mesmo servidor** tem a própria configuração. Proteja o servidor lá também.
- **Algumas mudanças não são percebidas**: um valor trocado no cofre, e o que um passo baixa ou cria enquanto roda.
