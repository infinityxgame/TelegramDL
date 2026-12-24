---
title: Notas de versión
description: Historial de versiones y cambios publicados de TelegramDL.
---

## Versión 3.0.0 · 2026-12-23

#### <span class="release-section-icon" aria-hidden="true">✧</span> Novedades
1. **Dos diseños de interfaz: Clásico y Obsidian**
   - Elige entre **Clásico** y **Obsidian** en **Ajustes > Temas y color > Diseño del panel**, de forma independiente del color de acento y del tema de color. La selección se guarda localmente en el navegador y se aplica antes de renderizar el panel.
   - **Clásico** conserva el panel tradicional de TelegramDL: barra lateral, cuadro de descarga principal, lista de actividad en vivo e historial reciente.
   - **Obsidian** reorganiza el panel como un espacio de trabajo multimedia: un riel de iconos con la navegación y los controles rápidos de la sesión, un compositor de descargas compacto, estadísticas de la sesión, barra de uso del disco, un pipeline de actividad en tarjetas con progreso circular, una colección de historial en cuadrícula y un inspector en vivo de la cola. Una barra de estado muestra la conexión del servicio, el límite activo, la velocidad, la cuenta y la versión.
   - Ambos diseños comparten el mismo motor, los ajustes y las paletas de color; el tema seleccionado ahora también define los acentos y las superficies del diseño Obsidian.

2. **Miniaturas del historial con FFmpeg**
   - Botón opcional **Mostrar miniaturas / Ocultar miniaturas** en la colección del historial de Obsidian para generar vistas previas de fotos, imágenes, videos y archivos de audio con portada incrustada.
   - El ajuste se persiste en SQLite y está desactivado por defecto. Antes de activarlo, el panel consulta `GET /api/thumbnails/status`; si FFmpeg no está disponible, se abre una ayuda de instalación que muestra solo el comando para el sistema del equipo que ejecuta el servidor (Windows, macOS o Linux), con un botón para copiarlo al portapapeles.
   - Las vistas previas se generan a demanda en el servidor y se cachean como JPEG en `~/.tgdown/thumbnails` (hasta 320 x 320 px, conservando la relación de aspecto). En videos se salta el primer segundo para evitar fotogramas negros; los audios sin portada y los tipos no compatibles se marcan para no reintentarlos continuamente.
   - Los elementos del historial sin vista previa conservan su icono por tipo de archivo. Al eliminar una entrada, limpiar el historial o limpiar la escucha se borran sus miniaturas cacheadas.
   - Se añadieron los endpoints REST `GET /api/thumbnails/status` y `GET /api/downloads/thumbnail?id=...` (autenticado, devuelve el `image/jpeg` cacheado).

3. **Iconos por tipo de archivo y etiquetas de extensión en el historial**
   - Las filas del historial en Clásico y las tarjetas del historial en Obsidian muestran ahora un icono y la extensión según el tipo de archivo: video, audio, imagen, ejecutable, sticker, documento, archivo comprimido o archivo genérico.

#### <svg class="release-section-icon" xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M4.5 16.5c-1.5 1.26-2 5-2 5s3.74-.5 5-2c.71-.84.7-2.13-.09-2.91a2.18 2.18 0 0 0-2.91-.09z"/><path d="m12 15-3-3a22 22 0 0 1 2-3.95A12.88 12.88 0 0 1 22 2c0 2.72-.78 7.5-6.05 11A22 22 0 0 1 12 15z"/><path d="M9 12H4s.55-3.03 2-4c1.62-1.08 5 0 5 0"/><path d="M12 15v5s3.03-.55 4-2c1.08-1.62 0-5 0-5"/><circle cx="16" cy="8" r="2"/></svg> Mejoras
1. **Barra lateral colapsable en Clásico**
   - Se añadió un botón para colapsar y expandir la barra lateral del diseño Clásico, recordando el estado entre sesiones (`tgdl_sidebar_collapsed`).
   - La barra lateral colapsada mantiene la navegación solo con iconos y tooltips, además de los controles rápidos, incluido un botón compacto de apagado. Se pulieron las transiciones y el espaciado de expansión y colapso en todos los temas, incluido el indicador de elemento activo en Twilight Comet.

