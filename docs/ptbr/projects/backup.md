# Backup

Todos os seus projetos vão em um arquivo cifrado, e voltam neste computador ou em outro.

## Fazer um

```bash
cops backup
```

Ele pede a senha mestra (em [um servidor](#de-um-servidor), uma que você escolhe) e deixa um arquivo como `capiops-2026-01-31-0900.tar.gz.age` na pasta em que você está. Para colocar em outro lugar, diga a pasta ou o nome: `cops backup /mnt/disk/`. No navegador, fica em **Settings** (configurações), **Download a backup** (baixar um backup).

Só um projeto? `cops backup --project shop`, ou o botão nas configurações do projeto.

Cada backup é aberto e lido até o fim antes de o capiops dizer que está pronto. Enquanto isso, as execuções podem continuar.

| Ele tem | Ele não tem |
|---|---|
| Tudo o que está na pasta de cada projeto, [onde quer que ela esteja](projects.md#onde-fica-cada-coisa): servidores, tarefas, arquivos, modelos e módulos | As suas chaves SSH e o `~/.ssh`, que não ficam nos projetos |
| O histórico e as senhas guardadas | Aquilo para onde um link dentro de um projeto aponta: só o link vai |
| As configurações, as identidades dos servidores que você confirmou, e o certificado do [painel web](../interfaces/web.md) | Backups antigos que estejam dentro de um projeto |
| Os usuários e as chaves deles, que continuam funcionando. Não vão no backup de um projeto só | |
| A [auditoria](../server/audit.md). Não vai no backup de um projeto só | |

## Trazer de volta

```bash
cops restore capiops-2026-01-31-0900.tar.gz.age
```

No navegador, é **Restore a backup** (restaurar um backup), na página dos projetos. Use `--project shop` para trazer só um.

**Ele nunca escreve por cima de um projeto.** Se já existe um com o mesmo nome, nada é restaurado: antes, mude o nome da pasta do antigo, ou traga só outro. Se algo der errado no meio do caminho, nada fica para trás. As configurações que um servidor novo já tem, como o endereço dele, ficam. Os projetos voltam para `~/.local/share/capiops/projects`: mova cada um para onde quiser, e rode `cops init` lá.

- **Em um computador onde o capiops ainda não foi usado,** os usuários, as configurações e a senha mestra vêm também. Fica tudo como era. Coloque a sua chave SSH de volta também.
- **Onde ele já foi usado,** os projetos entram com a senha mestra que você usa ali. Os usuários e as configurações continuam sendo os que você tem. A auditoria também.

## A senha

- Um backup é aberto com a **senha mestra que você tinha naquele dia**. Se você trocar depois, os backups mais antigos continuam precisando da antiga.
- Se você ainda não tem senha mestra, ele pede para você escolher uma para o arquivo.
- Sem a senha, ninguém abre o backup, nem você. Guarde em um gerenciador de senhas, **e não ao lado do backup**.

## Todo dia, sozinho

Um agendamento não consegue responder perguntas, então ele lê a senha de [um arquivo](projects.md#sem-digitar). Uma linha para o `crontab -e`:

```
0 3 * * * CAPIOPS_MASTER_PASSWORD_FILE=$HOME/.capiops-password $HOME/.local/bin/cops backup /mnt/disk/
```

Copie os backups para outro computador: uma cópia no mesmo disco se perde junto com ele. E teste trazer um de volta de vez em quando, com `CAPIOPS_HOME` em uma pasta vazia.

## De um servidor

Com o [servidor do capiops](../server/server.md) em uso, valem os mesmos comandos: `cops backup` deixa o arquivo no seu computador, e `cops restore` envia o arquivo para lá. O navegador também faz isso.

Um servidor não tem senha mestra, então **você escolhe uma para cada backup**, com pelo menos 10 caracteres. Ela abre aquele arquivo, e mais nada. Em outro servidor do capiops, as senhas passam a ficar com a chave dele. No seu computador, se o capiops ainda não foi usado ali, ela vira a sua senha mestra.

A chave do servidor e a chave SSH dele não estão no backup.

## Sem o capiops

O arquivo é um `.tar.gz` comum dentro de um [age](https://age-encryption.org), um formato conhecido. Em uma emergência, `age -d FILE | tar xz` abre o arquivo.
