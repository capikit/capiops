// Tasks, executions, schedules and approvals.
import type { Texts } from './index';

export const execution: Texts = {
	'What shall we run?': ['O que vamos executar?', '¿Qué vamos a ejecutar?'],
	'Command or task': ['Comando ou tarefa', 'Comando o tarea'],
	'Write a command, or choose a task': [
		'Escreva um comando ou escolha uma tarefa',
		'Escribe un comando o elige una tarea'
	],
	'On {name}': ['Em {name}', 'En {name}'],
	'On all {n} hosts': ['Em todos os {n} hosts', 'En los {n} hosts'],
	'Choose the hosts…': ['Escolher os hosts…', 'Elegir los hosts…'],
	'Needs attention': ['Precisa de atenção', 'Necesita atención'],
	'Needs you': ['Precisa de você', 'Te necesita'],
	'{name} waits for approval': ['{name} espera aprovação', '{name} espera aprobación'],
	'Everything is well, and nothing waits for you.': [
		'Está tudo bem, e nada espera por você.',
		'Todo está bien y nada te espera.'
	],
	'The last time of each task': ['Última vez de cada tarefa', 'Última vez de cada tarea'],
	'Not lately': ['Não recentemente', 'No recientemente'],
	'It is not for here': ['Não se aplica', 'No se aplica'],
	State: ['Estado', 'Estado'],
	Why: ['Por quê', 'Por qué'],
	Variables: ['Variáveis', 'Variables'],
	required: ['obrigatório', 'obligatorio'],
	you: ['você', 'tú'],
	'just now': ['agora', 'ahora mismo'],
	'{hosts} and {n} more': ['{hosts} e mais {n}', '{hosts} y {n} más'],
	'{n} of {hosts}': ['{n} de {hosts}', '{n} de {hosts}'],
	'As root, with sudo.': ['Como root, com sudo.', 'Como root, con sudo.'],
	', as root': [', como root', ', como root'],
	result: ['resultado', 'resultado'],
	results: ['resultados', 'resultados'],
	'the schedule {name}': ['agendamento {name}', 'programación {name}'],
	'an AI agent': ['um agente de IA', 'un agente de IA'],
	'{name}, with an AI agent': ['{name}, com um agente de IA', '{name}, con un agente de IA'],
	'the owner, with an AI agent': [
		'o dono, com um agente de IA',
		'el propietario, con un agente de IA'
	],
	'already right': ['já estava certo', 'ya estaba bien'],
	'already right|several': ['já estavam certos', 'ya estaban bien'],
	'changed|several': ['mudaram', 'cambiaron'],
	'would change': ['mudaria', 'cambiaría'],
	'would change|several': ['mudariam', 'cambiarían'],
	ran: ['executou', 'se ejecutó'],
	'would run': ['executaria', 'se ejecutaría'],
	'would run|several': ['executariam', 'se ejecutarían'],
	skipped: ['pulou', 'omitido'],
	failed: ['falhou', 'falló'],
	'failed|several': ['falharam', 'fallaron'],
	stopped: ['parou', 'se detuvo'],
	'stopped|several': ['pararam', 'se detuvieron'],
	'not run': ['não executou', 'no se ejecutó'],
	'not run|several': ['não executaram', 'no se ejecutaron'],
	'did not run': ['não executou', 'no se ejecutó'],
	'stopped without notice': ['parou sem aviso', 'se detuvo sin aviso'],
	'stopped halfway': ['parou no meio', 'se detuvo a medias'],
	'failed at step {n}': ['falhou no passo {n}', 'falló en el paso {n}'],
	'stopped at step {n}': ['parou no passo {n}', 'se detuvo en el paso {n}'],
	'step {n} of {all}': ['passo {n} de {all}', 'paso {n} de {all}'],
	'Did not run': ['Não executou', 'No se ejecutó'],
	'Failed on {n} of {hosts}': ['Falhou em {n} de {hosts}', 'Falló en {n} de {hosts}'],
	'Ready to apply': ['Pronto para aplicar', 'Listo para aplicar'],
	'Nothing to change': ['Nada a mudar', 'Nada que cambiar'],
	'check only': ['só simulação', 'solo simulación'],
	'check only, nothing was changed': [
		'só simulação, nada mudou',
		'solo simulación, no cambió nada'
	],
	Took: ['Duração', 'Duración'],
	Today: ['Hoje', 'Hoy'],
	Yesterday: ['Ontem', 'Ayer'],
	Result: ['Resultado', 'Resultado'],
	'Any result': ['Qualquer resultado', 'Cualquier resultado'],
	'Changed something': ['Mudou algo', 'Cambió algo'],
	Command: ['Comando', 'Comando'],
	Commands: ['Comandos', 'Comandos'],
	'All tasks': ['Todas as tarefas', 'Todas las tareas'],
	'Nothing has run yet': ['Nada foi executado ainda', 'Aún no se ha ejecutado nada'],
	'Start with a command that only looks: it also reads the system, the memory and the disk of each host.':
		[
			'Comece com um comando que só olha: ele também lê o sistema, a memória e o disco de cada host.',
			'Empieza con un comando que solo mira: también lee el sistema, la memoria y el disco de cada host.'
		],
	'What runs on the hosts of this project stays here, with what each one answered.': [
		'O que é executado nos hosts deste projeto fica aqui, com a resposta de cada um.',
		'Lo que se ejecuta en los hosts de este proyecto queda aquí, con la respuesta de cada uno.'
	],
	'Try with {command}': ['Testar com {command}', 'Probar con {command}'],
	'Add a host first': ['Adicionar um host antes', 'Añadir un host antes'],
	'Name, host or number': ['Nome, host ou número', 'Nombre, host o número'],
	'Search executions': ['Buscar execuções', 'Buscar ejecuciones'],
	'No execution like this': ['Nenhuma execução assim', 'Ninguna ejecución así'],
	'Only the newest 200 are here. Choose a task to look further back.': [
		'Aqui estão só as 200 mais novas. Escolha uma tarefa para ver as mais antigas.',
		'Aquí están solo las 200 más nuevas. Elige una tarea para ver las más antiguas.'
	],
	Execution: ['Execução', 'Ejecución'],
	'Execution {id}': ['Execução {id}', 'Ejecución {id}'],
	'execution #{id}': ['execução #{id}', 'ejecución #{id}'],
	'Show only the hosts': ['Mostrar só os hosts', 'Mostrar solo los hosts'],
	Started: ['Começou', 'Empezó'],
	'It was for': ['Era para', 'Era para'],
	'Running for': ['Executando há', 'En ejecución desde hace'],
	'Started by': ['Iniciada por', 'Iniciada por'],
	'Approved by': ['Aprovada por', 'Aprobada por'],
	'request {id}': ['pedido {id}', 'solicitud {id}'],
	'Used from the vault': ['Usou do cofre', 'Usó de la caja fuerte'],
	'Version of the files': ['Versão dos arquivos', 'Versión de los archivos'],
	'It wrote nothing': ['Não escreveu nada', 'No escribió nada'],
	'It ended without writing anything.': [
		'Terminou sem escrever nada.',
		'Terminó sin escribir nada.'
	],
	'Copy the output': ['Copiar a saída', 'Copiar la salida'],
	'Show less': ['Mostrar menos', 'Mostrar menos'],
	'Show {n} more lines': ['Mostrar mais {n} linhas', 'Mostrar {n} líneas más'],
	'See the executions': ['Ver as execuções', 'Ver las ejecuciones'],
	'Nothing ran at {when}': ['Nada foi executado em {when}', 'No se ejecutó nada el {when}'],
	'Not all that ran is here': [
		'Nem tudo o que foi executado está aqui',
		'No todo lo que se ejecutó está aquí'
	],
	'{results} could not be saved, as with a full disk. How each host ended is right.': [
		'Não foi possível salvar {results}, como acontece com o disco cheio. O final de cada host está certo.',
		'No se pudo guardar {results}, como pasa con el disco lleno. El final de cada host es correcto.'
	],
	'The output of the commands is in the vault': [
		'A saída dos comandos está no cofre',
		'La salida de los comandos está en la caja fuerte'
	],
	'The output was not saved': ['A saída não foi salva', 'La salida no se guardó'],
	'The vault was not open at the time. It only showed up where the execution started.': [
		'O cofre não estava aberto na hora. A saída só apareceu onde a execução começou.',
		'La caja fuerte no estaba abierta en ese momento. La salida solo apareció donde empezó la ejecución.'
	],
	'An admin of all projects has to open it.': [
		'Um admin de todos os projetos precisa abrir o cofre.',
		'Un admin de todos los proyectos tiene que abrirla.'
	],
	'Hide the commands': ['Esconder os comandos', 'Ocultar los comandos'],
	'Show the commands': ['Mostrar os comandos', 'Mostrar los comandos'],
	'Close all': ['Fechar todos', 'Cerrar todos'],
	'Open all': ['Abrir todos', 'Abrir todos'],
	Stop: ['Parar', 'Detener'],
	Stopping: ['Parando', 'Deteniendo'],
	'Run now': ['Executar agora', 'Ejecutar ahora'],
	'Run again': ['Executar de novo', 'Ejecutar de nuevo'],
	'Run again on all': ['De novo em todos', 'De nuevo en todos'],
	'Run again where it failed': ['De novo onde falhou', 'De nuevo donde falló'],
	'Run again where it stopped': ['De novo onde parou', 'De nuevo donde se detuvo'],
	'Apply on {hosts}': ['Aplicar em {hosts}', 'Aplicar en {hosts}'],
	'Back to the request': ['Voltar ao pedido', 'Volver a la solicitud'],
	'This task does not exist anymore, or has a mistake.': [
		'Esta tarefa não existe mais, ou tem um erro.',
		'Esta tarea ya no existe, o tiene un error.'
	],
	'Only on the hosts that did not get to the end of execution #{id}.': [
		'Só nos hosts que não chegaram ao fim da execução #{id}.',
		'Solo en los hosts que no llegaron al final de la ejecución #{id}.'
	],
	'The variables of that time are not repeated.': [
		'As variáveis daquela vez não são repetidas.',
		'Las variables de aquella vez no se repiten.'
	],
	'Run on {hosts}': ['Executar em {hosts}', 'Ejecutar en {hosts}'],
	'Ask to run on {hosts}': ['Pedir para executar em {hosts}', 'Pedir ejecutar en {hosts}'],
	'Ask to run it': ['Pedir aprovação', 'Pedir aprobación'],
	'See what would change': ['Ver o que mudaria', 'Ver qué cambiaría'],
	'See first what would change, or ask to run it.': [
		'Veja antes o que mudaria, ou peça para executar.',
		'Mira antes qué cambiaría, o pide ejecutarla.'
	],
	'See first what would change, or run it at once.': [
		'Veja antes o que mudaria, ou execute direto.',
		'Mira antes qué cambiaría, o ejecútala directamente.'
	],
	'Not in the project anymore: {hosts}.': [
		'Não está mais no projeto: {hosts}.',
		'Ya no está en el proyecto: {hosts}.'
	],
	'You cannot run on: {hosts}.': [
		'Você não pode executar em: {hosts}.',
		'No puedes ejecutar en: {hosts}.'
	],
	'Nothing will run there.': ['Nada será executado lá.', 'No se ejecutará nada allí.'],
	'Write the command.': ['Escreva o comando.', 'Escribe el comando.'],
	'Choose at least one host.': ['Escolha pelo menos um host.', 'Elige al menos un host.'],
	'Variables, just for this time': ['Variáveis, só desta vez', 'Variables, solo para esta vez'],
	'Run as root (sudo)': ['Executar como root (sudo)', 'Ejecutar como root (sudo)'],
	'Sudo password, if it asks for one that is not in the vault': [
		'Senha do sudo, se ele pedir uma que não está no cofre',
		'Contraseña de sudo, si pide una que no está en la caja fuerte'
	],
	'Show each command that runs on the hosts': [
		'Mostrar cada comando executado nos hosts',
		'Mostrar cada comando que se ejecuta en los hosts'
	],
	'Hosts at the same time': ['Hosts ao mesmo tempo', 'Hosts al mismo tiempo'],
	'as in the settings': ['como na configuração', 'según la configuración'],
	'{host} is protected: it runs only after another person approves it.': [
		'{host} é protegido: só executa depois que outra pessoa aprovar.',
		'{host} está protegido: solo se ejecuta después de que otra persona lo apruebe.'
	],
	'{hosts} are protected: it runs only after another person approves it.': [
		'{hosts} são protegidos: só executa depois que outra pessoa aprovar.',
		'{hosts} están protegidos: solo se ejecuta después de que otra persona lo apruebe.'
	],
	'Why, for who approves it': ['Por quê, para quem vai aprovar', 'Por qué, para quien lo apruebe'],
	'New task': ['Nova tarefa', 'Nueva tarea'],
	'No tasks yet': ['Nenhuma tarefa ainda', 'Aún no hay tareas'],
	'A task is what you do more than once on your hosts, written step by step. It can start from a ready one.':
		[
			'Uma tarefa é o que você faz mais de uma vez nos seus hosts, escrito passo a passo. Ela pode começar de um modelo pronto.',
			'Una tarea es lo que haces más de una vez en tus hosts, escrito paso a paso. Puede empezar de un modelo listo.'
		],
	'A task is what you do more than once on your hosts, written step by step. Who is an admin of this project can write them.':
		[
			'Uma tarefa é o que você faz mais de uma vez nos seus hosts, escrito passo a passo. Quem é admin deste projeto pode escrever tarefas.',
			'Una tarea es lo que haces más de una vez en tus hosts, escrito paso a paso. Quien es admin de este proyecto puede escribirlas.'
		],
	'Name, description or module': ['Nome, descrição ou módulo', 'Nombre, descripción o módulo'],
	'Search tasks': ['Buscar tarefas', 'Buscar tareas'],
	'Used by other tasks': ['Usada por outras tarefas', 'La usan otras tareas'],
	'It has a mistake': ['Tem um erro', 'Tiene un error'],
	'Never ran': ['Nunca executou', 'Nunca se ejecutó'],
	'No task like this': ['Nenhuma tarefa assim', 'Ninguna tarea así'],
	'No task like this.': ['Nenhuma tarefa assim.', 'Ninguna tarea así.'],
	'See all tasks': ['Ver todas as tarefas', 'Ver todas las tareas'],
	'Start from': ['Começar de', 'Empezar desde'],
	'{name} (yours)': ['{name} (seu)', '{name} (tuyo)'],
	'Use letters, numbers, spaces, dots, hyphens or _.': [
		'Use letras, números, espaços, pontos, hifens ou _.',
		'Usa letras, números, espacios, puntos, guiones o _.'
	],
	'There is already a task with this name.': [
		'Já existe uma tarefa com este nome.',
		'Ya hay una tarea con este nombre.'
	],
	'also the new ones': ['também as novas', 'también las nuevas'],
	'in all tasks': ['em todas as tarefas', 'en todas las tareas'],
	'not there now': ['não existe agora', 'ahora no existe'],
	'Save to run': ['Salve antes', 'Guarda antes'],
	'There is no task called {name}': [
		'Não existe uma tarefa chamada {name}',
		'No hay ninguna tarea llamada {name}'
	],
	'It can have another name now, or its file was deleted.': [
		'Ela pode ter outro nome agora, ou o arquivo dela foi excluído.',
		'Puede tener otro nombre ahora, o se eliminó su archivo.'
	],
	'Add a step': ['Adicionar um passo', 'Añadir un paso'],
	'Written in {file}': ['Escrita em {file}', 'Escrita en {file}'],
	'Where it runs': ['Onde executa', 'Dónde se ejecuta'],
	'Failed last time': ['Falhou na última vez', 'Falló la última vez'],
	'On the server of capiops, without SSH.': [
		'No servidor do capiops, sem SSH.',
		'En el servidor de capiops, sin SSH.'
	],
	'No host is in {groups} now.': [
		'Nenhum host está em {groups} agora.',
		'Ahora no hay ningún host en {groups}.'
	],
	'It does not say. Other tasks use it, or you choose the hosts when it runs.': [
		'Ela não diz. Outras tarefas a usam, ou você escolhe os hosts na hora de executar.',
		'No lo dice. La usan otras tareas, o eliges los hosts al ejecutarla.'
	],
	'Schedule|to make a schedule': ['Agendar', 'Programar'],
	'asked for each time': ['pedida a cada vez', 'se pide cada vez'],
	'See them in Executions': ['Ver em Execuções', 'Ver en Ejecuciones'],
	'This task has not run yet': [
		'Esta tarefa ainda não foi executada',
		'Esta tarea aún no se ha ejecutado'
	],
	'Press Run, and see first what would change.': [
		'Aperte Executar e veja antes o que mudaria.',
		'Pulsa Ejecutar y mira antes qué cambiaría.'
	],
	'Once for each': ['Uma vez para cada', 'Una vez por cada'],
	'Only if': ['Só se', 'Solo si'],
	'only if {test}': ['só se {test}', 'solo si {test}'],
	'Only if this changed:': ['Só se isto mudou:', 'Solo si esto cambió:'],
	'Keeps the answer in': ['Guarda a resposta em', 'Guarda la respuesta en'],
	'Stopped if it does not end in': ['Para se não terminar em', 'Se detiene si no termina en'],
	'Even if a step before it failed': [
		'Mesmo se um passo anterior falhou',
		'Aunque haya fallado un paso anterior'
	],
	'Where capiops runs, one time only': [
		'Onde o capiops roda, uma vez só',
		'Donde corre capiops, una sola vez'
	],
	'Where capiops runs, not on the host': [
		'Onde o capiops roda, e não no host',
		'Donde corre capiops, y no en el host'
	],
	'This task has no steps yet.': [
		'Esta tarefa ainda não tem passos.',
		'Esta tarea aún no tiene pasos.'
	],
	'What should the step do?': ['O que o passo deve fazer?', '¿Qué debe hacer el paso?'],
	'New step: {module}': ['Novo passo: {module}', 'Nuevo paso: {module}'],
	'Missing: {names}.': ['Falta: {names}.', 'Falta: {names}.'],
	'No module like this.': ['Nenhum módulo assim.', 'Ningún módulo así.'],
	'Name of the step': ['Nome do passo', 'Nombre del paso'],
	'What you see while it runs.': [
		'O que você vê enquanto ele executa.',
		'Lo que ves mientras se ejecuta.'
	],
	'Only if this test succeeds': ['Só se este teste der certo', 'Solo si esta prueba sale bien'],
	'Add to the task': ['Pôr na tarefa', 'Añadir a la tarea'],
	'New schedule': ['Novo agendamento', 'Nueva programación'],
	'Created {name}': ['Criado: {name}', 'Creado: {name}'],
	'Next time': ['Próxima vez', 'Próxima vez'],
	'Next:': ['Próxima:', 'Próxima:'],
	'Last:': ['Última:', 'Última:'],
	Never: ['Nunca', 'Nunca'],
	Paused: ['Pausado', 'Pausada'],
	Pause: ['Pausar', 'Pausar'],
	Resume: ['Retomar', 'Reanudar'],
	'Resume: it runs again at its times': [
		'Retomar: volta a executar nos seus horários',
		'Reanudar: vuelve a ejecutarse en sus horarios'
	],
	'Pause: it does not run until you resume it': [
		'Pausar: não executa até você retomar',
		'Pausar: no se ejecuta hasta que la reanudes'
	],
	'{name} runs again at its times': [
		'{name} volta a executar nos seus horários',
		'{name} vuelve a ejecutarse en sus horarios'
	],
	'{name} is paused': ['{name} está pausado', '{name} está en pausa'],
	'{task} on {hosts}': ['{task} em {hosts}', '{task} en {hosts}'],
	'Nothing runs by itself yet': [
		'Nada é executado sozinho ainda',
		'Aún no se ejecuta nada por sí solo'
	],
	'Choose a task and a time, like a backup every night at 03:00. The server runs it, and how it went stays in the executions.':
		[
			'Escolha uma tarefa e um horário, como um backup toda noite às 03:00. O servidor executa, e o resultado fica nas execuções.',
			'Elige una tarea y una hora, como una copia cada noche a las 03:00. El servidor la ejecuta, y el resultado queda en las ejecuciones.'
		],
	'The task does not run at this time anymore. What it ran stays in the executions.': [
		'A tarefa não executa mais neste horário. O que já foi executado continua nas execuções.',
		'La tarea ya no se ejecuta a esta hora. Lo que ya se ejecutó sigue en las ejecuciones.'
	],
	'The server runs a task by itself, at this time.': [
		'O servidor executa uma tarefa sozinho, neste horário.',
		'El servidor ejecuta una tarea solo, a esta hora.'
	],
	'Choose one': ['Escolha uma', 'Elige una'],
	'There is no task yet.': ['Ainda não há tarefas.', 'Aún no hay tareas.'],
	'How often': ['De quanto em quanto tempo', 'Cada cuánto'],
	'Days of the week': ['Dias da semana', 'Días de la semana'],
	Wait: ['Intervalo', 'Intervalo'],
	At: ['Às', 'A las'],
	'The time': ['O horário', 'La hora'],
	'Day of the month': ['Dia do mês', 'Día del mes'],
	'A month without this day is skipped.': [
		'Um mês sem este dia é pulado.',
		'Un mes sin este día se omite.'
	],
	'As cron does (minute, hour, day, month, day of the week), or a sentence.': [
		'Como no cron (minuto, hora, dia, mês, dia da semana), ou uma frase em inglês.',
		'Como en cron (minuto, hora, día, mes, día de la semana), o una frase en inglés.'
	],
	'This is the time of the server (UTC{zone}), and not of this device.': [
		'Este é o horário do servidor (UTC{zone}), e não deste aparelho.',
		'Esta es la hora del servidor (UTC{zone}), y no la de este dispositivo.'
	],
	'Where the task says: {hosts}. Choose here to change it.': [
		'Onde a tarefa diz: {hosts}. Escolha aqui para mudar.',
		'Donde dice la tarea: {hosts}. Elige aquí para cambiarlo.'
	],
	'Variables, only for this schedule': [
		'Variáveis, só para este agendamento',
		'Variables, solo para esta programación'
	],
	'Everybody in the project sees them. A password goes in the vault.': [
		'Todos no projeto veem estes valores. Uma senha vai no cofre.',
		'Todos en el proyecto ven estos valores. Una contraseña va en la caja fuerte.'
	],
	'It reaches a protected host, so it does not run before another person approves it.': [
		'Inclui um host protegido, então só executa depois que outra pessoa aprovar.',
		'Incluye un host protegido, así que no se ejecuta hasta que otra persona lo apruebe.'
	],
	'Choose the task.': ['Escolha a tarefa.', 'Elige la tarea.'],
	'Choose at least one day.': ['Escolha pelo menos um dia.', 'Elige al menos un día.'],
	'Choose where: this task does not say on which hosts it runs.': [
		'Escolha onde: esta tarefa não diz em quais hosts executa.',
		'Elige dónde: esta tarea no dice en qué hosts se ejecuta.'
	],
	'From Monday to Friday': ['De segunda a sexta', 'De lunes a viernes'],
	'On some days of the week': ['Em alguns dias da semana', 'Algunos días de la semana'],
	'Every month': ['Todo mês', 'Todos los meses'],
	'Every few minutes or hours': ['A cada tantos minutos ou horas', 'Cada tantos minutos u horas'],
	'Written by hand': ['Escrito à mão', 'Escrito a mano'],
	'Every minute': ['A cada minuto', 'Cada minuto'],
	'Every hour': ['A cada hora', 'Cada hora'],
	'Every {time}': ['A cada {time}', 'Cada {time}'],
	'every day at {at}': ['Todo dia às {at}', 'Todos los días a las {at}'],
	'every weekday at {at}': ['De segunda a sexta às {at}', 'De lunes a viernes a las {at}'],
	'every {days} at {at}': ['{days}, às {at}', '{days}, a las {at}'],
	'every month on day {day} at {at}': [
		'Todo mês, no dia {day}, às {at}',
		'Todos los meses, el día {day}, a las {at}'
	],
	approved: ['aprovado', 'aprobada'],
	refused: ['recusado', 'rechazada'],
	'taken back': ['retirado', 'retirada'],
	expired: ['expirado', 'caducada'],
	outdated: ['desatualizado', 'desactualizada'],
	'Approval {state}': ['Pedido {state}', 'Solicitud {state}'],
	'Waits for approval': ['Espera aprovação', 'Espera aprobación'],
	'Ask again': ['Pedir de novo', 'Pedir de nuevo'],
	'Ask again to approve {name}': [
		'Pedir de novo para aprovar {name}',
		'Pedir de nuevo que se apruebe {name}'
	],
	'Asked again': ['Aprovação pedida de novo', 'Aprobación pedida de nuevo'],
	'Schedule {name}: {task}': ['Agendamento {name}: {task}', 'Programación {name}: {task}'],
	'schedule {name}': ['agendamento {name}', 'programación {name}'],
	'{who} asked on {hosts}': ['{who} pediu em {hosts}', '{who} lo pidió en {hosts}'],
	'Ends {when}': ['Termina {when}', 'Termina {when}'],
	'Approved by {name}': ['Aprovado por {name}', 'Aprobada por {name}'],
	'Approved by the owner': ['Aprovado pelo dono', 'Aprobada por el propietario'],
	'Refused by {name}': ['Recusado por {name}', 'Rechazada por {name}'],
	'Refused by the owner': ['Recusado pelo dono', 'Rechazada por el propietario'],
	'Taken back by {name}': ['Retirado por {name}', 'Retirada por {name}'],
	'Taken back by the owner': ['Retirado pelo dono', 'Retirada por el propietario'],
	'Nothing was asked yet': ['Nada foi pedido ainda', 'Aún no se ha pedido nada'],
	'Say which hosts are important, like the ones of production. What runs on them waits here until an admin who did not ask for it says yes.':
		[
			'Diga quais hosts são importantes, como os de produção. O que for executar neles espera aqui até um admin que não fez o pedido dizer sim.',
			'Di qué hosts son importantes, como los de producción. Lo que se vaya a ejecutar en ellos espera aquí hasta que un admin que no lo pidió diga que sí.'
		],
	'Choose the protected hosts': ['Escolher os hosts protegidos', 'Elegir los hosts protegidos'],
	Answered: ['Respondidos', 'Respondidas'],
	'Nothing waits now.': ['Nada esperando agora.', 'Ahora no hay nada en espera.'],
	'Request {id}': ['Pedido {id}', 'Solicitud {id}'],
	'See the requests': ['Ver os pedidos', 'Ver las solicitudes'],
	'Nobody answered in a day. It has to be asked again.': [
		'Ninguém respondeu em um dia. É preciso pedir de novo.',
		'Nadie respondió en un día. Hay que pedirlo de nuevo.'
	],
	'Nothing ran, and it has to be asked again: {reason}.': [
		'Nada foi executado, e é preciso pedir de novo: {reason}.',
		'No se ejecutó nada, y hay que pedirlo de nuevo: {reason}.'
	],
	'No reason was given.': ['Nenhum motivo foi dado.', 'No se dio ningún motivo.'],
	'It did not run': ['Não foi executado', 'No se ejecutó'],
	'What would run': ['O que seria executado', 'Qué se ejecutaría'],
	'What was asked': ['O que foi pedido', 'Qué se pidió'],
	'Asked by': ['Pedido por', 'Pedida por'],
	Asked: ['Pedido em', 'Pedida el'],
	'Answered by': ['Respondido por', 'Respondida por'],
	'Runs by itself': ['Executa sozinho', 'Se ejecuta solo'],
	'Variables given, only the names': [
		'Variáveis informadas, só os nomes',
		'Variables indicadas, solo los nombres'
	],
	'Runs only with these versions': [
		'Só executa com estas versões',
		'Solo se ejecuta con estas versiones'
	],
	'On this server, and not on the host': [
		'Neste servidor, e não no host',
		'En este servidor, y no en el host'
	],
	checking: ['simulando', 'simulando'],
	'the check failed': ['a simulação falhou', 'la simulación falló'],
	'not checked': ['não simulado', 'sin simular'],
	'would change {steps}': ['mudaria {steps}', 'cambiaría {steps}'],
	'would change {steps} and run {n}': [
		'mudaria {steps} e executaria {n}',
		'cambiaría {steps} y ejecutaría {n}'
	],
	'would run {steps}': ['executaria {steps}', 'ejecutaría {steps}'],
	'It would change {n} of {all}.': ['Mudaria {n} de {all}.', 'Cambiaría {n} de {all}.'],
	'It would change this host.': ['Mudaria este host.', 'Cambiaría este host.'],
	'It would change all of them.': ['Mudaria todos eles.', 'Cambiaría todos.'],
	'It would run commands on {n} of {all}, and nobody can know before what they change.': [
		'Executaria comandos em {n} de {all}, e não dá para saber antes o que eles mudam.',
		'Ejecutaría comandos en {n} de {all}, y no se puede saber antes qué cambian.'
	],
	'It would run commands on this host, and nobody can know before what they change.': [
		'Executaria comandos neste host, e não dá para saber antes o que eles mudam.',
		'Ejecutaría comandos en este host, y no se puede saber antes qué cambian.'
	],
	'It would run commands on all of them, and nobody can know before what they change.': [
		'Executaria comandos em todos eles, e não dá para saber antes o que os comandos mudam.',
		'Ejecutaría comandos en todos, y no se puede saber antes qué cambian.'
	],
	'The check did not end well on all of them.': [
		'A simulação não terminou bem em todos eles.',
		'La simulación no terminó bien en todos.'
	],
	'There is nothing to change now.': [
		'Não há nada a mudar agora.',
		'Ahora no hay nada que cambiar.'
	],
	'A command cannot be tried before: read it above.': [
		'Não dá para simular um comando: leia acima.',
		'Un comando no se puede simular: léelo arriba.'
	],
	'Looking at the hosts, without changing them.': [
		'Olhando os hosts, sem mudar nada.',
		'Mirando los hosts, sin cambiar nada.'
	],
	'The check did not end well.': [
		'A simulação não terminou bem.',
		'La simulación no terminó bien.'
	],
	'You looked {ago}.': ['Você olhou {ago}.', 'Lo miraste {ago}.'],
	'You have not looked yet at what it would change.': [
		'Você ainda não olhou o que mudaria.',
		'Aún no has mirado qué cambiaría.'
	],
	'You have not looked at what it would change.': [
		'Você não olhou o que mudaria.',
		'No has mirado qué cambiaría.'
	],
	'An admin can look at what it would change.': [
		'Um admin pode olhar o que mudaria.',
		'Un admin puede mirar qué cambiaría.'
	],
	'See each step': ['Ver cada passo', 'Ver cada paso'],
	'Look again': ['Olhar de novo', 'Mirar de nuevo'],
	'It is not the same anymore': ['Não é mais o mesmo', 'Ya no es lo mismo'],
	'{files} changed after it was asked, so approving it runs nothing: it has to be asked again.': [
		'Houve mudança em {files} depois do pedido, então aprovar não executa nada: é preciso pedir de novo.',
		'Hubo cambios en {files} después de la solicitud, así que aprobarla no ejecuta nada: hay que pedirlo de nuevo.'
	],
	'Since the last time': ['Desde a última vez', 'Desde la última vez'],
	'This task has not run here yet.': [
		'Esta tarefa ainda não foi executada aqui.',
		'Esta tarea aún no se ha ejecutado aquí.'
	],
	'{files} changed since {execution}, {ago}.': [
		'Houve mudança em {files} desde a {execution}, {ago}.',
		'Hubo cambios en {files} desde la {execution}, {ago}.'
	],
	'The task and its modules are the same as in {execution}, {ago}.': [
		'A tarefa e os módulos dela são os mesmos da {execution}, {ago}.',
		'La tarea y sus módulos son los mismos que en la {execution}, {ago}.'
	],
	'Your answer': ['Sua resposta', 'Tu respuesta'],
	'Approved, it runs at its times without asking, until something in it changes.': [
		'Se aprovado, executa nos seus horários sem pedir, até algo nele mudar.',
		'Si se aprueba, se ejecuta en sus horarios sin pedir permiso, hasta que algo cambie.'
	],
	'Approved, it runs now, only once, on {hosts}.': [
		'Se aprovado, executa agora, uma vez só, em {hosts}.',
		'Si se aprueba, se ejecuta ahora, una sola vez, en {hosts}.'
	],
	'You asked for it, so another admin of the project has to approve it.': [
		'Foi você que pediu, então outro admin do projeto precisa aprovar.',
		'Lo pediste tú, así que otro admin del proyecto tiene que aprobarlo.'
	],
	'An admin of the project has to approve it.': [
		'Um admin do projeto precisa aprovar.',
		'Un admin del proyecto tiene que aprobarlo.'
	],
	'Only an admin of the project answers it.': [
		'Só um admin do projeto responde.',
		'Solo responde un admin del proyecto.'
	],
	Approve: ['Aprovar', 'Aprobar'],
	'Approve and run': ['Aprovar e executar', 'Aprobar y ejecutar'],
	'Approve {what}?': ['Aprovar {what}?', '¿Aprobar {what}?'],
	'Take back': ['Retirar', 'Retirar'],
	'It runs at its times on {hosts}.': [
		'Executa nos seus horários em {hosts}.',
		'Se ejecuta en sus horarios en {hosts}.'
	],
	'It runs now, once, on {hosts}.': [
		'Executa agora, uma vez, em {hosts}.',
		'Se ejecuta ahora, una vez, en {hosts}.'
	],
	'Take back this request?': ['Retirar este pedido?', '¿Retirar esta solicitud?'],
	'Refuse this request?': ['Recusar este pedido?', '¿Rechazar esta solicitud?'],
	'Nothing runs. You can ask again.': [
		'Nada é executado. Você pode pedir de novo.',
		'No se ejecuta nada. Puedes pedirlo de nuevo.'
	],
	'Nothing runs. Who asked can ask again.': [
		'Nada é executado. Quem pediu pode pedir de novo.',
		'No se ejecuta nada. Quien lo pidió puede pedirlo de nuevo.'
	],
	'Why, if you want to say it': ['Por quê, se quiser dizer', 'Por qué, si quieres decirlo']
};
