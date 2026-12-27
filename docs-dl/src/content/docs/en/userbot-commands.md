---
title: Userbot Commands
description: Configure and use TelegramDL commands directly from your own Telegram account.
---

The **Userbot** lets you control TelegramDL directly from your personal Telegram account, without creating a bot with @BotFather or configuring a Bot API token. It uses the Telegram session already signed in to TelegramDL through MTProto.

Unlike the notification bot, Userbot commands are sent from your own account and begin with a hyphen (**`-`**). For example: `-status`.

## Enable and configure

1. Open **Settings** in TelegramDL.
2. Find the **Userbot** section under notifications.
3. Enable **Userbot**.
4. Optionally configure how long Userbot replies should remain visible.

You do not need to create a bot, enter a token, or detect a chat. Once enabled, you can send commands from your own account in the chats where you want to use them.

### Reply deletion time

The **Message deletion time** setting controls how long each Userbot reply remains visible.

- Default: **10 seconds**.
- Allowed range: **1 to 3600 seconds**.
- TelegramDL automatically deletes each reply when the configured time expires.
- A value of 0 does not make the message permanent; it is normalized to the 10-second default.

The message containing the command is deleted after it has been processed. The reply remains visible for the configured duration.

The **Send test** button checks Userbot message delivery. The test message is sent to your account's **Saved Messages**.

## How it works

- Userbot processes only outgoing messages written by the Telegram account connected to TelegramDL.
- Commands must appear at the beginning of the message. Commands mentioned inside a sentence, unknown commands, and forwarded messages are ignored.
- Commands use a hyphen prefix: `-help`, not `/help`.
- Userbot commands are processed independently from the traditional notification bot. Enabling or disabling one does not change the state of the other.
- Control actions affect TelegramDL's global download queue, including tasks added through the panel, Listener, or Scanner.
- If you send a command as a reply to another message, the Userbot response is linked to that original message.
- Replies are temporary and are automatically deleted according to the configured time.

:::caution
Userbot uses your own Telegram account. Commands must be sent from that account, not from the notification bot. Disabling Userbot stops its command processing but does not disable the traditional bot.
:::

## Command list

| Command | Function |
| :--- | :--- |
| `-start` | Displays help and the command list. |
| `-help` | Displays the same help as `-start`. |
| `-status` | Shows a snapshot of the current download status. |
| `-history [page]` | Displays download history, ten entries per page (for example, `-history 2`). |
| `-storage` | Shows total and available space on the downloads drive, with a usage progress bar. |
| `-speed` | Checks or changes the global speed limit. |
| `-skip` | Skips the active download or, if none exists, the first queued task. |
| `-pause` | Pauses or resumes the download queue. |
| `-cancel` | Cancels all active, queued, or paused downloads. |
| `-cancelall` / `-cancel_all` | Aliases for `-cancel`. |
| `-info` | Reply to a message to inspect its ID, chat, type, size, original filename, caption filename, and default filename without downloading it. |
| `-download [count] [-o] [-n name]` | Queues the file from the message you are replying to. If you pass a count (for example `-download 5`), it checks that message and the following ones and queues only those with media. Use `-o` for the original filename or `-n` to assign a custom name. |

## Command details

### `-start` and `-help` — Help

Display basic Userbot instructions and the available command list. They do not start or restart TelegramDL.

### `-status` — Download status

Shows a snapshot of the queue at that moment, using the same status summary as the traditional bot:

- Names and statuses of the displayed tasks.
- Progress bar and percentage.
- Downloaded data and total size.
- Speed and estimated time remaining while a task is downloading.
- Number of active or pending tasks.

If downloads are in progress, active tasks are shown first; otherwise, queued or paused tasks are displayed. This is a one-time snapshot: **it does not update periodically**. It does not include historical totals for completed, failed, or cancelled downloads.

### `-history [page]` — Download history

Displays completed, cancelled, and failed downloads in pages of **10 entries**. The first page is shown by default:

