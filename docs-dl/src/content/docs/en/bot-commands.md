---
title: Bot Commands
description: Reference for all commands available to control TelegramDL from Telegram.
---

The **TelegramDL** Telegram bot lets you check download status and control the queue without opening the panel. You can also send Telegram links or media files to the bot to add them to the download queue.

To use these commands, open the private chat with the bot configured under **Settings → Telegram & Download Notifications**. Commands are case-insensitive and may also include the bot username suffix, for example `/pause@MyBot`.

## Command list

| Command | What it does |
| :--- | :--- |
| `/start` | Displays the welcome message, explains how to add downloads, and lists the available commands. |
| `/status` | Shows the current download progress and status. |
| `/storage` | Shows disk usage for the configured downloads drive, including total and available space. |
| `/skip` | Skips the file currently being processed or, if none is active, the first queued file. |
| `/pause` | Pauses the active queue or resumes paused downloads, depending on the queue state. |
| `/speed` | Checks or changes the global download speed limit. |
| `/cancel` | Cancels all active, queued, and paused downloads. |
| `/history` | Opens the paginated history of completed, cancelled, or failed downloads. |
| `/help` | Displays the same welcome message and instructions as `/start`. |

## Command details

### `/start` — Start the bot

Sends the welcome message with instructions for using the bot. It explains that you can send Telegram links —including message ranges— or upload and forward media files directly in the chat to add them to the download queue.

It also displays a summary of the main commands. It does not start or restart the desktop application; it only displays the bot's usage information.

### `/status` — Download status

Builds a download summary containing:

- The filename and status of each displayed task.
- A progress bar and completion percentage.
- The amount of data downloaded and the total file size.
- Current speed and estimated time remaining (ETA) while a task is downloading.
- The total number of active or pending tasks.

When downloads are in progress, up to three are displayed. If none are currently downloading, the bot displays queued or paused tasks instead. The message is refreshed every 5 seconds for one minute and then automatically deleted.

### `/storage` — Disk storage

Shows the usage of the drive containing the configured downloads folder. The message starts with a 20-segment progress bar showing the percentage of disk space occupied, followed by the total capacity and currently available space. It reports actual free space and does not subtract queued or active downloads.

### `/skip` — Skip the current file

Cancels only the task that should be skipped so the queue can move on:

- If a download is in progress, that task is skipped.
- If no download is active, the first queued task is skipped.
- If there are no active or queued tasks, the bot reports that there is nothing to skip.

This command affects TelegramDL's global queue, not only files sent to the bot.

### `/pause` — Pause or resume the queue

The command works as a toggle based on the current task state:

- If there are downloading or queued tasks, it pauses the entire queue.
- If there are no downloading or queued tasks but paused tasks exist, it resumes them.
- If there is nothing to pause or resume, the bot reports that no queue tasks are available.

Pausing preserves downloaded progress, so resumed files do not need to start from scratch. This control applies to the global queue.

### `/speed` — Check or change download speed

Lets you manage the same global speed limit configured in TelegramDL directly from Telegram. The limit applies to the entire download engine.

**Check the current limit**

Send the command without arguments:

```text
/speed
```

The bot replies with the current limit or indicates that downloads are unlimited.

**Set a speed limit**

Append a value and its unit to the command, without separating them:

```text
/speed 250KB
/speed 10MB
/speed 1GB
/speed 512B
/speed 1.5MB
```

Supported units are `B`, `KB`, `MB`, and `GB`. Unit names are case-insensitive, and decimal values are supported. The limit is expressed per second.

**Remove the limit**

Send:

```text
/speed 0
```

The value `0` disables throttling and allows downloads to run at the speed supported by your connection.

The command accepts exactly one argument. If the format is invalid, the bot displays the correct syntax. When saved successfully, the new limit is applied immediately and reflected in the panel and Settings. If the configuration cannot be saved, the previous limit remains active.

### `/cancel` — Cancel the queue

Cancels all tasks that are downloading, queued, or paused. It is not limited to downloads added through Telegram: it acts on TelegramDL's global queue.

If there are no unfinished tasks, the bot reports that there are no downloads to cancel. The aliases `/cancelall` and `/cancel_all` are also recognized.

### `/history` — Download history

Opens an interactive view of completed, cancelled, or failed tasks. Entries are displayed ten per page, with numbered buttons to open details and navigation controls to move between pages.

After selecting an entry, you can:

- **Retry**: puts the download back in the queue.
- **Delete**: removes the history record. If the download was completed, the downloaded file is kept; if it failed or was cancelled, its partial remnants are also removed.
- **Back**: returns to the history page.

### `/help` — Help

Displays the same welcome message and instructions as `/start`, including the command summary and instructions for sending links or files to the bot.

## Controls that affect the entire application

The `/skip`, `/pause`, `/speed`, and `/cancel` commands do not manage a separate bot-only queue: they control TelegramDL's global queue. Therefore, they also affect downloads added from the panel, Listener Mode, or the scanner, depending on their current state.

To configure the bot and its alerts, see [Notification System](/TelegramDL/en/notifications/).