---

---

## Versión 2.8.1 · 2026-12-20

#### <span class="release-section-icon" aria-hidden="true">✧</span> Novedades
1. **Contenido de mensajes efímeros**
   - Detecta en el Escáner Histórico los botones inline de tipo callback que permiten desbloquear o entregar contenido multimedia efímero.
   - Permite desbloquear el contenido directamente desde los resultados del escáner; los archivos recibidos se añaden a la cola de descargas.
   - Puede pulsar automáticamente los botones compatibles al añadir el enlace de un mensaje, con una opción para desactivar este comportamiento.
   - Captura contenido multimedia efímero recibido mediante las actualizaciones MTProto específicas de Telegram en el Modo Escucha, respetando el modo de descarga automática o detección manual de cada chat vigilado.

#### <svg class="release-section-icon" xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M4.5 16.5c-1.5 1.26-2 5-2 5s3.74-.5 5-2c.71-.84.7-2.13-.09-2.91a2.18 2.18 0 0 0-2.91-.09z"/><path d="m12 15-3-3a22 22 0 0 1 2-3.95A12.88 12.88 0 0 1 22 2c0 2.72-.78 7.5-6.05 11A22 22 0 0 1 12 15z"/><path d="M9 12H4s.55-3.03 2-4c1.62-1.08 5 0 5 0"/><path d="M12 15v5s3.03-.55 4-2c1.08-1.62 0-5 0-5"/><circle cx="16" cy="8" r="2"/></svg> Mejoras
1. **Controles de descarga efímera**
   - El flujo de publicación puede enviar el changelog en español e inglés a un chat o tema de Telegram configurado, si se proporcionan los secretos correspondientes.
   - Se añadió un interruptor para los botones del mensaje junto al campo de URL de descarga. Su estado se guarda localmente y se restaura al reiniciar TelegramDL.
   - Los resultados del escáner que solo contienen botones callback se mantienen separados de la selección de archivos normales y de las descargas masivas.

---

---

## Versión 2.8.0 · 2026-12-19

