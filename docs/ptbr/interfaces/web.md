# Painel web

O painel web faz no navegador o que os comandos fazem no terminal. Funciona no computador e no celular, e vem com [um servidor do capiops](../server/server.md): a instalação mostra o endereço dele.

Você entra com o seu nome de usuário, ou o seu e-mail, e a sua senha, ou de [outra forma](../server/sign-in.md). Se você só usa o capiops no seu próprio computador, tem [o terminal](terminal.md) e [o seu editor](editor.md), e não precisa de servidor.

## A primeira vez

1. **Cadastre o administrador.** A página pede um código, que [só o terminal do servidor mostra](../server/server.md), o seu nome completo, e o nome de usuário e a senha que você quer usar. O e-mail é opcional.
2. **Crie um projeto**, que só precisa de um nome, como `shop` ou `home`.
3. **Adicione um servidor.** Escolha como o capiops entra: com uma credencial do [cofre](../projects/vault.md), que você pode criar ali mesmo, ou com a chave do próprio servidor do capiops. Depois, ele mostra a identidade da máquina (um número que nenhum outro servidor tem) para você confirmar, e testa a conexão. Se algo estiver errado, você corrige ali mesmo.
4. **Execute a primeira tarefa.** Uma pronta, chamada `hello`, cria um pequeno arquivo de texto em `/tmp`. Primeiro você vê o que mudaria, depois aplica.
5. **Escolha um horário** para ela ser executada sozinha, se quiser.

Na primeira visita, um passeio curto mostra o que o capiops faz, e dá para pular. Para ver de novo, abra o menu da sua conta e escolha **Conhecer o capiops**.

A página **Primeiros passos** leva você por tudo isso, e uma linha no alto de cada tela diz o que fazer ali. Ela aparece para o administrador do primeiro projeto sem servidor, e o navegador lembra dela. **Pular os primeiros passos** tira a página. Em um projeto sem servidores, **Ver os primeiros passos** traz de volta.

Se você já usa o capiops em outro computador, escolha **Restaurar um backup** em vez de criar um projeto.

## Rodar uma tarefa

1. Abra **Tarefas**, escolha uma e clique em **Executar**.
2. Escolha os servidores e clique em **Ver o que mudaria**. Nada é mudado ainda.
3. Se for o que você quer, clique em **Aplicar**.

O botão **Aplicar** só aparece quando há algo para mudar e nada falhou. Se você não precisa olhar antes, clique em **Executar agora** no passo 2.

