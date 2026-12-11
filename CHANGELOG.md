# TelegramDL Changelog

All notable changes to TelegramDL are documented in this file.
Todas las novedades de TelegramDL se documentan en este archivo.

## [2.7.8] - 2026-12-11

### English

#### Added
- **Bot speed command:** Added `/speed` to check and change TelegramDL's global download speed limit directly from the Telegram bot.
  - `/speed` displays the current limit.
  - `/speed 5MB` sets the global limit to 5 MB/s.
  - `/speed 0` removes the limit and restores unlimited downloads.
  - Supported units: `B`, `KB`, `MB`, and `GB`.
  - Example:
    ```text
    /speed
    /speed 5MB
    /speed 0
    ```
- **In-app release notes:** TelegramDL now displays release notes inside the application, in English or Spanish according to the selected interface language.

#### Improved
- **Immediate speed-limit synchronization:** Changes made with `/speed` are immediately reflected in Settings and the sidebar, even when no download is active. The interface no longer has to wait for another download chunk.

### Español

#### Añadido
- **Comando de velocidad del bot:** Se añadió `/speed` para consultar y modificar el límite global de velocidad de descarga de TelegramDL directamente desde el bot de Telegram.
  - `/speed` muestra el límite actual.
  - `/speed 5MB` establece el límite global en 5 MB/s.
  - `/speed 0` elimina el límite y restablece las descargas sin restricciones.
  - Unidades admitidas: `B`, `KB`, `MB` y `GB`.
  - Ejemplo:
    ```text
    /speed
    /speed 5MB
    /speed 0
    ```
- **Novedades dentro del programa:** TelegramDL ahora muestra las notas de cada versión dentro de la aplicación, en inglés o español según el idioma seleccionado en la interfaz.

#### Mejorado
- **Sincronización inmediata del límite de velocidad:** Los cambios realizados con `/speed` se reflejan inmediatamente en Ajustes y en la barra lateral, incluso cuando no hay descargas activas. La interfaz ya no necesita esperar a que se complete otro fragmento de descarga.
