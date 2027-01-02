# Por dentro

Você não precisa ler isto para usar o capiops.

## O que acontece em um `cops run`

1. Ele lê os arquivos YAML e monta o plano de cada servidor. Um erro nos arquivos aparece aqui, antes de conectar.
2. Ele abre uma conexão por servidor com o `ssh` do seu computador, até 50 ao mesmo tempo, ou usa a que o último comando deixou aberta.
3. Por ela, ele inicia um pequeno programa em Go, o **helper** (ajudante). Só a primeira execução, e a primeira de uma versão nova, envia esse programa: cerca de 3 MB para cada servidor.
4. Ele envia todos os passos de uma vez. O helper executa os passos, e avisa quando cada um começa e como terminou. Um passo que precisa de um valor de `save_as` é montado no seu computador quando chega a vez dele, com as mesmas verificações dos outros.
5. Um arquivo vai só para os servidores onde ele está diferente, em pedaços de 512 KB, direto do disco de um lado para o disco do outro. Um arquivo grande não usa mais memória que um pequeno.
6. Cada resposta é salva no banco de dados, e a tela mostra.
7. O helper termina. A conexão fecha sozinha depois de um minuto sem uso.

Se a conexão cair, ou com `Ctrl+C`, o helper para o script que estava rodando. A exceção é a instalação de um pacote, que termina primeiro: parar no meio pode quebrar o servidor. Só um [`time_limit`](tasks/tasks.md#time_limit) do passo a interrompe.

Funciona nos sistemas Linux atuais, em amd64 e arm64.

## O helper que fica

O helper é um arquivo, não um serviço: quando o capiops não está trabalhando, nada dele roda no servidor. O arquivo fica lá para não precisar ser enviado de novo na próxima execução.

Ele fica em `/tmp/.capiops-UID`. Se não der para rodar programas em `/tmp`, vai para `/var/tmp` ou para a pasta pessoal. Ocupa cerca de 8 MB para cada usuário que entra, e mais uns 3 MB para cada [módulo oficial](tasks/official.md) usado nos últimos 7 dias. Ele some quando o sistema limpa essa pasta, o que muitos fazem ao ligar.

Ninguém consegue colocar outro programa no lugar dele:

- Antes de cada uso, o servidor calcula o SHA-256 do arquivo e compara com o que o seu computador enviou.
- A pasta tem que pertencer ao usuário que roda o helper, estar fechada para todos os outros e ficar onde ninguém possa criar outra com o mesmo nome.
- Com `sudo`, o root tem um helper só dele, que o usuário não consegue mudar.

Se algo disso não estiver certo, o helper é enviado de novo. Se o servidor não tiver um lugar seguro para guardar o arquivo, ele é usado uma vez e apagado.

Se você prefere não deixar nada nos servidores, mude a [configuração](projects/settings.md) `keep_helper` para `false`. O helper passa a ser apagado no fim de cada execução, inclusive o que já estava lá.

## A conexão que fica aberta

Abrir uma conexão SSH leva tempo, por isso o capiops mantém cada uma aberta por um minuto depois do último comando. É o `ControlMaster` do `ssh`. A configuração `ssh_seconds` muda esse tempo, e `0` desliga.

Só o seu usuário tem acesso a essa conexão. Mas, enquanto ela está aberta, qualquer programa que roda com o seu usuário pode entrar naquele servidor sem a senha, como acontece com um `ssh-agent`.

Cada projeto tem as próprias conexões, mesmo quando o servidor é igual, e cada credencial do cofre também: depois que uma é trocada, a conexão da antiga não é mais usada. Se o seu `~/.ssh/config` tem um `ControlPath` para o servidor, vale o que está lá, mas nunca quando o servidor tem `access`. Quando uma conexão aberta não responde em 10 segundos, o capiops abre outra. O `cops ssh` sempre abre uma nova.

## O que há nas pastas

Em `~/.local/share/capiops` ficam `projects/`, com os [projetos](projects/projects.md) e os links para os que estão em outro lugar, e `.capiops/`, com a chave trancada e, em um servidor do capiops, os usuários (`home.db`), as identidades dos servidores que você confirmou (`known_hosts`) e o certificado. As configurações de todos os projetos ficam em `~/.config/capiops/config.yaml`.

Na pasta de um projeto:

```
hosts.yaml          hosts, groups and variables
hosts/              more files with hosts, and the ones that a task creates
config.yaml         the settings, if you changed any
tasks/              the tasks, as many as you want in each file
templates/          your own starts for new tasks
files/              files that they send
modules/            your own modules
modules.yaml        the version of each installed module, and which are disabled
.capiops/           the SQLite database (secrets and history), outside Git
```

## O cofre

São três chaves, uma dentro da outra:

1. A senha mestra vira uma chave, com Argon2id (64 MiB, três passadas).
2. Essa chave abre uma segunda, que é aleatória e fica em `home.db`.
3. A segunda abre a chave de cada projeto, que também é aleatória. É ela que cifra cada valor, com AES-256-GCM.

É por isso que você pode trocar a senha mestra sem mexer nos projetos. A saída dos comandos é cifrada do mesmo jeito. Quando só um projeto vai em um backup, a chave dele é cifrada de novo no computador onde chega.

Em [um servidor](projects/vault.md#em-um-servidor), ninguém digita senha: no lugar dela há uma chave aleatória daquele computador (`internal/vault/server.go`), e `params` em `home.db` diz isso. A cópia de `home.db` que vai em um backup é cifrada com a senha do backup.

O que é secreto é cifrado junto com o nome e com o que se sabe dele. Se alguém trocar duas linhas do banco de dados entre si, nenhuma das duas abre. O usuário, a chave pública, a descrição e as datas não são secretos, e não são cifrados.

### Como uma credencial entra em um servidor

O `ssh` nunca recebe uma chave privada do cofre. Para cada conexão, o capiops cria um pequeno agente (`internal/remote/keeper.go`) em uma pasta que só o usuário dele consegue abrir:

1. O `ssh` recebe a chave pública e o caminho de um socket, e nenhuma outra chave do computador.
2. Ele pede ao agente que assine a entrada. O agente aceita uma conexão, só desse `ssh`, e não assina nada além de uma entrada por SSH.
3. Quando a conexão termina, o socket e a pasta são apagados. O que um programa que caiu deixou para trás é apagado depois, e não tem nada secreto.

Uma senha segue o mesmo caminho: o `ssh` pede a senha por um socket como esse. Nenhum segredo fica nos argumentos ou no ambiente de um programa, e o agente nunca é repassado ao servidor.

## A API

O terminal, a API REST e os agentes de IA pedem tudo por uma só interface, `app.API`, e quem responde é o service que fica atrás dela: ele confere o papel, aplica as regras e só então vai ao banco de dados. No seu computador, o terminal fala direto com o service, sem abrir uma porta. Com um servidor, ele usa a mesma interface pela rede, pela API REST. De fora, essa API é a de [um servidor](server/server.md), e sempre pede uma [chave](server/users.md#chaves-para-programas). O endereço é a [configuração](projects/settings.md) `listen`.

Na mesma porta, este computador pode usar HTTP. Quem vem de fora só é atendido por HTTPS.

```bash
curl -H "Authorization: Bearer $CAPIOPS_TOKEN" "https://infra.example.com/api/v1/reference?format=markdown"
```

Essa lista todas as rotas: o que cada uma faz e o papel de que ela precisa. Sem `format=markdown` a resposta é JSON, também com os campos que cada rota recebe e um exemplo do corpo. `q=vault` mostra só as que tratam disso. `GET /api/v1` é a mesma lista.

`GET /api/v1/health` diz se o capiops está no ar, sem token. Com um, diz também a versão, que vem no cabeçalho `X-Capiops-Version` das outras respostas também.

Um erro tem status 400 ou maior, e sempre o mesmo formato: a mensagem é para ler, e o código é para os programas.

```json
{"error": {"code": "not_found", "message": "tasks/site.yaml: not found"}}
```

Um navegador não guarda a chave: ele a troca por um cookie, e cada pedido que muda alguma coisa também envia o cabeçalho `X-Requested-With: capiops`, o que outro site não consegue fazer.

Execute um comando e acompanhe, com o `id` que o primeiro responde:

```bash
curl -H "Authorization: Bearer $CAPIOPS_TOKEN" -d '{"command": "uptime", "hosts": ["all"]}' https://infra.example.com/api/v1/projects/shop/runs
curl -N -H "Authorization: Bearer $CAPIOPS_TOKEN" https://infra.example.com/api/v1/projects/shop/runs/12/events
```

As de todos os projetos:

| Rota, em `/api/v1` | O que faz |
|---|---|
| `GET /reference` | A lista de todas as rotas |
| `GET /health` | Se está no ar |
| `GET /status` | Onde ficam o programa, os dados e as configurações |
| `GET` e `POST /projects` | Os projetos que você pode ver, e um novo |
| `POST /backup`, `POST /restore` | Todos os projetos em um arquivo, ou um só com `project`, e de volta |
| `GET /vault`, `POST /vault`, `POST /vault/open`, `POST /vault/close`, `PUT /vault/password`, `GET /vault/suggestion` | A senha mestra |
| `GET /vault/kinds` | Os [tipos](projects/vault.md#o-que-dá-para-guardar) de segredos, com os campos de cada um |
| `GET /auth/me`, `POST /auth/login`, `POST /auth/logout` | Quem é você, e a sessão de um navegador |
| `GET` e `POST /setup`, `POST /auth/invitation`, `PUT /auth/password` | Em um servidor, as senhas: cadastrar o administrador, aceitar um convite e mudar a sua. Só para a página do próprio capiops, nunca com uma chave |
| `/auth/passkey`, `/auth/passkeys`, `/auth/second-step`, `/auth/company` | As [outras formas de entrar](server/sign-in.md), com o mesmo cuidado |
| `GET` e `PUT /sign-in`, `GET`, `PUT` e `DELETE /domain` | Para um admin: o login de uma empresa, e o nome do servidor. Nenhuma resposta tem um segredo |
| `GET` e `POST /api-keys`, `DELETE /api-keys/{id}` | As suas [chaves](server/users.md#chaves-para-programas) |
| `GET /users`, `POST /users`, `PUT` e `DELETE /users/{name}`, `POST /users/{name}/invitation` | Os [usuários](server/users.md) |
| `GET /settings`, `PUT /settings/{name}` | As configurações de todos os projetos |
| `GET /audit` | A [auditoria](server/audit.md): quem mudou o quê |

As de um projeto, em `/api/v1/projects/{project}`:

| Rota | O que faz |
|---|---|
| `GET /hosts`, `/tasks`, `/modules` | O que o projeto tem |
| `POST /modules`, `/modules/update`, `/modules/file`, `PUT` e `DELETE /modules/{name}` | Instala, atualiza, desativa e apaga [módulos](tasks/official.md). `GET /modules?available=true` tem também os oficiais que não estão aqui |
| `POST /hosts/identity`, `POST /hosts` | Quem é um servidor, e um servidor novo em `hosts.yaml` |
| `GET` e `PUT /hosts/{host}/identity` | Quem é um servidor de `hosts.yaml`, e que uma pessoa confia nele |
| `GET /templates`, `/templates/{name}?as=NEW` | Os modelos para tarefas novas |
| `GET /files/{name}`, `PUT /files/{name}` | Lê e escreve `hosts.yaml`, `config.yaml` e as tarefas |
| `GET /lint` | Os erros nos arquivos do projeto |
| `POST /editor/problems`, `/editor/complete`, `/editor/help` | Os erros, as sugestões e a ajuda para um texto que ainda não foi salvo |
| `POST /plan` | Confere um pedido sem conectar a nada |
| `POST /runs` | Executa `{"task": "site"}` ou `{"command": "uptime", "hosts": ["web"]}` |
| `GET /runs`, `/runs/{id}` | As execuções |
| `GET /runs/{id}/events` | Os passos, ao vivo (server-sent events) |
| `POST /runs/{id}/cancel` | Para a execução |
| `GET /approvals`, `/approvals/{id}`, `POST /approvals/{id}/check`, `/approve`, `/refuse` | O que espera [outra pessoa](server/approvals.md). Ao rodar, `POST /runs` responde 409 com o código `waits_for_approval` e o número, em `approval` |
| `GET /secrets`, `GET`, `PUT` e `DELETE /secrets/{name}` | Os segredos, sem os valores: o que se sabe de cada um e onde é usado. `DELETE` responde com o erro `used` quando algo precisa dele, a não ser com `?force=true`. `PUT` faz o mesmo, sem `force` no corpo, quando colocaria outra chave privada no lugar de uma que abre servidores |
| `POST /hosts/try` | Testa uma credencial em um endereço que ainda não é um servidor do projeto. Só para um admin |
| `GET /settings`, `PUT /settings/{name}` | As configurações do projeto |

Como tudo é lido do mesmo banco de dados, uma execução aparece ao vivo em todo lugar, venha de onde vier.

## O código

| Pasta | Papel |
|---|---|
| `cmd` | O início de cada programa, e nada mais: `cmd/cops`, e `cmd/helper`, que o capiops envia aos servidores |
| `internal/app/{api,rules,service}.go` | O ponto de encontro: a interface `API`, quem pode usar cada método dela, e o service que responde |
| `internal/api` | A API REST: as rotas, a lista delas em `reference.go`, e o `remote.go`, a mesma interface para um servidor na rede |
| `internal/cli` | O terminal: lê as opções, chama a `app.API` e mostra a resposta. Todo comando novo entra em uma das partes de `tree.go` |
| `internal/cli/server.go`, `internal/service` | O [servidor do capiops](server/server.md): como ele é instalado, e o serviço do systemd |
| `internal/cli/{contexts,dial,login}.go` | Um servidor do capiops, usado de outro computador: os logins salvos, o certificado que uma pessoa confirmou, e a entrada pelo navegador (`internal/api/terminal.go`) |
| `internal/api/signin.go`, `internal/app/{signin,passwords}.go` | Como as pessoas entram em um servidor: o código do administrador, os convites, as senhas, os limites para quem tenta muitas vezes, e em que conexões uma senha é aceita. `internal/store/{codes,sessions}.go` guarda só hashes. Uma sessão é de um usuário, e não de uma senha, então pode haver outras formas de entrar: `internal/app/{passkeys,second,company,oidc}.go` |
| `internal/company` | Como perguntar a uma empresa quem é alguém, com OpenID Connect ou LDAP. `internal/companytest` é uma de mentira, para os testes |
| `internal/dnscert`, `internal/app/https.go` | O nome de um servidor: o certificado que vem pelo DNS, e quando renovar |
| `internal/app/setup.go` | O `setup.yaml`, e como um servidor novo começa |
| `internal/steps` | Um trabalho que demora: o que ele faz agora, uma barra quando se sabe o tamanho, e uma linha do que terminou. Todo comando que faz uma pessoa esperar usa isso, e em um pipe é texto simples |
| `internal/cli/{style,ask,live}.go` | As cores, as perguntas e a tela ao vivo, com as bibliotecas da [Charm](https://charm.land): Lip Gloss, Huh e Bubble Tea. Só para uma pessoa na frente de um terminal |
| `internal/ui` | O painel web em Svelte, embutido no programa. Ele só usa a API |
| `internal/official`, `internal/app/modules.go` | A lista assinada dos módulos oficiais e os arquivos deles: como são baixados, conferidos e abertos. `internal/project/installed.go` cuida do `modules.yaml` |
| `modules` | O código dos [módulos oficiais](tasks/official.md#fazer-um-módulo-oficial). Ele não está no programa |
| `pkg/sdk` | O que um módulo em Go importa, também em outro repositório. Só fica em `pkg` o que os outros podem importar |
| `tools/conformance` | Os casos que mostram que um SDK, em qualquer linguagem, segue [o protocolo dos módulos](tasks/module-spec.md) |
| `tools/release` | Cria a chave, assina o que é publicado e traz os arquivos assinados para a imagem. A maior parte está em [capikit/release](https://github.com/capikit/release) |
| `tools/modules` | Compila, compara e publica os módulos oficiais |
| `tools/private` | Procura dados privados no que uma mudança acrescenta |
| `internal/app` | O lugar com todos os projetos, um projeto aberto e as execuções dele |
| `internal/app/schedules.go`, `internal/when` | O que um servidor do capiops roda sozinho, e as frases que dizem a hora. `internal/store/schedules.go` guarda tudo no banco de dados do projeto |
| `internal/app/approvals.go` | O que espera outra pessoa. Tudo o que roda passa por `begin` em `runs.go`, que olha ali. `internal/store/approvals.go` guarda os pedidos no banco de dados do projeto |
| `internal/app/audit.go` | A auditoria. O que muda algo passa por `changing` ou `changed`, e um teste experimenta todas as rotas. `internal/store/audit.go` guarda tudo no banco de dados de todos os projetos |
| `internal/config` | O `config.yaml` e quem avisa quando ele muda |
| `internal/files` | A trava e a escrita dos arquivos |
| `internal/lan` | A porta: HTTP para este computador, HTTPS para a rede |
| `internal/helper/facts.go`, `internal/project/host.go` | O que é lido de cada servidor, e o nome e a ajuda de cada valor |
| `internal/project` | Lê os arquivos YAML e monta o plano |
| `internal/project/problems.go`, `quality.go` | Os erros em um arquivo, para o `lint`, os editores, o painel web e os agentes. As regras com nome ficam em `quality.go` |
| `internal/lang`, `internal/lsp` | A ajuda para os editores. As opções vêm dos mesmos tipos que leem os arquivos |
| `internal/api/agents.go`, `internal/app/agents.go` | Como um agente entra em um servidor do capiops pelo navegador (OAuth 2.1 com PKCE), as chaves dele, e `/api/v1/mcp` |
| `internal/mcp`, `internal/cli/mcp.go` | As ferramentas para um [agente de IA](interfaces/ai.md), feitas de chamadas à `app.API`, e o comando que ele inicia. Tudo fica aberto entre as chamadas, para o que está rodando continuar |
| `internal/core` | O único lugar que executa coisas nos servidores |
| `internal/remote` | A conexão SSH e o envio do helper. O `keeper.go` entrega uma credencial ao `ssh` sem passar pelo disco |
| `internal/helper`, `cmd/helper` | O que roda no servidor |
| `internal/proto` | O que os dois lados dizem um ao outro, em JSON-RPC |
| `internal/store` | O banco de dados, com um arquivo para cada tabela. O esquema fica em `migrations/` |
| `internal/update`, `internal/cli/update.go` | O `cops update`: encontra uma versão, confere quem a assinou e a coloca no lugar |
| `internal/vault` | O cofre: as chaves, e como cada segredo é cifrado |
| `internal/secret` | Os tipos de segredos, os campos deles, e o que torna um deles válido. Não sabe nada de arquivos nem de servidores |
| `internal/app/secrets.go`, `internal/project/uses.go` | As regras do cofre, e onde cada segredo é usado, o que é sempre lido dos arquivos |

As cores do painel web ficam no começo de `internal/ui/web/src/routes/layout.css`. Nenhuma tela tem uma cor própria, e o `test/colours.test.ts` confere. O menu está em `src/lib/places.ts`, e o que a Overview e a página de uma execução dizem está em `src/lib/overview.ts` e `src/lib/execution.ts`, separado da tela, com testes. Para ver ao vivo o que você muda nele, deixe um `cops server run` aberto e rode `bun --bun run dev` em `internal/ui/web`.

`make check` roda os testes, o vet, a verificação de formatação e os tipos do painel web. Os exemplos de YAML destes guias também são testados.

## Versões

Uma versão é um pull request que muda só o arquivo `VERSION`, como `0.1.0`. Depois do merge, o GitHub compila os programas e publica uma pré-versão, que o instalador ainda não aceita. Quem cuida do projeto então roda, no próprio computador:

```bash
make sign-release VERSION=v0.1.0
```

Ele pede a senha da chave e faz o resto sozinho. Compila os mesmos arquivos, compara com os publicados, assina as somas deles e marca a versão como a mais recente. Se um arquivo for diferente, nada é assinado. Em seguida, o GitHub publica a [imagem do Docker](interfaces/docker.md) com esses mesmos programas.

É preciso ter o `git` e o `gh`, já com a sua conta do GitHub. Para assinar sem digitar, deixe a senha em `CAPIKIT_RELEASE_PASSWORD`.

### A chave

A chave é um arquivo que prova quem fez uma versão. Ela é criada uma vez só, e é a mesma para a família toda:

```bash
make new-key
```

Ele pede uma senha nova, de pelo menos 16 caracteres, e deixa duas metades:

- **A privada** é o arquivo `~/.config/capikit/release.key`, fechado com essa senha. Ela nunca vai para o GitHub. `CAPIKIT_RELEASE_KEY` pode indicar outro arquivo.
- **A pública** vai para o instalador e para o programa, que conferem as versões com ela. Não é segredo: faça o commit dos dois arquivos.

Depois, guarde uma cópia do arquivo privado e da senha fora deste computador, por exemplo em um gerenciador de senhas. Para assinar em outro computador, coloque a cópia no mesmo lugar nele.

Sem o arquivo ou sem a senha, não dá para assinar mais nada, e ninguém consegue recuperá-los. O que está instalado continua funcionando, mas só aceita versões da chave que conhece. Nesse caso, tire o arquivo antigo do lugar, rode `make new-key` de novo, coloque a metade pública da chave perdida em `former`, no `tools/modules/main.go`, publique uma versão e avise as pessoas para instalar o capiops mais uma vez com a linha do README.

## Publicar os módulos

Eles não têm nada a ver com a versão do capiops. Quando uma mudança em `modules/` chega à `main`, o GitHub compila as versões novas e coloca os arquivos em uma release chamada `modules-1`, `modules-2` e assim por diante, que nunca é a mais recente. Um arquivo de lá nunca é substituído. Ninguém o vê ainda: o `cops` só aceita o que está na lista assinada. Quem cuida do projeto então roda:

```bash
make sign-modules
```

Ele compila os mesmos arquivos, compara, mostra o que muda na lista, pede a senha da chave e publica a lista e o `capiops-modules.tar.gz` na release `modules`. A chave é a das versões, mas o que é assinado diz para que serve e quando foi feito: uma lista nunca vale como versão, nem uma lista antiga no lugar de uma nova.
