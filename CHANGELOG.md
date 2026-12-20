# TelegramDL Changelog

All notable changes to TelegramDL are documented in this file.
Todas las novedades de TelegramDL se documentan en este archivo.

## [2.8.1] - 2026-12-20

### English

#### ✨ New features

1. **Ephemeral message content**
   - Detect inline callback buttons in the Historical Scanner that can unlock or deliver ephemeral media.
   - Unlock content directly from scanner results; returned files are added to the download queue.
   - Automatically press compatible message buttons when adding a message link, with an option to disable this behavior.
   - Capture ephemeral media delivered through Telegram's dedicated MTProto updates in Listener Mode, respecting each monitored chat's automatic-download or manual-detection setting.

#### 🚀 Improvements

1. **Ephemeral download controls**
   - The release workflow can send the version's English and Spanish changelog to a configured Telegram chat or topic when the corresponding secrets are provided.
   - Added a message-button toggle beside the download URL field. Its state is saved locally and restored after restarting TelegramDL.
   - Callback-only scanner results are kept separate from regular file selection and bulk download actions.

### Español

#### ✨ Novedades

1. **Contenido de mensajes efímeros**
   - Detecta en el Escáner Histórico los botones inline de tipo callback que permiten desbloquear o entregar contenido multimedia efímero.
   - Permite desbloquear el contenido directamente desde los resultados del escáner; los archivos recibidos se añaden a la cola de descargas.
   - Puede pulsar automáticamente los botones compatibles al añadir el enlace de un mensaje, con una opción para desactivar este comportamiento.
   - Captura contenido multimedia efímero recibido mediante las actualizaciones MTProto específicas de Telegram en el Modo Escucha, respetando el modo de descarga automática o detección manual de cada chat vigilado.

#### 🚀 Mejoras

1. **Controles de descarga efímera**
   - El flujo de publicación puede enviar el changelog en español e inglés a un chat o tema de Telegram configurado, si se proporcionan los secretos correspondientes.
   - Se añadió un interruptor para los botones del mensaje junto al campo de URL de descarga. Su estado se guarda localmente y se restaura al reiniciar TelegramDL.
   - Los resultados del escáner que solo contienen botones callback se mantienen separados de la selección de archivos normales y de las descargas masivas.

---

## [2.8.0] - 2026-12-19

### English

#### ✨ New features

1. **PhoneBox integration**
   - Share download status with [PhoneBox](https://github.com/ersinkoc/phonebox) on the same computer so active and queued downloads can be viewed from an Android panel.
   - Automatically detects PhoneBox and sends data only while the TelegramDL plugin is installed and enabled in PhoneBox, over the local loopback interface (`127.0.0.1`); no tokens, ports, or addresses need to be configured.
   - Includes a PhoneBox plugin package (`extras/phonebox-plugin/telegramdl-phonebox-1.0.0.zip`) with two widgets:
     - **Downloads**: detailed view of active and queued downloads, progress, speed, ETA, speed graph, task counts, disk space, and recent history.
     - **Summary**: compact tile with overall progress, total speed, and pending downloads.
   - Widgets support options such as showing or hiding file names, including or excluding finished downloads, toggling the speed graph, and changing the accent color.
   - Data is exchanged with PhoneBox only locally. TelegramDL does not send local file paths, chat names, Telegram account information, or session keys; shared status expires automatically if TelegramDL stops unexpectedly.

#### 🚀 Improvements

1. **Documentation**
   - Added PhoneBox integration guides in Spanish and English, linked from the documentation sidebar.
   - Improved readability of the active sidebar item in the documentation light theme.

### Español

#### ✨ Novedades

1. **Integración con PhoneBox**
   - Comparte el estado de las descargas con [PhoneBox](https://github.com/ersinkoc/phonebox) en el mismo equipo para consultar las descargas activas y en cola desde un panel en Android.
   - Detecta PhoneBox automáticamente y envía los datos solo mientras el plugin TelegramDL está instalado y activado en PhoneBox, mediante la interfaz local (`127.0.0.1`); no requiere configurar tokens, puertos ni direcciones.
   - Incluye el paquete del plugin para PhoneBox (`extras/phonebox-plugin/telegramdl-phonebox-1.0.0.zip`) con dos widgets:
     - **Downloads**: vista detallada de descargas activas y en cola, progreso, velocidad, tiempo estimado, gráfico de velocidad, contadores de tareas, espacio en disco e historial reciente.
     - **Summary**: tarjeta compacta con el progreso general, la velocidad total y las descargas pendientes.
   - Los widgets permiten mostrar u ocultar nombres de archivo, incluir o excluir descargas finalizadas, activar o desactivar el gráfico de velocidad y cambiar el color de acento.
   - El intercambio con PhoneBox es únicamente local. TelegramDL no envía rutas locales, nombres de chats, información de la cuenta de Telegram ni claves de sesión; el estado compartido caduca automáticamente si TelegramDL se cierra de forma inesperada.

#### 🚀 Mejoras

1. **Documentación**
   - Se añadieron guías de integración con PhoneBox en español e inglés, enlazadas desde la barra lateral de la documentación.
   - Se mejoró la legibilidad del elemento activo de la barra lateral en el tema claro de la documentación.

---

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
