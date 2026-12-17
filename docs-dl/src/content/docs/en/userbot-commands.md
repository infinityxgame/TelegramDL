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
| `-history [page]` | Shows download history, 10 entries per page. |
| `-delete number` | Deletes one file and its history record. |
| `-delete start-end` | Immediately deletes every download in the inclusive range. |
| `-speed` | Checks or changes the global speed limit. |
| `-skip` | Skips the active download or, if none exists, the first queued task. |
| `-pause` | Pauses or resumes the download queue. |
| `-cancel` | Cancels all active, queued, or paused downloads. |
| `-cancelall` / `-cancel_all` | Aliases for `-cancel`. |
| `-download` | Queues the file from the message you are replying to. |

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

### `-history` — Download history

Shows completed, cancelled, or failed downloads, ten per page. Use `-history 2` to open the second page directly. Numbering is global: if a download is listed as number 12, use `-delete 12` to remove it. You can also delete a whole range directly: for example, `-delete 1-10` deletes entries 1 through 10, inclusive. No confirmation is requested. The range must be ascending, and every number must exist in the current history.

### `-delete` — Delete a download

`-delete number` removes the downloaded file and its history record. It also accepts ranges: `-delete 1-10` immediately deletes entries 1 through 10, inclusive, without confirmation. For failed or cancelled downloads, it also cleans up temporary data. If another history entry references the same file path, the download engine protects the shared file. If an item in the range cannot be deleted, the result reports the number of successful deletions and failures.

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

### `-download` — Download a message

Reply to the message containing the file with:

```text
-download
```

TelegramDL adds the download from the replied-to message to the queue. If you do not reply to a message, Userbot explains how to use the command. The task is added to TelegramDL's global queue.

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
