---
title: Release Notes
description: TelegramDL version history and release changelogs.
---

## Version 3.0.0 · 2026-12-23

#### <span class="release-section-icon" aria-hidden="true">✧</span> New features
1. **Two interface layouts: Classic and Obsidian**
   - Choose between **Classic** and **Obsidian** under **Settings > Themes and color > Dashboard layout**, independently of the accent color and color theme. The selection is saved locally in the browser and applied before the panel renders.
   - **Classic** keeps TelegramDL's traditional dashboard: sidebar, main download box, live activity list, and recent history.
   - **Obsidian** reorganizes the panel as a media workspace: an icon rail with navigation and session quick controls, a compact download composer, session statistics, a disk usage bar, an activity pipeline of cards with circular progress, a history collection grid, and a live queue inspector. A status bar shows the service connection, active limit, speed, account, and version.
   - Both layouts share the same engine, settings, and color palettes; the selected theme now drives the accents and surfaces of the Obsidian layout as well..

2. **History thumbnails with FFmpeg**
   - Optional **Show thumbnails / Hide thumbnails** button in the Obsidian history collection generates previews for photos, images, videos, and audio files with embedded cover art.
   - The setting is persisted in SQLite and disabled by default. Before enabling it, the panel checks `GET /api/thumbnails/status`; if FFmpeg is unavailable, an installation help dialog shows only the command for the platform of the computer running the server (Windows, macOS, or Linux), with a button to copy it to the clipboard.
   - Previews are generated on demand by the server and cached as JPEG in `~/.tgdown/thumbnails` (up to 320 x 320 px, preserving aspect ratio). Video captures skip the first second to avoid black frames; audio without cover art and unsupported types are marked so they are not retried repeatedly.
   - History items without a preview keep their file-type icon. Deleting an entry, clearing history, or clearing the listener removes its cached preview.
   - Added REST endpoints `GET /api/thumbnails/status` and `GET /api/downloads/thumbnail?id=...` (authenticated, returns the cached `image/jpeg`).

3. **File-type icons and extension badges in history**
   - History rows in Classic and history cards in Obsidian now show an icon and extension label according to the file type: video, audio, image, executable, sticker, document, archive, or generic file.

#### <svg class="release-section-icon" xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M4.5 16.5c-1.5 1.26-2 5-2 5s3.74-.5 5-2c.71-.84.7-2.13-.09-2.91a2.18 2.18 0 0 0-2.91-.09z"/><path d="m12 15-3-3a22 22 0 0 1 2-3.95A12.88 12.88 0 0 1 22 2c0 2.72-.78 7.5-6.05 11A22 22 0 0 1 12 15z"/><path d="M9 12H4s.55-3.03 2-4c1.62-1.08 5 0 5 0"/><path d="M12 15v5s3.03-.55 4-2c1.08-1.62 0-5 0-5"/><circle cx="16" cy="8" r="2"/></svg> Improvements
1. **Collapsible sidebar in Classic**
   - Added a toggle to collapse and expand the Classic sidebar, with the state remembered between sessions (`tgdl_sidebar_collapsed`).
   - The collapsed sidebar keeps icon-only navigation with tooltips and quick controls, including a compact power-off button. Expanded/collapsed transitions and spacing were refined across themes, including the active item indicator in Twilight Comet.

---

## Version 2.8.1 · 2026-12-20

#### <span class="release-section-icon" aria-hidden="true">✧</span> New features
1. **Ephemeral message content**
   - Detect inline callback buttons in the Historical Scanner that can unlock or deliver ephemeral media.
   - Unlock content directly from scanner results; returned files are added to the download queue.
   - Automatically press compatible message buttons when adding a message link, with an option to disable this behavior.
   - Capture ephemeral media delivered through Telegram's dedicated MTProto updates in Listener Mode, respecting each monitored chat's automatic-download or manual-detection setting.

#### <svg class="release-section-icon" xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M4.5 16.5c-1.5 1.26-2 5-2 5s3.74-.5 5-2c.71-.84.7-2.13-.09-2.91a2.18 2.18 0 0 0-2.91-.09z"/><path d="m12 15-3-3a22 22 0 0 1 2-3.95A12.88 12.88 0 0 1 22 2c0 2.72-.78 7.5-6.05 11A22 22 0 0 1 12 15z"/><path d="M9 12H4s.55-3.03 2-4c1.62-1.08 5 0 5 0"/><path d="M12 15v5s3.03-.55 4-2c1.08-1.62 0-5 0-5"/><circle cx="16" cy="8" r="2"/></svg> Improvements
1. **Ephemeral download controls**
   - The release workflow can send the version's English and Spanish changelog to a configured Telegram chat or topic when the corresponding secrets are provided.
   - Added a message-button toggle beside the download URL field. Its state is saved locally and restored after restarting TelegramDL.
   - Callback-only scanner results are kept separate from regular file selection and bulk download actions.

---

