---
title: Comandos del Bot
description: Referencia de todos los comandos disponibles para controlar TelegramDL desde Telegram.
---

El bot de Telegram de **TelegramDL** permite consultar el estado de las descargas y controlar la cola sin abrir el panel. También puedes enviarle enlaces de Telegram o archivos multimedia para añadirlos a la cola.

Para usar estos comandos, abre el chat privado con el bot que configuraste en **Ajustes → Notificaciones por Telegram y Descarga**. Los comandos no distinguen entre mayúsculas y minúsculas y también admiten el sufijo del nombre del bot, por ejemplo `/pause@MiBot`.

## Lista de comandos

| Comando | Función |
| :--- | :--- |
| `/start` | Muestra el mensaje de bienvenida, explica cómo añadir descargas y presenta los comandos disponibles. |
| `/status` | Muestra el progreso y el estado actual de las descargas. |
| `/skip` | Omite la descarga que se está procesando o, si no hay ninguna activa, la primera que espera en la cola. |
| `/pause` | Pausa la cola activa o reanuda las descargas pausadas, según el estado de la cola. |
| `/speed` | Consulta o cambia el límite global de velocidad de descarga. |
| `/cancel` | Cancela todas las descargas activas, en espera o pausadas. |
| `/history` | Abre el historial paginado de descargas finalizadas, canceladas o fallidas. |
| `/help` | Muestra el mismo mensaje de bienvenida e instrucciones que `/start`. |

## Detalles de cada comando

### `/start` — Iniciar el bot

Envía el mensaje de bienvenida con instrucciones para utilizar el bot. Explica que puedes enviar enlaces de Telegram —incluidos enlaces a rangos de mensajes— o subir y reenviar archivos multimedia directamente al chat para incorporarlos a la cola de descargas.

También muestra un resumen de los comandos principales. No inicia ni reinicia el programa de escritorio: sirve para mostrar la información de uso del bot.

### `/status` — Estado de las descargas

Genera un resumen del trabajo de descarga que incluye:

- Nombre del archivo y estado de cada tarea mostrada.
- Barra de progreso y porcentaje completado.
- Cantidad de datos descargados y tamaño total.
- Velocidad actual y tiempo estimado restante (ETA) cuando la tarea está descargándose.
- Número total de tareas activas o pendientes.

Cuando hay descargas en curso, muestra hasta tres de ellas. Si no hay ninguna descargándose, muestra las tareas en cola o pausadas. El bot actualiza el mensaje cada 5 segundos durante un minuto y después lo elimina automáticamente.

### `/skip` — Omitir el archivo actual

Cancela únicamente la tarea que debe saltarse para que la cola pueda continuar:

- Si hay una descarga en curso, omite esa tarea.
- Si no hay ninguna descarga activa, omite la primera tarea en espera.
- Si no hay tareas activas ni en espera, informa que no hay nada que omitir.

La acción afecta a la cola global de TelegramDL, no solo a los archivos enviados al bot.

### `/pause` — Pausar o reanudar la cola

El comando funciona como un interruptor según el estado de las tareas:

- Si hay descargas activas o tareas en espera, pausa toda la cola.
- Si no hay tareas activas o en espera, pero existen tareas pausadas, las reanuda.
- Si no hay tareas que pausar o reanudar, el bot lo comunica.

La pausa conserva el progreso descargado, por lo que al reanudar no es necesario empezar los archivos desde cero. El control se aplica a la cola global.

### `/speed` — Consultar o cambiar la velocidad

Permite administrar desde Telegram el mismo límite global que se configura en TelegramDL. El límite se aplica al motor de descargas completo.

**Consultar el límite actual**

Envía el comando sin argumentos:

```text
/speed
```

El bot responderá con el límite vigente o indicará que las descargas están sin límite.

**Establecer un límite**

Añade al comando un valor seguido de su unidad, sin separar ambos elementos:

```text
/speed 250KB
/speed 10MB
/speed 1GB
/speed 512B
/speed 1.5MB
```

Se admiten las unidades `B`, `KB`, `MB` y `GB`. No importa si escribes las unidades en mayúsculas o minúsculas y también se aceptan valores decimales. El límite se expresa por segundo.

**Quitar el límite**

Envía:

```text
/speed 0
```

El valor `0` desactiva la limitación y permite descargar a la velocidad que admita la conexión.

El comando acepta un solo argumento. Si el formato no es válido, el bot muestra la sintaxis correcta. Cuando el cambio se guarda correctamente, se aplica inmediatamente y se refleja en el panel y en Ajustes. Si no se puede guardar la configuración, se mantiene el límite anterior.

### `/cancel` — Cancelar la cola

Cancela todas las tareas que estén descargándose, esperando o pausadas. No se limita a las descargas añadidas desde Telegram: actúa sobre la cola global de TelegramDL.

Si no hay tareas pendientes de finalizar, el bot informa que no hay descargas que cancelar. También se reconocen los alias `/cancelall` y `/cancel_all`.

### `/history` — Historial de descargas

Abre una vista interactiva del historial con las tareas completadas, canceladas o fallidas. Las entradas se muestran en páginas de diez elementos, con botones numerados para abrir los detalles y controles de navegación entre páginas.

Al seleccionar una entrada puedes:

- **Reintentar**: vuelve a poner la descarga en la cola.
- **Eliminar**: elimina el registro del historial. Si la descarga estaba completada, conserva el archivo descargado; si estaba fallida o cancelada, elimina también sus restos parciales.
- **Atrás**: regresa a la página del historial.

### `/help` — Ayuda

Muestra el mismo mensaje de bienvenida e instrucciones que `/start`, incluido el resumen de comandos y las indicaciones para enviar enlaces o archivos al bot.

## Controles que afectan a toda la aplicación

Los comandos `/skip`, `/pause`, `/speed` y `/cancel` no administran una cola independiente del bot: controlan la cola global de TelegramDL. Por tanto, también afectan a las descargas añadidas desde el panel, el modo Escucha o el escáner, según su estado.

Para configurar el bot y las alertas, consulta [Sistema de Notificaciones](/TelegramDL/notifications/).