#### <span class="release-section-icon" aria-hidden="true">✧</span> Novedades
1. **Integración con PhoneBox**
   - Comparte el estado de las descargas con [PhoneBox](https://github.com/ersinkoc/phonebox) en el mismo equipo para consultar las descargas activas y en cola desde un panel en Android.
   - Detecta PhoneBox automáticamente y envía los datos solo mientras el plugin TelegramDL está instalado y activado en PhoneBox, mediante la interfaz local (`127.0.0.1`); no requiere configurar tokens, puertos ni direcciones.
   - Incluye el paquete del plugin para PhoneBox (`extras/phonebox-plugin/telegramdl-phonebox-1.0.0.zip`) con dos widgets:
     - **Downloads**: vista detallada de descargas activas y en cola, progreso, velocidad, tiempo estimado, gráfico de velocidad, contadores de tareas, espacio en disco e historial reciente.
     - **Summary**: tarjeta compacta con el progreso general, la velocidad total y las descargas pendientes.
   - Los widgets permiten mostrar u ocultar nombres de archivo, incluir o excluir descargas finalizadas, activar o desactivar el gráfico de velocidad y cambiar el color de acento.
   - El intercambio con PhoneBox es únicamente local. TelegramDL no envía rutas locales, nombres de chats, información de la cuenta de Telegram ni claves de sesión; el estado compartido caduca automáticamente si TelegramDL se cierra de forma inesperada.

#### <svg class="release-section-icon" xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M4.5 16.5c-1.5 1.26-2 5-2 5s3.74-.5 5-2c.71-.84.7-2.13-.09-2.91a2.18 2.18 0 0 0-2.91-.09z"/><path d="m12 15-3-3a22 22 0 0 1 2-3.95A12.88 12.88 0 0 1 22 2c0 2.72-.78 7.5-6.05 11A22 22 0 0 1 12 15z"/><path d="M9 12H4s.55-3.03 2-4c1.62-1.08 5 0 5 0"/><path d="M12 15v5s3.03-.55 4-2c1.08-1.62 0-5 0-5"/><circle cx="16" cy="8" r="2"/></svg> Mejoras
1. **Documentación**
   - Se añadieron guías de integración con PhoneBox en español e inglés, enlazadas desde la barra lateral de la documentación.
   - Se mejoró la legibilidad del elemento activo de la barra lateral en el tema claro de la documentación.

---

---

## Versión 2.7.9 · 2026-12-17

#### <span class="release-section-icon" aria-hidden="true">✧</span> Novedades
1. **Userbot de Telegram**
   - Controla TelegramDL directamente desde tu propia cuenta de Telegram mediante MTProto, sin crear otro bot ni configurar un token de Bot API.
   - Utiliza `-start` y `-help` para consultar los comandos disponibles, `-status` para revisar la actividad de las descargas y `-speed` para consultar o cambiar el límite global de velocidad.
   - Controla la cola con `-pause`, `-skip` y `-cancel` (también disponible como `-cancelall` y `-cancel_all`).
   - Responde a un mensaje que contenga un archivo con `-download` para añadirlo a la cola de descargas.
   - Configura la eliminación automática de las respuestas del Userbot (10 segundos de forma predeterminada).

#### <svg class="release-section-icon" xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M4.5 16.5c-1.5 1.26-2 5-2 5s3.74-.5 5-2c.71-.84.7-2.13-.09-2.91a2.18 2.18 0 0 0-2.91-.09z"/><path d="m12 15-3-3a22 22 0 0 1 2-3.95A12.88 12.88 0 0 1 22 2c0 2.72-.78 7.5-6.05 11A22 22 0 0 1 12 15z"/><path d="M9 12H4s.55-3.03 2-4c1.62-1.08 5 0 5 0"/><path d="M12 15v5s3.03-.55 4-2c1.08-1.62 0-5 0-5"/><circle cx="16" cy="8" r="2"/></svg> Mejoras
1. **Mayor fiabilidad en las descargas de Escucha**
   - Los elementos de Escucha se conservan si el motor de descargas no está disponible o rechaza una tarea, en lugar de desaparecer antes de ser aceptados por la cola.
   - Se mejoró la lógica de reintentos y recuperación ante errores temporales, incluidas las referencias de archivos de Telegram caducadas.
   - Los mensajes fallidos o no disponibles permanecen en el historial para poder revisarlos e intentar descargarlos nuevamente cuando sea posible.
   - La confirmación para limpiar la lista ahora aclara que también se eliminan los registros asociados y los datos temporales de descargas parciales.

2. **Ajustes y documentación**
   - Se añadió una sección «Acerca de» con la versión de la aplicación, el desarrollador y el enlace al repositorio.
   - Se incorporó una guía específica de los comandos del Userbot en español e inglés.

---

---

## Versión 2.7.8 · 2026-12-11

#### <span class="release-section-icon" aria-hidden="true">✧</span> Novedades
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

#### <svg class="release-section-icon" xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M4.5 16.5c-1.5 1.26-2 5-2 5s3.74-.5 5-2c.71-.84.7-2.13-.09-2.91a2.18 2.18 0 0 0-2.91-.09z"/><path d="m12 15-3-3a22 22 0 0 1 2-3.95A12.88 12.88 0 0 1 22 2c0 2.72-.78 7.5-6.05 11A22 22 0 0 1 12 15z"/><path d="M9 12H4s.55-3.03 2-4c1.62-1.08 5 0 5 0"/><path d="M12 15v5s3.03-.55 4-2c1.08-1.62 0-5 0-5"/><circle cx="16" cy="8" r="2"/></svg> Mejoras
1. **Sincronización inmediata de la velocidad**
   - Los cambios realizados con `/speed` se reflejan inmediatamente en Ajustes y en la barra lateral, incluso cuando no hay descargas activas.