Você acompanha tudo ao vivo, também o que começou no terminal. Quando algo falha em alguns servidores, **De novo onde falhou** tenta [só neles](../tasks/tasks.md#só-onde-falhou).

Para ver o que é feito por trás de cada passo, marque **Mostrar cada comando executado nos hosts** antes de rodar. É como o `-vv` no terminal, e não fica guardado no histórico.

### As cores dos passos

| Cor | O que quer dizer |
|---|---|
| Cinza | Já estava certo, ou o script rodou bem |
| Forte (branco no tema escuro, preto no claro) | Mudou alguma coisa, ou mudaria |
| Âmbar | Está rodando |
| Vermelho | Falhou |
| Apagado | Ainda não rodou, ou foi pulado |

O verde é só para o que está bem por inteiro, como uma execução que deu certo. Uma execução que você parou fica cinza, porque não falhou.

## Encontrar o que você precisa

Aperte `Ctrl+K` para procurar servidores, tarefas e páginas. Você também pode digitar `run site` para rodar uma tarefa, ou `ssh web1` para abrir um terminal. No celular, use a lupa no topo.

Se você tem mais de um [projeto](../projects/projects.md), escolha no topo da página. Cada projeto tem o próprio endereço, então dá para guardar nos favoritos do navegador.

Estas são as telas de um projeto:

| Tela | Para que serve |
|---|---|
| Overview (visão geral) | Ver primeiro o que precisa de você: o que falhou, o que espera aprovação e o que está rodando. Depois vêm as partes do projeto e as últimas execuções |
| Executions (execuções) | Procurar o que rodou, por tarefa ou só o que falhou ou mudou. Acompanhar, parar ou rodar de novo |
| Approvals (aprovações) | Aprovar ou recusar o que espera [outra pessoa](../server/approvals.md). Mostra o que rodaria e onde, o que mudaria e o que está diferente desde a última vez. Só em [um servidor](../server/server.md) |
| Schedules (agendamentos) | Ver e escolher o que [roda sozinho](../server/schedules.md), e quando. Só em [um servidor](../server/server.md) |
| Hosts (servidores) | Adicionar um servidor, editar o `hosts.yaml`, ou rodar um comando em todos ou em um grupo. A página de cada servidor tem o sistema, a memória e o disco, o que rodou ali e as tarefas para ele |
| Tasks (tarefas) | Criar, editar e rodar. Cada tarefa tem os passos, o YAML e o histórico. Os erros do projeto inteiro aparecem no topo, como no `cops lint` |
| Modules (módulos) | Ver o que cada módulo faz, com as opções. Um admin pode instalar, atualizar, desativar e apagar os [oficiais](../tasks/official.md), ou enviar um módulo em um arquivo |
| Vault (cofre) | Guardar chaves SSH, senhas e outros [segredos](../projects/vault.md), ver onde cada um é usado e até quando vale, e trocar ou apagar. Os valores nunca são mostrados. Só para um admin, ou para quem [cuida do cofre](../server/users.md#cuidar-do-cofre) |
| Settings (configurações) | Mudar as configurações do projeto, e fazer o backup dele |

E estas valem para todos os projetos:

| Tela | Para que serve |
|---|---|
| Projects (projetos) | Ver como cada um terminou da última vez, e o que espera aprovação. Criar um projeto, restaurar um backup, ou tirar um projeto da lista sem apagar os arquivos |
| Settings (configurações) | Mudar as configurações de todos os projetos, e fazer o backup de todos. Em [um servidor](../server/server.md), as suas chaves também ficam aqui |
| Users (usuários) | Escolher quem mais pode entrar, e [em quais projetos](../server/users.md#em-quais-projetos). Só em [um servidor](../server/server.md) |
| Audit (auditoria) | Ver [quem mudou o quê](../server/audit.md), quando e de onde. Só para um admin |

O menu da sua conta, no topo à direita, troca entre o tema escuro e o claro, e escolhe o idioma: português, inglês ou espanhol. No começo, vale o do seu navegador. A página de entrar tem a mesma escolha embaixo.

As outras cores ficam em **Configurações**, em **Sua conta**, **Aparência**: quatro temas, cada um com a versão escura e a clara. A escolha vale só naquele navegador.

### As barrinhas

As barrinhas ao lado de um servidor ou de uma tarefa são as últimas 12 execuções, com a mais nova à direita. As cores são as [mesmas dos passos](#as-cores-dos-passos).

O que você vê sobre um servidor é da última vez em que algo rodou nele. O capiops não vigia os servidores entre uma execução e outra.

## Escrever os arquivos

O painel edita os mesmos arquivos YAML que estão na pasta do projeto.

Se você não conhece YAML, comece com **Adicionar um passo**, dentro de uma tarefa. O painel pergunta o que o passo deve fazer, mostra um campo para cada opção e escreve o texto para você. Confira o resultado e salve. Para mudar um passo depois, clique nele, e o texto abre na linha certa.

Quando você escreve o YAML por conta própria, a página ajuda do mesmo jeito que [o seu editor](editor.md):

- **Sugestões** de módulos, opções, servidores, arquivos, variáveis e nomes de segredos. `Enter` aceita uma, `Esc` fecha a lista e `Ctrl+Space` abre.
- **Os erros** aparecem sublinhados, com a explicação abaixo do texto. Clique em um para ir até a linha.
- **A ajuda** sobre um nome aparece quando você para o mouse em cima.
- **Comentar linhas** transforma as linhas selecionadas em comentários, ou desfaz isso. No computador, `Ctrl+/` faz a mesma coisa.
- **Um `-` novo** vai sozinho para o lugar certo do próximo passo.

Você não perde o que digitou. Se o arquivo foi mudado em outro lugar enquanto isso, o capiops não escreve por cima: ele marca as diferenças, e você escolhe em cada parte. Se a sua sessão acabar, o texto continua lá quando você entrar de novo.

Algumas coisas ainda precisam do seu próprio editor: os arquivos em `files/` e `modules/`, e apagar uma tarefa.

## Um terminal no navegador

Clique em **Abrir terminal** na lista de servidores ou na página de um deles. Você entra como com o `cops ssh`, com o usuário, a chave e a senha que o projeto já tem.

**Fechar a janela encerra o que está rodando nela.** `Esc` e um clique fora não fecham a janela, mas 30 minutos sem digitar nada fecham.

Para copiar, selecione o texto e aperte `Ctrl+C`. Para colar, aperte `Ctrl+Shift+V`.

Só um admin pode abrir um terminal. A [auditoria](../server/audit.md) guarda quem abriu, quando e em qual servidor, mas não o que foi digitado. Se você precisa disso no histórico, rode um comando ou uma tarefa.

Um servidor que precisa de [aprovação](../server/approvals.md) não pode ser aberto assim, porque ninguém consegue aprovar antes o que ainda vai ser digitado.

## Usar no celular

O celular precisa alcançar o servidor: estar na mesma rede, ou na mesma VPN. Abra o mesmo endereço que você usa no computador e entre com a sua senha. Na primeira vez, o navegador mostra um aviso, explicado abaixo.

### O aviso da primeira vez

Na rede, tudo passa com criptografia, por HTTPS. O certificado, que prova ao navegador com qual servidor ele está falando, foi criado pelo próprio capiops. O navegador não conhece esse certificado, e por isso avisa.

Primeiro, confira se você está falando com o seu servidor, e não com alguém no meio do caminho. No aviso, abra os detalhes do certificado e compare o SHA-256 com o que o `sudo cops server status` mostra no servidor. Isso é ainda mais importante em uma rede que não é sua. Se forem iguais, escolha um destes caminhos:

- **Dar um nome ao servidor.** É de graça, e nenhum aparelho avisa mais: [como fazer](../server/server.md#um-nome-sem-o-aviso).
- **Só continuar.** É rápido, mas o navegador pode perguntar de novo de vez em quando.
- **Instalar o certificado no celular**, e o aviso não volta. Baixe de `https://IP:7070/ca.crt` e depois:
  - Android: Configurações → Segurança → Criptografia e credenciais → Instalar um certificado → Certificado de CA.
  - iPhone: abra o arquivo, instale em Ajustes → Geral → VPN e Gerenciamento de Dispositivo, e ative em Ajustes → Geral → Sobre → Ajustes de Confiança de Certificado.

É seguro instalar, porque o certificado só funciona para endereços de redes locais. Mesmo que alguém copiasse a chave dele, não conseguiria se passar por um site da internet.

### O celular não abre

Quase sempre é o firewall do servidor. No Ubuntu com o `ufw` ligado, libere a sua própria rede. Troque a faixa pela da sua rede:

```bash
sudo ufw allow from 192.168.0.0/24 to any port 7070 proto tcp
```

Se você está em uma rede de visitantes, use a principal. Redes de visitantes costumam impedir que um aparelho fale com outro.

## A sua sessão

O navegador continua conectado por 30 dias, ou por 12 horas com o login de uma empresa. Para sair antes disso, use **Sair**, no menu da sua conta. Para encerrar as sessões dos seus outros navegadores, troque a sua senha em **Configurações**.

Depois que você entra, o navegador guarda um cookie, e não a senha, e nenhum script de uma página consegue ler esse cookie.
