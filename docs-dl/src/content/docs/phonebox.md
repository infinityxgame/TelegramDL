---
title: Integración con PhoneBox
description: Consulta el estado de las descargas de TelegramDL desde un panel PhoneBox en tu dispositivo Android.
---

TelegramDL puede compartir el estado de sus descargas con [PhoneBox](https://github.com/ersinkoc/phonebox), una aplicación que convierte un teléfono Android en un panel auxiliar para tu computadora. Una vez instalado y activado el plugin de TelegramDL en PhoneBox, las descargas aparecen en los widgets del panel del teléfono.

La integración no requiere introducir direcciones, tokens ni configurar conexiones manualmente: TelegramDL detecta PhoneBox en el mismo equipo.

## Requisitos

- Una versión de TelegramDL que incluya la integración con PhoneBox.
- [PhoneBox 0.11.5 o posterior](https://github.com/ersinkoc/phonebox/releases).
- Un dispositivo con **Android 10 o posterior**.
- PhoneBox instalado y conectado entre la computadora y el teléfono, mediante USB o Wi-Fi.

## Descargar el plugin

Descarga el paquete ZIP del plugin:

[**Descargar TelegramDL para PhoneBox (ZIP)**](https://github.com/infinityxgame/TelegramDL/raw/refs/heads/main/extras/phonebox-plugin/telegramdl-phonebox-1.0.0.zip)

No descomprimas el archivo. PhoneBox recibe directamente el ZIP desde su panel de configuración.

## Instalar y activar el plugin

1. Abre la interfaz de configuración de PhoneBox en la computadora. Normalmente está disponible en [http://127.0.0.1:8765](http://127.0.0.1:8765).
2. Entra en **Settings → General → Plugins**.
3. Selecciona **Install** y elige el archivo `telegramdl-phonebox-1.0.0.zip` que descargaste.
4. PhoneBox mostrará la información del plugin y los datos que solicita leer. Comprueba que el valor solicitado sea `telegramdl.status` y confirma la instalación.
5. En la lista de plugins, activa el interruptor de **TelegramDL**. Los plugins se instalan desactivados hasta que el usuario los habilita.
6. Ve a **Settings → Layout → Add a widget → Plugins**.
7. Añade uno de los widgets de TelegramDL al diseño. Guarda los cambios.

## Widgets disponibles

### Downloads

Muestra una vista detallada de las descargas:

- Archivos en curso y en cola, con su estado y porcentaje de progreso.
- Velocidad de descarga y tiempo estimado restante cuando están disponibles.
- Gráfico de velocidad.
- Resumen de tareas activas, pendientes, pausadas, completadas y fallidas.
- Espacio libre y capacidad total del disco.
- Historial reciente de descargas terminadas.

En sus opciones puedes mostrar u ocultar los nombres de los archivos, incluir o no las descargas finalizadas, activar o desactivar el gráfico y cambiar el color de acento.

### Summary

Es una tarjeta compacta que muestra el progreso general, la velocidad total y la cantidad de descargas pendientes. También permite elegir si se muestra el nombre del archivo y cambiar el color de acento.

## Cómo funciona

Cuando TelegramDL está abierto, comprueba periódicamente si PhoneBox está disponible y si el plugin **TelegramDL** está activado. Si ambas condiciones se cumplen, envía el estado de las descargas al agente local de PhoneBox. No hay que iniciar una conexión desde Android ni configurar un puerto manualmente.

PhoneBox distribuye después los datos autorizados a los paneles de los dispositivos emparejados. El flujo es:

```mermaid
flowchart LR
    A[TelegramDL en la computadora] -->|Estado de descargas| B[PhoneBox local]
    B -->|Panel sincronizado| C[Teléfono Android]
    C --> D[Widget Downloads o Summary]
```

La comunicación entre TelegramDL y PhoneBox se realiza mediante la dirección local `127.0.0.1`; ese envío no sale directamente del equipo. PhoneBox es quien muestra la información en el teléfono emparejado.

TelegramDL actualiza los datos cuando cambia el estado y envía comprobaciones periódicas para mantenerlos vigentes. Si cierras TelegramDL o desactivas el plugin, el estado compartido se limpia o deja de actualizarse.

## Privacidad

La integración está diseñada para enviar información únicamente cuando el plugin está instalado y activado en PhoneBox.

TelegramDL comparte los nombres de archivo, tamaños, progreso, velocidad, estados y estadísticas de espacio en disco. **No envía rutas locales, nombres de chats, información de la cuenta de Telegram ni claves de sesión** mediante esta integración.

PhoneBox necesita recibir esos datos para poder mostrarlos en el dispositivo emparejado. Si prefieres no mostrar nombres en el panel, desactiva **Show file names** en las opciones del widget correspondiente. Esta opción oculta los nombres en la interfaz del widget; no cambia los datos que TelegramDL entrega al agente local de PhoneBox.

Si desactivas el plugin en PhoneBox, TelegramDL deja de enviarle el estado. Si no tienes PhoneBox instalado o abierto, TelegramDL continúa funcionando normalmente.

## Solución de problemas

- **El plugin no aparece en PhoneBox:** comprueba que instalaste el ZIP desde **Settings → General → Plugins** y que PhoneBox es la versión 0.11.5 o posterior.
- **El widget no aparece en el catálogo:** confirma que el plugin está activado y vuelve a abrir **Settings → Layout → Add a widget → Plugins**.
- **El widget aparece vacío:** abre TelegramDL en la misma computadora, verifica que el plugin esté activado y espera unos segundos a que se detecte PhoneBox y se envíe el primer estado.
- **El teléfono no muestra el panel actualizado:** comprueba que el teléfono esté emparejado y conectado a PhoneBox y que el diseño guardado incluya el widget.
- **La integración no se inicia:** verifica que estás utilizando una versión de TelegramDL que incluya el soporte para PhoneBox.

Para obtener ayuda sobre la instalación, conexión del teléfono o funcionamiento general de PhoneBox, consulta el [repositorio y la documentación de PhoneBox](https://github.com/ersinkoc/phonebox).
