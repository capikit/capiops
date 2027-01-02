// The hosts, the vault, the editor of files and what is known of each execution.
import type { Texts } from './index';

export const hosts: Texts = {
	schedule: ['agendamento', 'programación'],
	schedules: ['agendamentos', 'programaciones'],
	module: ['módulo', 'módulo'],
	modules: ['módulos', 'módulos'],
	file: ['arquivo', 'archivo'],
	files: ['arquivos', 'archivos'],
	group: ['grupo', 'grupo'],
	groups: ['grupos', 'grupos'],
	execution: ['execução', 'ejecución'],
	executions: ['execuções', 'ejecuciones'],
	mistake: ['erro', 'error'],
	mistakes: ['erros', 'errores'],
	warning: ['aviso', 'aviso'],
	warnings: ['avisos', 'avisos'],
	Host: ['Host', 'Host'],
	'Edit hosts': ['Editar os hosts', 'Editar los hosts'],
	'Run on {group}': ['Executar em {group}', 'Ejecutar en {group}'],
	'Run on all': ['Executar em todos', 'Ejecutar en todos'],
	'No hosts yet': ['Nenhum host ainda', 'Aún no hay hosts'],
	'A host is a machine that capiops reaches by SSH. Nothing is installed on it.': [
		'Um host é uma máquina que o capiops acessa por SSH. Nada é instalado nela.',
		'Un host es una máquina a la que capiops llega por SSH. No se instala nada en ella.'
	],
	'Who is an admin of this project can add them.': [
		'Quem é admin deste projeto pode adicionar.',
		'Quien es admin de este proyecto puede añadirlos.'
	],
	'Write hosts.yaml': ['Escrever o hosts.yaml', 'Escribir hosts.yaml'],
	'Name, address or system': ['Nome, endereço ou sistema', 'Nombre, dirección o sistema'],
	'Run on these': ['Executar nestes', 'Ejecutar en estos'],
	'Edit hosts.yaml': ['Editar hosts.yaml', 'Editar hosts.yaml'],
	'Without a group': ['Sem grupo', 'Sin grupo'],
	'Search hosts': ['Buscar hosts', 'Buscar hosts'],
	Groups: ['Grupos', 'Grupos'],
	'No host like this': ['Nenhum host assim', 'Ningún host así'],
	'No connection': ['Sem conexão', 'Sin conexión'],
	'Open terminal': ['Abrir terminal', 'Abrir terminal'],
	'on {name}': ['em {name}', 'en {name}'],
	'Last 12': ['Últimas 12', 'Últimas 12'],
	System: ['Sistema', 'Sistema'],
	Memory: ['Memória', 'Memoria'],
	Disk: ['Disco', 'Disco'],
	'Not read yet': ['Ainda não lido', 'Aún sin leer'],
	'{failed} of the last {executions} failed': [
		'{failed} de {executions} com falha',
		'{failed} de {executions} con fallo'
	],
	'No executions': ['Nenhuma execução', 'Ninguna ejecución'],
	'Never reached': ['Nunca acessado', 'Nunca se llegó a él'],
	'Failed: {why}': ['Falhou: {why}', 'Falló: {why}'],
	Working: ['Funcionando', 'Funcionando'],
	Kernel: ['Kernel', 'Kernel'],
	Processor: ['Processador', 'Procesador'],
	Connection: ['Conexão', 'Conexión'],
	Credential: ['Credencial', 'Credencial'],
	'Gets in with {name}, of the vault': [
		'Entra com {name}, do cofre',
		'Se entra con {name}, de la caja fuerte'
	],
	'Last run': ['Última execução', 'Última ejecución'],
	'{free} free of {all}': ['{free} livres de {all}', '{free} libres de {all}'],
	'{use}% full': ['{use}% cheio', '{use}% lleno'],
	'It is known, and it is still the same': [
		'É conhecida, e continua a mesma',
		'Es conocida, y sigue siendo la misma'
	],
	'{name} is trusted now': ['Agora {name} é de confiança', 'Ahora {name} es de confianza'],
	'Worked {ago}': ['Funcionou {ago}', 'Funcionó {ago}'],
	'There is no host called {name}': [
		'Não existe um host chamado {name}',
		'No existe un host llamado {name}'
	],
	'It can have another name now, or it left the project.': [
		'Ele pode ter outro nome agora, ou saiu do projeto.',
		'Puede tener otro nombre ahora, o salió del proyecto.'
	],
	'See all hosts': ['Ver todos os hosts', 'Ver todos los hosts'],
	'How it is': ['Como está', 'Cómo está'],
	'What ran here': ['O que rodou aqui', 'Qué se ejecutó'],
	'Tasks for it': ['Tarefas', 'Tareas'],
	'Nothing has run here yet. The first task or command also reads the system, the memory and the disk.':
		[
			'Nada rodou aqui ainda. A primeira tarefa ou comando também lê o sistema, a memória e o disco.',
			'Aún no se ejecutó nada aquí. La primera tarea o comando también lee el sistema, la memoria y el disco.'
		],
	'Run {task} on {host}': ['Executar {task} em {host}', 'Ejecutar {task} en {host}'],
	'No task says that it runs here.': [
		'Nenhuma tarefa diz que roda aqui.',
		'Ninguna tarea dice que se ejecuta aquí.'
	],
	'Written in': ['Escrito em', 'Escrito en'],
	'Asking the host': ['Perguntando ao host', 'Preguntando al host'],
	'See its identity': ['Ver a identidade', 'Ver su identidad'],
	'Read {ago}. Each execution reads it again.': [
		'Lido {ago}. Cada execução lê de novo.',
		'Leído {ago}. Cada ejecución lo lee de nuevo.'
	],
	'The identity of {name}': ['A identidade de {name}', 'La identidad de {name}'],
	'The host answered, but did not take this password for the user {user}. The name or the password is wrong, or the host only takes keys.':
		[
			'O host respondeu, mas não aceitou esta senha para o usuário {user}. O nome ou a senha está errado, ou o host só aceita chaves.',
			'El host respondió, pero no aceptó esta contraseña para el usuario {user}. El nombre o la contraseña están mal, o el host solo acepta claves.'
		],
	'The host answered, but does not have this key yet for the user {user}.': [
		'O host respondeu, mas ainda não tem esta chave para o usuário {user}.',
		'El host respondió, pero aún no tiene esta clave para el usuario {user}.'
	],
	'It got in, but could not run as root.': [
		'Entrou, mas não conseguiu executar como root.',
		'Entró, pero no pudo ejecutar como root.'
	],
	'It did not work.': ['Não funcionou.', 'No funcionó.'],
	'There is already a host with this name.': [
		'Já existe um host com este nome.',
		'Ya existe un host con este nombre.'
	],
	'The vault is closed.': ['O cofre está fechado.', 'La caja fuerte está cerrada.'],
	'How to reach it': ['Como chegar nele', 'Cómo llegar a él'],
	'Is it yours?': ['É seu?', '¿Es tuyo?'],
	'Test|the last step to add a host': ['Teste', 'Prueba'],
	Test: ['Testar', 'Probar'],
	'Test again': ['Testar de novo', 'Probar de nuevo'],
	'A machine that the server reaches. Nothing is installed on it.': [
		'Uma máquina que o servidor acessa. Nada é instalado nela.',
		'Una máquina a la que llega el servidor. No se instala nada en ella.'
	],
	'Only an admin of this project adds hosts': [
		'Só um admin deste projeto adiciona hosts',
		'Solo un admin de este proyecto añade hosts'
	],
	'See the hosts': ['Ver os hosts', 'Ver los hosts'],
	Done: ['Pronto', 'Listo'],
	'How you call it here.': ['Como você chama ele aqui.', 'Cómo lo llamas aquí.'],
	'Letters, numbers, - and _': ['Letras, números, - e _', 'Letras, números, - y _'],
	'SSH port': ['Porta SSH', 'Puerto SSH'],
	'A number': ['Um número', 'Un número'],
	'User on the host': ['Usuário no host', 'Usuario en el host'],
	'It comes from the credential. Change it if this host has another.': [
		'Vem da credencial. Mude se este host tem outro.',
		'Viene de la credencial. Cámbialo si este host tiene otro.'
	],
	'Who capiops gets in as.': [
		'O usuário com que o capiops entra.',
		'El usuario con el que entra capiops.'
	],
	'Groups (optional)': ['Grupos (opcional)', 'Grupos (opcional)'],
	'Separated by spaces. A task can run on a whole group.': [
		'Separados por espaços. Uma tarefa pode rodar em um grupo inteiro.',
		'Separados por espacios. Una tarea puede ejecutarse en un grupo entero.'
	],
	'Password of sudo (optional)': ['Senha do sudo (opcional)', 'Contraseña de sudo (opcional)'],
	'Only if sudo asks {user} for one. It goes to the vault.': [
		'Só se o sudo pede uma para {user}. Ela vai para o cofre.',
		'Solo si sudo le pide una a {user}. Va a la caja fuerte.'
	],
	'Only if sudo asks the user for one. It goes to the vault.': [
		'Só se o sudo pede uma para o usuário. Ela vai para o cofre.',
		'Solo si sudo le pide una al usuario. Va a la caja fuerte.'
	],
	'Groups and password of sudo': ['Grupos e senha do sudo', 'Grupos y contraseña de sudo'],
	'Looking for it': ['Procurando', 'Buscando'],
	'Add it anyway': ['Adicionar mesmo assim', 'Añadir de todos modos'],
	'Yes, it is mine': ['Sim, é meu', 'Sí, es mío'],
	'It works, and {name} was added': [
		'Funciona, e {name} foi adicionado',
		'Funciona, y {name} fue añadido'
	],
	'Capiops got in as {user}, with {access}. The host says:': [
		'O capiops entrou como {user}, com {access}. O host diz:',
		'Capiops entró como {user}, con {access}. El host dice:'
	],
	'Capiops got in as {user}. The host says:': [
		'O capiops entrou como {user}. O host diz:',
		'Capiops entró como {user}. El host dice:'
	],
	'The host was added. It is protected, so nothing ran there yet: run a command, and another person approves it.':
		[
			'O host foi adicionado. Ele é protegido, então nada rodou lá ainda: execute um comando, e outra pessoa aprova.',
			'El host fue añadido. Está protegido, así que aún no se ejecutó nada allí: ejecuta un comando, y otra persona lo aprueba.'
		],
	'The host was added. It did not answer yet: test it when it is on.': [
		'O host foi adicionado. Ele ainda não respondeu: teste quando estiver ligado.',
		'El host fue añadido. Aún no respondió: pruébalo cuando esté encendido.'
	],
	'Let the new key into the host': [
		'Libere a chave nova no host',
		'Autoriza la clave nueva en el host'
	],
	'You do this once in each host.': [
		'Você faz isto uma vez em cada host.',
		'Esto se hace una vez en cada host.'
	],
	'Running a first command on {name}': [
		'Executando um primeiro comando em {name}',
		'Ejecutando un primer comando en {name}'
	],
	'Getting into {address}': ['Entrando em {address}', 'Entrando en {address}'],
	'Ask an admin of the server to let capiops in. They find its key in Settings, and put it in {file} of {user}, on the host.':
		[
			'Peça a um admin do servidor para liberar o capiops. A chave está em Configurações, e vai em {file} de {user}, no host.',
			'Pide a un admin del servidor que autorice a capiops. La clave está en Configuración, y va en {file} de {user}, en el host.'
		],
	'The host was not added yet.': [
		'O host ainda não foi adicionado.',
		'El host aún no fue añadido.'
	],
	'See the host': ['Ver o host', 'Ver el host'],
	'Add another': ['Adicionar outro', 'Añadir otro'],
	'Edit the host': ['Editar o host', 'Editar el host'],
	'Type the password again': ['Digitar a senha de novo', 'Escribir de nuevo la contraseña'],
	'The host was not added, and what you typed will be lost.': [
		'O host não foi adicionado, e o que você digitou vai se perder.',
		'El host no fue añadido, y lo que escribiste se perderá.'
	],
	'Open a terminal on the host as {user}, the way you always do.': [
		'Abra um terminal no host como {user}, do jeito que você sempre faz.',
		'Abre un terminal en el host como {user}, como lo haces siempre.'
	],
	'Open a terminal on each host as {user}, the way you always do.': [
		'Abra um terminal em cada host como {user}, do jeito que você sempre faz.',
		'Abre un terminal en cada host como {user}, como lo haces siempre.'
	],
	'Open a terminal on the host as the user that gets in, the way you always do.': [
		'Abra um terminal no host com o usuário que entra, do jeito que você sempre faz.',
		'Abre un terminal en el host con el usuario que entra, como lo haces siempre.'
	],
	'Open a terminal on each host as the user that gets in, the way you always do.': [
		'Abra um terminal em cada host com o usuário que entra, do jeito que você sempre faz.',
		'Abre un terminal en cada host con el usuario que entra, como lo haces siempre.'
	],
	'Paste this there, and press Enter:': [
		'Cole isto lá, e aperte Enter:',
		'Pega esto allí, y pulsa Enter:'
	],
	'Come back here and press {button}.': [
		'Volte aqui e aperte {button}.',
		'Vuelve aquí y pulsa {button}.'
	],
	'This server has another identity than the one that was known. It can have been installed again, or somebody can be in the middle. Nothing was sent to it.':
		[
			'Este servidor tem uma identidade diferente da que era conhecida. Ele pode ter sido instalado de novo, ou alguém pode estar no meio do caminho. Nada foi enviado para ele.',
			'Este servidor tiene una identidad distinta de la que era conocida. Puede que se haya instalado de nuevo, o que haya alguien en medio. No se le envió nada.'
		],
	'If you installed it again, forget the old identity in the terminal of the capiops server, and try once more:':
		[
			'Se você instalou de novo, apague a identidade antiga no terminal do servidor do capiops, e tente outra vez:',
			'Si lo instalaste de nuevo, borra la identidad antigua en el terminal del servidor de capiops, e inténtalo otra vez:'
		],
	'Is this your server?': ['Este servidor é seu?', '¿Este servidor es tuyo?'],
	'It is the first time that the capiops server talks to {name}. Every server has a number of its own, like a fingerprint. If you confirm it, capiops warns you when another one answers in its place.':
		[
			'É a primeira vez que o servidor do capiops fala com {name}. Todo servidor tem um número só dele, como uma impressão digital. Se você confirmar, o capiops avisa quando outro responder no lugar dele.',
			'Es la primera vez que el servidor de capiops habla con {name}. Cada servidor tiene un número propio, como una huella digital. Si lo confirmas, capiops te avisa cuando otro responda en su lugar.'
		],
	'How do I check it?': ['Como eu confiro?', '¿Cómo lo compruebo?'],
	'In your house or on a rented server that you have just created, it is common to only confirm. To be sure, open the console of the server in the page of who rents it, and see if this shows the same one:':
		[
			'Na sua casa, ou em um servidor alugado que você acabou de criar, é comum só confirmar. Para ter certeza, abra o console do servidor na página de quem aluga, e veja se isto mostra o mesmo número:',
			'En tu casa, o en un servidor alquilado que acabas de crear, es común solo confirmar. Para estar seguro, abre la consola del servidor en la página de quien lo alquila, y mira si esto muestra el mismo número:'
		],
	'gets in as {user}': ['entra como {user}', 'entra como {user}'],
	'the one of this project': ['a deste projeto', 'la de este proyecto'],
	"The server's own key": ['A chave do próprio servidor', 'La clave del propio servidor'],
	'Every project of this server can use it': [
		'Todo projeto deste servidor pode usar',
		'Todos los proyectos de este servidor pueden usarla'
	],
	'This one expired on {day}': ['Esta venceu em {day}', 'Esta caducó el {day}'],
	'This one expires on {day}': ['Esta vence em {day}', 'Esta caduca el {day}'],
	'How does capiops get in?': ['Como o capiops entra?', '¿Cómo entra capiops?'],
	'A credential is an SSH key, or a user and a password. You save it once, in the vault, and use it in as many hosts as you want.':
		[
			'Uma credencial é uma chave SSH, ou um usuário e uma senha. Você salva uma vez, no cofre, e usa em quantos hosts quiser.',
			'Una credencial es una clave SSH, o un usuario y una contraseña. La guardas una vez, en la caja fuerte, y la usas en todos los hosts que quieras.'
		],
	'Create the first credential': ['Criar a primeira credencial', 'Crear la primera credencial'],
	'Or, without saving anything:': ['Ou, sem salvar nada:', 'O, sin guardar nada:'],
	'Search credentials': ['Buscar credenciais', 'Buscar credenciales'],
	'New credential': ['Nova credencial', 'Nueva credencial'],
	'The file of the hosts changed. Edit it in Hosts.': [
		'O arquivo dos hosts mudou. Edite em Hosts.',
		'El archivo de los hosts cambió. Edítalo en Hosts.'
	],
	'The hosts of this project get in with {name}': [
		'O capiops entra nos hosts deste projeto com {name}',
		'Capiops entra en los hosts de este proyecto con {name}'
	],
	'Use it for all hosts': ['Usar em todos os hosts', 'Usar en todos los hosts'],
	'Use {name} for all the hosts?': [
		'Usar {name} em todos os hosts?',
		'¿Usar {name} en todos los hosts?'
	],
	'Use it for all': ['Usar em todos', 'Usar en todos'],
	'Every host of this project that does not have its own credential, key or password gets in with it, and the next ones too. Check before that it is good for the ones that you have already.':
		[
			'O capiops entra com ela em todo host deste projeto que não tem credencial, chave ou senha própria, e nos próximos também. Confira antes se ela serve para os que você já tem.',
			'Capiops entra con ella en todos los hosts de este proyecto que no tienen credencial, clave o contraseña propia, y también en los próximos. Comprueba antes que sirve para los que ya tienes.'
		],
	'All hosts': ['Todos os hosts', 'Todos los hosts'],
	'The server of capiops': ['O servidor do capiops', 'El servidor de capiops'],
	'here, without SSH': ['aqui, sem SSH', 'aquí, sin SSH'],
	'group, {hosts}': ['grupo, {hosts}', 'grupo, {hosts}'],
	'in all hosts': ['em todos os hosts', 'en todos los hosts'],
	'in {group}': ['em {group}', 'en {group}'],
	'Search hosts and groups': ['Buscar hosts e grupos', 'Buscar hosts y grupos'],
	'No host like this.': ['Nenhum host assim.', 'Ningún host así.'],
	'No hosts here.': ['Nenhum host aqui.', 'No hay hosts aquí.'],
	'The connection with capiops was lost.': [
		'A conexão com o capiops caiu.',
		'Se perdió la conexión con capiops.'
	],
	'Closing this window ends what runs in it. Ctrl+Shift+V pastes.': [
		'Fechar esta janela encerra o que roda nela. Ctrl+Shift+V cola.',
		'Cerrar esta ventana termina lo que se ejecuta en ella. Ctrl+Shift+V pega.'
	],
	'Open again': ['Abrir de novo', 'Abrir de nuevo'],
	'It was closed.': ['Foi fechado.', 'Se cerró.'],
	'It could not connect, or the connection fell: the reason is above.': [
		'Não conseguiu conectar, ou a conexão caiu: o motivo está acima.',
		'No pudo conectar, o se cayó la conexión: el motivo está arriba.'
	],
	'You left the host.': ['Você saiu do host.', 'Saliste del host.'],
	'Only an admin, or who looks after the vault, comes in here': [
		'Só entra aqui um admin, ou quem cuida do cofre',
		'Aquí solo entra un admin, o quien cuida la caja fuerte'
	],
	'Nothing is saved in this project yet': [
		'Nada foi salvo neste projeto ainda',
		'Aún no hay nada guardado en este proyecto'
	],
	'Save the SSH key that gets into your hosts, or a password that a task needs. The files of the project have only its name.':
		[
			'Salve a chave SSH que entra nos seus hosts, ou uma senha de que uma tarefa precisa. Nos arquivos do projeto fica só o nome.',
			'Guarda la clave SSH que entra en tus hosts, o una contraseña que necesita una tarea. En los archivos del proyecto solo queda su nombre.'
		],
	'Save the first one': ['Salvar o primeiro', 'Guardar el primero'],
	'Search the vault': ['Buscar no cofre', 'Buscar en la caja fuerte'],
	'Show only': ['Mostrar só', 'Mostrar solo'],
	'What is saved': ['O que está salvo', 'Lo que está guardado'],
	Kind: ['Tipo', 'Tipo'],
	'Where it is used': ['Onde é usado', 'Dónde se usa'],
	'Good until': ['Vale até', 'Vale hasta'],
	'No end': ['Não vence', 'No caduca'],
	'Nothing like this': ['Nada assim', 'Nada así'],
	'SSH key': ['Chave SSH', 'Clave SSH'],
	'To get into the hosts, without a password': [
		'Para entrar nos hosts, sem senha',
		'Para entrar en los hosts, sin contraseña'
	],
	Login: ['Login', 'Login'],
	'A user and a password, for a host or a program': [
		'Um usuário e uma senha, de um host ou de um programa',
		'Un usuario y una contraseña, de un host o de un programa'
	],
	'The key of an API': ['A chave de uma API', 'La clave de una API'],
	Text: ['Texto', 'Texto'],
	'One secret, like the password of a database, or a whole file': [
		'Um segredo só, como a senha de um banco de dados, ou um arquivo inteiro',
		'Un solo secreto, como la contraseña de una base de datos, o un archivo entero'
	],
	Certificate: ['Certificado', 'Certificado'],
	'For HTTPS, together with its private key': [
		'Para HTTPS, junto com a chave privada dele',
		'Para HTTPS, junto con su clave privada'
	],
	Fields: ['Campos', 'Campos'],
	'Several secrets under one name': [
		'Vários segredos com um nome só',
		'Varios secretos con un solo nombre'
	],
	'Password of the key': ['Senha da chave', 'Contraseña de la clave'],
	'Chain of certificates': ['Cadeia de certificados', 'Cadena de certificados'],
	'Private key': ['Chave privada', 'Clave privada'],
	'Public key': ['Chave pública', 'Clave pública'],
	Value: ['Valor', 'Valor'],
	Fingerprint: ['Impressão digital', 'Huella digital'],
	'All the hosts that choose nothing else': [
		'Todos os hosts que não escolhem outra coisa',
		'Todos los hosts que no eligen otra cosa'
	],
	'The variables of all the hosts': [
		'As variáveis de todos os hosts',
		'Las variables de todos los hosts'
	],
	'The file of the hosts': ['O arquivo dos hosts', 'El archivo de los hosts'],
	Module: ['Módulo', 'Módulo'],
	File: ['Arquivo', 'Archivo'],
	'Group of hosts': ['Grupo de hosts', 'Grupo de hosts'],
	'In the file of the hosts': ['No arquivo dos hosts', 'En el archivo de los hosts'],
	'Not used': ['Não usado', 'Sin usar'],
	'Ended on {day}': ['Venceu em {day}', 'Caducó el {day}'],
	'Until {day}': ['Até {day}', 'Hasta el {day}'],
	'Ends in {days}': ['Vence em {days}', 'Caduca en {days}'],
	'Ends today': ['Vence hoje', 'Caduca hoy'],
	'{when} by {who}': ['{when} por {who}', '{when} por {who}'],
	Replace: ['Substituir', 'Reemplazar'],
	'Copy: {name}': ['Copiar: {name}', 'Copiar: {name}'],
	'The vault has nothing called {name}': [
		'O cofre não tem nada chamado {name}',
		'La caja fuerte no tiene nada llamado {name}'
	],
	'It can have been deleted.': ['Pode ter sido excluído.', 'Puede que se haya eliminado.'],
	'See the vault': ['Ver o cofre', 'Ver la caja fuerte'],
	'What is known': ['O que se sabe', 'Lo que se sabe'],
	'It has no end': ['Não vence', 'No caduca'],
	Created: ['Criado', 'Creado'],
	'Last change': ['Última mudança', 'Último cambio'],
	'Not yet': ['Ainda não', 'Aún no'],
	'{hosts}, as the one of all hosts': [
		'{hosts}, como a de todos os hosts',
		'{hosts}, como la de todos los hosts'
	],
	'Nothing uses it yet.': ['Nada usa ainda.', 'Aún no lo usa nada.'],
	'Let it into a host': ['Liberar em um host', 'Autorizarla en un host'],
	'How to use it': ['Como usar', 'Cómo usarlo'],
	'To get into a host, choose it in “Add a host”, or write in hosts.yaml:': [
		'Para entrar em um host, escolha em “Adicionar um host”, ou escreva no hosts.yaml:',
		'Para entrar en un host, elígelo en “Añadir un host”, o escribe en hosts.yaml:'
	],
	'In a task, write this where the value goes:': [
		'Em uma tarefa, escreva isto no lugar do valor:',
		'En una tarea, escribe esto en el lugar del valor:'
	],
	'The tasks and this key': ['As tarefas e esta chave', 'Las tareas y esta clave'],
	'The tasks can read the private key.': [
		'As tarefas podem ler a chave privada.',
		'Las tareas pueden leer la clave privada.'
	],
	'Who writes a task can copy it.': [
		'Quem escreve uma tarefa pode copiar a chave.',
		'Quien escribe una tarea puede copiarla.'
	],
	'No task can read the private key.': [
		'Nenhuma tarefa pode ler a chave privada.',
		'Ninguna tarea puede leer la clave privada.'
	],
	'It only gets into the hosts, and most keys should stay like this.': [
		'Ela só entra nos hosts, e a maioria das chaves deve ficar assim.',
		'Solo entra en los hosts, y la mayoría de las claves debe quedarse así.'
	],
	'Close it to the tasks': ['Fechar para as tarefas', 'Cerrarla a las tareas'],
	'Let tasks read it': ['Deixar as tarefas lerem', 'Dejar que la lean'],
	'Replaced {name}': ['Substituído: {name}', 'Reemplazado: {name}'],
	'{name} gets into hosts': ['{name} entra em hosts', '{name} entra en hosts'],
	'Make another key': ['Criar outra chave', 'Crear otra clave'],
	'Replace anyway': ['Substituir assim mesmo', 'Reemplazar igual'],
	'Capiops will be locked out of these until they have the new key:': [
		'O capiops não vai conseguir entrar nestes até eles terem a chave nova:',
		'Capiops no podrá entrar en estos hasta que tengan la clave nueva:'
	],
	'The safe way: make another key with another name, put it on the hosts, and then change them to it.':
		[
			'O jeito seguro: crie outra chave com outro nome, coloque nos hosts, e depois mude os hosts para ela.',
			'La forma segura: crea otra clave con otro nombre, ponla en los hosts, y después cámbialos a ella.'
		],
	'{name} is in use': ['{name} está em uso', '{name} está en uso'],
	'Without it, these stop working:': [
		'Sem ele, estes param de funcionar:',
		'Sin él, estos dejan de funcionar:'
	],
	'Delete {name} for good?': ['Excluir {name} para sempre?', '¿Eliminar {name} para siempre?'],
	'Still in use: {where}.': ['Ainda em uso: {where}.', 'Todavía en uso: {where}.'],
	'Nothing in this project uses it.': ['Nada neste projeto usa.', 'Nada en este proyecto lo usa.'],
	'It cannot come back, and nobody can read what it has.': [
		'Não dá para recuperar, e ninguém consegue ler o que ele tem.',
		'No se puede recuperar, y nadie puede leer lo que tiene.'
	],
	'Close this key to the tasks?': [
		'Fechar esta chave para as tarefas?',
		'¿Cerrar esta clave a las tareas?'
	],
	'Let the tasks read this key?': [
		'Deixar as tarefas lerem esta chave?',
		'¿Dejar que las tareas lean esta clave?'
	],
	'Close it': ['Fechar', 'Cerrarla'],
	'Let them read it': ['Deixar ler', 'Dejar que la lean'],
	'The tasks that read the private key stop working. The hosts go on as they are.': [
		'As tarefas que leem a chave privada param de funcionar. Os hosts continuam como estão.',
		'Las tareas que leen la clave privada dejan de funcionar. Los hosts siguen como están.'
	],
	'Who can change a task of this project will be able to copy the private key, and get into the hosts without capiops. Only do it if a task really needs the key.':
		[
			'Quem pode mudar uma tarefa deste projeto vai poder copiar a chave privada, e entrar nos hosts sem o capiops. Só faça isto se uma tarefa precisa mesmo da chave.',
			'Quien puede cambiar una tarea de este proyecto podrá copiar la clave privada, y entrar en los hosts sin capiops. Hazlo solo si una tarea necesita de verdad la clave.'
		],
	'There is already one with this name in the vault.': [
		'Já existe um com este nome no cofre.',
		'Ya existe uno con este nombre en la caja fuerte.'
	],
	'Two fields have the same name.': [
		'Dois campos têm o mesmo nome.',
		'Dos campos tienen el mismo nombre.'
	],
	'Leave at least one field.': ['Deixe pelo menos um campo.', 'Deja al menos un campo.'],
	'Nothing was filled in yet.': ['Nada foi preenchido ainda.', 'Aún no se ha rellenado nada.'],
	'{name} is saved': ['{name} está salvo', '{name} está guardado'],
	'Replace {name}': ['Substituir {name}', 'Reemplazar {name}'],
	'New: {kind}': ['Novo: {kind}', 'Nuevo: {kind}'],
	'What do you want to save?': ['O que você quer salvar?', '¿Qué quieres guardar?'],
	'One thing is left: let the key into the hosts.': [
		'Falta uma coisa: liberar a chave nos hosts.',
		'Falta una cosa: autorizar la clave en los hosts.'
	],
	'If the key is not on the hosts yet, let it in.': [
		'Se a chave ainda não está nos hosts, libere.',
		'Si la clave aún no está en los hosts, autorízala.'
	],
	'What gets into the host. It stays in the vault.': [
		'O que entra no host. Fica no cofre.',
		'Lo que entra en el host. Se queda en la caja fuerte.'
	],
	'Once saved, nobody sees it again, not even you.': [
		'Depois de salvar, ninguém vê de novo, nem você.',
		'Una vez guardado, nadie lo vuelve a ver, ni siquiera tú.'
	],
	'What uses it takes the new one from now on.': [
		'O que usa passa a usar o novo a partir de agora.',
		'Lo que lo usa toma el nuevo desde ahora.'
	],
	'What uses it takes the new one from now on. What you leave empty stays as it is.': [
		'O que usa passa a usar o novo a partir de agora. O que você deixar vazio fica como está.',
		'Lo que lo usa toma el nuevo desde ahora. Lo que dejes vacío se queda como está.'
	],
	'Make a new one': ['Criar uma nova', 'Crear una nueva'],
	'Paste one that I have': ['Colar uma que eu tenho', 'Pegar una que tengo'],
	'This is only the public part, that can be shown. You find it again in the page of the key.': [
		'Esta é só a parte pública, que pode ser mostrada. Você acha ela de novo na página da chave.',
		'Esta es solo la parte pública, que se puede mostrar. La encuentras de nuevo en la página de la clave.'
	],
	'The current key stops working at once. Put the new one on the host that uses it, or capiops does not get in.':
		[
			'A chave atual para de funcionar na hora. Coloque a nova no host que usa ela, ou o capiops não entra.',
			'La clave actual deja de funcionar al momento. Pon la nueva en el host que la usa, o capiops no entra.'
		],
	'The current key stops working at once. Put the new one on the {n} hosts that use it, or capiops does not get in.':
		[
			'A chave atual para de funcionar na hora. Coloque a nova nos {n} hosts que usam ela, ou o capiops não entra.',
			'La clave actual deja de funcionar al momento. Pon la nueva en los {n} hosts que la usan, o capiops no entra.'
		],
	'The key': ['A chave', 'La clave'],
	'Capiops makes the key and keeps the private part. You get the public one, to put on the hosts.':
		[
			'O capiops cria a chave e guarda a parte privada. Você recebe a pública, para colocar nos hosts.',
			'Capiops crea la clave y guarda la parte privada. Tú recibes la pública, para ponerla en los hosts.'
		],
	'The fields': ['Os campos', 'Los campos'],
	'Name of the field {n}': ['Nome do campo {n}', 'Nombre del campo {n}'],
	name: ['nome', 'nombre'],
	'Value of {name}': ['Valor de {name}', 'Valor de {name}'],
	'Value of the field {n}': ['Valor do campo {n}', 'Valor del campo {n}'],
	'stays as it is': ['fica como está', 'se queda como está'],
	value: ['valor', 'valor'],
	'Take out the field {n}': ['Remover o campo {n}', 'Quitar el campo {n}'],
	'Another field': ['Outro campo', 'Otro campo'],
	'Only if the key asks for one.': ['Só se a chave pede uma.', 'Solo si la clave pide una.'],
	'Only if who gave you the certificate sent this too.': [
		'Só se quem deu o certificado mandou isto também.',
		'Solo si quien te dio el certificado envió esto también.'
	],
	'It is only one line': ['É uma linha só', 'Es una sola línea'],
	'It has several lines, or is a file': [
		'Tem várias linhas, ou é um arquivo',
		'Tiene varias líneas, o es un archivo'
	],
	'{field} (optional)': ['{field} (opcional)', '{field} (opcional)'],
	'Who gets in with it, like root. A host can have another.': [
		'Quem entra com ela, como root. Um host pode ter outro.',
		'Quién entra con ella, como root. Un host puede tener otro.'
	],
	'As it is written on the host, or in the program.': [
		'Como está escrito no host, ou no programa.',
		'Como está escrito en el host, o en el programa.'
	],
	'Make a strong one for me': ['Criar uma forte para mim', 'Crear una segura para mí'],
	'Nobody sees it, not even you. A task uses it by its name.': [
		'Ninguém vê, nem você. Uma tarefa usa pelo nome.',
		'Nadie la ve, ni siquiera tú. Una tarea la usa por su nombre.'
	],
	'What it is for (optional)': ['Para que serve (opcional)', 'Para qué sirve (opcional)'],
	'What it is for': ['Para que serve', 'Para qué sirve'],
	'Last day that it is good (optional)': [
		'Último dia em que vale (opcional)',
		'Último día en que vale (opcional)'
	],
	'Last day that it is good': ['Último dia em que vale', 'Último día en que vale'],
	'The vault warns you 30 days before.': [
		'O cofre avisa você 30 dias antes.',
		'La caja fuerte te avisa 30 días antes.'
	],
	Description: ['Descrição', 'Descripción'],
	'Description and last day': ['Descrição e último dia', 'Descripción y último día'],
	'Make the key': ['Criar a chave', 'Crear la clave'],
	'None of this is secret.': ['Nada disto é secreto.', 'Nada de esto es secreto.'],
	'The hosts that do not say another user get in as this one.': [
		'O capiops entra com este usuário nos hosts que não dizem outro.',
		'Capiops entra con este usuario en los hosts que no indican otro.'
	],
	'Empty, it has no end. The vault warns you 30 days before.': [
		'Vazio, não vence. O cofre avisa você 30 dias antes.',
		'Vacío, no caduca. La caja fuerte te avisa 30 días antes.'
	],
	'This file is too big for the vault, that takes up to 512 KB.': [
		'Este arquivo é grande demais para o cofre, que aceita até 512 KB.',
		'Este archivo es demasiado grande para la caja fuerte, que acepta hasta 512 KB.'
	],
	'Choose a file': ['Escolher um arquivo', 'Elegir un archivo'],
	'This is not the password above. Copy it, save it, and paste it here.': [
		'Esta não é a senha acima. Copie, guarde, e cole aqui.',
		'Esta no es la contraseña de arriba. Cópiala, guárdala, y pégala aquí.'
	],
	'It closes the passwords of your servers, in all projects. Nobody can recover it, not even capiops, so save it in a password manager or on paper, in a safe place.':
		[
			'Ela protege as senhas dos seus servidores, em todos os projetos. Ninguém consegue recuperar, nem o capiops, então guarde em um gerenciador de senhas ou no papel, em um lugar seguro.',
			'Protege las contraseñas de tus servidores, en todos los proyectos. Nadie puede recuperarla, ni siquiera capiops, así que guárdala en un gestor de contraseñas o en papel, en un lugar seguro.'
		],
	'Your master password': ['Sua senha mestra', 'Tu contraseña maestra'],
	'A strong one, made now for you': [
		'Uma senha forte, criada agora para você',
		'Una segura, creada ahora para ti'
	],
	'Copy the password': ['Copiar a senha', 'Copiar la contraseña'],
	'Type or paste it here, after you saved it': [
		'Digite ou cole aqui, depois de guardar',
		'Escríbela o pégala aquí, después de guardarla'
	],
	'I saved it, continue': ['Já guardei, continuar', 'Ya la guardé, continuar'],
	'Use the one made for me': ['Usar a que foi criada', 'Usar la creada para mí'],
	'Choose my own': ['Escolher a minha', 'Elegir la mía'],
	'It is the last time: from now on, this server opens it alone.': [
		'É a última vez: a partir de agora, este servidor abre sozinho.',
		'Es la última vez: desde ahora, este servidor la abre solo.'
	],
	'Open|the button that opens the vault': ['Abrir', 'Abrir'],
	'There is no file {name}.': ['Não existe o arquivo {name}.', 'No existe el archivo {name}.'],
	'What you had not saved is here again.': [
		'O que você não tinha salvado está aqui de novo.',
		'Lo que no habías guardado está aquí de nuevo.'
	],
	'Somebody already saved the same text': [
		'Alguém já salvou o mesmo texto',
		'Alguien ya guardó el mismo texto'
	],
	'Your text was changed for the saved one': [
		'Seu texto foi trocado pelo que estava salvo',
		'Tu texto se cambió por el guardado'
	],
	Undo: ['Desfazer', 'Deshacer'],
	'Save this text': ['Salvar este texto', 'Guardar este texto'],
	'Saved, but it does not run yet: {why}': [
		'Salvo, mas ainda não roda: {why}',
		'Guardado, pero aún no se ejecuta: {why}'
	],
	'Somebody else saved this file while you were writing': [
		'Outra pessoa salvou este arquivo enquanto você escrevia',
		'Otra persona guardó este archivo mientras escribías'
	],
	'Your text is below, as you left it. In red is what the saved file has in its place. Choose in each part, then save.':
		[
			'Seu texto está abaixo, como você deixou. Em vermelho está o que o arquivo salvo tem no lugar. Escolha em cada parte, depois salve.',
			'Tu texto está abajo, como lo dejaste. En rojo está lo que el archivo guardado tiene en su lugar. Elige en cada parte, y después guarda.'
		],
	'Use all of the saved one': ['Usar todo o salvo', 'Usar todo lo guardado'],
	'Keep mine': ['Manter o meu', 'Mantener lo mío'],
	'Use the saved one': ['Usar o salvo', 'Usar lo guardado'],
	'Only to read': ['Só para ler', 'Solo para leer'],
	'Not saved': ['Não salvo', 'Sin guardar'],
	'Comment or uncomment the selected lines': [
		'Comentar ou descomentar as linhas selecionadas',
		'Comentar o descomentar las líneas seleccionadas'
	],
	'Comment lines': ['Comentar linhas', 'Comentar líneas'],
	Problems: ['Problemas', 'Problemas'],
	'Your changes to {name} will be lost.': [
		'Suas mudanças em {name} vão se perder.',
		'Tus cambios en {name} se perderán.'
	],
	'{many} in the files': ['{many} nos arquivos', '{many} en los archivos'],
	'{file}, line {line}': ['{file}, linha {line}', '{file}, línea {line}'],
	'{file}, line {line}, a warning': [
		'{file}, linha {line}, um aviso',
		'{file}, línea {line}, un aviso'
	],
	Program: ['Programa', 'Programa'],
	Data: ['Dados', 'Datos'],
	'{file} (no file yet: all are the defaults)': [
		'{file} (sem arquivo ainda: tudo está no padrão)',
		'{file} (aún sin archivo: todo está por defecto)'
	],
	'SSH key, for the hosts': ['Chave SSH, para os hosts', 'Clave SSH, para los hosts'],
	'Project {name}': ['Projeto {name}', 'Proyecto {name}'],
	'Where things are, in the server': [
		'Onde ficam as coisas, no servidor',
		'Dónde están las cosas, en el servidor'
	],
	'No command failed.': ['Nenhum comando falhou.', 'Ningún comando falló.'],
	'No command in the history.': ['Nenhum comando no histórico.', 'Ningún comando en el historial.'],
	'No execution of {task} failed.': [
		'Nenhuma execução de {task} falhou.',
		'Ninguna ejecución de {task} falló.'
	],
	'No execution of {task} in the history.': [
		'Nenhuma execução de {task} no histórico.',
		'Ninguna ejecución de {task} en el historial.'
	],
	'No execution failed.': ['Nenhuma execução falhou.', 'Ninguna ejecución falló.'],
	'No execution like this.': ['Nenhuma execução assim.', 'Ninguna ejecución así.'],
	'{name}, in the vault, is not good anymore': [
		'{name}, no cofre, não vale mais',
		'{name}, en la caja fuerte, ya no vale'
	],
	'{name}, in the vault, is about to end': [
		'{name}, no cofre, está perto de vencer',
		'{name}, en la caja fuerte, está por vencer'
	],
	'With a problem': ['Com problema', 'Con problemas'],
	'Name, description or user': ['Nome, descrição ou usuário', 'Nombre, descripción o usuario'],
	'All|tasks': ['Todas', 'Todas'],
	'All kinds': ['Todos os tipos', 'Todos los tipos'],
	'Name, username or e-mail': ['Nome, usuário ou e-mail', 'Nombre, usuario o correo'],
	'Search users': ['Buscar usuários', 'Buscar usuarios'],
	'No user like this': ['Nenhum usuário assim', 'Ningún usuario así'],
	'Name, task or host': ['Nome, tarefa ou host', 'Nombre, tarea o host'],
	'Search schedules': ['Buscar agendamentos', 'Buscar programaciones'],
	'No schedule like this': ['Nenhum agendamento assim', 'Ninguna programación así'],
	'Search projects': ['Buscar projetos', 'Buscar proyectos'],
	'No project like this': ['Nenhum projeto assim', 'Ningún proyecto así']
};
