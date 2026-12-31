# Auditoria

A auditoria é o registro de quem mudou o quê no capiops, quando e de onde. Ela se escreve sozinha, do mesmo jeito para o terminal, o navegador, a [API](../internals.md) e um [agente de IA](../interfaces/ai.md).

```bash
cops audit list
```

No navegador, é a página **Audit** (auditoria). Ela também funciona no seu próprio computador, onde tudo é seu.

| Eu quero | Comando |
|---|---|
| Só um projeto | `cops audit list --project shop` |
| Só uma pessoa | `--user maria`, ou `--user owner` para o dono |
| Só a partir de um momento | `--since 7d`, `--since 12h` ou `--since 2026-12-01` |
| Só até um momento | `--until 2026-12-31`. O dia conta inteiro |
| Mais linhas do que as últimas 20 | `--limit 200`, até 500 |
| Os dados, para outro programa | `-o json` |

## O que tem nela

- **Pessoas:** usuários, o que cada um pode fazer, antes e depois, tokens e chaves novos, e cada terminal ou agente de IA que alguém deixou entrar.
- **Senhas:** o cofre, a senha mestra e os nomes do que está guardado lá. Nunca um valor, uma chave ou um token.
- **Projetos:** os novos, os servidores e as identidades em que se confiou, os agendamentos, e uma execução que foi parada.
- **Aprovações:** o que foi [pedido, aprovado, recusado e retirado](approvals.md), e quando os servidores protegidos mudam. Um pedido que ninguém respondeu a tempo só aparece em `cops approval list`.
- **Arquivos:** o nome, e a impressão digital da versão de antes e da de depois. O texto, não.
- **Módulos:** cada um instalado, atualizado, desativado, ativado ou apagado, com a versão.
- **Configurações:** o valor de antes e o de depois.
- **Backups:** cada um que foi feito ou restaurado.

O que só lê não está lá, nem a entrada por um navegador. O que rodou nos servidores está no histórico: `cops execution list`.

## Qual versão rodou

Cada execução guarda a impressão digital dos arquivos de que ela foi feita: as tarefas, e os [seus próprios módulos](../tasks/modules.md). É a mesma da auditoria, então você descobre quem escreveu aquela versão:

```bash
cops execution show 12
cops audit list --project shop
sha256sum tasks/site.yaml
```

Os dois primeiros mostram só o começo dela, e `-o json` mostra inteira. O `hosts.yaml`, as variáveis e os arquivos que a tarefa envia não entram nela.

## Quem vê

O dono e os admins de todos os projetos veem tudo. O admin de um projeto vê só o que é daquele projeto. Os outros não veem nada.

Ninguém pode mudar ou apagar uma linha, nem o dono. As antigas saem sozinhas depois de um ano. Para guardar por mais tempo, ou por menos, a partir de 30 dias:

```bash
cops config edit audit_days 730
```

## De onde veio

O endereço é o da conexão. Atrás de um proxy, é o endereço do proxy: o que ele diz sobre a pessoa poderia ser inventado por qualquer um. Um agente de IA aparece marcado quando usa o MCP do capiops.

## Quando não dá para escrever

- **Usuários, chaves e a senha mestra:** nada muda. Um backup não é entregue, e um agente de IA não entra.
- **O resto,** como um arquivo ou uma configuração: a mudança já foi feita, e fica. A resposta é um erro que diz isso, `not_recorded`, e a linha vai para o log do capiops.

## O que ela não prova

- Um arquivo que alguém edita **direto no servidor** não está na auditoria. Só a impressão digital da próxima execução muda.
- Quem é root no servidor pode mudar o banco de dados. Um admin também pode, se esse servidor também for um dos servidores de um projeto.

Para ter uma prova, envie o log para outro computador, onde essas pessoas não têm acesso. Cada mudança também é uma linha lá, `msg=change`, com qualquer `log_level`:

```bash
sudo cops server logs
```

O que você faz no terminal do próprio servidor, como `sudo cops server link`, está na auditoria, mas não nesse log.

## Em um backup

O [backup](../projects/backup.md) de tudo tem a auditoria. Ela só volta onde o capiops ainda não foi usado, junto com os usuários de quem ela fala. O backup de um projeto só não tem.
