---
title: Modo Escucha (Listener)
description: Configuración de monitoreo en tiempo real y descarga automática para canales y grupos.
---

El **Modo Escucha** de TelegramDL convierte la aplicación en un receptor automatizado y vigilante en tiempo real de canales, grupos y chats de Telegram.

---

## ¿Cómo Funciona la Escucha?

El motor de escucha (`pkg/listener/listener.go`) se conecta directamente al despachador de eventos MTProto de Telegram:

```mermaid
flowchart TD
    Update[Nuevo Mensaje MTProto] --> CheckEnabled{¿Escucha Activada?}
    CheckEnabled -- No --> Ignore[Ignorar Mensaje]
    CheckEnabled -- Sí --> CheckOwn{¿Es Mensaje Propio?}
    CheckOwn -- Sí --> CheckOwnEnabled{¿"Mis Mensajes" Activado?}
    CheckOwnEnabled -- No --> Ignore
    CheckOwnEnabled -- Sí --> CheckChat{¿Chat está en Lista de Vigilados?}
    CheckOwn -- No --> CheckChat
    CheckChat -- No --> Ignore
    CheckChat -- Sí --> FilterCheck{¿Pasa Filtros Multimedia?}
    FilterCheck -- No --> Ignore
    FilterCheck -- Sí --> AutoCheck{¿Descarga Automática?}
    AutoCheck -- Sí --> Queue[Encolar en Motor de Descargas]
    AutoCheck -- No --> Detected[Añadir a Multimedia Detectada]
```

---

## Filtros Granulares por Tipo de Contenido

Para cada canal o grupo que agregues a la escucha, puedes configurar filtros independientes:

- **Fotos**: Imágenes y capturas directas.
- **Vídeos**: Películas, series, clips y animaciones de vídeo.
- **Audios / Música**: Canciones, notas de voz y pistas de audio.
- **Documentos / Archivos**: Archivos comprimidos (`.zip`, `.rar`, `.7z`), PDFs, instaladores, etc.
- **Stickers**: Stickers estáticos y animados.

---

## Modos de Operación

### 1. Descarga Automática (`AutoDownload = true`)

Cualquier archivo entrante que cumpla con los filtros seleccionados se envía inmediatamente a la cola de descargas activas y comienza a transferirse sin intervención del usuario.

### 2. Detección Manual (`AutoDownload = false`)

Los archivos se registran en la pestaña **"Multimedia Detectada"** con estado disponible. Podrás revisar la lista con vista previa, tamaño y título, y decidir con un solo clic si deseas descargar elementos específicos o pulsar **"Descargar Todo"**.

### 3. Captura de Mensajes Propios («Mis mensajes» / `listen_self`)

Por defecto, TelegramDL ignora los mensajes salientes o enviados por tu propia cuenta (`out: true`) para evitar la descarga de archivos subidos por ti mismo. Sin embargo, para cada chat vigilado puedes activar el interruptor **«Mis mensajes»**:

- **Desactivado (por defecto)**: Ignora cualquier archivo multimedia enviado desde tu propio usuario.
- **Activado**: Procesa y descarga el contenido multimedia de los mensajes que envíes tú mismo. Esta función es ideal para canales o chats de **Mensajes guardados**, permitiéndote usar Telegram como canal personal para enviar archivos desde tu teléfono o cliente web y descargarlos automáticamente en tu ordenador.

---

## Sistema de Selección y Renombrado de Archivos

TelegramDL permite personalizar el nombre final de los archivos detectados antes de agregarlos a la cola de descargas.

### Conmutador "Nombre" por Chat Vigilado

En la sección de **Chats Vigilados**, cada origen cuenta con un interruptor **Nombre**:

- **Activado: Original**: todos los archivos de ese chat en la escucha tomaran el nombre original con el que se subió a telegram.

- **Activado: caption**: todos los archivos de ese chat en la escucha tomaran el nombre basado en el caption (`pie de mensaje`), solo tendrá en cuenta la primera línea con un máximo de 50 caractéres.

- **Desactivado**: Debe poner manual si desea el nombre original o el caption en cada archivo de la lista o de forma masiva, por defecto se usa le caption.

  - **Original**: Nombre original del archivo
  - **Caption**:  caption (`pie de mensaje`) disponible

En la lista de **Multimedia Detectada**, cada elemento perteneciente a un chat con la opción **Nombre** desactivada dispone de un botón **Nombre** para elegir de forma manual el nombre deseado por archivo o si desea que todos de golpe tomen un nombre arriba de la lista hay un botón dedicado con el que todos los archivos pertenecientes a un chat que no tiene la opción de un nombre activa se le puede asignar de forma masiva el nombre original o el caption.

---

## Reordenamiento y Organización de Archivos Detectados

En la lista de **Multimedia Detectada**, los elementos no están restringidos a un orden fijo. Puedes organizar y reordenar libremente los archivos moviéndolos hacia arriba o hacia abajo unos respecto de otros:

- **Arrastrar y soltar (Drag & Drop)**: Mantén pulsado el icono de agarre (asidero de reordenación) situado a la izquierda de cualquier archivo y arrástralo hacia arriba o hacia abajo en la lista para reubicarlo.
- **Guardado automático del orden**: Al soltar el elemento en su nueva posición, el sistema actualiza inmediatamente la secuencia en el servidor (`/api/listener/reorder`), asegurando que los archivos se mantengan en el orden exacto en el que deseas procesarlos o descargarlos.

---

## Soporte para Temas y Foros (Topics)

TelegramDL incluye soporte para supergrupos con temas organizados:

- Puedes vigilar el **grupo completo** (todos los temas).
- O puedes seleccionar un **tema específico** (por ejemplo, vigilar solo el tema *"Documentos importantes"* e ignorar el resto de temas del grupo).
- El sistema resuelve los nombres de los temas automáticamente mediante el endpoint `/api/listener/topics`.

---

## Regla Importante de Aislamiento

:::note
**Las descargas manuales introducidas mediante enlace nunca se ven afectadas por los filtros del Listener.**
Si pegas un enlace directo a una foto en la pestaña de descargas, se descargará aunque en la configuración de ese canal tengas desmarcada la opción de fotos. Los filtros del Listener solo aplican a los mensajes entrantes en tiempo real.
:::


## Captura de mensajes efímeros

Telegram también puede entregar mensajes efímeros mediante actualizaciones MTProto específicas. Son mensajes visibles para tu cuenta, pero no aparecen al consultar el historial normal del chat. TelegramDL escucha esas actualizaciones y procesa el contenido multimedia recibido.

- La captura funciona en los chats que tengas añadidos al Modo Escucha y que cumplan las reglas y filtros configurados.
- Si el chat utiliza **Descarga automática**, el archivo efímero compatible se incorpora directamente a la cola.
- Si utiliza **Detección manual**, el contenido se registra en **Multimedia Detectada** para que decidas cuándo descargarlo.
- Cuando el mensaje efímero es la respuesta a un botón que TelegramDL está pulsando para desbloquear contenido, se entrega a esa operación y no se procesa también por Escucha, evitando duplicados.

La disponibilidad depende de que Telegram entregue el mensaje efímero a la sesión activa de TelegramDL. No se puede recuperar posteriormente desde el historial si esa actualización ya no está disponible.
