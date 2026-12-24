---
title: Funcionalidades y Motor de Descargas
description: Resumen de capacidades y arquitectura del motor de descargas de TelegramDL.
---

**TelegramDL** está diseñado específicamente para maximizar la velocidad, la fiabilidad y la flexibilidad en la descarga de archivos multimedia de Telegram.

---

## Autenticación flexible y conexión estable

- **Dos métodos de acceso**: inicia sesión con tu número de teléfono o escaneando un **código QR** desde Telegram. Puedes cambiar de método sin reiniciar la aplicación.
- **Reloj sincronizado por NTP**: TelegramDL corrige el desfase del reloj antes de crear el cliente MTProto, evitando fallos de sesión y caducidades prematuras del QR.
- **Conexión supervisada**: si el transporte directo no está disponible, se reintenta por WebSocket; las reconexiones no obligan a volver a autenticarse.
- **Sesión persistente**: el estado `WAITING_CODE` o `WAITING_2FA` se conserva durante una reconexión, y una caída temporal se muestra como `CONNECTING` en lugar de reiniciar el asistente.
- **Entrega alternativa del código**: si Telegram ofrece otro método de entrega, el asistente permite solicitarlo manualmente.

Consulta [Conexión y Autenticación](/TelegramDL/connection-auth/) para el flujo completo y la solución de problemas.

---

## Formatos de Enlace Soportados

TelegramDL cuenta con un analizador sintáctico inteligente (`pkg/downloader/parser.go`) capaz de procesar enlaces directos, rangos continuos y enlaces de temas en supergrupos:

| Formato de Enlace | Tipo | Descripción |
| :--- | :--- | :--- |
| `https://t.me/c/2121902112/31449` | Mensaje único en canal privado | Descarga el archivo del mensaje `31449` |
| `https://t.me/c/2121902112/31449-31455` | **Rango de mensajes** | Encola todos los mensajes desde el `31449` hasta el `31455` |
| `https://t.me/nombrecanal/1234` | Canal o supergrupo público | Descarga el mensaje `1234` del canal público |
| `https://t.me/c/2121902112/450/455` | Mensaje en subtema (topic) | Descarga el mensaje `455` perteneciente al tema `450` |
| `https://t.me/nombrecanal/s/1234` | Historia (story) pública | Descarga la historia `1234` del usuario o canal |
| `https://t.me/c/2121902112/s/1234` | Historia en canal privado | Descarga la historia `1234` del canal privado |
| `https://t.me/nombrecanal/s/100-110` | **Rango de historias** | Encola las historias desde la `100` hasta la `110` |
| `@nombrecanal/s` | **Todas las historias activas** | Encola todas las historias vigentes del usuario o canal sin necesidad de conocer sus IDs |
| `https://t.me/nombrecanal/s` | **Todas las historias activas** | Equivalente al atajo anterior; también se acepta la variante `/stories` |
| `https://t.me/c/2121902112/s` | **Todas las historias de un canal privado** | Encola todas las historias activas visibles del canal privado |
| `https://t.me/...1 https://t.me/...2` | **Descarga en Lote (Batch)** | Procesa múltiples enlaces separados por espacio en orden secuencial |

### Descarga en Lote de Múltiples Enlaces
El formulario principal de descargas permite pegar varios enlaces a la vez en una sola entrada, separándolos mediante **espacios**, **saltos de línea (Enter)**, **comas** o **puntos y comas**. El sistema los extrae encolándolos y procesándolos respetando de forma estricta el **orden secuencial** de entrada (el primer enlace ingresado se procesa primero).

### Descarga de Historias (Stories)
Además de los mensajes, TelegramDL puede descargar las **historias de Telegram** de usuarios, canales y supergrupos a los que tengas acceso:

