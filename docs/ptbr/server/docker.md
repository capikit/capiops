# O servidor com Docker

Outro jeito de ter [um servidor](server.md), em vez de `cops server install`. Para o seu próprio computador você não precisa dele: [`cops ui`](../interfaces/web.md) basta.

## Iniciar

Em uma pasta nova, copie o [`compose.yaml`](../../../deploy/compose.yaml) e crie o arquivo `.env`, com o endereço deste computador que os outros alcançam:

```bash
echo "CAPIOPS_LISTEN=192.0.2.10:7070" > .env
docker compose up -d
```

Use o endereço de uma rede privada ou de uma VPN: **o servidor central abre todos os seus servidores, e não pode ficar aberto para a internet.** Depois, pegue o link para entrar, a linha para o seu terminal e a chave SSH para colocar nos servidores:

```bash
docker exec capiops cops server link
```

Daqui em diante, é tudo como em [Em um servidor](server.md#usar-do-seu-computador).

| Eu quero | Comando |
|---|---|
| Ver o que ele diz | `docker compose logs -f` |
| Ir para uma versão nova | `docker compose pull`, e depois `docker compose up -d` |
| Parar | `docker compose down`. Os projetos ficam como estão |
| Entrar de novo, quando o link se perdeu | `docker exec capiops cops server link` |
| Dizer o fuso horário dele, que os [agendamentos](schedules.md) usam | `TZ=America/Sao_Paulo` no `.env` |

Atualizar, reiniciar ou parar interrompe o que está rodando.

## O que ele recebe

- **O volume `capiops`**, com tudo: os projetos, as senhas, os usuários, as configurações e a chave SSH dele. Dentro do contêiner, é `/data`. Para usar uma pasta no lugar, escreva `CAPIOPS_DIR=/srv/capiops` no `.env`, e crie a pasta antes, com o usuário 1000 como dono.
- **A rede do computador.** É assim que ele alcança os servidores e que você o alcança.

Ele roda sem root, com o usuário 1000, e não consegue escrever em nenhum outro lugar.

## Limites

- O [cofre](../projects/vault.md#em-um-servidor) abre sozinho, com uma chave que está no volume. Quem tem uma cópia do volume inteiro tem as senhas: para ter uma cópia, faça um [backup](../projects/backup.md).
- O Docker no Mac e no Windows não oferece a rede do computador do mesmo jeito. Isto é para Linux.
- A imagem é para amd64.
