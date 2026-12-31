# Auditoria

A auditoria mostra quem mudou o quê no capiops, quando e de onde. Use quando algo está diferente e você quer saber quem mexeu. Não é preciso ligar nada: toda mudança fica registrada, seja pelo terminal, pelo navegador, pela [API](../internals.md) ou por um [agente de IA](../interfaces/ai.md).

```bash
cops audit list
```

As mudanças mais recentes aparecem primeiro:

```
WHEN              WHO        FROM        PROJECT  WHAT               CHANGE
2026-12-30 14:10  ana        192.0.2.50  shop     config edit forks  7 → 8
2026-12-30 14:02  ana        192.0.2.50           user create maria  shop: viewer
```

No navegador, é a página **Audit** (auditoria). Ela também funciona no seu próprio computador, onde todas as mudanças são suas.

A auditoria é sobre o próprio capiops. Para ver o que rodou nos servidores, use o histórico: `cops execution list`.

## Encontrar uma mudança

Você pode juntar mais de uma destas opções:

| Eu quero ver | Opção |
|---|---|
| Só um projeto | `--project shop` |
| Só uma pessoa | `--user maria`, ou `--user owner` para o dono |
| Só a partir de uma data | `--since 7d`, `--since 12h` ou `--since 2026-12-01` |
| Só até uma data | `--until 2026-12-31`. O dia inteiro conta |
| Mais do que as últimas 20 linhas | `--limit 200`, até 500 |
| Os dados, para outro programa | `-o json` |

## O que fica registrado

| Sobre | O que você encontra |
|---|---|
| Pessoas | Quem cadastrou o servidor, usuários novos, o que cada um podia fazer antes e depois, convites, trocas de senha, chaves novas, e cada terminal ou agente de IA que alguém deixou entrar |
| Entradas | Quem entrou pelo navegador, e quem tentou com uma senha ou um código errado. De muitas tentativas seguidas, só uma parte é escrita |
| O cofre | O que foi criado, mudado ou apagado, pelo nome, e quais partes mudaram. Também quando uma chave privada foi liberada ou fechada para as tarefas, quando uma credencial foi testada, e trocas da senha mestra. Nunca um valor, uma senha, um código ou uma chave |
| Projetos | Projetos e servidores novos, as identidades de servidores em que alguém confiou, agendamentos e execuções que alguém parou |
| Aprovações | O que foi [pedido, aprovado e recusado, e as desistências](approvals.md), e as mudanças nos servidores protegidos. Um pedido que ninguém respondeu a tempo só aparece em `cops approval list` |
| Arquivos | O nome e a impressão digital do arquivo antes e depois, mas não o texto |
| Módulos | Cada um que foi instalado, atualizado, desativado, ativado ou apagado, com a versão |
| Configurações | O valor de antes e o de depois |
| Backups | Cada um que foi feito ou restaurado |

O que só lê não fica registrado.

Uma mudança no [cofre](../projects/vault.md) aparece assim:

```
WHAT                    CHANGE
vault set production    new, ssh_key
vault set production    changed: private_key (generated)
vault allow production  the tasks cannot use the private key → the tasks can use the private key
```

Quem **usou** um segredo não está aqui, e sim no histórico: o `cops execution show 12` diz os nomes dos que a execução usou.

## Quem pode ver

O dono e os admins de todos os projetos veem tudo. O admin de um projeto vê só o que é daquele projeto, e as outras pessoas não veem nada.

Ninguém consegue mudar ou apagar uma linha pelo capiops, nem o dono. As linhas são apagadas sozinhas depois de um ano. Para escolher outro prazo, a partir de 30 dias:

```bash
cops config edit audit_days 730
```

## Descobrir quem escreveu a versão que rodou

Uma impressão digital é um código curto que muda quando o texto de um arquivo muda. Cada execução guarda as impressões digitais das tarefas e dos [seus próprios módulos](../tasks/modules.md), e a auditoria tem as mesmas. Assim, dá para comparar:

```bash
cops execution show 12
cops audit list --project shop
sha256sum tasks/site.yaml
```

O primeiro comando mostra o que rodou, o segundo mostra quem salvou aquela versão, e o terceiro dá a impressão digital de um arquivo que você tem. Os dois primeiros mostram só o começo do código, e com `-o json` ele aparece inteiro.

As impressões digitais não incluem o `hosts.yaml`, as variáveis nem os arquivos que a tarefa envia.

## Até onde dá para confiar

A auditoria basta para entender o que aconteceu, mas não é uma prova contra alguém que controla o servidor do capiops:

- **Um arquivo editado direto no servidor do capiops** não aparece na auditoria. Você só percebe que a impressão digital da próxima execução é outra.
- **Quem é root no servidor do capiops** pode mudar o banco de dados. Um admin também pode, se essa máquina também estiver entre os servidores de um projeto.
- **O endereço é o da conexão.** Se há um proxy na frente do capiops, você vê o endereço do proxy, porque o que ele diz sobre a pessoa poderia ser inventado.
- **Um agente de IA só aparece marcado** quando usa o MCP do capiops, e não quando usa o terminal de uma pessoa.

Se você precisa de uma prova, envie o log para outro computador, onde essas pessoas não têm acesso. Cada mudança também é uma linha no log, com `msg=change`, qualquer que seja o `log_level`:

```bash
sudo cops server logs
```

O que você faz no terminal do próprio servidor, como `sudo cops server setup`, aparece na auditoria, mas não nesse log.

## Se não der para registrar uma mudança

Isso pode acontecer, por exemplo, com o disco cheio. O que o capiops faz depende da mudança:

- **Usuários, chaves e a senha mestra** não são mudados. Um backup não é entregue, e um agente de IA não entra.
- **O resto**, como um arquivo ou uma configuração, já foi mudado e fica assim. A resposta é o erro `not_recorded`, que avisa isso, e a linha vai para o log do capiops.

## Em um backup

O [backup](../projects/backup.md) de tudo inclui a auditoria, e o de um projeto só não inclui. Ao restaurar, a auditoria só volta se o capiops ainda não tiver sido usado ali, junto com os usuários.
