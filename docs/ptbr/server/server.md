# Em um servidor

Instale o capiops em um servidor quando mais de uma pessoa for usar, quando você trabalha em vários computadores ou quando uma tarefa precisa rodar com o seu computador desligado. Se você trabalha sozinho e em um computador só, não precisa de nada disto: um [projeto](../projects/projects.md) é só uma pasta, e você pode começar com `cops init`. No fim da página há uma [comparação dos dois jeitos](#seu-computador-ou-um-servidor).

## Instalar

Você precisa de um servidor Linux que dê para acessar por uma rede privada ou uma VPN, e que use o systemd, como quase todos. Se você prefere contêineres, ou se não há systemd, instale com [Docker](docker.md) e volte para [a próxima parte](#usar-do-seu-computador).

**Este servidor consegue entrar em todos os outros, então cuide dele como o mais importante.** Nunca deixe a porta dele (7070) aberta para a internet.

**1. Instale o programa.** Rode isto no servidor. É o mesmo [instalador](../../../README.md#instalação) que você usa no seu computador:

```bash
curl -fsSL https://raw.githubusercontent.com/capikit/capiops/main/deploy/setup.sh | bash
```

**2. Transforme em servidor:**

```bash
sudo ~/.local/bin/cops server install
```

Se a máquina estiver em mais de uma rede, ele pergunta por qual delas você vai acessar. Escolha a rede privada ou a VPN. No fim, aparecem as duas coisas de que você precisa agora:

```
✓ The server is open, and comes back with this computer

1. Open this address in your browser:

  https://192.0.2.10:7070/

2. Type this code there, and choose your name and your password:

  ABCD-EFGH-JKMN-PQRS

The code is good for one hour, and only once. The browser warns that it does not know the
certificate: that is expected, because this server made it. To check it: `sudo cops server status`
```

**3. Cadastre o administrador.** Abra o endereço no navegador do seu computador, digite o código e preencha o seu nome completo, um nome de usuário, o e-mail se quiser, e uma senha. Daí em diante, você entra com o nome de usuário ou com o e-mail. Você é o dono deste servidor, que pode fazer tudo. Enquanto ninguém se cadastra, quem abrir a página não consegue fazer nada sem o código.

O navegador avisa que não conhece o certificado, porque foi o próprio servidor que o criou. Confira se a impressão digital SHA-256 (*fingerprint*) é a que o `sudo cops server status` mostra no servidor e continue. Para não ver mais o aviso, [dê um nome ao servidor](#um-nome-sem-o-aviso) ou [instale o certificado](../interfaces/web.md#o-aviso-da-primeira-vez).

Se o código não funcionar mais, peça outro com `sudo cops server setup`.

O servidor está pronto. Você já pode fazer tudo pelo navegador, ou conectar também o seu terminal.

### Um nome, sem o aviso

Com um nome, como `my-home.duckdns.org`, os navegadores param de avisar, e você pode usar [passkeys](sign-in.md#passkey). É de graça, e o servidor continua fechado para a internet: o nome leva ao endereço privado dele.

**1.** Abra [duckdns.org](https://www.duckdns.org), entre e escolha um nome. O token está na mesma página.

**2.** No painel web, abra **Configurações**, escolha **Acesso ao servidor**, clique em **Dar um nome** e digite o nome e o token. Ou faça isso no terminal, que pede o token:

```bash
cops config edit domain my-home.duckdns.org
```

Em um ou dois minutos o certificado chega, e daí em diante o servidor renova sozinho. Ele é da Let's Encrypt, uma autoridade pública: ao continuar, você aceita os termos dela, e o nome entra na lista pública de certificados. Um nome do [desec.io](https://desec.io) também serve.

Se o celular ou o computador não encontrar o nome, é o roteador que esconde nomes que levam a endereços privados. Libere esse nome nele, na proteção contra DNS rebinding.

### Começar com tudo pronto

Um arquivo pode dizer como um servidor novo começa. Serve para refazer o mesmo servidor, ou para preparar um para uma equipe. Chame de `setup.yaml`:

```yaml
domain: my-home.duckdns.org
projects:
  - {name: shop, from: "https://git.example.com/shop.git"}
  - name: site
users:
  - {name: ana, role: admin}
  - {name: maria, role: operator, projects: [shop], hosts: [web]}
```

```bash
sudo ~/.local/bin/cops server install --setup setup.yaml
```

No fim, aparece um código para cada pessoa. O primeiro admin sem `projects` é o dono.

| Campo | O que faz |
|---|---|
| `domain` | [O nome do servidor](#um-nome-sem-o-aviso) |
| `projects` | Os projetos. Com `from`, eles vêm de um repositório do Git |
| `users` | Quem entra, com o [papel](users.md#o-que-cada-papel-pode-fazer) e, se você quiser, `full_name`, `email`, `projects`, `hosts`, `tasks` e `vault` |
| `sign_in` | [O login de uma empresa](sign-in.md#o-login-de-uma-empresa) |
| `restore` | O caminho de um [backup](../projects/backup.md). Ele já tem os projetos e os usuários, então o único outro campo que vai junto é `domain` |

**Nenhuma senha ou token vai no arquivo.** O terminal pede. Para instalar sem perguntas, coloque nestas variáveis, ou coloque o caminho de um arquivo no mesmo nome com `_FILE` no fim:

| Variável | O que é |
|---|---|
| `CAPIOPS_DNS_TOKEN` | O token do serviço de DNS, para `domain` |
| `CAPIOPS_GIT_TOKEN` | O token de repositórios privados, para `from` |
| `CAPIOPS_OIDC_SECRET` | O segredo do cliente, para `sign_in` |
| `CAPIOPS_LDAP_PASSWORD` | A senha da conta do diretório, para `sign_in` |
| `CAPIOPS_MASTER_PASSWORD` | A senha do backup, para `restore` |

O arquivo é lido uma vez só, enquanto o servidor está vazio. Depois, mude as coisas como sempre. As configurações continuam no `config.yaml`.

## Usar do seu computador

**1. Faça login.** No seu computador, onde o capiops também precisa estar instalado, use o endereço do seu servidor e o nome que você quiser:

```bash
cops login 192.0.2.10:7070 --name office
```

Ele mostra a impressão digital do certificado. Compare com a que o `sudo cops server status` mostra no servidor e confirme. Essa pergunta aparece uma vez só: dali em diante, o capiops recusa um servidor que mostre outra.

Depois, o navegador abre. Entre com o seu nome e a sua senha, se ainda não entrou, confira se o código é o mesmo do terminal e clique em **Permitir**.

**2. Crie um projeto lá e escolha esse projeto:**

```bash
cops init shop
cops use shop
```

**3. Crie a chave que entra nas máquinas de que ele vai cuidar.** A chave fica no cofre do servidor do capiops, e uma só serve para todas:

```bash
cops vault set production --kind ssh_key --user root --generate
```

A resposta tem um comando para colar. Entre na máquina com esse usuário, do jeito que você já entra, cole o comando lá e aperte Enter.

A página [Cofre](../projects/vault.md#entrar-nos-servidores-com-uma-chave-ssh) explica isso, e como escrever a chave uma vez só para todas. Se a máquina só aceita senha, pule este passo e, no próximo, use `--user root --ask-password` no lugar de `--access production`.

**4. Adicione o servidor e veja se ele responde:**

```bash
cops host create web1 192.0.2.20 --access production
cops exec all -- uptime
```

O servidor do capiops também tem uma chave própria, que o `cops status` mostra. Uma máquina sem `access` usa essa chave, que é a mesma para todos os projetos e não vai no backup. Se você usa o cofre, pode ignorar.

Daqui em diante, você trabalha como se não houvesse um servidor no meio. Os projetos ficam lá, e nenhuma pasta é criada no seu computador. Antes de mudar alguma coisa, cada comando diz onde vai mexer:

```
→ office, project shop
```

Para abrir o painel web do servidor, use o mesmo endereço no navegador.

## O que fazer agora

- **Dê acesso a outras pessoas.** Crie um [usuário](users.md) para cada uma, em vez de compartilhar o seu, e escolha o que elas podem fazer.
- **Facilite ou proteja mais a entrada**, com uma passkey, um código do celular ou o login da sua empresa: [Formas de entrar](sign-in.md).
- **Rode uma tarefa toda noite**, ou em qualquer outro horário, com um [agendamento](schedules.md).
- **Peça que outra pessoa olhe** antes de algo rodar em produção, com as [aprovações](approvals.md).
- **Deixe um agente de IA entrar**, com um limite que o admin escolhe: [Com um agente de IA](../interfaces/ai.md#com-um-servidor).
- **Faça um backup** de vez em quando e guarde em outro computador. [Veja como](#backup-e-mudança-de-servidor).

## Com projetos no seu computador também

Você pode usar um servidor e continuar com projetos no seu computador. **Dentro da pasta de um projeto, os comandos valem para aquele projeto. Em qualquer outro lugar, valem para o servidor do capiops.**

| Eu quero | Comando |
|---|---|
| Ver em quais servidores fiz login e qual está em uso | `cops use` |
| Escolher um projeto do servidor | `cops use shop` |
| Ir para outro servidor e um dos projetos dele | `cops use home/blog` |
| Escolher o servidor e o projeto em um comando só | `--context office --project shop`, em qualquer comando |
| Criar um projeto no meu computador enquanto um servidor está em uso | `cops init shop --context local` |
| Sair | `cops logout office` |

## O que é diferente lá

Os comandos são os mesmos, com estas diferenças:

- **O `cops ssh` só funciona com os projetos do seu computador**, porque nenhuma chave ou senha sai do servidor do capiops. Para entrar em uma máquina que está em um projeto de lá, abra um [terminal no navegador](../interfaces/web.md#um-terminal-no-navegador).
- **Se a sua conexão cair enquanto uma tarefa roda, a tarefa continua.** Para voltar a acompanhar, rode `cops execution show`.
- **O [cofre](../projects/vault.md#em-um-servidor) fica sempre aberto lá**, sem senha mestra.
- **Uma tarefa com `hosts: here` não roda**, porque "here" (aqui) é o próprio servidor do capiops, onde estão os projetos de todo mundo. Para permitir, rode `cops config edit run_here true`. Um passo com `here` sempre funciona, não importa essa configuração.
- **Uma máquina que fica atrás de outra** (`ProxyJump` no SSH) precisa estar na configuração de SSH do servidor do capiops, em `/var/lib/capiops/.ssh/config`. Depois, confirme uma vez a identidade dela, no próprio servidor: `sudo -Hu capiops ssh NAME`.

## Cuidar do servidor

Rode estes comandos no próprio servidor do capiops:

| Eu quero | Comando |
|---|---|
| Atualizar | `sudo cops update` |
| Ver se está no ar, o endereço e o certificado | `sudo cops server status` |
| Acompanhar o log ao vivo | `sudo cops server logs -f` |
| Reiniciar | `sudo cops server restart` |
| Pedir um código para o dono, que [perdeu a senha](#se-o-dono-perder-a-senha) | `sudo cops server setup` |
| Mudar o endereço | `sudo cops server install --listen 192.0.2.10:7070` |

- Atualizar e reiniciar interrompem as tarefas que estão rodando, então veja antes se há alguma. Se a versão nova não abrir, a antiga volta.

### Se o dono perder a senha

Só quem pode usar `sudo` no servidor consegue outra, e nunca pela rede. Rode isto lá:

```bash
sudo cops server setup
```

Depois, abra o endereço no navegador, escolha **Tenho um código** e digite o seu nome, o código e uma senha nova. O código vale por uma hora, e uma vez só. Os seus navegadores precisam entrar de novo, e as suas passkeys, a segunda etapa e a ligação com uma empresa deixam de valer: ligue de novo as que você quiser. As chaves dos seus terminais e programas continuam valendo.

Qualquer outra pessoa que perdeu a senha pede [outro convite](users.md#quem-perdeu-a-senha) a um admin.

### Se você entrava com um link

As versões antigas não tinham senha: o dono tinha um link com um token. Depois da atualização, esse link não funciona mais, nem os navegadores que entraram com ele. A página pede para você cadastrar o administrador. Peça o código com `sudo cops server setup` e escolha o seu nome e a sua senha, uma vez só.

Os projetos, o histórico e os usuários ficam como estão. As chaves dos seus terminais e programas passam a ser do dono que você cadastrou. As outras pessoas continuam com os terminais delas, e precisam de [um convite](users.md#quem-perdeu-a-senha) para entrar pelo navegador.

### Atrás de um proxy

O capiops só aceita uma senha em uma conexão criptografada. Ele tem o próprio certificado, então sem proxy não há nada para fazer. Com um na frente, como o Nginx ou o Caddy:

- **O endereço que as pessoas abrem precisa ser `https://`.**
- **Do proxy até o capiops também é `https://`**, mesmo no mesmo computador: `https://127.0.0.1:7070`. Entregue ao proxy o certificado do capiops, que está em `https://IP:7070/ca.crt`, para ele confiar na conexão.

Não há nenhuma configuração para isso. Se faltar algo, a página diz que o endereço não é seguro e não mostra os campos.

### Backup e mudança de servidor

O `cops backup` roda no seu computador e salva o arquivo nele. O `cops restore` envia o arquivo para o servidor. O [backup](../projects/backup.md) tem tudo, inclusive os usuários.

- **Para mudar de servidor**, instale o capiops no novo, cadastre o administrador e restaure o backup. Os usuários vêm com as senhas deles. Se o dono do servidor antigo tinha outro nome, ele vem como admin de todos os projetos. As credenciais do cofre também vêm, então as máquinas com `access` funcionam na hora. A chave do próprio servidor não vai no backup: nas máquinas que usam essa chave, coloque a do servidor novo.
- **Para levar os projetos que estão no seu computador**, faça um backup deles com `cops backup shop.age --context local` e envie com `cops restore shop.age`.

### Remover

Isto para o servidor e remove o serviço. Os dados continuam em `/var/lib/capiops`:

```bash
sudo cops server uninstall
```

Para apagar também os dados, rode isto depois. **Os projetos, as senhas e o histórico do servidor se perdem**, então faça um backup antes, se ainda puder precisar deles:

```bash
curl -fsSL https://raw.githubusercontent.com/capikit/capiops/main/deploy/setup.sh | sudo bash -s -- --purge
```

## Quando algo trava ou o disco enche

**Um passo que nunca termina.** Um passo que espera por algo que nunca chega fica parado ali, a não ser que tenha um limite de tempo. Veja o número da execução em `cops execution list` e pare com `cops execution stop 42`, ou use o botão no navegador. Se um comando pode travar, coloque um [`time_limit`](../tasks/tasks.md#time_limit) no passo.

**Uma queda de rede.** Se uma máquina perde a conexão com o servidor do capiops, ela percebe e para o passo em uns 2 minutos.

**Pouca memória.** Um backup precisa de uns 450 MB livres enquanto é feito ou restaurado, por causa da forma como a senha dele é protegida. Se o servidor tem menos de 1 GB, faça o backup quando nada mais estiver rodando. Se duas pessoas pedirem ao mesmo tempo, a segunda espera.

**Disco cheio.** Nada novo começa e nada pode ser mudado até haver espaço. Quem já entrou continua vendo o histórico e pode parar o que está rodando, mas ninguém novo consegue entrar pelo navegador. Quando houver espaço de novo, o resultado das tarefas que estavam rodando é salvo, mas não o que cada passo mostrou nesse meio-tempo, e a execução avisa isso.

Se você tirar o acesso de alguém com o disco cheio, ele acaba na hora, mas a resposta diz que não deu para salvar a mudança. **Libere espaço e tire o acesso outra vez**, senão ele volta a funcionar quando o servidor reiniciar.

## A chave do terminal

Cada terminal que faz login recebe uma chave própria. **Se um notebook for perdido, apague a chave dele** em **Configurações**, no painel web: o nome começa com `terminal_`. O `cops logout` não resolve esse caso, porque só faz este computador esquecer a chave.

A chave fica em `~/.config/capiops/ctl.yaml`. Só você pode ler esse arquivo, e ela só é enviada para o endereço em que você fez login, sempre criptografada.

## Em um script

Um script não faz login. Informe o endereço e uma [chave](users.md#chaves-para-programas) nestas variáveis, e sempre diga o projeto:

```bash
export CAPIOPS_SERVER=https://infra.example.com
export CAPIOPS_TOKEN=cops_...
cops run site --project shop
```

Enquanto as variáveis estiverem definidas, os comandos valem para esse servidor, mesmo dentro da pasta de um projeto ou com outra escolha no `cops use`.

Se o computador não conhece o certificado do servidor, faça login nele uma vez com a chave: `cops login ADDRESS --trust FINGERPRINT --with-token < key`.

## Seu computador ou um servidor

| | No seu computador | Em um servidor |
|---|---|---|
| Bom para | Uma pessoa, em um computador só | Mais pessoas, mais computadores ou tarefas que rodam sozinhas |
| Para começar | `cops init shop` | `sudo cops server install` no servidor e `cops login` no seu computador |
| Onde ficam os projetos, as senhas e o histórico | No seu computador | No servidor. Nada vem para o seu computador |
| Quem se conecta às máquinas | O seu computador, com uma credencial do cofre ou a sua chave SSH | O servidor do capiops, com uma credencial do cofre ou uma chave própria |
| Usuários e permissões | Não há: só existe você | [Sim](users.md) |

No servidor, o capiops é um serviço do systemd que inicia junto com a máquina. Ele roda com um usuário próprio, `capiops`, que não pode mudar o sistema, e guarda tudo em `/var/lib/capiops`.
