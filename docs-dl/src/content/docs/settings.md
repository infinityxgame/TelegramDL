---
title: Ajustes y Configuración
description: Guía detallada de todos los ajustes disponibles en TelegramDL, incluyendo rendimiento, temas, notificaciones por Telegram y creación de bot.
---

La pestaña **Ajustes** de TelegramDL permite personalizar el comportamiento del motor de descargas, la apariencia visual, el idioma, el acceso remoto, la exportación de datos y las notificaciones automáticas mediante un bot propio de Telegram.

Toda la configuración se persiste localmente en la base de datos SQLite del sistema (`.tgdown/tgdown.sqlite3`) y se sincroniza automáticamente al realizar cualquier cambio.

---

## 1. Configuración de Descarga

Controla el rendimiento del motor de red y la organización de archivos en disco:

- **Descargas simultáneas**: Define cuántos archivos se transfieren al mismo tiempo (de 1 a 32, por defecto 3).
- **Partes simultáneas (Parallel Chunks)**: Activa la fragmentación paralela de archivos en bloques de 512 KB directamente sobre el protocolo MTProto.
- **Workers por archivo**: Cantidad de hilos paralelos por cada descarga (de 1 a 8, por defecto 4). Aumentar este valor acelera archivos grandes saturando el ancho de banda.
- **Límite global de velocidad**: Establece una velocidad máxima de descarga global en `KB/s`, `MB/s` o `GB/s`. Introduce `0` para quitar el límite de velocidad.
- **Espacio mínimo libre en disco**: Reserva de espacio que TelegramDL no ocupará, expresada en `MB` o `GB`. Cuando el disco libre llega a ese valor, las descargas se pausan en lugar de llenarlo; además se comprueba el tamaño estimado antes de empezar. Usa `0` para desactivar la reserva. Cuando la reserva entra en juego, el panel muestra un modal informativo y las tareas pausadas se pueden reanudar después de liberar espacio.
- **Carpeta de descargas**: Ruta del sistema donde se guardarán los archivos completados. Incluye un explorador integrado de carpetas.
- **Carpeta por chat (escucha)**: Al activar esta opción, los archivos descargados desde la pestaña **Escucha** se organizan automáticamente en subcarpetas nombradas según el chat o canal de origen (o su ID numérico si contiene caracteres no válidos para el sistema de archivos).
- **Minimizar al System Tray**: Al minimizar la ventana principal en la aplicación de escritorio, esta se oculta en la bandeja del sistema (área de notificación junto al reloj) para continuar las descargas en segundo plano. Si la cola de trabajo finaliza mientras está minimizada, enviará una notificación nativa con el sonido del panel.

---

## 2. Temas y Color

Permite personalizar los colores de acento y los estilos del panel de control:

- **Diseño del panel (variantes de interfaz)**: elige cómo se organiza el panel de forma independiente del tema de color. La elección se guarda localmente en el navegador y se aplica al instante; ambos diseños comparten el motor de descargas, los ajustes y las paletas de color.
  - **Clásico**: mantiene el diseño tradicional de TelegramDL, con barra lateral, cuadro de descarga principal, actividad en vivo e historial reciente. La barra lateral incluye un botón para colapsarla o expandirla; en estado colapsado conserva los iconos con tooltips y los controles rápidos, y recuerda la preferencia entre sesiones.
  - **Obsidian**: organiza el panel como un espacio de trabajo multimedia. Incluye un riel lateral de iconos con la navegación, los controles rápidos de la sesión (sonido de la app, avisos del bot, cerrar al terminar, minimizar a la bandeja y apagar al terminar con cuenta atrás en el propio botón) y el cierre de sesión; un compositor de descargas compacto; tarjetas con el resumen de la sesión y el uso del disco; un pipeline de descargas activas en tarjetas con progreso circular y reordenación; una colección de historial en cuadrícula con miniaturas opcionales e iconos por tipo de archivo; un inspector en vivo de la cola; y una barra de estado inferior con el estado del servicio, el límite de descargas activas, la velocidad, la cuenta y la versión.
