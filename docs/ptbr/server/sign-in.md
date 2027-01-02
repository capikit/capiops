# Formas de entrar

Todo mundo começa com um nome de usuário, ou um e-mail, e uma senha. Em [um servidor](server.md), cada pessoa pode adicionar uma passkey ou uma segunda etapa, e uma empresa pode usar as contas que já tem.

| | Para | Quem liga |
|---|---|---|
| [Passkey](#passkey) | Entrar com o dedo, o rosto ou o PIN do aparelho | Cada pessoa |
| [Segunda etapa](#segunda-etapa) | Pedir um código do celular depois da senha | Cada pessoa |
| [OpenID Connect](#openid-connect) | Entrar com Keycloak, Entra ID, Authentik e outros | Um admin |
| [Diretório (LDAP)](#diretório-ldap) | Entrar com Active Directory, OpenLDAP e outros | Um admin |

A senha continua funcionando, mesmo quando você tem uma passkey. Não existe login com redes sociais.

## Passkey

No painel web, abra **Configurações** e clique em **Adicionar uma passkey**. Digite a sua senha, e o aparelho pede o dedo, o rosto ou o PIN dele. Daí em diante, a página de entrada tem o botão **Entrar com uma passkey**, que não pede nome nem senha.

Adicione uma para cada aparelho. Se perder um aparelho, entre de outra forma e apague a passkey dele no mesmo lugar.

**Uma passkey só funciona quando o servidor tem um nome**, porque os navegadores não aceitam passkey em um endereço feito de números. Antes, [dê um nome a ele](server.md#um-nome-sem-o-aviso). A passkey pertence a esse nome: se ele mudar, adicione de novo.

## Segunda etapa

Em **Configurações**, clique em **Ativar** ao lado de **Segunda etapa**. Leia a imagem com um aplicativo de códigos, como Google Authenticator, Aegis ou Bitwarden, e digite o código que ele mostrar.

Depois a página mostra 10 códigos de reserva, uma vez só. Cada um vale uma vez, para quando você estiver sem o celular. **Guarde esses códigos fora do celular.**

Quem entra com uma passkey não precisa digitar o código, porque o aparelho já conferiu quem é.

Se você perdeu o celular e os códigos de reserva, peça [outro convite](users.md#quem-perdeu-a-senha) a um admin. O dono [pede um código no servidor](server.md#se-o-dono-perder-a-senha).

## O login de uma empresa

Com ele, ninguém precisa de mais uma senha, e os grupos da empresa dizem o que cada pessoa pode fazer. Você pode usar OpenID Connect, um diretório, ou os dois.

Um admin de todos os projetos configura isso em **Configurações**, em **Acesso ao servidor**, **Login de uma empresa**, ou no terminal:

```bash
cops config edit sign_in
```

O comando abre um exemplo no seu editor. Quando você salva, o capiops pede o segredo, testa tudo e só então guarda. Se algo estiver errado, nada muda.

### OpenID Connect

**1.** No provedor, crie um cliente para o capiops. Ele pede o endereço de retorno, que é o do seu servidor com `/auth/callback` no fim:

```
https://my-home.duckdns.org:7070/auth/callback
```

Se as pessoas abrem o servidor por mais de um endereço, adicione uma linha para cada um.

**2.** Diga ao capiops onde está o provedor:

```yaml
oidc:
  title: My company
  issuer: https://keycloak.example.com/realms/company
  client: capiops
```

A página de entrada agora tem o botão **Sign in with My company** (entrar com My company).

Outros dois campos são só para quem precisa. `groups_claim` é o nome do campo em que o provedor manda os grupos, quando não é `groups`. `ca` é o certificado da empresa, em PEM, quando o provedor usa um que a própria empresa assinou.

### Diretório (LDAP)

As pessoas digitam o nome e a senha da empresa na mesma página de sempre. Na primeira vez, o nome completo e o e-mail vêm da empresa, e podem ser mudados aqui depois.

```yaml
ldap:
  address: ldaps://ldap.example.com
  account: cn=reader,dc=example,dc=com
  base: dc=example,dc=com
  login: uid
```

| Campo | O que é |
|---|---|
| `address` | O diretório. Com `ldap://`, o capiops só continua se o diretório aceitar criptografar a conexão (StartTLS) |
| `account` | Uma conta que pode pesquisar. Ela só precisa ler, e ver o `entryUUID` ou, no Active Directory, o `objectGUID`: é por ele que o capiops conhece cada pessoa, e não pelo nome |
| `base` | Onde ficam as pessoas e os grupos |
| `login` | O atributo com o nome que as pessoas digitam. É `uid` se você não disser, e `sAMAccountName` no Active Directory |
| `ca` | O certificado da empresa, em PEM, quando ela assina os próprios |

Quem tem uma senha do capiops entra só com ela, e nunca com a do diretório.

### O que cada grupo pode fazer

```yaml
groups:
  - group: infra
    role: admin
  - group: support
    role: operator
    projects: [shop]
    tasks: [restart-nginx]
```

Os [papéis](users.md#o-que-cada-papel-pode-fazer) são os de qualquer usuário. Sem `projects`, o grupo vale para todos os projetos. Em um diretório, um grupo é `support` ou o nome inteiro, como `cn=support,ou=groups,dc=example,dc=com`. **Um grupo que dá o papel `admin` ou o cofre precisa do nome inteiro**, porque outro grupo do diretório pode ter o mesmo nome curto.

- **Quem não está em nenhum grupo da lista não entra.**
- **Se dois grupos falam do mesmo projeto, vale o primeiro da lista.**
- **Os grupos são lidos cada vez que a pessoa entra**, e substituem o que você mudou para ela em **Usuários**.
- **Sem `groups`, todo mundo da empresa consegue entrar**, e não pode fazer nada até um admin dizer o que pode, em **Usuários**.

### Quem já tem um usuário

O capiops nunca entrega um usuário a alguém da empresa só porque o nome é igual. Se o seu usuário já existe, entre com a sua senha, abra **Configurações** e clique em **Conectar** ao lado de **Login da sua empresa**. Com um diretório não há o que conectar: você continua com a sua senha do capiops.

Os grupos não mudam nada para quem conectou assim. A pessoa continua com o que um admin deu a ela.

### Quando alguém sai da empresa

A pessoa não consegue mais entrar. O que ela deixou aberto acaba sozinho:

| | Acaba em |
|---|---|
| Os navegadores | 12 horas no máximo |
| As chaves dos terminais, programas e agentes de IA dela | 7 dias no máximo depois da última vez que ela entrou |

Para acabar com tudo na hora, apague o usuário:

```bash
cops user delete maria
```

Quem continua na empresa e usa só o terminal precisa entrar pelo navegador uma vez por semana. Depois disso, a mesma chave volta a funcionar.

Quando você muda os grupos, os novos valem na hora para todo mundo. Quando você tira o login, ou troca por outro provedor, quem entrou por ele sai na hora.

### Muitas senhas erradas

Muitos diretórios bloqueiam a conta de uma pessoa depois de algumas senhas erradas. Por isso, o capiops para de perguntar ao diretório depois de 3 delas, até passar uma hora sem outra. Em um navegador em que a pessoa já entrou antes, há mais uma tentativa.

Para a conta não ser bloqueada, o diretório precisa aceitar pelo menos 5 senhas erradas e contar essas tentativas por uma hora ou menos.

### Se o login da empresa parar

Quem tem uma senha do capiops, como o dono, entra como sempre. O log do servidor diz o que está errado: `sudo cops server logs`.

Para desligar, clique em **Remover** em **Configurações**, em **Acesso ao servidor**, ou rode `cops config reset sign_in`.
