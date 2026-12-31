# O servidor com Docker

Use esta página para ter o capiops [em um servidor](server.md) dentro de um contêiner, se você prefere Docker ou se a máquina não tem systemd. No seu próprio computador você não precisa disso, porque o [`cops ui`](../interfaces/web.md) já basta.

É preciso ter Linux, em amd64. O Docker no Mac e no Windows não entrega a rede do computador ao contêiner do mesmo jeito.

## Iniciar

**1.** Crie uma pasta nova no servidor e copie o [`compose.yaml`](../../../deploy/compose.yaml) para ela.

**2.** Monte a imagem. Ainda não há uma pronta para baixar, então isso leva alguns minutos na primeira vez:

```bash
docker build -t ghcr.io/capikit/capiops:latest --build-arg VERSION=v0.1.6 https://github.com/capikit/capiops.git#v0.1.6
```

**3.** Crie o arquivo `.env` com o endereço que os outros computadores usam para chegar a este, e inicie:

```bash
echo "CAPIOPS_LISTEN=192.0.2.10:7070" > .env
docker compose up -d
```

**Use o endereço de uma rede privada ou de uma VPN, e nunca um que esteja aberto para a internet**, porque este servidor consegue entrar em todos os outros.

**4.** Peça o que você precisa para entrar:

```bash
docker exec capiops cops server link
```

Ele mostra o link de dono, o comando para o seu terminal e a chave SSH para colocar nos servidores de que o capiops vai cuidar. Não passe o link para ninguém, porque quem tiver o link pode fazer tudo.

Daqui em diante, siga [os mesmos passos de qualquer servidor](server.md#usar-do-seu-computador).

## Cuidar dele

| Eu quero | Comando |
|---|---|
| Acompanhar o log ao vivo | `docker compose logs -f` |
| Passar para uma versão nova | Monte de novo com o número da versão nova, como no passo 2, e depois rode `docker compose up -d` |
| Parar. Os projetos ficam como estão | `docker compose down` |
| Pedir um novo link de dono, se o primeiro se perdeu | `docker exec capiops cops server link` |
| Escolher o fuso horário, que os [agendamentos](schedules.md) usam | `TZ=America/Sao_Paulo` no `.env` |

Atualizar, reiniciar ou parar o contêiner interrompe as tarefas que estão rodando.

## Onde ficam os dados

Tudo fica no volume `capiops`: os projetos, as senhas, os usuários, as configurações e a chave SSH do servidor. Dentro do contêiner, é a pasta `/data`.

**Quem copia o volume inteiro tem as senhas**, porque a chave que abre o [cofre](../projects/vault.md#em-um-servidor) sozinho também está ali. Quando precisar de uma cópia, faça um [backup](../projects/backup.md), que é protegido por senha.

Para guardar os dados em uma pasta, em vez do volume, crie a pasta com o usuário 1000 como dono e escreva `CAPIOPS_DIR=/srv/capiops` no `.env`.

## O que o contêiner pode fazer

Ele roda sem root, com o usuário 1000, e só escreve nos próprios dados. Usa diretamente a rede do computador, porque é assim que ele chega aos servidores e que você chega a ele.
