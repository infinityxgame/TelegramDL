---
title: Features & Download Engine
description: Overview of TelegramDL's download capabilities and architecture.
---

**TelegramDL** is specifically engineered to maximize speed, reliability, and flexibility when downloading media from Telegram.

---

## Flexible Authentication and Stable Connectivity

- **Two sign-in methods**: log in with your phone number or by scanning a **QR code** from Telegram. You can switch methods without restarting the application.
- **NTP-synchronized clock**: TelegramDL corrects the clock offset before creating the MTProto client, preventing session failures and premature QR expiry.
- **Supervised connection**: if the direct transport is unavailable, it retries over WebSocket; reconnects do not force you to authenticate again.
- **Persistent session**: the `WAITING_CODE` or `WAITING_2FA` stage survives a reconnect, and a temporary outage is shown as `CONNECTING` instead of restarting the wizard.
- **Alternative code delivery**: if Telegram offers another delivery method, the wizard lets you request it manually.

See [Connection & Authentication](/TelegramDL/en/connection-auth/) for the full flow and troubleshooting.

---

## Supported Link Formats

TelegramDL features an intelligent URL parser (`pkg/downloader/parser.go`) that handles direct messages, continuous ranges, and forum topics:

| Link Format | Type | Description |
| :--- | :--- | :--- |
| `https://t.me/c/2121902112/31449` | Single private channel message | Downloads media from message `31449` |
| `https://t.me/c/2121902112/31449-31455` | **Message Range** | Queues all messages from `31449` to `31455` |
| `https://t.me/publicchannel/1234` | Public channel or supergroup | Downloads message `1234` from public channel |
| `https://t.me/c/2121902112/450/455` | Topic message | Downloads message `455` within topic `450` |
| `https://t.me/publicchannel/s/1234` | Public story | Downloads story `1234` from the user or channel |
| `https://t.me/c/2121902112/s/1234` | Private channel story | Downloads story `1234` from the private channel |
| `https://t.me/publicchannel/s/100-110` | **Story range** | Queues stories from `100` through `110` |
| `@publicchannel/s` | **All active stories** | Queues every active story from the user or channel without knowing individual IDs |
| `https://t.me/publicchannel/s` | **All active stories** | Equivalent to the shortcut above; the `/stories` variant is also accepted |
| `https://t.me/c/2121902112/s` | **All active stories in a private channel** | Queues every active story visible in the private channel |
| `https://t.me/...1 https://t.me/...2` | **Batch Download** | Processes multiple links separated by space in sequential order |

### Batch Download of Multiple Links
The main download box supports pasting multiple links simultaneously in a single entry, separated by **spaces**, **newlines (Enter)**, **commas**, or **semicolons**. The system parses and queues them preserving their strict **sequential order** (the first link entered is queued and processed first).

### Story Download
In addition to messages, TelegramDL can download **Telegram stories** from users, channels, and supergroups you have access to:

- Supported formats: `https://t.me/user/s/ID`, `https://t.me/c/CHAT/s/ID`, the `?story=ID` variants (`https://t.me/user?story=ID` and `https://t.me/c/CHAT?story=ID`), and the `tg://story?peer=user&id=ID` scheme.
- You can request a single story or a range (`.../s/100-110`). Ranges obey the same **500 items per task** limit as messages.
- **If you don't have the link to a specific story**, request all active stories from the peer with the `@user/s` shortcut or its URL form `https://t.me/user/s`. For private channels use `https://t.me/c/CHAT/s`. The `/stories` variants are also accepted (`@user/stories`, `https://t.me/user/stories`, `https://t.me/c/CHAT/stories`) as well as the `tg://stories?peer=user` scheme (`tg://stories?peer=<id>` for private channels).
- When any of these links is processed, TelegramDL queries Telegram for the peer's live stories and queues **one task per active story**; no ID is needed. Only active stories are downloaded: expired, archived, or inaccessible ones are left out. If the peer has no active stories, the operation is rejected with an error message and no task is created.
- Each story is queued as an independent task with the same pause, resume, cancel, and progress controls as any download. Files are saved with the `historia_` prefix.
- If a story in the range or in the active-stories batch is no longer available or you lack permission to view it, it is discarded and the reason is recorded in the **Activity Log** without stopping the rest of the batch.

---

## Multi-Worker Chunk Download Engine

The download engine (`pkg/downloader/engine.go`) performs parallel segmented downloads directly over the MTProto protocol:

```mermaid
graph TD
    A[File in Telegram DC] --> B[512 KB Chunk Slicer]
    B --> W1[Worker 1]
    B --> W2[Worker 2]
    B --> W3[Worker 3]
    B --> W4[Worker 4...8]
    W1 --> D[Concurrent File.WriteAt]
    W2 --> D
    W3 --> D
    W4 --> D
    D --> E[Verified Output File]
```

### Engine Highlights:
1. **Per-file Concurrency**: Assigns up to 8 parallel workers per download, saturating your available network bandwidth.
2. **Global Concurrency Semaphore**: Throttles active tasks (`MaxConcurrentDownloads`, default 3 active tasks) to avoid rate limits.
3. **Deduplication Safeguards**: If a file already exists on disk with identical size, it is immediately marked as `skipped` (100% complete) without network transfer.
4. **Smoothed Speed Calculation**: Uses exponential moving averages to prevent misleading bandwidth spikes.

