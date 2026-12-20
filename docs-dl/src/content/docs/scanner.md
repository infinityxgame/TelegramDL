---
title: Escáner Histórico y Buscador por Chats
description: Guía de uso del escáner histórico de TelegramDL para buscar y descargar archivos multimedia pasados en chats, grupos y bots.
---

El **Escáner Histórico** de TelegramDL permite inspeccionar el historial de cualquier chat, supergrupo, canal o bot al que tengas acceso para encontrar y descargar contenido multimedia antiguo publicado en el pasado.

---

## ¿Cómo Funciona el Escáner Histórico?

El motor del escáner (`pkg/scanner/scanner.go`) se conecta directamente a la API MTProto de Telegram para recorrer secuencialmente los mensajes del chat objetivo:

```mermaid
flowchart TD
    Target[Objetivo: Chat ID, Bot o Enlace] --> Resolve{Resolver Objetivo}
    Resolve -->|Válido| ScanBatch[Inspeccionar Lote de Mensajes MTProto]
    ScanBatch --> FloodCheck{¿Protección FLOOD_WAIT?}
    FloodCheck -->|Pausa Automática| ScanBatch
    FloodCheck -->|Mensajes Leídos| FilterEngine[Motor de Filtros]
    FilterEngine --> TypeFilter{Filtro por Tipo}
    TypeFilter -->|Foto / Video / Audio / Doc / Sticker| DateFilter{Filtro por Fechas}
    DateFilter --> SizeFilter{Filtro por Tamaño}
    SizeFilter --> ResultsTable[Tabla de Resultados Filtrados]
    ResultsTable --> NameMode[Selección de Nombre: Caption o Original]
    NameMode --> QueueDownload[Encolar en Motor de Descargas]
```

### Protección contra Límites de Velocidad (FLOOD_WAIT)
Telegram impone restricciones estrictas cuando se realizan consultas masivas al historial. El escáner de TelegramDL aplica pausas inteligentes calculadas automáticamente entre cada bloque de mensajes inspeccionados, protegiendo tu cuenta contra bloqueos temporales.

---

## Identificación del Objetivo (Target)

En el campo **"ID de Chat, Bot o Enlace"** puedes introducir cualquier origen válido:

| Tipo de Objetivo | Ejemplo | Descripción |
| :--- | :--- | :--- |
| **ID Numérico de Supergrupo/Canal** | `-1001234567890` | Canal o grupo privado o público por su ID. |
| **Nombre de Usuario (@Username)** | `@nombre_bot` o `@nombre_canal` | Bots, canales o chats públicos usando su alias. |
| **Enlace Directo de Telegram** | `https://t.me/c/123456789/500` | Enlace a un mensaje específico o canal. |

---

## Filtros Avanzados de Búsqueda

Puedes afinar los resultados con filtros combinados que se procesan al instante:

### 1. Rango de Fechas por Defecto y Personalización
- **Rango por Defecto (3 Meses)**: Al abrir el escáner, las fechas se inicializan automáticamente con un rango de **3 meses** (la fecha *Hasta* se fija en el día actual y *Desde* en 3 meses hacia el pasado). Esto previene búsquedas involuntarias del chat completo y evita posibles bloqueos por `FLOOD_WAIT`.
- **Personalización Libre**: Puedes modificar las fechas *Desde* y *Hasta* en cualquier momento para ajustar el rango de búsqueda según tus necesidades.
- **Caché Inteligente por Rangos**: El motor del escáner almacena en caché los mensajes ya escaneados por chat. Si amplías el rango (por ejemplo, para inspeccionar un 4.º mes atrás), el sistema únicamente solicita a Telegram los días faltantes. Los elementos fuera del rango seleccionado actualmente se ocultan de la vista, pero se conservan en la caché de la sesión.

### 2. Filtros por Tipo de Archivo
Marca o desmarca los tipos de contenido que deseas incluir en los resultados:
- **Fotos**: Imágenes y capturas directas.
- **Vídeos**: Vídeos, clips y películas.
- **Audios**: Canciones, notas de voz y pistas musicales.
- **Documentos**: Archivos comprimidos (`.zip`, `.rar`, `.7z`), PDFs, APKs, etc.
- **Stickers**: Stickers estáticos y animados.