- **Color de Acento y Tema**:
  - **Telegram**: 16 variantes de color oficiales correspondientes a los temas de Telegram Premium (colores planos y degradados).
  - **Colores temáticos**: paletas temáticas avanzadas para la interfaz del panel, como Twilight Comet, Edge Runner UI, Rainy Garden, Silent Cherry, osX, Herbal Apothecary, Darling Red y UDYAT. El tema elegido se aplica tanto al diseño Clásico como al diseño Obsidian.
  - **Restablecer color de la cuenta**: Vuelve a aplicar el color de acento asignado por defecto a tu cuenta de Telegram.
- **Color de Loader**:
  - Permite personalizar individualmente el color del indicador circular de progreso (spinner/loader) independientemente del tema principal.
  - **Restablecer color del loader**: Vuelve a sincronizar el color del loader con el color de acento principal.

---

## 3. Idioma

TelegramDL incluye soporte multilingüe completo:

- **Idiomas disponibles**: **Español** e **Inglés**.
- La primera vez que ejecutas TelegramDL, el sistema detecta automáticamente el idioma de tu sistema operativo.
- El idioma seleccionado se aplica en tiempo real tanto a la interfaz del panel web como a los mensajes formateados en el **Registro de Actividad (Logs)**.

---

## 4. Configuración de Proxy (Multi-Proxy)

TelegramDL permite conectarse a Telegram a través de servidores proxy **SOCKS5**, **MTProto** o **HTTP**, con soporte para gestionar múltiples proxies guardados:

- **Activar / Desactivar Proxy**: Interruptor principal para habilitar o deshabilitar la conexión por proxy.
- **Importar por enlace (`telegramdl://`)**:
  - Campo de entrada rápida para pegar enlaces de proxy en formato URL Scheme (ejemplo: `telegramdl://socks?server=1.1.1.1&port=1080&user=admin&pass=1234`).
  - Al presionar `Enter` o el botón `+`, verifica la disponibilidad del proxy, muestra los milisegundos de latencia y lo añade a la base de datos de proxies guardados.
- **Añadir Proxy Manualmente**:
  - Formulario independiente para ingresar Tipo (`SOCKS5`, `MTProto`, `HTTP`), Servidor/Host, Puerto, Usuario, Contraseña o Secreto.
  - Al presionar el botón `+`, se realiza la comprobación de conectividad. Si responde con éxito, se añade a la lista y se limpia el formulario.
- **Lista de Proxies Guardados**:
  - Muestra todos los proxies almacenados en SQLite en una cuadrícula compacta de 2 columnas.
  - Cada proxy muestra un **círculo selector (radio)** para activarlo al instante con un clic, el servidor/host y la latencia en milisegundos (o mensaje amigable si no responde).
  - Botón de **Información `(i)`**: Abre un modal flotante compacto donde puedes editar sus datos, eliminar el proxy de la base de datos o hacer clic en **Compartir** para copiar su enlace `telegramdl://` al portapapeles.

:::info[Configuración de Proxy en el Inicio de Sesión]
Tanto en el asistente de inicio de sesión de Telegram como en la pantalla de acceso remoto, dispones de un botón rápido de **Proxy** para configurar y probar tu conexión antes de autenticarte, garantizando acceso en redes restringidas.
:::

---

## 5. Acceso Remoto

Permite controlar TelegramDL desde otros dispositivos (smartphones, tablets u otras computadoras) a través de un navegador web o mediante llamadas a la API REST.

- **Token de acceso Bearer**: Token secreto de autenticación generado por el servidor.
- **Opciones disponibles**:
  - **Mostrar / Ocultar**: Permite visibilizar el token en pantalla.
  - **Copiar**: Copia el token directamente al portapapeles.
  - **Regenerar token**: Invalida el token anterior y genera uno nuevo.
  - **Enviármelo a Telegram**: Envía una copia del token directamente a la conversación de **Mensajes guardados** de tu cuenta de Telegram con un solo clic, permitiéndote copiarlo cómodamente desde tu móvil.
  - **Permitir acceso desde la red**: Interruptor que cambia la dirección de escucha entre `127.0.0.1` (solo este equipo) y `0.0.0.0` (todas las interfaces de red). Al guardar, el panel avisa de que debes **reiniciar TelegramDL** para aplicar la nueva dirección. Si la dirección está fijada con la variable de entorno `TGDL_BIND_HOST` o `BIND_HOST`, el interruptor no puede modificarla.

