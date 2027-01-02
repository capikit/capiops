# O servidor com Docker

Use esta página para ter o capiops [em um servidor](server.md) dentro de um contêiner, se você prefere Docker ou se a máquina não tem systemd. No seu próprio computador você não precisa de um servidor: use [o terminal](../interfaces/terminal.md), ou [o comando com Docker](../interfaces/docker.md) se não quiser instalar nada.

É preciso ter Linux, em amd64 ou arm64. O Docker no Mac e no Windows não entrega a rede do computador ao contêiner do mesmo jeito.

## Iniciar

**1.** Crie uma pasta nova no servidor e copie o [`compose.yaml`](../../../deploy/compose.yaml) para ela.

**2.** Crie o arquivo `.env` com o endereço que os outros computadores usam para chegar a este, e inicie:

```bash
echo "CAPIOPS_LISTEN=192.0.2.10:7070" > .env
docker compose up -d
```

**Use o endereço de uma rede privada ou de uma VPN, e nunca um que esteja aberto para a internet**, porque este servidor consegue entrar em todos os outros.

**3.** Peça o código para cadastrar o administrador:

```bash
docker exec capiops cops server setup
```

Ele mostra o endereço e um código, que vale por uma hora e uma vez só. Abra o endereço no navegador, digite o código e escolha um nome de usuário e uma senha.

Daqui em diante, siga [os mesmos passos de qualquer servidor](server.md#usar-do-seu-computador).

Para começar com os projetos e os usuários prontos, escreva um [`setup.yaml`](server.md#começar-com-tudo-pronto) ao lado do `compose.yaml` e adicione isto ao serviço. Depois, o `docker compose up -d` faz o que está nele, só na primeira vez:

```yaml
    command: [server, run, --setup, /setup.yaml]
    volumes:
      - ${CAPIOPS_DIR:-capiops}:/data
      - ./setup.yaml:/setup.yaml:ro
```

Os códigos dos usuários não vão para o log. O `docker exec capiops cops server setup` mostra o do dono, que convida os outros de novo em **Usuários**.

## Cuidar dele

| Eu quero | Comando |
|---|---|
| Acompanhar o log ao vivo | `docker compose logs -f` |
| Passar para uma versão nova | `docker compose pull`, e depois `docker compose up -d` |
| Parar. Os projetos ficam como estão | `docker compose down` |
| Pedir um código para o dono, que [perdeu a senha](server.md#se-o-dono-perder-a-senha) | `docker exec capiops cops server setup` |
| Escolher o fuso horário, que os [agendamentos](schedules.md) usam | `TZ=America/Sao_Paulo` no `.env` |

Atualizar, reiniciar ou parar o contêiner interrompe as tarefas que estão rodando.

## Onde ficam os dados

Tudo fica no volume `capiops`: os projetos, as senhas, os usuários, as configurações e a chave SSH do servidor. Dentro do contêiner, é a pasta `/data`.

**Quem copia o volume inteiro tem as senhas**, porque a chave que abre o [cofre](../projects/vault.md#em-um-servidor) sozinho também está ali. Quando precisar de uma cópia, faça um [backup](../projects/backup.md), que é protegido por senha.

Para guardar os dados em uma pasta, em vez do volume, crie a pasta com o usuário 1000 como dono e escreva `CAPIOPS_DIR=/srv/capiops` no `.env`.

## O que o contêiner pode fazer

Ele roda sem root, com o usuário 1000, e só escreve nos próprios dados. Usa diretamente a rede do computador, porque é assim que ele chega aos servidores e que você chega a ele.
