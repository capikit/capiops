# Painel web

Tudo o que o terminal faz, no navegador. Funciona no computador e no celular.

```bash
cops ui
```

Rode em qualquer pasta: o navegador abre, já conectado. Ele é só para você, e fica ligado até você apertar `Ctrl+C`. Para algo sempre aberto, ou para mais pessoas, existe [um servidor](../server/server.md).

## A primeira vez

Ele leva você pela mão, em três etapas:

![A primeira abertura, com uma senha forte pronta para guardar.](../../images/start.png)

1. **A senha mestra.** Ele sugere uma forte. Guarde em um gerenciador de senhas antes de continuar: [ninguém consegue recuperá-la](../projects/projects.md#a-senha-mestra).
2. **Um projeto**, que é só um nome, como `shop` ou `home`.
3. **Um servidor:** um nome, o endereço, e como você entra: com a sua chave SSH, ou com uma senha, que vai cifrada para o cofre. Ele mostra a identidade do servidor para você confirmar, e depois testa. Se o usuário ou a senha estiver errado, ele avisa, e você corrige ali mesmo.

Se você vem de outro computador, escolha **Restore a backup** (restaurar um backup).

## O que você pode fazer

Com mais de um [projeto](../projects/projects.md), escolha no topo do menu, ou na página dos projetos. Cada um tem o próprio endereço, então você pode guardar nos favoritos.

| Tela | Para quê |
|---|---|
| Overview (visão geral) | Primeiro o que precisa de você: o que falhou e onde, o que espera aprovação e o que está rodando. Depois, um cartão para cada parte do projeto, com a situação dela, e as últimas execuções |
| Executions (execuções) | Procurar o que rodou, ver só uma tarefa ou só o que falhou ou mudou, acompanhar ao vivo, parar, rodar de novo, em todos os servidores dela ou [só onde falhou](../tasks/tasks.md#só-onde-falhou) |
| Tasks (tarefas) | Criar, editar e rodar. Cada tarefa tem os passos, o YAML e o histórico dela. Os erros do projeto inteiro aparecem no topo, como no `cops lint` |
| Schedules (agendamentos) | Só em [um servidor](../server/server.md): o que [roda sozinho](../server/schedules.md), e quando |
| Approvals (aprovações) | Só em [um servidor](../server/server.md): o que espera [outra pessoa](../server/approvals.md), para aprovar ou recusar: o que rodaria e onde, o que mudaria, e o que está diferente desde a última vez |
| Modules (módulos) | O que cada módulo faz, com as opções dele. Um administrador instala, atualiza, desativa e apaga os [oficiais](../tasks/official.md) ali, ou envia um em um arquivo |
| Hosts (servidores) | Ver a lista, adicionar um por um formulário, rodar um comando em todos ou em um grupo, editar `hosts.yaml`, abrir um em um terminal. Cada servidor tem a própria página: o sistema, a memória, o disco, o que rodou ali e as tarefas para ele |
| Vault (cofre) | Criar, abrir e fechar, e guardar, mudar e apagar senhas. Os valores nunca são mostrados |
| Settings (configurações) | As do projeto, e o backup dele |
| Projects (projetos) | Como cada um terminou da última vez, e o que espera aprovação. Criar um, tirar um da lista sem apagar os arquivos dele, restaurar um backup |
| General settings (configurações gerais) | As configurações de todos os projetos, e o backup deles |
| Users (usuários), e as suas chaves | Só em [um servidor](../server/server.md): quem mais pode entrar, e [em quais projetos](../server/users.md#em-quais-projetos) |
| Audit (auditoria) | Só para um admin: [quem mudou o quê](../server/audit.md), quando e de onde |

`Ctrl+K` procura servidores, tarefas e páginas, e também roda uma tarefa: digite `run site`, ou `ssh web1` para abrir um terminal. No celular, use a lupa do topo. O menu da sua conta, ao lado dela, troca entre escuro e claro.

As barrinhas ao lado de um servidor ou de uma tarefa são as últimas 12 execuções, com a mais nova à direita. As cores são as [dos passos](#as-cores-dos-passos). O que se diz de um servidor fala da última vez em que algo rodou nele: o capiops não vigia os servidores nesse meio-tempo.

Quando você roda uma tarefa, o botão principal mostra primeiro **o que mudaria**, e então aparece o botão **Apply** (aplicar). **Run now** (rodar agora) pula isso.

Marque **Show each command that runs on the hosts** (mostrar cada comando que roda nos servidores) para ver o que é feito por trás de cada passo, como `-vv` no terminal. Isso não fica no histórico.

## Um terminal no navegador

**Open terminal** (abrir terminal), na lista de servidores ou na página de um deles, entra nele como o `cops ssh`, com o usuário, a chave e a senha que o projeto já tem.

- Fechar a janela encerra o que roda nela. `Esc` e um clique fora não a fecham.
- Com um texto selecionado, `Ctrl+C` copia. `Ctrl+Shift+V` cola.
- Depois de 30 minutos sem nada digitado, ele fecha.
- Só um admin pode abrir, e a [auditoria](../server/audit.md) guarda quem abriu, quando e em qual servidor. O que é digitado não fica guardado: para isso, rode um comando ou uma tarefa.
- Um servidor que espera [aprovação](../server/approvals.md) não abre, porque ninguém consegue aprovar o que é digitado.

## Escrever os arquivos

**Add a step** (adicionar um passo), dentro de uma tarefa, pergunta o que o passo deve fazer e mostra um campo para cada opção. Ele só escreve o YAML para você: confira e salve. Para mudar um passo, aperte nele e o texto abre na linha dele.

O editor ajuda enquanto você digita, com as mesmas respostas que o seu próprio [editor](editor.md) teria:

- **Sugestões:** módulos, opções, servidores, arquivos, variáveis e nomes de segredos. `Enter` aceita uma, `Esc` fecha a lista e `Ctrl+Space` abre.
- **Erros:** sublinhados, e explicados abaixo do texto. Clique em um para ir até a linha dele.
- **Ajuda:** pare o mouse em cima de um nome.

Um `-` novo vai sozinho para o lugar do próximo passo. Selecione as linhas e aperte **Comment lines** (comentar linhas) para comentar ou descomentar. No computador, `Ctrl+/` faz o mesmo.

Ele escreve nos mesmos arquivos YAML. Se você editar um arquivo em outro lugar enquanto ele está aberto na tela, ele não escreve por cima: guarda o seu texto e marca o que está diferente, para você escolher em cada parte. O que você digitou também continua ali quando a sessão acaba e você entra de novo. Ele não edita `files/` nem `modules/`, e não apaga tarefas: isso ainda é com o seu editor.

O que roda no terminal também aparece aqui ao vivo, e vice-versa.

## As cores dos passos

| Cor | Quer dizer |
|---|---|
| Cinza | Já estava certo, ou o script rodou bem |
| Forte: branco no escuro, preto no claro | Mudou, ou mudaria |
| Âmbar | Está rodando |
| Vermelho | Falhou |
| Apagado | Ainda vai rodar, ou foi pulado |

O verde é só para o que está bem por inteiro, como uma execução que deu certo. A que você parou fica cinza, porque não falhou.

## Usar no celular

O celular tem que estar na mesma rede que o computador. Uma vez só, diga que o painel pode escutar na rede:

```bash
cops config edit listen 0.0.0.0:7070
```

Depois, sempre que quiser usar:

```bash
cops ui
```

Aponte a câmera do celular para o QR code no terminal. Quando terminar, `Ctrl+C` fecha tudo.

Para voltar a escutar só neste computador: `cops config reset listen`.

### O aviso da primeira vez

Na rede, tudo passa por HTTPS. O próprio capiops cria o certificado, então o navegador avisa que não o conhece. Há dois jeitos de resolver:

- **Rápido:** no aviso, abra os detalhes do certificado, confira se o SHA-256 é o mesmo do terminal, e continue. O navegador pode perguntar de novo de vez em quando.
- **De vez:** instale o certificado no celular. Baixe de `https://IP:7070/ca.crt`, depois de conferir como acima.
  - Android: Configurações → Segurança → Criptografia e credenciais → Instalar um certificado → Certificado de CA.
  - iPhone: abra o arquivo, instale em Ajustes → Geral → VPN e Gerenciamento de Dispositivo, e ative em Ajustes → Geral → Sobre → Ajustes de Confiança de Certificado.

Conferir o SHA-256 é importante em uma rede que não é sua: é o que mostra que você está falando com o seu computador, e não com alguém no meio do caminho.

Este certificado só funciona para endereços de redes locais. Mesmo que alguém copie a chave dele, não consegue se passar por um site da internet.

### O celular não abre

Quase sempre é o firewall do computador. No Ubuntu, com o `ufw` ligado, libere só a sua própria rede (use a sua faixa):

```bash
sudo ufw allow from 192.168.0.0/24 to any port 7070 proto tcp
```

Redes de visitantes costumam impedir que um aparelho fale com outro. Nesse caso, use a rede principal.

## O token

O link que o `cops ui` mostra tem um token, e quem tem o token comanda os seus servidores. Trate como uma senha.

- Cada vez que você abre há um novo, e o anterior não funciona mais.
- O navegador troca o token por um cookie, que nenhum script de uma página consegue ler. Ele acaba com o `cops ui`, ou quando o navegador fecha. **Sign out** (sair), no menu da sua conta no topo, acaba com ele antes.
- Em [um servidor](../server/server.md), cada [usuário](../server/users.md) tem um token, e o navegador continua conectado por 30 dias. Ali, `cops ui` abre a página com um link que só funciona uma vez.
- Um cofre que você abre na tela fica aberto até você apertar **Close the vault** (fechar o cofre), na página dele, ou até o `cops ui` terminar. Esse botão também fecha o cofre para os seus terminais.
