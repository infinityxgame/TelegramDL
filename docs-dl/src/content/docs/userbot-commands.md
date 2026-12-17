---
title: Comandos del Userbot
description: Configura y utiliza los comandos de TelegramDL desde tu propia cuenta de Telegram.
---

El **Userbot** permite controlar TelegramDL directamente desde tu cuenta personal de Telegram, sin crear un bot con @BotFather ni configurar un token de Bot API. Utiliza la sesión de Telegram que ya tienes iniciada en TelegramDL mediante MTProto.

A diferencia del bot de notificaciones, los comandos del Userbot se escriben desde tu propia cuenta y comienzan con un guion (**`-`**). Por ejemplo: `-status`.

## Activar y configurar

1. Abre **Ajustes** en TelegramDL.
2. Busca el apartado **Userbot** dentro de la sección de notificaciones.
3. Activa **Userbot**.
4. Configura, si lo deseas, el tiempo durante el cual permanecerán visibles las respuestas.

No necesitas crear un bot, introducir un token ni detectar un chat. Una vez activado, puedes escribir los comandos desde tu cuenta en los chats donde quieras utilizarlos.

### Tiempo de eliminación de las respuestas

El ajuste **Tiempo de eliminación de mensajes** controla cuánto tiempo permanece visible cada respuesta del Userbot.

- Valor predeterminado: **10 segundos**.
- Rango permitido: **1 a 3600 segundos**.
- Al terminar el tiempo configurado, TelegramDL elimina automáticamente la respuesta.
- El valor 0 no significa que el mensaje quede permanente: se normaliza al valor predeterminado de 10 segundos.

El mensaje que contiene el comando se elimina después de procesarlo. La respuesta permanece durante el tiempo configurado.

El botón **Enviar prueba** permite comprobar el envío del Userbot. La prueba se envía a **Mensajes guardados** de tu cuenta.

## Cómo funciona

- El Userbot procesa únicamente mensajes salientes escritos por la propia cuenta de Telegram conectada a TelegramDL.
- Los comandos deben aparecer al principio del mensaje. Se ignoran menciones dentro de una frase, comandos desconocidos y mensajes reenviados.
- Se utiliza un guion delante del nombre del comando: `-help`, no `/help`.
- Los comandos se procesan de forma independiente del bot tradicional de notificaciones. Activar o desactivar uno no modifica el estado del otro.
- Las acciones de control afectan a la cola global de TelegramDL, incluidas las tareas añadidas desde el panel, la escucha o el escáner.
- Si escribes un comando como respuesta a otro mensaje, la respuesta del Userbot queda asociada al mensaje original.
- Las respuestas son temporales y se eliminan automáticamente según el tiempo configurado.

:::caution
El Userbot utiliza tu propia cuenta. Los comandos deben enviarse desde esa cuenta, no desde el bot de notificaciones. Desactivar el Userbot detiene el procesamiento de sus comandos, pero no desactiva el bot tradicional.
:::

## Lista de comandos

| Comando | Función |
| :--- | :--- |
| `-start` | Muestra la ayuda y la lista de comandos. |
| `-help` | Muestra la misma ayuda que `-start`. |
| `-status` | Muestra una captura del estado actual de las descargas. |
| `-history [página]` | Muestra el historial de descargas, 10 registros por página. |
| `-delete número` | Elimina un archivo y su registro del historial. |
| `-delete inicio-fin` | Elimina directamente todas las descargas del rango indicado, ambos extremos incluidos. |
| `-speed` | Consulta o cambia el límite global de velocidad. |
| `-skip` | Omite la descarga activa o, si no existe, la primera tarea en cola. |
| `-pause` | Pausa o reanuda la cola de descargas. |
| `-cancel` | Cancela todas las descargas activas, en espera o pausadas. |
| `-cancelall` / `-cancel_all` | Alias de `-cancel`. |
| `-download` | Añade a la cola el archivo del mensaje al que estás respondiendo. |

## Detalles de cada comando

### `-start` y `-help` — Ayuda

Muestran las instrucciones básicas del Userbot y la lista de comandos disponibles. No inician ni reinician TelegramDL.

### `-status` — Estado de las descargas

