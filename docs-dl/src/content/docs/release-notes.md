---
title: Notas de versión
description: Historial de versiones y cambios publicados de TelegramDL.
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