:::tip[Recomendación de Seguridad]
No expongas la IP y puerto de TelegramDL directamente a internet sin protección. Utiliza una red VPN como [Tailscale](https://tailscale.com) o un túnel seguro como Cloudflare Tunnel para un acceso remoto protegido.
:::

---

## 5. Notificaciones por Telegram y Descarga

TelegramDL puede enviarte notificaciones push instantáneas a tu teléfono o computadora cuando se completan descargas, ocurren errores o se vacía la cola de trabajo, utilizando un **bot privado de Telegram**.

```mermaid
sequenceDiagram
    autonumber
    actor Usuario
    participant BotFather as Telegram @BotFather
    participant App as TelegramDL
    participant TelegramAPI as API Bot Telegram
    
    Usuario->>BotFather: /newbot
    BotFather-->>Usuario: Token HTTP API (123456789:ABC...)
    Usuario->>App: Activar notificaciones y pegar Token
    Usuario->>TelegramAPI: Enviar /start al nuevo Bot
    Usuario->>App: Hacer clic en "Detectar chat"
    App->>TelegramAPI: GET /getUpdates
    TelegramAPI-->>App: Chat ID detectado (ej: 987654321)
    App-->>Usuario: Muestra "Chat detectado"
    Usuario->>App: Hacer clic en "Enviar prueba"
    App->>TelegramAPI: POST /sendMessage (Notificación de prueba)
    TelegramAPI-->>Usuario: Mensaje de prueba recibido en Telegram
```

### Guía Paso a Paso: Cómo Crear y Configurar tu Bot de Notificaciones

#### Paso 1: Crear el Bot en Telegram con @BotFather
1. Abre tu aplicación de Telegram y busca el contacto oficial **`@BotFather`** (o haz clic en [https://t.me/BotFather](https://t.me/BotFather)).
2. Inicia el chat y envía el comando `/newbot`.
3. `@BotFather` te pedirá un **nombre** para el bot (ejemplo: `Notificador TelegramDL`).
4. A continuación, te pedirá un **nombre de usuario (username)** único que debe terminar en `bot` (ejemplo: `mi_tgdown_bot` o `MiTgDownNotifierBot`).
5. `@BotFather` te responderá con un mensaje de confirmación que contiene el **Token de acceso HTTP API**. El token tiene un formato similar a:
   `123456789:ABCdefGHIjklMNOpqrsTUVwxyz`

#### Paso 2: Introducir el Token en TelegramDL
1. En TelegramDL, ve a **Ajustes** -> **Notificaciones por Telegram y Descarga**.
2. Marca la casilla **"Activar notificaciones"**.
3. Pega el token recibido en el campo **Token del bot**.

#### Paso 3: Iniciar la Conversación y Detectar el Chat
1. En tu aplicación de Telegram, abre el chat con el bot que acabas de crear y presiona el botón **`INICIAR`** o envíale el comando `/start`. *(Este paso es obligatorio para que Telegram permita al bot enviarte mensajes).*
2. En TelegramDL, haz clic en el botón **"Detectar chat"**.
3. TelegramDL consultará los eventos del bot y rellenará automáticamente el campo **ID del chat** con tu identificador numérico, mostrando el nombre de tu usuario.

#### Paso 4: Configurar Tema (Opcional) y Probar Conexión
- **ID del tema (opcional)**: Si deseas recibir las notificaciones en un canal o grupo con temas (topics), puedes especificar el `message_thread_id` en este campo. Para chats privados convencionales, déjalo vacío.
- Haz clic en **"Enviar prueba"**: TelegramDL enviará un mensaje de prueba a tu chat para confirmar que la integración funciona correctamente.

#### Paso 5: Configurar el Modo de Renombrado de Archivos Recibidos
- **Nombre de archivos recibidos**: Puedes elegir entre **Automático** y **Manual (seleccionar entre caption y original)**.
  - Al enviarle enlaces de Telegram o subir/reenviar archivos multimedia (vídeos, audios, documentos, fotos) a tu bot, este los añadirá a la cola de descargas.
  - En modo **Manual**, si el archivo incluye un pie de foto (*caption*), el bot te enviará un mensaje interactivo con dos botones (`Nombre original` y `Caption`) para que elijas con cuál guardarlo.

#### Paso 6: Controlar las Descargas desde el Bot
Además de añadir enlaces, el bot permite gestionar la cola y consultar el historial desde el propio chat:

- **`/status`**: Muestra una barra visual de progreso, velocidad, tiempo estimado (ETA) y contador de tareas. El mensaje se actualiza en tiempo real cada 5 segundos durante 1 minuto y luego se borra automáticamente para mantener limpio el historial del chat.
- **`/history`**: Abre el historial paginado de descargas terminadas, con una ficha por entrada y botones para reintentar o eliminar.
- **`/skip`**: Omite la descarga en curso (o la primera en cola si no hay ninguna activa).
- **`/pause`**: Pausa toda la cola activa; si no hay descargas activas y sí pausadas, las reanuda.
- **`/cancel`**: Cancela todas las descargas activas, en cola y pausadas.

Consulta la guía del [Sistema de Notificaciones](/TelegramDL/notifications) para el detalle de cada comando.

#### Control Rápido desde la Barra Lateral
Una vez configurado el bot en Ajustes, puedes activar o desactivar el envío de alertas automáticas en cualquier momento presionando el botón **«Avisos del bot»** (icono de bot) en la barra lateral izquierda del panel.

---

## 6. Datos y Respaldo

Permite respaldar y administrar la información almacenada en el sistema:

- **Exportar escucha**: Descarga un archivo JSON (`tgdown-escucha-*.json`) con la lista completa de chats vigilados en el Modo Escucha, incluyendo sus nombres, reglas y filtros configurados.
- **Importar escucha**: Permite restaurar o fusionar un archivo de configuración de escucha previo. La importación conserva los chats existentes y añade o actualiza los del archivo importado.
- **Limpiar historial**: Elimina de la base de datos el historial de descargas completadas, omitidas, fallidas y canceladas.
  
:::note
La acción de limpiar historial **nunca elimina los archivos físicos** descargados en el disco duro.
:::

---

## 8. Opciones Adicionales de la Barra Lateral

- **Cerrar al terminar**: Al activar el interruptor «Cerrar al terminar» en la barra lateral, la aplicación o ventana se cerrará automáticamente 10 segundos después de que la cola de descargas quede totalmente vacía. *(Ajuste temporal por sesión)*.
- **Apagar al terminar**: Al activar el interruptor «Apagar al terminar» en la barra lateral, el equipo se apagará automáticamente 15 segundos después de que la cola de descargas quede totalmente vacía. Mientras esté activo, se mostrará una cuenta atrás en vivo. *(Ajuste temporal por sesión)*.
- **Avisos del bot**: Botón rápido para activar o desactivar en cualquier momento los avisos y alertas enviados por tu bot de Telegram.
- **Sonido de la app**: Activa o desactiva las alertas sonoras al finalizar una descarga (tanto en el panel web como en las notificaciones del System Tray al estar minimizado).
- **Cerrar sesión de Telegram**: Cierra de forma segura la sesión activa de Telegram sin borrar tus ajustes locales ni la base de datos.

:::tip[Guía Completa de Notificaciones]
Para información detallada sobre cómo configurar y activar/desactivar las alertas del bot, tonos del panel o notificaciones del System Tray, consulta la guía del [Sistema de Notificaciones](/TelegramDL/notifications).
:::


---

## Userbot

El apartado **Userbot** permite controlar TelegramDL desde tu propia cuenta de Telegram mediante comandos MTProto. Es independiente del bot tradicional de notificaciones y no requiere crear un bot con @BotFather ni introducir un token.

- **Activar Userbot**: habilita o deshabilita el procesamiento de comandos enviados desde tu propia cuenta de Telegram.
- **Tiempo de eliminación de mensajes**: establece cuánto tiempo permanecen visibles las respuestas del Userbot. El valor predeterminado es **10 segundos** y el rango permitido es de **1 a 3600 segundos**. El valor `0` se ajusta al valor predeterminado de 10 segundos; no mantiene los mensajes indefinidamente.
- **Enviar prueba**: envía un mensaje de prueba a **Mensajes guardados** para comprobar que el Userbot puede enviar mensajes.

Los mensajes que contienen comandos se eliminan después de procesarlos. Las respuestas se eliminan automáticamente al cumplirse el tiempo configurado.

Los comandos utilizan el prefijo `-` (por ejemplo, `-status`). Para ver todos los comandos, su sintaxis y ejemplos de uso, consulta [Comandos del Userbot](/TelegramDL/userbot-commands).