Muestra una captura del estado de la cola en ese momento, utilizando el mismo resumen de estado del bot tradicional:

- Nombre y estado de las tareas mostradas.
- Barra y porcentaje de progreso.
- Datos descargados y tamaño total.
- Velocidad y tiempo estimado restante cuando una tarea está descargándose.
- Cantidad de tareas activas o pendientes.

Si hay descargas en curso, se muestran primero las activas; si no, se muestran las tareas pendientes o pausadas. El mensaje es una consulta puntual: **no se actualiza periódicamente**. No incluye estadísticas históricas de descargas completadas, fallidas o canceladas.

### `-history` — Historial de descargas

Muestra las descargas completadas, canceladas o fallidas, diez por página. Usa `-history 2` para abrir directamente la segunda página. La numeración es global: si una descarga aparece como número 12, utiliza `-delete 12` para eliminarla. También puedes eliminar un rango completo de forma directa, por ejemplo `-delete 1-10` elimina las entradas del 1 al 10, ambos incluidos. No se solicita confirmación. El rango debe ser ascendente y todos sus números deben existir en el historial actual.

### `-delete` — Eliminar una descarga

`-delete número` elimina el archivo descargado y su registro del historial. También acepta rangos: `-delete 1-10` elimina directamente las entradas numeradas del 1 al 10, ambos incluidos, sin confirmación. Para descargas fallidas o canceladas también limpia los datos temporales. Si otra entrada del historial comparte la misma ruta, el motor protege el archivo compartido. Si algún elemento del rango no se puede eliminar, el resultado informa cuántos se eliminaron y cuántos fallaron.

### `-speed` — Consultar o cambiar la velocidad

Sin argumentos, muestra el límite global actual:

```text
-speed
```

Para establecer un límite, añade un valor y una unidad:

```text
-speed 500KB
-speed 5MB
-speed 1GB
-speed 0
```

Se admiten las unidades `B`, `KB`, `MB` y `GB`, también con valores decimales. El límite se expresa por segundo. El valor `0` elimina la limitación de velocidad.

El cambio se guarda en la configuración y se aplica al motor global de descargas. Solo se admite un argumento.

### `-skip` — Omitir una descarga

Cancela únicamente la tarea que debe saltarse para que la cola continúe:

- Si hay una descarga en curso, omite esa tarea.
- Si no hay ninguna activa, omite la primera tarea en espera.
- Si no existe una descarga activa o en espera, informa que no hay nada que omitir.

### `-pause` — Pausar o reanudar

Actúa como un interruptor sobre la cola global:

- Si hay descargas activas o en espera, pausa la cola.
- Si no hay tareas activas o en espera, pero existen tareas pausadas, las reanuda.
- Si no hay tareas que controlar, informa de ello.

### `-cancel`, `-cancelall` y `-cancel_all` — Cancelar la cola

Cancela todas las descargas que estén descargándose, en espera o pausadas. Los tres comandos realizan la misma acción. No elimina los archivos completados.

### `-download` — Descargar un mensaje

Para utilizarlo, responde al mensaje que contiene el archivo con:

```text
-download
```

TelegramDL añade a la cola la descarga del mensaje al que respondiste. Si no respondes a un mensaje, el Userbot te indicará cómo utilizar el comando. La tarea se incorpora a la misma cola global de TelegramDL.

## Diferencias entre el Bot y el Userbot

| Característica | Bot de notificaciones | Userbot |
| :--- | :--- | :--- |
| Identidad | Bot creado con @BotFather | Tu propia cuenta de Telegram |
| Configuración | Token y chat ID | Activar el interruptor Userbot |
| Prefijo | Barra, por ejemplo `/status` | Guion, por ejemplo `-status` |
| Añadir archivos | Enviando medios o enlaces al bot | Respondiendo al mensaje del archivo con `-download` |
| Respuestas | Según la configuración del bot | Se eliminan tras el tiempo configurado |
| Funcionamiento | Bot API | Sesión MTProto de TelegramDL |

Para configurar el bot tradicional y sus notificaciones, consulta [Sistema de Notificaciones](/TelegramDL/notifications) y [Comandos del Bot](/TelegramDL/bot-commands).