- Se aceptan los formatos `https://t.me/usuario/s/ID`, `https://t.me/c/CHAT/s/ID`, las variantes con parámetro `?story=ID` (`https://t.me/usuario?story=ID` y `https://t.me/c/CHAT?story=ID`) y el esquema `tg://story?peer=usuario&id=ID`.
- Puedes indicar una historia suelta o un rango (`.../s/100-110`). Los rangos respetan el mismo límite de **500 elementos por tarea** que los mensajes.
- **Si no tienes el enlace de una historia concreta**, pide todas las historias activas del peer con el atajo `@usuario/s` o con su forma de enlace `https://t.me/usuario/s`. En canales privados usa `https://t.me/c/CHAT/s`. También se admiten las variantes `/stories` (`@usuario/stories`, `https://t.me/usuario/stories`, `https://t.me/c/CHAT/stories`) y el esquema `tg://stories?peer=usuario` (o `tg://stories?peer=<id>` en canales privados).
- Al procesar cualquiera de esos enlaces, TelegramDL consulta a Telegram las historias vigentes del usuario o canal y encola **una tarea por cada historia activa**; no es necesario indicar ningún ID. Solo se descargan las historias activas: las caducadas, archivadas o sin permiso de visualización quedan fuera. Si el peer no tiene historias activas, la operación se rechaza con un mensaje de error y no se crea ninguna tarea.
- Cada historia se encola como una tarea independiente, con el mismo control de pausa, reanudación, cancelación y progreso que cualquier descarga. Los archivos se guardan con el prefijo `historia_`.
- Si una historia del rango o del lote de activas ya no está disponible o no tienes permiso para verla, se descarta y el motivo queda registrado en el **Registro de Actividad** sin detener el resto del lote.

---

## Motor de Descargas Multihilo por Fragmentos

El motor de descarga (`pkg/downloader/engine.go`) implementa descargas segmentadas en paralelo directamente sobre el protocolo MTProto:

```mermaid
graph TD
    A[Archivo en Telegram DC] --> B[Segmentador de Chunks 512 KB]
    B --> W1[Worker 1]
    B --> W2[Worker 2]
    B --> W3[Worker 3]
    B --> W4[Worker 4...8]
    W1 --> D[Escritura Concurrente File.WriteAt]
    W2 --> D
    W3 --> D
    W4 --> D
    D --> E[Archivo Final Verificado]
```

### Características del Motor:
1. **Concurrencia configurable por archivo**: Asigna hasta 8 workers paralelos por descarga, saturando eficientemente el ancho de banda disponible.
2. **Descargas simultáneas globales**: Controladas mediante un semáforo de concurrencia (`MaxConcurrentDownloads`, por defecto 3 tareas activas).
3. **Control de duplicados**: Si el archivo ya existe en disco con el tamaño exacto, la descarga se marca como `skipped` (completada al 100%) sin consumir ancho de banda.
4. **Cálculo de velocidad suavizado**: Se aplica una media móvil exponencial para evitar picos falsos causados por ráfagas de red.

---

## Reanudación Inteligente de Fragmentos

A diferencia de clientes tradicionales que descargan archivos secuencialmente:

- Los bloques descargados se registran en la tabla `download_chunks` de SQLite.
- Los archivos en curso se guardan con la extensión temporal `.temp`.
- Si se interrumpe la conexión, se apaga el ordenador o se pausa la tarea, **no se vuelve a transferir ningún fragmento ya descargado**.
- Al completarse el 100% de los fragmentos, el archivo temporal se renombra automáticamente al nombre final.

---

## Control Total de Tareas

Desde la interfaz o a través de la API REST, puedes controlar cualquier tarea en cualquier momento:

- **Pausar**: Detiene la transferencia de datos y libera los workers para otras descargas en cola.
- **Reanudar**: Vuelve a encolar la tarea y continúa exactamente desde el último fragmento completado.
- **Cancelar**: Cancela el contexto de red activo y marca la tarea como cancelada.
- **Reintentar**: Vuelve a poner en cola una descarga que haya fallado o sido cancelada.
- **Borrar**: Permite eliminar el registro de la base de datos y, opcionalmente, borrar el archivo físico del disco.
- **Abrir archivo**: Abre el archivo descargado directamente con la aplicación predeterminada de tu sistema operativo.
- **Abrir carpeta**: Abre el explorador de archivos del sistema (Explorador de Windows, macOS Finder o gestor de archivos de Linux) directo en la carpeta donde se descargó el archivo.
- **Limpiar Historial**: Limpia los registros completados, fallidos o cancelados sin tocar los archivos descargados.

---

## Miniaturas e iconos en el historial

En el diseño **Obsidian**, la colección del historial permite activar vistas previas de los archivos descargados y muestra iconos según el tipo de archivo:

- **Mostrar / Ocultar miniaturas**: botón de la colección del historial que activa o desactiva las miniaturas. El ajuste (`thumbnails_enabled`) se guarda en SQLite, está desactivado por defecto y el panel recuerda el cambio.
- **Requisito de FFmpeg**: las miniaturas las genera el servidor con **FFmpeg** en el equipo donde se ejecuta TelegramDL (no en el navegador). Si FFmpeg no está disponible, el panel abre una ayuda que muestra únicamente el comando correspondiente al sistema del servidor: `winget install Gyan.FFmpeg` en Windows, `brew install ffmpeg` en macOS y `apt`, `dnf` o `pacman` en Linux. Tras instalarlo hay que reiniciar la aplicación para que lo detecte.
- **Tipos compatibles**: fotos e imágenes, videos (se toma un fotograma evitando el primer segundo negro) y audio con portada incrustada. Los stickers, los audios sin portada y los tipos no compatibles muestran el icono del archivo en lugar de una miniatura.
- **Caché y limpieza**: las vistas previas se generan bajo demanda y se guardan como JPEG en `~/.tgdown/thumbnails`. Al eliminar una descarga, limpiar el historial o eliminar elementos del Modo Escucha se borran las miniaturas asociadas.
- **Iconos por tipo y extensión**: tanto en las filas del historial de **Clásico** como en las tarjetas de **Obsidian** se muestra un icono y la extensión del archivo para videos, audio, imágenes, ejecutables, stickers, documentos, archivos comprimidos y archivos genéricos.

---

## Protección de Espacio en Disco

El ajuste **Espacio mínimo libre en disco** (en **Ajustes ➔ Configuración de Descarga**) reserva una cantidad de espacio que TelegramDL nunca ocupa. Su objetivo es evitar que las descargas llenen por completo el disco del sistema:

- Se configura con un **valor** y una **unidad** (`MB` o `GB`). El valor `0` desactiva la reserva.
- Antes de iniciar una descarga se comprueba que quepan la reserva configurada y el tamaño estimado del archivo. Durante la transferencia también se vigila el espacio libre.
- Si el disco baja del mínimo reservado, las descargas **no fallan**: se **pausan** y el motivo aparece en la propia tarea.
- El panel muestra un **modal informativo** una sola vez por episodio, explicando que las descargas se pausaron, cuánto espacio hay reservado y qué hacer. No se repite mientras el disco siga por debajo del mínimo.
- Cuando liberes espacio, pulsa **Reanudar** en las descargas pausadas. Los fragmentos ya descargados se conservan, así que la transferencia continúa donde se quedó.
- Si el sistema no permite consultar el espacio libre, la descarga continúa y se registra un aviso en el **Registro de Actividad**; la reserva es una salvaguarda, no un requisito para descargar.

---

## Reordenamiento de la Cola de Descargas

En la lista de descargas activas y en cola, no estás limitado al orden inicial en el que agregaste los enlaces. Puedes ajustar la prioridad de descarga en cualquier momento:

- **Arrastrar y soltar (Drag & Drop)**: Mantén pulsado el icono de agarre (asidero de reordenación) situado a la izquierda de cualquier tarea en cola y arrástrala a la nueva posición deseada.
- **Prioridad en tiempo real**: Al soltar el elemento en su nueva posición, el sistema notifica al servidor (`POST /api/downloads/reorder`), reorganizando la secuencia de ejecución para que el primer elemento de la cola sea el siguiente en descargarse.

---

## Límite de Velocidad (Throttling)

Puedes establecer un límite de velocidad global (en KB/s o MB/s) desde la barra inferior o desde **Ajustes**. El motor ajustará el caudal de recepción de los fragmentos en tiempo real para no saturar tu conexión doméstica o de trabajo.

---

## Apagado Automático al Terminar la Cola

El interruptor **«Apagar al terminar»** de la barra lateral en **Clásico** o el **botón de apagado del riel** en **Obsidian** (entre los controles rápidos y el cierre de sesión) arma el apagado del equipo tras pedir confirmación:

- Cuando la cola de descargas se queda vacía tras haber tenido actividad, el servidor espera **15 segundos** de cortesía y apaga el PC.
- Encolar cualquier descarga durante la cuenta atrás **cancela el apagado** automáticamente; también se cancela al desactivar el interruptor o al cerrar la aplicación.
- Mientras el apagado está programado, la barra lateral de Clásico muestra la **cuenta atrás en tiempo real** y el botón de apagado de Obsidian muestra los segundos restantes en su interior, con el tooltip y la etiqueta accesible actualizados.
- El ajuste **no se guarda**: es solo de la sesión, así que cada vez que abras la aplicación tendrás que activarlo de nuevo. Así no hay riesgo de que el PC se apague un día cualquiera porque lo dejaste puesto en otra sesión.

En Windows se apaga con `shutdown /s /t 0` sin forzar el cierre de aplicaciones: si otro programa tiene trabajo sin guardar, puede frenar el apagado.
