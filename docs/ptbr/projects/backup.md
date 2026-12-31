# Backup

Um backup salva todos os seus projetos em um arquivo criptografado. Com ele, você recupera tudo neste computador ou em outro.

## Fazer um backup

```bash
cops backup
```

O capiops pede a senha mestra e deixa um arquivo como `capiops-2026-01-31-0900.tar.gz.age` na pasta em que você está. Antes de dizer que o backup está pronto, ele abre o arquivo e lê até o fim, para ter certeza de que funciona. Enquanto isso, as execuções podem continuar.

| Para | Use |
|---|---|
| Salvar em outro lugar | `cops backup /mnt/disk/`, com uma pasta ou o nome de um arquivo |
| Salvar um projeto só | `cops backup --project shop`, ou o botão nas configurações do projeto |
| Usar o navegador | **Settings** (configurações) e depois **Download a backup** (baixar um backup) |

### O que vai nele

| O que vai | Detalhes |
|---|---|
| Os projetos | Tudo o que está na pasta de cada um, [onde quer que ela esteja](projects.md#onde-fica-cada-coisa): servidores, tarefas, arquivos, modelos e módulos |
| O histórico e o [cofre](vault.md) | As senhas, as chaves SSH e os tokens que você guardou continuam criptografados |
| As configurações | Também as identidades dos servidores que você confirmou e o certificado do [painel web](../interfaces/web.md) |
| Os usuários, as chaves deles e a [auditoria](../server/audit.md) | As chaves continuam funcionando. O backup de um projeto só não tem esta parte |

**As chaves SSH de `~/.ssh` não vão no backup**, porque não ficam nos projetos. Se os seus servidores usam uma delas, tenha uma cópia em outro lugar, ou [guarde a chave no cofre](vault.md#guardar-o-que-você-já-tem). Sem ela, você pode não conseguir entrar nos servidores.

Mais duas coisas ficam de fora. Se um projeto tem um link para um arquivo que está fora dele, só o link é salvo, e não o arquivo. Os backups antigos que estiverem dentro de um projeto também não são salvos.

## Trazer de volta

```bash
cops restore capiops-2026-01-31-0900.tar.gz.age
```

O capiops pede a senha e coloca os projetos em `~/.local/share/capiops/projects`. Depois, você pode mover cada um para onde quiser e rodar `cops init` lá.

Para trazer um projeto só, acrescente `--project shop`. No navegador, use **Restore a backup** (restaurar um backup), na página dos projetos.

### Em um computador novo

Se o capiops ainda não foi usado ali, os usuários, as configurações e a senha mestra vêm também, e tudo fica como era. Se o computador novo for um servidor do capiops, ele mantém as configurações que já tem, como o endereço. Se os seus servidores usam uma chave de `~/.ssh`, coloque essa chave de volta também.

### Onde você já usa o capiops

Os projetos entram e passam a usar a senha mestra que você tem ali. Os seus usuários, as suas configurações e a sua auditoria não mudam.

**Um backup nunca substitui um projeto.** Se já existe um com o mesmo nome, nada é restaurado. Você pode trazer só outro projeto, com `--project`, ou abrir espaço para este:

- Se o projeto está em uma pasta que você escolheu, use `cops project delete shop`. Ele sai da lista, e os arquivos continuam onde estão.
- Se está em `~/.local/share/capiops/projects`, mude o nome da pasta dele ali.

Se algo der errado no meio do caminho, o capiops desfaz o que começou, e não sobra nada pela metade.

## A senha

Um backup abre com a **senha mestra que você tinha no dia em que ele foi feito**. Se você trocar a senha depois, os backups mais velhos continuam precisando da antiga. Se você ainda não tem uma senha mestra, o capiops pede para você escolher uma para o arquivo.

**Sem a senha, ninguém consegue abrir o backup, nem você.** Guarde a senha em um gerenciador de senhas, e não no mesmo lugar que o backup.

## Todo dia, sozinho

Um comando agendado não consegue responder perguntas, então ele lê a senha de [um arquivo que só você pode ler](projects.md#sem-digitar). Rode `crontab -e` e acrescente esta linha, que faz um backup todo dia às 3 da manhã:

```
0 3 * * * CAPIOPS_MASTER_PASSWORD_FILE=$HOME/.capiops-password $HOME/.local/bin/cops backup /mnt/disk/
```

Copie os backups também para outro computador, porque uma cópia no mesmo disco se perde se o disco estragar.

De vez em quando, teste se você consegue trazer um de volta. Para fazer isso sem mexer nos seus projetos, use `cops restore` com a variável `CAPIOPS_HOME` apontando para uma pasta vazia.

## De um servidor

Se você usa um [servidor do capiops](../server/server.md), os comandos são os mesmos: `cops backup` salva o arquivo no seu computador, e `cops restore` envia o arquivo para o servidor. Também dá para usar o navegador.

O que muda é a senha. Um servidor não tem senha mestra, então **você escolhe uma para cada backup**, com pelo menos 10 caracteres. Ela abre só aquele arquivo.

O que acontece com o cofre depende de onde você restaura o backup:

- **Em outro servidor do capiops,** ele fica protegido pela chave daquele servidor.
- **No seu computador,** se o capiops ainda não foi usado ali, a senha do backup vira a sua senha mestra.

Os servidores com [`access`](hosts.md#como-o-capiops-entra) funcionam na hora, porque a credencial deles vem com o cofre. O backup não tem a chave que abre o cofre do servidor do capiops, nem a chave SSH do próprio servidor.

## Sem o capiops

O backup é um arquivo `.tar.gz` comum, criptografado com o [age](https://age-encryption.org), que é um formato conhecido. Em uma emergência, você pode abrir sem o capiops: `age -d FILE | tar xz`.
