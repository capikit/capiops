# Cofre

Ele guarda senhas cifradas, cada uma no seu projeto. Uma [**senha mestra**](projects.md#a-senha-mestra) só abre as de todos os projetos.

Em [um servidor](../server/server.md) não há senha mestra: [o servidor abre o cofre sozinho](#em-um-servidor).

## Usar

**1. Guarde uma senha.** Na primeira vez, o cofre é criado, e você escolhe a senha mestra:

```bash
cops vault set db_password
```

**2. Use o nome dela** nos arquivos:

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

Funciona dentro de `run` também. A senha nunca é escrita no script: ela vai em uma variável do shell, então não aparece na lista de programas do servidor, a não ser que o script a passe para um programa como argumento.

## Por quanto tempo ele fica aberto

A senha mestra é pedida quando é necessária. Depois, o cofre fica aberto por 15 minutos desde o último uso, em todos os seus terminais.

```bash
cops config edit vault_minutes 60     # one hour; 0 always asks
cops vault open                       # for the next commands, and for an AI agent
cops vault close                      # forget it now
```

O que ele lembra é uma chave, e não a sua senha. Ela fica só na memória do Linux, e some quando o tempo acaba ou o computador reinicia. Enquanto o cofre está aberto, qualquer programa do seu usuário pode usar as senhas, então escolha um tempo que faça sentido para o seu computador. Em outros sistemas, ele pede toda vez.

Em um script, onde ninguém pode responder, [use uma variável](projects.md#sem-digitar).

## Em um servidor

Um servidor do capiops trabalha quando não há ninguém por perto, inclusive depois de reiniciar. Por isso o cofre dele abre sozinho, com uma chave aleatória que o servidor cria na primeira vez. Você não digita nada e não tem nada para guardar.

| Onde está o servidor | Onde está a chave |
|---|---|
| `cops server install` | Cifrada pelo systemd, em `/etc/credstore.encrypted/capiops.server_key`. Só funciona naquele computador |
| Docker, ou um computador onde o systemd não consegue fazer isso | Em `.capiops/server.key`, ao lado dos dados, que só o servidor pode ler |

- **Quem é root no servidor pode ler as senhas.** Com Docker, também quem copia o volume inteiro. Cuide dos dois como os mais importantes que você tem.
- **A chave não vai em um backup.** Você escolhe uma senha para cada [backup](backup.md#de-um-servidor), e com ela as senhas voltam em outro servidor.
- **Se a chave se perde, as senhas se perdem.** Copiar a pasta dos dados para outro servidor não leva a chave: use um backup.
- Se os dados vieram de um computador que tinha uma senha mestra, o servidor pede essa senha uma vez, e dali em diante abre sozinho.

## Senhas para entrar nos servidores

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

O formulário de **Add a host** (adicionar um servidor), e `cops host create web1 192.0.2.10 --ask-password`, fazem as duas coisas para você: a senha vai para o cofre, e só o nome dela para o arquivo.

Se vários servidores têm a mesma senha, coloque em `defaults:` ou no grupo. O capiops recusa uma senha escrita direto no arquivo.

Só desta vez, sem guardar nada? Use `--ask-sudo`.

## Outros comandos

| Eu quero | Comando |
|---|---|
| Ver os nomes guardados | `cops vault list` |
| Guardar um arquivo, como um certificado | `cops vault set certificate < cert.pem` |
| Mudar o valor | `cops vault set db_password`, de novo |
| Apagar | `cops vault delete db_password` |
| Abrir por um tempo | `cops vault open` |
| Fechar agora | `cops vault close` |
| Trocar a senha mestra, de todos os projetos | `cops vault password` |

## O que você precisa saber

- **Se você perder a senha mestra do seu computador, perde as senhas.** Não há como recuperar. Guarde em um gerenciador de senhas.
- **O cofre fica em `.capiops/`, fora do Git.** Quem clona o projeto não recebe as senhas. Se quiser uma cópia, [faça um backup](backup.md).
- **Nenhum comando mostra um valor de volta.**
- **Na tela e no histórico, a senha vira `***`.** Ela só escapa se o seu script a transformar, por exemplo em base64.
- **Cada senha só vai para quem a usa:** o script que cita a variável dela, ou o arquivo que a contém.
- **Cada projeto tem as próprias senhas.** Uma tarefa de um não alcança as de outro.
- Escrever a senha mestra no `.zshrc` funciona, mas aí todo programa que você abre pode ler.
