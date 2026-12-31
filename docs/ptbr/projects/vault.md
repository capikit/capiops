# Cofre

O cofre guarda as senhas de que as suas tarefas e os seus servidores precisam, para você nunca escrever uma senha em um arquivo. Elas ficam criptografadas no seu computador, e uma única [**senha mestra**](projects.md#a-senha-mestra) abre as de todos os projetos.

Esta página trata do capiops no seu próprio computador. Em [um servidor](../server/server.md), não há senha mestra: [o cofre abre sozinho](#em-um-servidor).

## Guardar uma senha e usar

**1. Guarde a senha com um nome.** Na primeira vez, o capiops cria o cofre e pede para você escolher a senha mestra:

```bash
cops vault set db_password
```

**Guarde a senha mestra em um gerenciador de senhas.** Se você perder essa senha, perde o que está no cofre, porque ninguém consegue recuperar.

**2. Use o nome nos seus arquivos**, no lugar da senha:

```yaml
# tasks/example-vault.yaml
- name: example-vault
  hosts: all
  vars: { password: "${{ vault.db_password }}" }
  steps:
    - name: configuration
      file:
        path: /etc/app.conf
        content: "password=${{ vault.db_password }}\n"
        mode: "0600"
        state: present

    - name: check the password
      run: test -n "${{ password }}" && echo "the password is here"
```

Também funciona em um `run`. Nesse caso, a senha vai em uma variável do shell e não fica escrita no script. Mas, se o seu script passar a senha para um programa como argumento, os outros usuários daquele servidor podem ver a senha na lista de programas em execução.

## Senhas para entrar nos servidores

Se você entra em um servidor com senha, o capiops pode guardar essa senha na hora de adicionar o servidor:

```bash
cops host create web1 192.0.2.10 --ask-password
```

A senha vai para o cofre, e só o nome dela vai para o `hosts.yaml`. O formulário **Add a host** (adicionar um servidor), no navegador, faz a mesma coisa.

Você também pode escrever os nomes à mão:

```yaml
# hosts.yaml
hosts:
  web1:
    address: 192.0.2.10
    user: admin
    password: ${{ vault.ssh_web1 }}           # if it does not take a key
    key_password: ${{ vault.my_key }}         # if your SSH key has a password
    sudo_password: ${{ vault.sudo_web1 }}     # if sudo asks for a password
```

Se vários servidores têm a mesma senha, escreva o nome dela uma vez só, em `defaults:` ou no grupo. O capiops recusa uma senha escrita direto no arquivo.

Para usar uma senha do `sudo` só desta vez, sem guardar, acrescente `--ask-sudo` ao `cops run` ou ao `cops exec`.

## Por quanto tempo ele fica aberto

O capiops pede a senha mestra quando precisa dela. Depois disso, o cofre fica aberto em todos os seus terminais, até passar 15 minutos sem uso. Você pode mudar esse tempo, ou abrir e fechar o cofre quando quiser:

```bash
cops config edit vault_minutes 60     # one hour; 0 always asks
cops vault open                       # for the next commands, and for an AI agent
cops vault close                      # forget it now
```

Enquanto o cofre está aberto, qualquer programa que roda com o seu usuário pode usar as senhas. Por isso, escolha um tempo que faça sentido para o seu computador.

O capiops não guarda a sua senha mestra durante esse tempo. Ele guarda uma chave, só na memória do Linux, que some quando o tempo acaba ou o computador reinicia. Em outros sistemas, ele pede a senha toda vez.

Um script não consegue responder à pergunta. Nesse caso, [use uma variável](projects.md#sem-digitar).

## Outros comandos

| Para | Use |
|---|---|
| Ver os nomes guardados | `cops vault list` |
| Guardar um arquivo, como um certificado | `cops vault set certificate < cert.pem` |
| Mudar uma senha | `cops vault set db_password`, de novo |
| Apagar uma senha | `cops vault delete db_password` |
| Trocar a senha mestra, de todos os projetos | `cops vault password` |

## Quem consegue ver uma senha

- **Nenhum comando mostra uma senha guardada.** Você só pode trocar ou apagar.
- **Na tela e no histórico, ela aparece como `***`.** Isso não funciona se o seu script transformar a senha, por exemplo em base64, então evite mostrar a senha na saída.
- **Cada senha só vai para quem precisa dela:** o script que cita a variável, ou o arquivo em que ela aparece.
- **Cada projeto tem as próprias senhas.** Uma tarefa de um projeto não consegue usar as de outro.
- **Elas não vão para o Git.** O cofre está em `.capiops/`, que fica de fora, então quem clona o projeto não recebe as senhas. Para ter uma cópia, [faça um backup](backup.md).
- **Evite escrever a senha mestra no `.zshrc`.** Funciona, mas aí todo programa que você abre consegue ler a senha.

## Em um servidor

Um servidor do capiops precisa trabalhar quando não há ninguém por perto, inclusive depois de reiniciar. Por isso, o cofre dele abre sozinho, com uma chave aleatória que o servidor cria na primeira vez. Você não digita nada e não tem nenhuma senha para guardar.

O lugar dessa chave depende de como você instalou o servidor:

| Instalado com | Onde está a chave |
|---|---|
| `cops server install` | Em `/etc/credstore.encrypted/capiops.server_key`, criptografada pelo systemd. Só funciona naquele computador |
| Docker, ou um computador em que o systemd não consegue fazer isso | Em `.capiops/server.key`, ao lado dos dados. Só o servidor consegue ler |

O que isso significa para você:

- **Quem é root no servidor pode ler as senhas.** Com Docker, quem copia o volume inteiro também pode. Proteja os dois como você protege as suas senhas mais importantes.
- **Se a chave se perder, as senhas se perdem.** Copiar a pasta dos dados para outro servidor não leva a chave junto. Para mudar de servidor, use um [backup](backup.md#de-um-servidor): você escolhe uma senha para ele, e com ela as senhas guardadas voltam.
- **A chave não vai no backup**, então a segurança do backup depende da senha que você escolher para ele.

Se os dados vieram de um computador que tinha uma senha mestra, o servidor pede essa senha uma vez. Depois disso, ele abre o cofre sozinho.
