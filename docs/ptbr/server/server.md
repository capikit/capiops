# Em um servidor

Há dois jeitos de usar o capiops, e os comandos são os mesmos nos dois:

| | No seu computador | Em um servidor |
|---|---|---|
| Para | Quem cuida dos servidores sozinho, de um computador só | Mais pessoas, mais computadores, ou algo sempre ligado |
| Para começar | `cops init shop` | `sudo cops server install`, lá, e `cops login`, aqui |
| Os projetos, as senhas e o histórico | No seu computador | No servidor. Nada vem para o seu computador |
| Quem conecta nos servidores | O seu computador, com a sua chave SSH | O servidor central, com uma chave própria |
| Usuários e permissões | Nenhum: só existe você | [Sim](users.md) |

Você não precisa desta página para usar no seu computador: ali, um [projeto](../projects/projects.md) é só uma pasta.

## Instalar

No servidor, [instale o programa](../../../README.md#instalação) e depois:

```bash
sudo ~/.local/bin/cops server install
```

Ele pergunta por qual rede você o alcança, se houver mais de uma, e mostra três coisas:

1. **Um link**, para entrar como dono pelo navegador. Ele tem a chave de tudo, então não dê a ninguém.
2. **A linha para o seu terminal**, para a próxima etapa.
3. **A chave SSH do servidor central.** Coloque essa linha no `~/.ssh/authorized_keys` de cada servidor de que ele vai cuidar.

É um serviço do systemd que volta quando o servidor liga. Ele roda com um usuário próprio, `capiops`, que não consegue mudar o sistema, e guarda tudo em `/var/lib/capiops`. Sem systemd, ou se você prefere contêineres, use [Docker](docker.md).

**Este servidor abre todos os outros, então cuide dele como o mais importante.** Nunca deixe a porta dele aberta para a internet: use uma rede privada ou uma VPN.

## Usar do seu computador

```bash
cops login 192.0.2.10:7070 --name office
```

1. Se o seu computador não conhece o certificado, ele mostra a impressão digital. Compare com a que a instalação mostrou. Ele pergunta uma vez só, e dali em diante recusa qualquer outra.
2. O navegador abre. Confira se o código é o mesmo do terminal, e aperte **Allow** (permitir).

Depois crie um projeto lá, escolha esse projeto, e trabalhe como sempre:

```bash
cops init shop
cops use shop
cops host create web1 192.0.2.20 --user root
cops exec all -- uptime
```

Nenhuma pasta é criada no seu computador. Cada comando que muda alguma coisa diz antes onde está:

```
→ office, project shop
```

Para ver no navegador, já conectado: `cops ui`.

## Com projetos no seu computador também

Uma regra só: **na pasta de um projeto, os comandos valem para aquele projeto. Fora dela, valem para o servidor central.**

| Eu quero | Comando |
|---|---|
| Ver os servidores do capiops em que entrei, e o que está em uso | `cops use` |
| Escolher um projeto do servidor | `cops use shop` |
| Ir para outro servidor, e um dos projetos dele | `cops use home/blog` |
| Dizer isso em um comando só | `--context office --project shop`, em qualquer comando |
| Criar um projeto no meu computador enquanto um servidor está em uso | `cops init shop --context local` |
| Sair | `cops logout office` |

## O que é diferente lá

- `cops ssh` só funciona com os projetos do seu computador, porque nenhuma chave ou senha sai do servidor central. Para um servidor de lá, abra um [terminal no navegador](../interfaces/web.md#um-terminal-no-navegador).
- Um servidor que fica atrás de outro (`ProxyJump`) precisa do `~/.ssh/config` do servidor central, em `/var/lib/capiops/.ssh/config`, e de ser confirmado uma vez lá: `sudo -Hu capiops ssh NAME`.
- `cops backup` salva o arquivo no seu computador, e `cops restore` envia o arquivo para lá.
- O [cofre](../projects/vault.md#em-um-servidor) está sempre aberto lá, sem senha mestra.
- Uma tarefa com `hosts: here` roda no próprio servidor central, então lá isso vem desligado. Para permitir: `cops config edit run_here true`. Um passo com `here` não muda com isso.
- Se a sua conexão cair enquanto uma tarefa roda, ela continua. Para ver de novo: `cops execution show`.

O que você pode fazer é o que o seu [usuário](users.md) pode fazer. Para dar acesso a outra pessoa, crie um usuário para ela em vez de compartilhar o seu.

## Cuidar do servidor

No próprio servidor central:

| Eu quero | Comando |
|---|---|
| Atualizar. O que está rodando para, e se a versão nova não abrir, a antiga volta | `sudo cops update` |
| Ver se está no ar | `cops server status` |
| Ver o que ele diz | `sudo cops server logs -f` |
| Reiniciar. O que está rodando para | `sudo cops server restart` |
| Entrar de novo, quando o link se perdeu | `sudo cops server link`. O anterior para de funcionar |
| Mudar o endereço em que ele está | `sudo cops server install --listen 192.0.2.10:7070` |
| Remover. Os dados ficam | `sudo cops server uninstall` |
| Remover com tudo, os dados também | A linha acima, e depois `curl -fsSL https://raw.githubusercontent.com/capikit/capiops/main/deploy/setup.sh \| sudo bash -s -- --purge` |

Faça um [backup](../projects/backup.md) de vez em quando, para outro computador. Em um servidor novo, instale e restaure o backup: tudo volta, os usuários também. A chave SSH não vai no backup, então o servidor novo mostra a dele.

Para levar os projetos que você tem no seu computador, faça um backup deles aqui, e restaure lá: `cops backup shop.age --context local` e `cops restore shop.age`.

### Memória, disco e tempo

- **Memória.** Um backup precisa de uns 450 MB livres enquanto é feito ou restaurado, por causa da forma como a senha dele é protegida. Só um é feito por vez, e os outros esperam. Em um servidor com menos de 1 GB, faça quando nada mais estiver rodando.
- **Um disco cheio.** Nada novo começa e nada é mudado, porque não daria para salvar. Quem já entrou ainda vê o histórico e para o que está rodando, no navegador e no terminal, mas ninguém novo entra pelo navegador. Como uma tarefa terminou é salvo quando houver espaço de novo, mas não o que cada passo disse nesse meio tempo, e a execução avisa. Se você tirar o acesso de alguém, ele acaba na hora, mas a resposta diz que não deu para salvar: libere espaço e faça de novo, porque depois de reiniciar aquele acesso funcionaria.
- **Tempo.** Um passo não tem limite de tempo, então um que espera por algo que nunca chega fica lá. Para parar a execução: `cops execution stop 42`, com o número dela em `cops execution list`, ou o botão no navegador. Para um comando que pode travar, ponha o limite nele: `timeout 10m ./deploy.sh`.
- **Uma rede cortada.** O host percebe que o servidor sumiu, e para o passo em uns 2 minutos.

## Rodar tarefas sozinho

Ele está sempre ligado, então pode rodar uma tarefa toda noite: [Agendamentos](schedules.md).

Para outra pessoa olhar antes de algo rodar em produção: [Aprovações](approvals.md).

## A chave do terminal

Cada terminal recebe a própria chave, que começa com `terminal_` em **Settings** (configurações). Apague ali para tirar o acesso, por exemplo de um notebook que se perdeu. `cops logout` só faz este computador esquecer a chave.

Ela fica em `~/.config/capiops/ctl.yaml`, que só você pode ler, e vai só para o endereço em que você entrou, sempre cifrada.

## Um agente de IA

Ele também pode entrar, com um limite que o admin escolhe: [Com um agente de IA](../interfaces/ai.md#com-um-servidor).

## Em um script

Não faça login: dê o endereço e uma [chave](users.md#chaves-para-programas), e sempre diga o projeto.

```bash
export CAPIOPS_SERVER=https://infra.example.com
export CAPIOPS_TOKEN=cops_...
cops run site --project shop
```

Eles valem mais que a pasta e que o que o `cops use` escolheu. Com um certificado que o computador não conhece, entre uma vez com uma chave: `cops login ADDRESS --trust FINGERPRINT --with-token < key`.