### 3. Filtros por Tamaño de Archivo
- **Tamaño Mínimo** y **Tamaño Máximo**: Define límites de tamaño con selector de unidad (`B`, `KB`, `MB`, `GB`).
- *Nota*: Si se dejan en blanco, el filtro permanece abierto y muestra archivos de cualquier tamaño.

### Reactividad Instantánea en Cliente
Al cambiar las opciones de fecha, tipo o tamaño tras realizar una búsqueda, los resultados de la tabla se filtran en tiempo real sin requerir una nueva petición al servidor.

---

## Ordenación Dinámica de Resultados

La tabla de resultados permite ordenar los elementos haciendo clic directamente sobre los encabezados de las columnas:

- **Por Defecto**: Muestra los mensajes más recientes primero (orden por fecha descendente).
- **Tipo de Archivo**: Al hacer clic en el encabezado *Tipo*, ordena los elementos según la jerarquía: **Audio → Documentos → Fotos → Stickers → Videos** (y en orden inverso al pulsar de nuevo).
- **Nombre de Archivo**: Ordenación alfabética ascendente (A-Z) y descendente (Z-A).
- **Fecha**: Alterna entre mensajes más recientes primero y más antiguos primero.
- **Tamaño**: Ordena de mayor a menor tamaño o de menor a mayor.

---

## Selección y Personalización de Nombres de Archivo

TelegramDL te permite elegir la regla de nombre de los archivos antes de enviarlos a la cola de descargas:

### Selección Individual por Archivo
En la columna **Nombre** de la tabla de resultados, cada elemento cuenta con un botón de configuración que despliega las opciones disponibles:
- **Caption (Leyenda)**: Usa el texto o pie de foto del mensaje como nombre de archivo.
- **Original**: Aplica el nombre de archivo original asignado al subirlo a Telegram.

### Cambiar Nombre Masivo
En la barra superior de herramientas de la tabla se encuentra el botón **"Nombre"**:
- **Usar Caption**: Asigna la leyenda a todos los archivos visibles en la tabla que tengan pie de foto disponible.
- **Usar Original**: Aplica el nombre original a todos los archivos de la tabla.

---

## Acciones de Descargar y Paginación

- **Selección Múltiple**: Puedes marcar casillas individuales o usar el botón **"Seleccionar todos" / "Deseleccionar todos"**.
- **Descargar seleccionados**: Encola únicamente los elementos marcados.
- **Descargar todos**: Encola la totalidad de los archivos filtrados en pantalla.
- **Paginación**: Permite organizar la vista de resultados en páginas de **10, 25, 50 o 100** elementos por página para una navegación fluida.


---

## Descarga de contenido efímero mediante botones inline

El escáner puede detectar mensajes que no contienen un archivo descargable directamente, pero incluyen botones inline que, al pulsarlos, desbloquean o entregan contenido multimedia efímero.

- **Identificación de botones**: estos elementos aparecen en los resultados como acciones de desbloqueo y no como archivos normales. Por eso no se incluyen en las casillas de selección ni en las acciones **Descargar seleccionados** o **Descargar todos**.
- **Desbloquear contenido**: utiliza el botón de acción de la fila correspondiente para pulsar el botón inline del mensaje. Si Telegram devuelve archivos, TelegramDL los incorpora a la cola de descargas.
- **Descargas normales**: los archivos que ya están visibles en el mensaje siguen descargándose con las acciones habituales; el botón de desbloqueo es una operación independiente.

### Activar o desactivar el desbloqueo automático

En el formulario para añadir una descarga mediante enlace, el botón cuadrado con el icono de mensaje controla la opción **Desbloquear botones del mensaje (efímero)**:

- **Activado**: al añadir un enlace a un mensaje compatible, TelegramDL intenta pulsar sus botones inline y añadir el contenido devuelto a la cola.
- **Desactivado**: se añade únicamente el archivo que ya está visible en el mensaje; no se pulsan los botones inline.

La opción se guarda en la configuración local y conserva su estado al reiniciar TelegramDL. El botón muestra visualmente si la función está activa; pasa el cursor sobre él para consultar su nombre y estado.

:::caution[Disponibilidad del contenido]
El desbloqueo depende de que el mensaje siga accesible y de que Telegram todavía permita ejecutar el botón. TelegramDL no puede recuperar contenido que el origen haya eliminado o que ya no esté disponible. El resultado de pulsar el botón se procesa como una nueva descarga y queda sujeto a las condiciones normales de la cola.
:::
