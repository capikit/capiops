// Who comes in and how: the sign-in, the passwords, the users, the keys and the company.
import type { Texts } from './index';

export const signin: Texts = {
	'Allow a terminal': ['Permitir um terminal', 'Permitir un terminal'],
	'Nobody waits with this code. It lasts 10 minutes: run `cops login` again.': [
		'Ninguém está esperando com este código. Ele dura 10 minutos: execute `cops login` de novo.',
		'Nadie está esperando con este código. Dura 10 minutos: ejecuta `cops login` otra vez.'
	],
	'Allowed. You can go back to the terminal.': [
		'Permitido. Você pode voltar ao terminal.',
		'Permitido. Puedes volver al terminal.'
	],
	'To take it back one day, delete its key in {settings}.': [
		'Para voltar atrás um dia, exclua a chave dele em {settings}.',
		'Si un día cambias de idea, elimina su clave en {settings}.'
	],
	'Refused. That terminal got nothing.': [
		'Recusado. Aquele terminal não recebeu nada.',
		'Rechazado. Ese terminal no recibió nada.'
	],
	'Is this the code in your terminal?': [
		'É este o código no seu terminal?',
		'¿Es este el código de tu terminal?'
	],
	Computer: ['Computador', 'Ordenador'],
	'It will do everything that {who} can do here. If you did not run {command} now, refuse it.': [
		'Ele vai poder fazer tudo o que {who} pode fazer aqui. Se você não executou {command} agora, recuse.',
		'Podrá hacer todo lo que {who} puede hacer aquí. Si no ejecutaste {command} ahora, recházalo.'
	],
	Allow: ['Permitir', 'Permitir'],
	'Allow an AI agent': ['Permitir um agente de IA', 'Permitir un agente de IA'],
	'This server does not know the agent. Take its login away in the agent, and connect again.': [
		'Este servidor não conhece o agente. Remova o login no agente e conecte de novo.',
		'Este servidor no conoce al agente. Quita el inicio de sesión en el agente y conéctalo otra vez.'
	],
	'The agent asked for the answer in an address that it did not say before, so it was refused.': [
		'O agente pediu a resposta em um endereço que não tinha informado antes, então foi recusado.',
		'El agente pidió la respuesta en una dirección que no había indicado antes, así que se rechazó.'
	],
	'The agent could not come in.': ['O agente não conseguiu entrar.', 'El agente no pudo entrar.'],
	'No agent waits here. It lasts 10 minutes: connect again in the agent.': [
		'Nenhum agente está esperando aqui. O pedido dura 10 minutos: conecte de novo no agente.',
		'Ningún agente está esperando aquí. La petición dura 10 minutos: conecta otra vez en el agente.'
	],
	'Allowed. You can go back to the agent.': [
		'Permitido. Você pode voltar ao agente.',
		'Permitido. Puedes volver al agente.'
	],
	'Refused. The agent got nothing.': [
		'Recusado. O agente não recebeu nada.',
		'Rechazado. El agente no recibió nada.'
	],
	'This is the name that it says. Nobody checked it.': [
		'Este é o nome que ele diz ter. Ninguém conferiu.',
		'Este es el nombre que dice tener. Nadie lo ha comprobado.'
	],
	'The answer goes to': ['A resposta vai para', 'La respuesta va a'],
	'{address}, a program in this computer.': [
		'{address}, um programa neste computador.',
		'{address}, un programa de este ordenador.'
	],
	'{address}, a site on the internet. Allow it only if you know this site.': [
		'{address}, um site na internet. Só permita se você conhece este site.',
		'{address}, un sitio de internet. Permítelo solo si conoces este sitio.'
	],
	'It will see everything that {who} can see here, and change nothing.': [
		'Ele vai ver tudo o que {who} pode ver aqui, e não vai mudar nada.',
		'Verá todo lo que {who} puede ver aquí, y no cambiará nada.'
	],
	'It will do what {who} can do here, up to running the tasks that exist. The admin of this server does not let agents do more.':
		[
			'Ele vai poder fazer o que {who} pode fazer aqui, até executar as tarefas que existem. O admin deste servidor não deixa os agentes fazerem mais do que isso.',
			'Podrá hacer lo que {who} puede hacer aquí, hasta ejecutar las tareas que existen. El admin de este servidor no deja que los agentes hagan más.'
		],
	'It will do everything that {who} can do here, also run commands on the hosts.': [
		'Ele vai poder fazer tudo o que {who} pode fazer aqui, e também executar comandos nos hosts.',
		'Podrá hacer todo lo que {who} puede hacer aquí, y también ejecutar comandos en los hosts.'
	],
	'If you did not connect an agent now, refuse it.': [
		'Se você não conectou um agente agora, recuse.',
		'Si no conectaste un agente ahora, recházalo.'
	],
	'Sign in': ['Entrar', 'Iniciar sesión'],
	'Register the administrator': ['Cadastrar o administrador', 'Registrar al administrador'],
	'This server is new, and you are the first one here. A code proves that the server is yours.': [
		'Este servidor é novo, e você é a primeira pessoa aqui. Um código prova que o servidor é seu.',
		'Este servidor es nuevo, y eres la primera persona aquí. Un código demuestra que el servidor es tuyo.'
	],
	'1. Get the code': ['1. Pegue o código', '1. Consigue el código'],
	'2. Who you are': ['2. Quem é você', '2. Quién eres'],
	'In a terminal of the server:': ['Em um terminal do servidor:', 'En un terminal del servidor:'],
	'Or, if capiops is in Docker:': [
		'Ou, se o capiops está no Docker:',
		'O, si capiops está en Docker:'
	],
	Code: ['Código', 'Código'],
	'Good for one hour, and only once': [
		'Vale por uma hora, e só uma vez',
		'Vale una hora, y una sola vez'
	],
	'Good only once': ['Vale só uma vez', 'Vale una sola vez'],
	'Register and come in': ['Cadastrar e entrar', 'Registrar y entrar'],
	'With your username and password of the company, or the ones that you have here.': [
		'Com o seu usuário e senha da empresa, ou os que você tem aqui.',
		'Con tu usuario y contraseña de la empresa, o los que tienes aquí.'
	],
	'Choose how, or type your username and password.': [
		'Escolha como, ou digite seu usuário e senha.',
		'Elige cómo, o escribe tu usuario y contraseña.'
	],
	'With your username, or your e-mail, and your password.': [
		'Com o seu usuário, ou o seu e-mail, e a sua senha.',
		'Con tu usuario, o tu correo, y tu contraseña.'
	],
	'Sign in with {company}': ['Entrar com {company}', 'Iniciar sesión con {company}'],
	'Sign in with a passkey': ['Entrar com uma passkey', 'Iniciar sesión con una passkey'],
	'Were you invited, or did you lose your password? An admin gives you a code.': [
		'Recebeu um convite ou perdeu a senha? Um admin dá um código a você.',
		'¿Te invitaron o perdiste la contraseña? Un admin te da un código.'
	],
	'I have a code': ['Tenho um código', 'Tengo un código'],
	'Now the code': ['Agora o código', 'Ahora el código'],
	'Open the app of codes in your phone, and type the one of capiops.': [
		'Abra o app de códigos no celular e digite o do capiops.',
		'Abre la app de códigos en el móvil y escribe el de capiops.'
	],
	'Without the phone, type one of your reserve codes': [
		'Sem o celular, digite um dos seus códigos de reserva',
		'Sin el móvil, escribe uno de tus códigos de reserva'
	],
	'Choose your password': ['Escolha sua senha', 'Elige tu contraseña'],
	'With the username and the code that an admin gave you. Only you will know the password.': [
		'Com o usuário e o código que um admin deu a você. Só você vai saber a senha.',
		'Con el usuario y el código que te dio un admin. Solo tú sabrás la contraseña.'
	],
	'Username or e-mail': ['Usuário ou e-mail', 'Usuario o correo'],
	'New password': ['Nova senha', 'Nueva contraseña'],
	'Save and come in': ['Salvar e entrar', 'Guardar y entrar'],
	'Back to sign in': ['Voltar para entrar', 'Volver a iniciar sesión'],
	'Are you the owner of this server? Then you get the code yourself.': [
		'Você é o dono deste servidor? Então pegue o código você mesmo.',
		'¿Eres el propietario de este servidor? Entonces consigue el código tú mismo.'
	],
	'This address is not safe': ['Este endereço não é seguro', 'Esta dirección no es segura'],
	'What you type here could be read on the way, so capiops does not take a password in it.': [
		'O que você digita aqui poderia ser lido no caminho, então o capiops não aceita senhas neste endereço.',
		'Lo que escribes aquí podría leerse por el camino, así que capiops no acepta contraseñas en esta dirección.'
	],
	'Open the same address with {https} at the beginning. If there is a proxy in front of capiops, it has to use https on both sides.':
		[
			'Abra o mesmo endereço com {https} no começo. Se há um proxy na frente do capiops, ele precisa usar https dos dois lados.',
			'Abre la misma dirección con {https} al principio. Si hay un proxy delante de capiops, tiene que usar https en los dos lados.'
		],
	'Open with https': ['Abrir com https', 'Abrir con https'],
	'Your company did not let you in, or you gave up there.': [
		'A sua empresa não deixou você entrar, ou você desistiu lá.',
		'Tu empresa no te dejó entrar, o lo cancelaste allí.'
	],
	'It did not work': ['Não deu certo', 'No funcionó'],
	'Nothing changed here.': ['Nada mudou aqui.', 'Aquí no cambió nada.'],
	'Coming back from your company…': ['Voltando da sua empresa…', 'Volviendo de tu empresa…'],
	'No answer from the server. Is it on, and are you on its network?': [
		'O servidor não respondeu. Ele está ligado, e você está na rede dele?',
		'El servidor no respondió. ¿Está encendido, y estás en su red?'
	],
	'The API answered {status}': ['A API respondeu {status}', 'La API respondió {status}'],
	'This needs the vault, which is closed. Ask an admin of all projects to open it.': [
		'Isto precisa do cofre, que está fechado. Peça a um admin de todos os projetos para abrir.',
		'Esto necesita la caja fuerte, que está cerrada. Pide a un admin de todos los proyectos que la abra.'
	],
	'The same password again': ['A mesma senha de novo', 'La misma contraseña otra vez'],
	'Change your password': ['Mudar sua senha', 'Cambiar tu contraseña'],
	'Your other browsers have to sign in again. The keys of your terminals and programs go on.': [
		'Seus outros navegadores vão precisar entrar de novo. As chaves dos seus terminais e programas continuam valendo.',
		'Tus otros navegadores tendrán que iniciar sesión otra vez. Las claves de tus terminales y programas siguen valiendo.'
	],
	'Your current password': ['Sua senha atual', 'Tu contraseña actual'],
	'Your password is another one now': ['Sua senha foi trocada', 'Tu contraseña se cambió'],
	'Change it': ['Mudar', 'Cambiar'],
	'Your password': ['Sua senha', 'Tu contraseña'],
	Passkeys: ['Passkeys', 'Passkeys'],
	'Sign in with your finger, your face or the PIN of your device. Your password goes on working.': [
		'Entre com o dedo, o rosto ou o PIN do seu aparelho. Sua senha continua funcionando.',
		'Inicia sesión con el dedo, la cara o el PIN de tu dispositivo. Tu contraseña sigue funcionando.'
	],
	'To sign in with your finger or your face, open capiops by a name, like my-home.duckdns.org. It does not work in an address of numbers.':
		[
			'Para entrar com o dedo ou o rosto, abra o capiops por um nome, como my-home.duckdns.org. Não funciona em um endereço de números.',
			'Para iniciar sesión con el dedo o la cara, abre capiops por un nombre, como my-home.duckdns.org. No funciona en una dirección de números.'
		],
	'This browser has no passkeys.': [
		'Este navegador não tem passkeys.',
		'Este navegador no tiene passkeys.'
	],
	'Add a passkey': ['Adicionar uma passkey', 'Añadir una passkey'],
	'You can sign in with this device now': [
		'Agora você pode entrar com este aparelho',
		'Ya puedes iniciar sesión con este dispositivo'
	],
	'For {domain}, last used {when}': [
		'Para {domain}, último uso {when}',
		'Para {domain}, último uso {when}'
	],
	'For {domain}, not used yet': ['Para {domain}, ainda sem uso', 'Para {domain}, todavía sin uso'],
	'Your password first. Then your browser asks where to keep the passkey: in this device, in your phone or in a security key.':
		[
			'Primeiro a sua senha. Depois o navegador pergunta onde guardar a passkey: neste aparelho, no celular ou em uma chave de segurança.',
			'Primero tu contraseña. Después el navegador pregunta dónde guardar la passkey: en este dispositivo, en el móvil o en una llave de seguridad.'
		],
	'To know later which one it is': ['Para saber depois qual é', 'Para saber después cuál es'],
	'It does not open this server anymore. Your device can still show it: delete it there too.': [
		'Ela não abre mais este servidor. Seu aparelho ainda pode mostrar a passkey: exclua lá também.',
		'Ya no abre este servidor. Tu dispositivo todavía puede mostrarla: elimínala allí también.'
	],
	'This device has a passkey of yours already.': [
		'Este aparelho já tem uma passkey sua.',
		'Este dispositivo ya tiene una passkey tuya.'
	],
	'Nothing was done: it was cancelled, or there was no passkey to use.': [
		'Nada foi feito: alguém cancelou, ou não havia passkey para usar.',
		'No se hizo nada: se canceló, o no había ninguna passkey que usar.'
	],
	'This device could not do it. Try another one, or use your password.': [
		'Este aparelho não conseguiu. Tente outro, ou use sua senha.',
		'Este dispositivo no pudo hacerlo. Prueba con otro, o usa tu contraseña.'
	],
	'Android phone': ['Celular Android', 'Móvil Android'],
	'Windows computer': ['Computador Windows', 'Ordenador Windows'],
	'Linux computer': ['Computador Linux', 'Ordenador Linux'],
	'My device': ['Meu aparelho', 'Mi dispositivo'],
	'Second step': ['Segunda etapa', 'Segundo paso'],
	'on|the second step': ['ativa', 'activo'],
	'After your password, a code of your phone.': [
		'Depois da senha, um código do seu celular.',
		'Después de la contraseña, un código de tu móvil.'
	],
	'You have 1 reserve code.': ['Você tem 1 código de reserva.', 'Tienes 1 código de reserva.'],
	'You have {n} reserve codes.': [
		'Você tem {n} códigos de reserva.',
		'Tienes {n} códigos de reserva.'
	],
	'After your password, also ask for a code of an app in your phone, like Google Authenticator, Aegis or Bitwarden.':
		[
			'Depois da senha, pedir também um código de um app no seu celular, como Google Authenticator, Aegis ou Bitwarden.',
			'Después de la contraseña, pedir también un código de una app de tu móvil, como Google Authenticator, Aegis o Bitwarden.'
		],
	'Turn on': ['Ativar', 'Activar'],
	'Turn off': ['Desativar', 'Desactivar'],
	'Turn on the second step': ['Ativar a segunda etapa', 'Activar el segundo paso'],
	'After your password, you also type a code that only your phone shows.': [
		'Depois da senha, você também digita um código que só o seu celular mostra.',
		'Después de la contraseña, también escribes un código que solo muestra tu móvil.'
	],
	'New reserve codes': ['Novos códigos de reserva', 'Nuevos códigos de reserva'],
	'The ones that you have now stop working.': [
		'Os que você tem agora param de funcionar.',
		'Los que tienes ahora dejan de funcionar.'
	],
	'Give me new codes': ['Gerar novos códigos', 'Generar nuevos códigos'],
	'Turn off the second step': ['Desativar a segunda etapa', 'Desactivar el segundo paso'],
	'Your password alone opens this server again.': [
		'Só a sua senha volta a abrir este servidor.',
		'Tu contraseña sola vuelve a abrir este servidor.'
	],
	'The second step is off': ['A segunda etapa foi desativada', 'El segundo paso está desactivado'],
	'Scan it with the app, and type the code that it shows.': [
		'Leia a imagem com o app e digite o código que ele mostra.',
		'Escanéalo con la app y escribe el código que muestra.'
	],
	'QR code for the app in your phone': [
		'Código QR para o app do seu celular',
		'Código QR para la app de tu móvil'
	],
	'Without a camera, type this in the app:': [
		'Sem câmera, digite isto no app:',
		'Sin cámara, escribe esto en la app:'
	],
	'The 6 numbers of now': ['Os 6 números de agora', 'Los 6 números de ahora'],
	'Keep your reserve codes': ['Guarde seus códigos de reserva', 'Guarda tus códigos de reserva'],
	'For the day without your phone: each one works once, in the place of the code of the app. Keep them out of the phone. They are shown only now.':
		[
			'Para o dia em que você estiver sem o celular: cada um funciona uma vez, no lugar do código do app. Guarde fora do celular. Eles só aparecem agora.',
			'Para el día en que no tengas el móvil: cada uno funciona una vez, en lugar del código de la app. Guárdalos fuera del móvil. Solo se muestran ahora.'
		],
	'Reserve codes of capiops, {host}': [
		'Códigos de reserva do capiops, {host}',
		'Códigos de reserva de capiops, {host}'
	],
	'Copy the codes': ['Copiar os códigos', 'Copiar los códigos'],
	'I kept them': ['Já guardei', 'Ya los guardé'],
	viewer: ['leitor', 'lector'],
	operator: ['operador', 'operador'],
	admin: ['admin', 'admin'],
	Role: ['Papel', 'Rol'],
	'of all projects': ['de todos os projetos', 'de todos los proyectos'],
	'of {project}': ['de {project}', 'de {project}'],
	'on all hosts': ['em todos os hosts', 'en todos los hosts'],
	'on {names}': ['em {names}', 'en {names}'],
	'all tasks': ['todas as tarefas', 'todas las tareas'],
	'only {names}': ['só {names}', 'solo {names}'],
	'only no task': ['nenhuma tarefa', 'ninguna tarea'],
	'looks after the vault': ['cuida do cofre', 'cuida de la caja fuerte'],
	'Delete {name}': ['Excluir {name}', 'Eliminar {name}'],
	'Remove {name}': ['Remover {name}', 'Quitar {name}'],
	'New user': ['Novo usuário', 'Nuevo usuario'],
	'Only an admin of all projects sees the users': [
		'Só um admin de todos os projetos vê os usuários',
		'Solo un admin de todos los proyectos ve los usuarios'
	],
	'Only you come in': ['Só você entra', 'Solo entras tú'],
	'Create a user for each person, with what they can do in each project. You give them a code, and they choose their own password.':
		[
			'Crie um usuário para cada pessoa, com o que ela pode fazer em cada projeto. Você dá um código, e ela escolhe a própria senha.',
			'Crea un usuario para cada persona, con lo que puede hacer en cada proyecto. Le das un código, y ella elige su propia contraseña.'
		],
	'What they can do': ['O que pode fazer', 'Qué puede hacer'],
	Company: ['Empresa', 'Empresa'],
	Invited: ['Com convite', 'Con invitación'],
	'No password': ['Sem senha', 'Sin contraseña'],
	Owner: ['Dono', 'Propietario'],
	'of this server, does everything': ['deste servidor, faz tudo', 'de este servidor, hace todo'],
	'Invite again': ['Convidar de novo', 'Invitar otra vez'],
	'Invite again: another code to choose a password': [
		'Convidar de novo: outro código para escolher uma senha',
		'Invitar otra vez: otro código para elegir una contraseña'
	],
	'What changes here is worth at once.': [
		'O que você muda aqui vale na hora.',
		'Lo que cambias aquí vale en el momento.'
	],
	'You get a code for them, shown only once.': [
		'Você recebe um código para a pessoa, que só aparece uma vez.',
		'Recibes un código para la persona, que solo se muestra una vez.'
	],
	'Sees the hosts, the tasks and what has run, with the outputs.': [
		'Vê os hosts, as tarefas e o que foi executado, com as saídas.',
		'Ve los hosts, las tareas y lo que se ejecutó, con las salidas.'
	],
	'Also runs the tasks that exist: all, or only the ones that you choose, on the hosts that you choose.':
		[
			'Também executa as tarefas que existem: todas, ou só as que você escolher, nos hosts que você escolher.',
			'También ejecuta las tareas que existen: todas, o solo las que elijas, en los hosts que elijas.'
		],
	'Does everything there: commands, files and the vault. Their tasks can also run commands on the server itself, so give it only to who you trust with all of it.':
		[
			'Faz tudo ali: comandos, arquivos e o cofre. As tarefas dessa pessoa também podem executar comandos no próprio servidor, então dê este papel só a quem você confia tudo isso.',
			'Hace todo ahí: comandos, archivos y la caja fuerte. Sus tareas también pueden ejecutar comandos en el propio servidor, así que da este rol solo a quien le confíes todo eso.'
		],
	'Does everything, like you: also creates projects and users, and makes backups.': [
		'Faz tudo, como você: também cria projetos e usuários, e faz backups.',
		'Hace todo, como tú: también crea proyectos y usuarios, y hace copias de seguridad.'
	],
	'Where they can run': ['Onde pode executar', 'Dónde puede ejecutar'],
	'Choose where they can run: a host, a group or all.': [
		'Escolha onde a pessoa pode executar: um host, um grupo ou todos.',
		'Elige dónde puede ejecutar: un host, un grupo o todos.'
	],
	'Tasks they can run': ['Tarefas que pode executar', 'Tareas que puede ejecutar'],
	'Can look after the vault': ['Pode cuidar do cofre', 'Puede cuidar de la caja fuerte'],
	'Creates and replaces credentials, and never sees a value.': [
		'Cria e substitui credenciais, e nunca vê um valor.',
		'Crea y reemplaza credenciales, y nunca ve un valor.'
	],
	'Another project': ['Outro projeto', 'Otro proyecto'],
	'Invite {name} again?': ['Convidar {name} de novo?', '¿Invitar a {name} otra vez?'],
	'Make a new code': ['Gerar novo código', 'Generar otro código'],
	'For who lost the password. The current password stops working at once, with all their keys and browsers, and they choose another with the new code.':
		[
			'Para quem perdeu a senha. A senha atual para de funcionar na hora, com todas as chaves e navegadores da pessoa, e ela escolhe outra com o novo código.',
			'Para quien perdió la contraseña. La contraseña actual deja de funcionar en el momento, con todas las claves y navegadores de la persona, y ella elige otra con el nuevo código.'
		],
	'They get another code to choose a password. The code before stops working.': [
		'A pessoa recebe outro código para escolher uma senha. O código anterior para de funcionar.',
		'La persona recibe otro código para elegir una contraseña. El código anterior deja de funcionar.'
	],
	'Their password and their keys stop working at once. What they ran stays in the executions.': [
		'A senha e as chaves da pessoa param de funcionar na hora. O que ela executou continua nas execuções.',
		'La contraseña y las claves de la persona dejan de funcionar en el momento. Lo que ejecutó sigue en las ejecuciones.'
	],
	'Invitation of {name}': ['Convite de {name}', 'Invitación de {name}'],
	'Send this to them, in a private way. They open the address, choose “I have a code”, and choose a password that only they know. It is shown only now.':
		[
			'Envie isto à pessoa, de um jeito privado. Ela abre o endereço, escolhe “Tenho um código” e cria uma senha que só ela sabe. Isto só aparece agora.',
			'Envía esto a la persona, de forma privada. Ella abre la dirección, elige “Tengo un código” y crea una contraseña que solo ella sabe. Solo se muestra ahora.'
		],
	'Open the address, choose "I have a code", and choose your password.': [
		'Abra o endereço, escolha "Tenho um código" e crie sua senha.',
		'Abre la dirección, elige "Tengo un código" y crea tu contraseña.'
	],
	'The code works only once, until {when}.': [
		'O código funciona só uma vez, até {when}.',
		'El código funciona una sola vez, hasta {when}.'
	],
	'This address only opens on the server itself. For another device, change the listen address in Settings, and send the address of the network.':
		[
			'Este endereço só abre no próprio servidor. Para outro aparelho, mude o endereço de escuta em Configurações e envie o endereço da rede.',
			'Esta dirección solo se abre en el propio servidor. Para otro dispositivo, cambia la dirección de escucha en Configuración y envía la dirección de la red.'
		],
	'Copy the invitation': ['Copiar o convite', 'Copiar la invitación'],
	'Your keys': ['Suas chaves', 'Tus claves'],
	'For your terminals, your AI agents, and programs that use the API, like capiflow.': [
		'Para seus terminais, seus agentes de IA e programas que usam a API, como o capiflow.',
		'Para tus terminales, tus agentes de IA y programas que usan la API, como capiflow.'
	],
	'New key': ['Nova chave', 'Nueva clave'],
	'AI agent': ['Agente de IA', 'Agente de IA'],
	'read-only': ['só leitura', 'solo lectura'],
	'Read-only': ['Só leitura', 'Solo lectura'],
	'Starts with {prefix}, last used {when}': [
		'Começa com {prefix}, último uso {when}',
		'Empieza por {prefix}, último uso {when}'
	],
	'Starts with {prefix}, not used yet': [
		'Começa com {prefix}, ainda sem uso',
		'Empieza por {prefix}, todavía sin uso'
	],
	'It opens the API as you, from a program or another device.': [
		'Ela abre a API como você, em um programa ou em outro aparelho.',
		'Abre la API como tú, desde un programa u otro dispositivo.'
	],
	'It sees everything that you see, and changes nothing.': [
		'Ela vê tudo o que você vê, e não muda nada.',
		'Ve todo lo que tú ves, y no cambia nada.'
	],
	'It does everything that you do. Treat it like a password.': [
		'Ela faz tudo o que você faz. Cuide dela como de uma senha.',
		'Hace todo lo que tú haces. Trátala como una contraseña.'
	],
	'Key {name}': ['Chave {name}', 'Clave {name}'],
	'It is shown only now. Keep it where the program reads it.': [
		'Ela só aparece agora. Guarde onde o programa vai ler.',
		'Solo se muestra ahora. Guárdala donde el programa la lea.'
	],
	'Copy the key': ['Copiar a chave', 'Copiar la clave'],
	'What uses this key stops working at once.': [
		'O que usa esta chave para de funcionar na hora.',
		'Lo que usa esta clave deja de funcionar en el momento.'
	],
	'Login of your company': ['Login da sua empresa', 'Inicio de sesión de tu empresa'],
	'the company': ['a empresa', 'la empresa'],
	'You can also sign in with {company}.': [
		'Você também pode entrar com {company}.',
		'También puedes iniciar sesión con {company}.'
	],
	'Connect your account of {company}, and sign in with one button.': [
		'Conecte sua conta de {company} e entre com um botão.',
		'Conecta tu cuenta de {company} e inicia sesión con un botón.'
	],
	Connect: ['Conectar', 'Conectar'],
	Disconnect: ['Desconectar', 'Desconectar'],
	Disconnected: ['Desconectado', 'Desconectado'],
	'Connect your account of {company}': [
		'Conectar sua conta de {company}',
		'Conectar tu cuenta de {company}'
	],
	'First your password here. Then the page of the company opens, for you to sign in there.': [
		'Primeiro a sua senha daqui. Depois a página da empresa abre, para você entrar lá.',
		'Primero tu contraseña de aquí. Después se abre la página de la empresa, para que inicies sesión allí.'
	],
	'Your password here': ['Sua senha daqui', 'Tu contraseña de aquí'],
	'Disconnect your company?': ['Desconectar sua empresa?', '¿Desconectar tu empresa?'],
	'You go on signing in here with your password.': [
		'Você continua entrando aqui com a sua senha.',
		'Sigues iniciando sesión aquí con tu contraseña.'
	],
	'Login of a company': ['Login de uma empresa', 'Inicio de sesión de una empresa'],
	'OpenID Connect': ['OpenID Connect', 'OpenID Connect'],
	'For Keycloak, Entra ID, Authentik and others. People sign in with one button.': [
		'Para Keycloak, Entra ID, Authentik e outros. As pessoas entram com um botão.',
		'Para Keycloak, Entra ID, Authentik y otros. Las personas inician sesión con un botón.'
	],
	'Name of the company': ['Nome da empresa', 'Nombre de la empresa'],
	'The button says: Sign in with this.': [
		'O botão diz: Entrar com este nome.',
		'El botón dice: Iniciar sesión con este nombre.'
	],
	'My company': ['Minha empresa', 'Mi empresa'],
	'Address of the provider': ['Endereço do provedor', 'Dirección del proveedor'],
	'They call it issuer.': ['Lá o nome é issuer.', 'Allí se llama issuer.'],
	'Client ID': ['ID do cliente', 'ID del cliente'],
	'Directory (LDAP)': ['Diretório (LDAP)', 'Directorio (LDAP)'],
	'For Active Directory, OpenLDAP and others. People type their name and password of the company.':
		[
			'Para Active Directory, OpenLDAP e outros. As pessoas digitam o nome e a senha da empresa.',
			'Para Active Directory, OpenLDAP y otros. Las personas escriben su nombre y contraseña de la empresa.'
		],
	'Address of the directory': ['Endereço do diretório', 'Dirección del directorio'],
	'Where the people are': ['Onde as pessoas estão', 'Dónde están las personas'],
	'They call it base DN.': ['Lá o nome é base DN.', 'Allí se llama base DN.'],
	'Account that can search': ['Conta que pode pesquisar', 'Cuenta que puede buscar'],
	'It only reads.': ['Ela só lê.', 'Solo lee.'],
	'Where the groups come': ['Onde vêm os grupos', 'Dónde vienen los grupos'],
	'The name of the claim. Empty is groups.': [
		'O nome do claim. Vazio é groups.',
		'El nombre del claim. Vacío es groups.'
	],
	'Attribute with the name that they type': [
		'Atributo com o nome que a pessoa digita',
		'Atributo con el nombre que escribe la persona'
	],
	'Empty is uid. In Active Directory it is sAMAccountName.': [
		'Vazio é uid. No Active Directory é sAMAccountName.',
		'Vacío es uid. En Active Directory es sAMAccountName.'
	],
	'{company}, at {address}': ['{company}, em {address}', '{company}, en {address}'],
	'Set up': ['Configurar', 'Configurar'],
	'What each group can do': ['O que cada grupo pode fazer', 'Qué puede hacer cada grupo'],
	'No groups. Anybody of the company comes in, and can do nothing until you say so in Users.': [
		'Sem grupos. Qualquer pessoa da empresa entra, e não pode fazer nada até você dizer o que ela pode em Usuários.',
		'Sin grupos. Cualquier persona de la empresa entra, y no puede hacer nada hasta que lo digas en Usuarios.'
	],
	'Choose groups': ['Escolher grupos', 'Elegir grupos'],
	'The groups are the ones of the company. Who is in none of them does not come in. Of two about the same project, the first counts. What changes here counts at once.':
		[
			'Os grupos são os da empresa. Quem não está em nenhum deles não entra. Se dois falam do mesmo projeto, vale o primeiro. O que você muda aqui vale na hora.',
			'Los grupos son los de la empresa. Quien no está en ninguno no entra. Si dos hablan del mismo proyecto, vale el primero. Lo que cambias aquí vale en el momento.'
		],
	'In a directory, a group that makes somebody an admin or gives the vault needs its whole name, like {example}.':
		[
			'Em um diretório, um grupo que torna alguém admin ou dá o cofre precisa do nome inteiro, como {example}.',
			'En un directorio, un grupo que hace admin a alguien o da la caja fuerte necesita el nombre entero, como {example}.'
		],
	'The keys of a person who does not sign in with the company for 7 days stop working until they do.':
		[
			'As chaves de quem fica 7 dias sem entrar com a empresa param de funcionar até a pessoa entrar de novo.',
			'Las claves de quien pasa 7 días sin iniciar sesión con la empresa dejan de funcionar hasta que vuelva a hacerlo.'
		],
	'If you change it to another one, who got their user from the one before is out at once.': [
		'Se você trocar por outro, quem ganhou o usuário pelo anterior sai na hora.',
		'Si lo cambias por otro, quien obtuvo su usuario con el anterior queda fuera en el momento.'
	],
	'Create a client for capiops in the provider. It asks for the address to come back to:': [
		'Crie um cliente para o capiops no provedor. Ele pede o endereço de volta:',
		'Crea un cliente para capiops en el proveedor. Te pide la dirección de vuelta:'
	],
	'Secret of the client': ['Segredo do cliente', 'Secreto del cliente'],
	'Password of this account': ['Senha desta conta', 'Contraseña de esta cuenta'],
	'Certificate of the company': ['Certificado da empresa', 'Certificado de la empresa'],
	'Only if the company signs its own certificates. Empty trusts the same ones as this server.': [
		'Só se a empresa assina os próprios certificados. Vazio confia nos mesmos que este servidor.',
		'Solo si la empresa firma sus propios certificados. Vacío confía en los mismos que este servidor.'
	],
	'New group': ['Novo grupo', 'Nuevo grupo'],
	Group: ['Grupo', 'Grupo'],
	'Remove this group': ['Remover este grupo', 'Quitar este grupo'],
	'This is changed in a terminal:': [
		'Isto se muda em um terminal:',
		'Esto se cambia en un terminal:'
	],
	'Another group': ['Outro grupo', 'Otro grupo'],
	'Try and save': ['Testar e salvar', 'Probar y guardar'],
	'Nobody comes in this way anymore, and who got their user from it is out at once. To let one of them in again, invite them in Users.':
		[
			'Ninguém mais entra por aqui, e quem ganhou o usuário por este login sai na hora. Para deixar alguém entrar de novo, mande um convite em Usuários.',
			'Nadie más entra por aquí, y quien obtuvo su usuario con este inicio de sesión queda fuera en el momento. Para dejar entrar a alguien otra vez, envíale una invitación en Usuarios.'
		],
	'Full name': ['Nome completo', 'Nombre completo'],
	Username: ['Nome de usuário', 'Nombre de usuario'],
	'E-mail (optional)': ['E-mail (opcional)', 'Correo (opcional)'],
	'How you show up on the screens': [
		'Como você aparece nas telas',
		'Cómo apareces en las pantallas'
	],
	'How they show up on the screens': [
		'Como a pessoa aparece nas telas',
		'Cómo aparece la persona en las pantallas'
	],
	'To sign in. Only lowercase letters, numbers and _, and it does not change later': [
		'Para entrar. Só letras minúsculas, números e _, e não muda depois',
		'Para iniciar sesión. Solo letras minúsculas, números y _, y no cambia después'
	],
	'You can sign in with it, instead of the username': [
		'Você pode entrar com ele, no lugar do nome de usuário',
		'Puedes iniciar sesión con él, en lugar del nombre de usuario'
	],
	'They can sign in with it, instead of the username': [
		'A pessoa pode entrar com ele, no lugar do nome de usuário',
		'La persona puede iniciar sesión con él, en lugar del nombre de usuario'
	],
	'Edit your data': ['Editar seus dados', 'Editar tus datos'],
	'Your data was saved': ['Seus dados foram salvos', 'Tus datos se guardaron'],
	'Username: {name}': ['Usuário: {name}', 'Usuario: {name}'],
	'E-mail: {email}': ['E-mail: {email}', 'Correo: {email}']
};