---

## Intelligent Chunk-based Resume

Unlike sequential download tools:

- Finished chunks are recorded in SQLite's `download_chunks` table.
- Active files are saved with a temporary `.temp` suffix.
- If network drops, your PC reboots, or a task is paused, **already downloaded chunks are never re-transferred**.
- Upon reaching 100% completion, the `.temp` file is seamlessly renamed to its final filename.

---

## Complete Task Management

From either the UI or the REST API, you can control any task at any time:

- **Pause**: Stops network transfer and frees up workers for queued tasks.
- **Resume**: Re-enqueues the task, continuing from the last downloaded chunk.
- **Cancel**: Aborts active network context and marks the item as cancelled.
- **Retry**: Re-queues any failed or cancelled downloads.
- **Delete**: Removes database records and optionally purges the file from disk.
- **Open File**: Opens the downloaded file directly with your system's default application.
- **Open Folder**: Opens your system file manager (Windows Explorer, macOS Finder, or Linux file manager) in the destination directory where the file was saved.
- **Clear History**: Purges completed, failed, or cancelled records while preserving downloaded files.

---

## History Thumbnails and File Icons

In the **Obsidian** layout, the history collection lets you enable previews of downloaded files and shows icons according to the file type:

- **Show / Hide thumbnails**: button in the history collection that enables or disables previews. The setting (`thumbnails_enabled`) is stored in SQLite, is disabled by default, and the panel remembers the change.
- **FFmpeg requirement**: thumbnails are generated by the server with **FFmpeg** on the computer running TelegramDL (not in the browser). If FFmpeg is unavailable, the panel opens installation help with the command for the server's platform: `winget install Gyan.FFmpeg` on Windows, `brew install ffmpeg` on macOS, and `apt`, `dnf`, or `pacman` on Linux. After installing it, restart the application so it is detected.
- **Supported types**: photos and images, videos (a frame is taken past the first second to avoid a black image), and audio with embedded cover art. Stickers, audio without cover art, and unsupported types show the file icon instead of a preview.
- **Cache and cleanup**: previews are generated on demand and saved as JPEG in `~/.tgdown/thumbnails`. Deleting a download, clearing history, or removing Listener Mode items deletes their cached previews.
- **File-type and extension icons**: both the history rows in **Classic** and the history cards in **Obsidian** show an icon and the file extension for videos, audio, images, executables, stickers, documents, archives, and generic files.

---

## Disk Space Protection

The **Minimum free disk space** setting (under **Settings ➔ Download Configuration**) reserves an amount of space that TelegramDL will never consume. Its purpose is to keep downloads from completely filling the system drive:

- Configure a **value** and a **unit** (`MB` or `GB`). A value of `0` disables the reserve.
- Before starting a download, TelegramDL checks that both the configured reserve and the estimated file size fit. Free space is also monitored during the transfer.
- If free space drops below the reserve, downloads **do not fail**: they are **paused**, and the reason is shown on the task itself.
- The panel shows an **informational modal** once per episode, explaining that downloads were paused, how much space is reserved, and what to do. It is not shown again while the disk remains below the minimum.
- After freeing up space, press **Resume** on the paused downloads. Already downloaded chunks are preserved, so the transfer continues where it left off.
- If the system cannot report free space, the download continues and a warning is written to the **Activity Log**; the reserve is a safeguard, not a requirement to download.

---

## Download Queue Reordering

In the active downloads list, you are not restricted to the initial order in which links were added. You can easily adjust download priority at any time:

- **Drag & Drop**: Click and hold the grab handle (reorder icon) on the left side of any queued download and drag it to your preferred position in the list.
- **Real-Time Priority Update**: Releasing the item immediately updates the queue on the server (`POST /api/downloads/reorder`), ensuring the top item in the queue is processed next.

---

## Speed Throttling

You can set a global speed limit (in KB/s or MB/s) from the status bar or the **Settings** view. The engine adjusts chunk dispatching dynamically to prevent network congestion.

---

## Automatic Shutdown When the Queue Finishes

The **«Apagar al terminar»** (Power off when done) switch in the **Classic** sidebar or the **power button in the Obsidian rail** (between the quick controls and sign-out) arms PC shutdown after asking for confirmation:

- Once the download queue becomes empty after having activity, the server waits a **15-second** grace period and powers off the machine.
- Queueing any download during the countdown **cancels the shutdown** automatically; turning the switch off or closing the application cancels it too.
- While a shutdown is scheduled, the Classic sidebar shows a **live countdown** and the Obsidian power button displays the remaining seconds inside it, with updated tooltip and accessible label.
- The setting is **not persisted**: it is session-only, so every time you open the application it starts off and must be armed again. This avoids an unexpected shutdown one day just because it was left on in another session.

On Windows it shuts down via `shutdown /s /t 0` without forcing applications to close: a program with unsaved work may hold the shutdown.