## Version 2.8.0 · 2026-12-19

#### <span class="release-section-icon" aria-hidden="true">✧</span> New features
1. **PhoneBox integration**
   - Share download status with [PhoneBox](https://github.com/ersinkoc/phonebox) on the same computer so active and queued downloads can be viewed from an Android panel.
   - Automatically detects PhoneBox and sends data only while the TelegramDL plugin is installed and enabled in PhoneBox, over the local loopback interface (`127.0.0.1`); no tokens, ports, or addresses need to be configured.
   - Includes a PhoneBox plugin package (`extras/phonebox-plugin/telegramdl-phonebox-1.0.0.zip`) with two widgets:
     - **Downloads**: detailed view of active and queued downloads, progress, speed, ETA, speed graph, task counts, disk space, and recent history.
     - **Summary**: compact tile with overall progress, total speed, and pending downloads.
   - Widgets support options such as showing or hiding file names, including or excluding finished downloads, toggling the speed graph, and changing the accent color.
   - Data is exchanged with PhoneBox only locally. TelegramDL does not send local file paths, chat names, Telegram account information, or session keys; shared status expires automatically if TelegramDL stops unexpectedly.

#### <svg class="release-section-icon" xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M4.5 16.5c-1.5 1.26-2 5-2 5s3.74-.5 5-2c.71-.84.7-2.13-.09-2.91a2.18 2.18 0 0 0-2.91-.09z"/><path d="m12 15-3-3a22 22 0 0 1 2-3.95A12.88 12.88 0 0 1 22 2c0 2.72-.78 7.5-6.05 11A22 22 0 0 1 12 15z"/><path d="M9 12H4s.55-3.03 2-4c1.62-1.08 5 0 5 0"/><path d="M12 15v5s3.03-.55 4-2c1.08-1.62 0-5 0-5"/><circle cx="16" cy="8" r="2"/></svg> Improvements
1. **Documentation**
   - Added PhoneBox integration guides in Spanish and English, linked from the documentation sidebar.
   - Improved readability of the active sidebar item in the documentation light theme.

---

## Version 2.7.9 · 2026-12-17

#### <span class="release-section-icon" aria-hidden="true">✧</span> New features
1. **Telegram Userbot**
   - Control TelegramDL directly from your own Telegram account using MTProto, without creating a separate bot or configuring a Bot API token.
   - Use `-start` and `-help` to view available commands, `-status` to check download activity, and `-speed` to view or change the global speed limit.
   - Manage the download queue with `-pause`, `-skip`, and `-cancel` (also available as `-cancelall` and `-cancel_all`).
   - Reply to a message containing media with `-download` to add it to the download queue.
   - Configure automatic deletion of Userbot replies (10 seconds by default).

#### <svg class="release-section-icon" xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M4.5 16.5c-1.5 1.26-2 5-2 5s3.74-.5 5-2c.71-.84.7-2.13-.09-2.91a2.18 2.18 0 0 0-2.91-.09z"/><path d="m12 15-3-3a22 22 0 0 1 2-3.95A12.88 12.88 0 0 1 22 2c0 2.72-.78 7.5-6.05 11A22 22 0 0 1 12 15z"/><path d="M9 12H4s.55-3.03 2-4c1.62-1.08 5 0 5 0"/><path d="M12 15v5s3.03-.55 4-2c1.08-1.62 0-5 0-5"/><circle cx="16" cy="8" r="2"/></svg> Improvements
1. **More reliable Listener downloads**
   - Listener items remain available if the download engine is unavailable or rejects a task, instead of disappearing before the queue accepts them.
   - Improved retry and recovery behavior for temporary download errors, including expired Telegram file references.
   - Failed or unavailable messages remain in the download history so they can be reviewed and retried when possible.
   - The clear-list confirmation now explains that associated download records and temporary partial data are also removed.

2. **Settings and documentation**
   - Added an About section with the application version, developer, and repository link.
   - Added dedicated Userbot command documentation in Spanish and English.

---

## Version 2.7.8 · 2026-12-11

#### <span class="release-section-icon" aria-hidden="true">✧</span> New features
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

#### <svg class="release-section-icon" xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M4.5 16.5c-1.5 1.26-2 5-2 5s3.74-.5 5-2c.71-.84.7-2.13-.09-2.91a2.18 2.18 0 0 0-2.91-.09z"/><path d="m12 15-3-3a22 22 0 0 1 2-3.95A12.88 12.88 0 0 1 22 2c0 2.72-.78 7.5-6.05 11A22 22 0 0 1 12 15z"/><path d="M9 12H4s.55-3.03 2-4c1.62-1.08 5 0 5 0"/><path d="M12 15v5s3.03-.55 4-2c1.08-1.62 0-5 0-5"/><circle cx="16" cy="8" r="2"/></svg> Improvements
1. **Immediate speed-limit synchronization**
   - Changes made with `/speed` are immediately reflected in Settings and the sidebar, even when no download is active.
