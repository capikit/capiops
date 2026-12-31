# Aprovações

Com as aprovações, o que mexe em um servidor importante, como os de produção, espera até **outra pessoa** olhar e aprovar. É para [um servidor do capiops](server.md) que mais de uma pessoa usa, ou uma pessoa e um [agente de IA](../interfaces/ai.md). Fica desligado até um admin ligar.

## Ligar

Diga quais servidores ou grupos do projeto são protegidos:

```bash
cops config edit approval production
```

Mais de um vai com vírgulas: `production, db1`. Para desligar: `cops config reset approval`. No navegador, fica em **Settings** (configurações), no menu do projeto.

No seu próprio computador não faz nada, porque não há mais ninguém para aprovar.

## Pedir, olhar e aprovar

João é operator, e Maria é admin. João roda a tarefa como sempre:

```bash
cops run site --reason "The new prices"
```

Nada roda ainda. A resposta tem o número do pedido, e Maria usa esse número:

```bash
cops approval list
cops approval show 7 --check
cops approval approve 7
```

O primeiro mostra o que espera, o segundo o que mudaria nos servidores, sem mudar, e o terceiro roda. No navegador, é a página **Approvals** (aprovações), com um número no menu quando algo espera.

| Eu quero | Comando |
|---|---|
| Ver só o que espera | `cops approval list --state waiting` |
| Recusar, e dizer por quê | `cops approval refuse 7 --reason "Not on a Friday"` |
| Retirar o que eu pedi | `cops approval refuse 7` |
| Pedir, e ficar ali até alguém responder | `cops run site --wait` |

Em um script, um comando que espera termina com o código 3, e nada fica travado.

O histórico diz quem pediu e quem aprovou, e a [auditoria](audit.md) tem o que foi pedido, aprovado, recusado e retirado.

## O que espera

- Uma tarefa, `cops exec` e `--failed`, pelo terminal, pelo navegador, pela [API](../internals.md) e por um agente de IA.
- A execução inteira, se só um dos servidores dela for protegido.
- Um [agendamento](schedules.md) que chega a um servidor protegido, quando alguém o cria ou muda.

`--check` não espera. É para quem já pode rodar a tarefa.

## Quem aprova

Um admin do projeto, e nunca quem pediu. Há duas exceções:

- **O dono do servidor do capiops** pode aprovar o próprio pedido, porque a máquina já é dele.
- **O que um agente de IA pediu** pode ser aprovado pela pessoa que o deixou entrar, no navegador ou no terminal. Nenhum agente aprova nada.

## Com um agente de IA

Ana trabalha sozinha com um agente, e quer ver o que ele faz em produção. Ela liga as aprovações, e deixa o agente entrar [como operator](../interfaces/ai.md#o-quanto-um-agente-pode-fazer-lá):

```bash
cops config edit approval production
cops config edit agents operator
```

O agente roda o que quiser nos outros servidores. Em produção ele recebe um número e o endereço do pedido, e para ali. Ana abre no celular, olha o que mudaria, e aprova.

Para um agente, `--check` em um servidor protegido não roda nada da tarefa: o que depende da resposta de um comando aparece como desconhecido.

Conecte o agente [direto no servidor do capiops](../interfaces/ai.md#com-um-servidor), com uma chave só dele. Um que usa o seu terminal, com o seu `cops login`, pode se passar por você.

## O que é aprovado

Exatamente o que foi pedido: a tarefa, os servidores, as variáveis, `--sudo`, e a versão dos arquivos, do `hosts.yaml` para esses servidores, e dos módulos que não vêm prontos. Se algo muda antes de rodar, não roda, e é preciso pedir de novo. Instalar, atualizar, desativar ou ativar um [módulo](../tasks/official.md) que a tarefa usa encerra o pedido na hora.

- Roda uma vez, e só se alguém aprovar em 24 horas.
- Quem pediu ainda precisa poder rodar naquele momento. Se o usuário foi apagado, ou pode menos, não roda.
- Se o servidor do capiops para no meio, não roda uma segunda vez.
- Um pedido que veio em um [backup](../projects/backup.md) não vale mais.

Um agendamento aprovado roda todas as vezes sem pedir. Se a tarefa ou os servidores dele mudam, ele para até alguém aprovar de novo. Os que já existiam antes de você ligar as aprovações também esperam: abra cada um e peça.

## As senhas

- **As variáveis** que você dá ficam cifradas com o [cofre](../projects/vault.md). Quem aprova vê os nomes, e não os valores.
- **A senha do sudo** não é guardada, então `--ask-sudo` é recusado aqui. Guarde no cofre, e use `sudo_password` no `hosts.yaml`.
- **Um comando** do `cops exec` fica guardado como você escreveu, e o motivo também. Não coloque uma senha ali.

Se o cofre está fechado quando alguém aprova, nada roda e o pedido continua esperando.

## O que isso não impede

As aprovações evitam enganos e surpresas. Não seguram um admin que quer dar a volta nelas:

- **Um admin pode desligar,** ou tirar o servidor do grupo. Isso fica na auditoria, como `approval hosts`, com os servidores de antes e os de depois. Dê o papel de admin a poucas pessoas.
- **Quem entra no servidor de outro jeito** não passa pelo capiops. É também quem pode usar SSH no servidor do capiops.
- **Um passo com `here`** roda no servidor do capiops, e dali pode se conectar a qualquer coisa. Procure por ele antes de aprovar.
- **`--check` de uma pessoa** roda o que a tarefa diz que só lê, como `if` e `read_only`. Quem escreve a tarefa pode dizer isso de algo que muda o servidor.
- **Outro projeto** com o mesmo servidor tem a própria configuração. Proteja lá também.
- **Um valor trocado no cofre,** e o que um passo baixa ou cria enquanto roda, não são comparados.