```text
-history
```

To open a specific page, append its number:

```text
-history 2
```

Each entry shows its filename, final status, and file size. The page heading indicates the current page and the range of entries being displayed. If the requested page does not exist, Userbot reports the total number of pages and provides the command to open the last page. If there are no completed, cancelled, or failed downloads, it reports that the history is empty.

### `-storage` — Disk storage

Shows the usage of the drive containing the configured downloads folder. The 20-segment progress bar represents the percentage of disk space occupied; below it, TelegramDL displays the drive's total capacity and currently available space. The reported free space is the actual value and does not subtract queued or active downloads. The reply is automatically deleted according to the Userbot message-deletion setting.

### `-speed` — Check or change speed

Without arguments, displays the current global limit:

```text
-speed
```

To set a limit, add a value and unit:

```text
-speed 500KB
-speed 5MB
-speed 1GB
-speed 0
```

Supported units are `B`, `KB`, `MB`, and `GB`, including decimal values. The limit is per second. A value of `0` removes the speed limit.

The setting is saved and applied to the global download engine. Only one argument is accepted.

### `-skip` — Skip a download

Cancels only the task that should be skipped so the queue can continue:

- If a download is in progress, that task is skipped.
- If no download is active, the first queued task is skipped.
- If there is no active or queued download, Userbot reports that there is nothing to skip.

### `-pause` — Pause or resume

Acts as a toggle for the global queue:

- If there are active or queued downloads, it pauses the queue.
- If there are no active or queued tasks but paused tasks exist, it resumes them.
- If there are no tasks to control, it reports that.

### `-cancel`, `-cancelall`, and `-cancel_all` — Cancel the queue

Cancels all downloads that are in progress, queued, or paused. All three commands perform the same action. Completed files are not deleted.

### `-info` — Inspect a message

Reply to the message you want to inspect with:

```text
-info
```

The Userbot displays the message details without adding it to the queue or downloading the file:

- Message and chat IDs.
- Media type.
- Size.
- Original filename.
- Filename generated from the caption.
- Default filename that would be used.

If the message has no downloadable media, it says so. If you do not reply to a message, it explains how to use the command.

### `-download [count] [-o] [-n name]` - Download a message or several

Reply to the message containing the file with:

```text
-download
```

You can also specify how many messages to check, starting from the replied-to message:

```text
-download 5
```

In that case TelegramDL checks the replied-to message and the following ones up to the requested count; only messages containing downloadable media are added to the queue. The maximum is 100 messages per command.

TelegramDL adds the download from the replied-to message to the queue. If you do not reply to a message, Userbot explains how to use the command. The task is added to TelegramDL's global queue.

To keep the file's original filename instead of the caption-based name, add `-o`:

```text
-download -o
-download 5 -o
```

To assign a custom name, use `-n` followed by the name. If it contains spaces, enclose it in quotes:

```text
-download -n "My movie"
-download 2 -n "Season 1"
-download 2 -o -n "Season 1"
```

The custom name applies to every queued file. If there are several media files, they are numbered automatically as `Season 1 (1).mp4`, `Season 1 (2).mp4`, and so on. Each file's extension is preserved automatically and is not duplicated if you already included it in the name. `-n` takes precedence over `-o` and over the caption. Options can be written in any order.

## Bot vs. Userbot

| Feature | Notification bot | Userbot |
| :--- | :--- | :--- |
| Identity | Bot created with @BotFather | Your own Telegram account |
| Setup | Token and chat ID | Enable the Userbot toggle |
| Prefix | Slash, e.g. `/status` | Hyphen, e.g. `-status` |
| Add files | Send media or links to the bot | Reply to a file message with `-download` |
| Replies | Based on bot configuration | Deleted after the configured time |
| Operation | Bot API | TelegramDL's MTProto session |

To configure the traditional bot and its notifications, see [Notifications System](/TelegramDL/en/notifications) and [Bot Commands](/TelegramDL/en/bot-commands).
