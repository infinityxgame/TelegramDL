# TelegramDL Changelog

All notable changes to TelegramDL are documented in this file.
Todas las novedades de TelegramDL se documentan en este archivo.

## [2.7.9] - 2026-12-17

### English

#### ✨ New features

1. **Telegram Userbot**
   - Control TelegramDL directly from your own Telegram account using MTProto, without creating a separate bot or configuring a Bot API token.
   - Use `-start` and `-help` to view available commands, `-status` to check download activity, and `-speed` to view or change the global speed limit.
   - Manage the download queue with `-pause`, `-skip`, and `-cancel` (also available as `-cancelall` and `-cancel_all`).
   - Reply to a message containing media with `-download` to add it to the download queue.
   - Configure automatic deletion of Userbot replies (10 seconds by default).

#### 🚀 Improvements

1. **More reliable Listener downloads**
   - Listener items remain available if the download engine is unavailable or rejects a task, instead of disappearing before the queue accepts them.
   - Improved retry and recovery behavior for temporary download errors, including expired Telegram file references.
   - Failed or unavailable messages remain in the download history so they can be reviewed and retried when possible.
   - The clear-list confirmation now explains that associated download records and temporary partial data are also removed.

2. **Settings and documentation**
   - Added an About section with the application version, developer, and repository link.
   - Added dedicated Userbot command documentation in Spanish and English.

### Español

#### ✨ Novedades

1. **Userbot de Telegram**
   - Controla TelegramDL directamente desde tu propia cuenta de Telegram mediante MTProto, sin crear otro bot ni configurar un token de Bot API.
   - Utiliza `-start` y `-help` para consultar los comandos disponibles, `-status` para revisar la actividad de las descargas y `-speed` para consultar o cambiar el límite global de velocidad.
   - Controla la cola con `-pause`, `-skip` y `-cancel` (también disponible como `-cancelall` y `-cancel_all`).
   - Responde a un mensaje que contenga un archivo con `-download` para añadirlo a la cola de descargas.
   - Configura la eliminación automática de las respuestas del Userbot (10 segundos de forma predeterminada).

#### 🚀 Mejoras

1. **Mayor fiabilidad en las descargas de Escucha**
   - Los elementos de Escucha se conservan si el motor de descargas no está disponible o rechaza una tarea, en lugar de desaparecer antes de ser aceptados por la cola.
   - Se mejoró la lógica de reintentos y recuperación ante errores temporales, incluidas las referencias de archivos de Telegram caducadas.
   - Los mensajes fallidos o no disponibles permanecen en el historial para poder revisarlos e intentar descargarlos nuevamente cuando sea posible.
   - La confirmación para limpiar la lista ahora aclara que también se eliminan los registros asociados y los datos temporales de descargas parciales.

2. **Ajustes y documentación**
   - Se añadió una sección «Acerca de» con la versión de la aplicación, el desarrollador y el enlace al repositorio.
   - Se incorporó una guía específica de los comandos del Userbot en español e inglés.

---

## [2.7.8] - 2026-12-11

### English

#### ✨ New features

1. **Telegram Stories**
   - Download individual stories, selected story ranges, or all currently active stories from a user or channel.
   - Supports story links such as `https://t.me/username/s/12` and private-channel links such as `https://t.me/c/12345/s/12`.
   - Supports story ranges (for example, `/s/1-10`) and links to all active stories (for example, `https://t.me/username/s`).
   - Story media is added to the download queue and processed like other Telegram downloads.

2. **Download speed command**
   - Control TelegramDL's global download speed limit directly from the Telegram bot.
   - `/speed` displays the current limit.
   - `/speed 5MB` sets the global limit to 5 MB/s.
   - `/speed 0` removes the limit and restores unlimited downloads.
   - Supported units: `B`, `KB`, `MB`, and `GB`.

#### 🚀 Improvements

1. **Immediate speed-limit synchronization**
   - Changes made with `/speed` are immediately reflected in Settings and the sidebar, even when no download is active.

### Español

#### ✨ Novedades

1. **Historias de Telegram**
   - Descarga historias individuales, rangos seleccionados o todas las historias activas de un usuario o canal.
   - Admite enlaces de historias como `https://t.me/usuario/s/12` y enlaces de canales privados como `https://t.me/c/12345/s/12`.
   - Admite rangos de historias (por ejemplo, `/s/1-10`) y enlaces para descargar todas las historias activas (por ejemplo, `https://t.me/usuario/s`).
   - Los archivos multimedia de las historias se incorporan a la cola y se procesan como las demás descargas de Telegram.

2. **Comando de velocidad de descarga**
   - Permite controlar el límite global de velocidad de descarga de TelegramDL directamente desde el bot de Telegram.
   - `/speed` muestra el límite actual.
   - `/speed 5MB` establece el límite global en 5 MB/s.
   - `/speed 0` elimina el límite y restablece las descargas sin restricciones.
   - Unidades admitidas: `B`, `KB`, `MB` y `GB`.

#### 🚀 Mejoras

1. **Sincronización inmediata de la velocidad**
   - Los cambios realizados con `/speed` se reflejan inmediatamente en Ajustes y en la barra lateral, incluso cuando no hay descargas activas.
