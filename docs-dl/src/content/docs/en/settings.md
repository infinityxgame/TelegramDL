---
title: Settings & Configuration
description: Comprehensive guide to all configurable settings in TelegramDL, including download performance, themes, Telegram notifications, and bot creation.
---

The **Settings** view in TelegramDL allows you to customize download engine performance, visual appearance, language, remote access, data export, and automatic notifications using your own Telegram bot.

All configuration is persisted locally in the system's SQLite database (`.tgdown/tgdown.sqlite3`) and automatically synchronized whenever changes are made.

---

## 1. Download Configuration

Controls network engine performance and file organization on disk:

- **Concurrent downloads**: Sets how many files download simultaneously (from 1 to 32, default 3).
- **Parallel Chunks**: Enables parallel chunked downloading in 512 KB segments directly over the MTProto protocol.
- **Workers per file**: Number of concurrent parallel threads assigned to each download (from 1 to 8, default 4). Increasing this saturates bandwidth for large files.
- **Global speed limit**: Sets a maximum total download rate in `KB/s`, `MB/s`, or `GB/s`. Enter `0` to disable speed limiting.
- **Minimum free disk space**: Space reserve that TelegramDL will not consume, expressed in `MB` or `GB`. When free space reaches that value, downloads are paused instead of filling the drive; the estimated file size is also checked before starting. Use `0` to disable the reserve. When it triggers, the panel shows an informational modal and paused tasks can be resumed after you free up space.
- **Download folder**: System destination directory where completed files are saved. Includes an interactive folder picker.
- **Subfolder per chat (Listener)**: When enabled, files downloaded from the **Listener** tab are automatically organized in subfolders named after the source chat or channel (or its numeric ID if non-printable characters are present).
- **Minimize to System Tray**: When minimizing the main desktop application window, it hides in the system notification area (near the taskbar clock) to keep downloads running in the background. Shows a native toast with panel audio when the queue completes.

---

## 2. Themes & Color

Customizes accent colors and visual panel styles:

- **Dashboard layout (interface variants)**: choose how the panel is organized independently of the color theme. The selection is saved locally in the browser and applied immediately; both layouts share the download engine, settings, and color palettes.
  - **Classic**: keeps TelegramDL's traditional layout, with a sidebar, main download box, live activity, and recent history. The sidebar includes a button to collapse or expand it; when collapsed it keeps icons with tooltips and quick controls, and remembers the preference between sessions.
  - **Obsidian**: organizes the panel as a media workspace. It includes an icon rail with navigation, session quick controls (app sound, bot alerts, close when done, minimize to tray, and power off when done with a countdown inside the button itself), and sign-out; a compact download composer; session summary and disk usage cards; an active downloads pipeline with circular-progress cards and queue reordering; a history collection grid with optional thumbnails and file-type icons; a live queue inspector; and a bottom status bar with service state, active download limit, speed, account, and version.
- **Accent Color and Theme**:
  - **Telegram**: 16 official Telegram Premium color variants (flat colors and gradients).
  - **Thematic colors**: advanced custom themes for the panel interface, such as Twilight Comet, Edge Runner UI, Rainy Garden, Silent Cherry, osX, Herbal Apothecary, Darling Red and UDYAT. The selected theme applies to both the Classic and Obsidian layouts.
  - **Reset account color**: Reverts to your default Telegram account accent color.
- **Loader Color**:
  - Allows separate customization of the circular progress indicator (spinner/loader) color independently from the main theme.
  - **Reset loader color**: Re-synchronizes the loader color with the primary accent color.

---

## 3. Language

TelegramDL includes full multilingual support:

- **Available languages**: **Spanish** and **English**.
- Upon first launch, TelegramDL automatically detects your operating system language.
- Your selected language applies in real time to both the panel interface and formatted entries in the **Activity Log**.

---

## 4. Proxy Configuration (Multi-Proxy)

TelegramDL allows connecting to Telegram through **SOCKS5**, **MTProto**, or **HTTP** proxy servers, with support for managing multiple saved proxies:

- **Enable / Disable Proxy**: Primary toggle switch to enable or disable proxy connections.
- **Import via Link (`telegramdl://`)**:
  - Quick input field to paste custom proxy links in URL Scheme format (e.g. `telegramdl://socks?server=1.1.1.1&port=1080&user=admin&pass=1234`).
  - Pressing `Enter` or the `+` button checks proxy availability, displays ping latency in milliseconds, and adds it to the saved proxies database.
- **Add Proxy Manually**:
  - Independent input form to enter Type (`SOCKS5`, `MTProto`, `HTTP`), Server/Host, Port, Username, Password, or Secret.
  - Pressing `+` checks connectivity. If successful, saves the proxy and clears the input fields.
- **Saved Proxies List**:
  - Displays all proxies stored in SQLite in a compact 2-column grid.
  - Each proxy features a **selection circle (radio)** to activate it instantly with one click, the server/host address, and latency in ms (or a friendly message if unreachable).
  - **Info Button `(i)`**: Opens a floating modal dialog to edit details, delete the proxy from DB, or click **Share** to copy its `telegramdl://` link to the clipboard.

:::info[Proxy Setup at Authentication]
Both the Telegram login wizard and the Remote Access screen feature a quick **Proxy** button to configure and test your connection before authenticating, ensuring access on restricted networks.
:::

---

## 5. Remote Access

Allows controlling TelegramDL from other devices (smartphones, tablets, or other PCs) via web browser or REST API endpoints.

- **Bearer Access Token**: Secret authentication token generated by the server.
- **Available Actions**:
  - **Show / Hide**: Toggles token visibility on screen.
  - **Copy**: Copies token directly to your clipboard.
  - **Regenerate token**: Invalidates the existing token and generates a new one.
  - **Send to my Telegram**: Sends a copy of the token directly to your Telegram **Saved Messages** chat with a single click, allowing easy copying on your mobile device.
  - **Allow access from the network**: Switch that changes the listening address between `127.0.0.1` (this computer only) and `0.0.0.0` (all network interfaces). After saving, the panel warns that you must **restart TelegramDL** to apply the new address. If the address is fixed by the `TGDL_BIND_HOST` or `BIND_HOST` environment variable, the switch cannot change it.

:::tip[Security Recommendation]
Do not expose TelegramDL's IP and port directly to the public internet without protection. Use a VPN mesh like [Tailscale](https://tailscale.com) or a secure tunnel like Cloudflare Tunnel for safe remote access.
:::

---

## 5. Telegram & Download Notifications

TelegramDL can send push notifications to your phone or PC when downloads complete, errors occur, or the queue empties, using a **private Telegram bot**.

```mermaid
sequenceDiagram
    autonumber
    actor User
    participant BotFather as Telegram @BotFather
    participant App as TelegramDL
    participant TelegramAPI as Telegram Bot API
    
    User->>BotFather: /newbot
    BotFather-->>User: HTTP API Token (123456789:ABC...)
    User->>App: Enable notifications & paste Token
    User->>TelegramAPI: Send /start to the new Bot
    User->>App: Click "Detect chat"
    App->>TelegramAPI: GET /getUpdates
    TelegramAPI-->>App: Chat ID detected (e.g. 987654321)
    App-->>User: Displays "Detected chat"
    User->>App: Click "Send test"
    App->>TelegramAPI: POST /sendMessage (Test notification)
    TelegramAPI-->>User: Test message received in Telegram
```

### Step-by-Step Guide: How to Create and Configure Your Notification Bot

#### Step 1: Create the Bot in Telegram via @BotFather
1. Open Telegram and search for the official account **`@BotFather`** (or open [https://t.me/BotFather](https://t.me/BotFather)).
2. Start the chat and send the `/newbot` command.
3. `@BotFather` will prompt you for a **display name** for your bot (e.g. `TelegramDL Notifier`).
4. Next, it will ask for a unique **username** that must end in `bot` (e.g. `my_tgdown_bot` or `MyTgDownNotifierBot`).
5. `@BotFather` will reply with a confirmation message containing your **HTTP API Access Token**. The token format looks like:
   `123456789:ABCdefGHIjklMNOpqrsTUVwxyz`

#### Step 2: Enter the Token in TelegramDL
1. In TelegramDL, go to **Settings** -> **Telegram & Download Notifications**.
2. Check the **"Enable notifications"** box.
3. Paste the received token into the **Bot token** field.

#### Step 3: Start Conversation & Detect Chat
1. In Telegram, open the chat with your newly created bot and tap **`START`** or send `/start`. *(This step is required so Telegram allows the bot to send you messages).*
2. In TelegramDL, click the **"Detect chat"** button.
3. TelegramDL will query bot updates and automatically fill in your **Chat ID** and user name.

#### Step 4: Optional Topic ID & Test Message
- **Topic ID (optional)**: If you want notifications sent to a specific topic within a forum supergroup, specify its `message_thread_id`. Leave empty for standard private chats.
- Click **"Send test"**: TelegramDL sends a test notification to confirm integration is active.

#### Step 5: Configure Received Files Naming Mode
- **Received files naming mode**: You can choose between **Automatic** and **Manual (choose between caption and original)**.
  - When sending Telegram links or uploading/forwarding media files (videos, audio, documents, photos) to your bot, it adds them to the download queue.
  - In **Manual** mode, if the file includes a caption, the bot sends an interactive message with two buttons (`Original name` and `Caption`) so you can select which name to save it as.

#### Step 6: Control Downloads from the Bot
In addition to adding links, the bot can manage the queue and show the history from the chat itself:

- **`/status`**: Shows a visual progress bar, speed, estimated time remaining (ETA), and remaining task counter. The message updates live every 5 seconds for 1 minute (60 seconds) and automatically deletes when finished to keep your chat history clean.
- **`/history`**: Opens the paginated history of finished downloads, with a detail card and buttons to retry or delete each entry.
- **`/skip`**: Skips the current download (or the first queued one if none is active).
- **`/pause`**: Pauses the entire active queue; if there are no active downloads but some paused ones, it resumes them.
- **`/cancel`**: Cancels all active, queued, and paused downloads.

See the [Notifications System](/TelegramDL/en/notifications) guide for details on each command.

#### Quick Toggle from Sidebar
Once configured, you can turn automatic alerts on or off at any time using the **«Bot alerts»** button (bot icon) in the left sidebar.

---

## 6. Data & Backup

Allows backing up and managing system data:

- **Export Listener**: Downloads a JSON file (`tgdown-escucha-*.json`) containing all monitored chats, rules, and filters from Listener Mode.
- **Import Listener**: Restores or merges a previously exported listener configuration file. Existing chats are preserved while incoming chats are added or updated.
- **Clear history**: Purges records of completed, skipped, failed, and cancelled downloads from the SQLite database.
  
:::note
Clearing history **never deletes physical files** from your hard drive.
:::

---

## 8. Additional Sidebar Controls

- **Close when done**: Toggling «Cerrar al terminar» in the sidebar schedules automatic app/window closure 10 seconds after the download queue empties. *(Session-only setting)*.
- **Power off when done**: Toggling «Apagar al terminar» in the sidebar arms automatic PC shutdown 15 seconds after the download queue empties. Displays a live countdown while active. *(Session-only setting)*.
- **Bot alerts**: Quick button to toggle push notification alerts sent by your Telegram bot.
- **App sound**: Toggles audio alerts when downloads complete (both in the web panel and in System Tray notifications when minimized).
- **Log out of Telegram**: Safely closes the active Telegram session without removing local settings or database records.

:::tip[Complete Notifications Guide]
For detailed information on configuring and toggling bot alerts, panel chimes, or System Tray notifications, check the [Notification System](/TelegramDL/en/notifications) guide.
:::


---

## Userbot

The **Userbot** section lets you control TelegramDL from your own Telegram account using MTProto commands. It is independent from the traditional notification bot and does not require creating a bot with @BotFather or entering a token.

- **Enable Userbot**: enables or disables command processing for messages sent from your own Telegram account.
- **Message deletion time**: sets how long Userbot replies remain visible. The default is **10 seconds**, and the allowed range is **1 to 3600 seconds**. A value of `0` is normalized to the 10-second default; it does not keep messages indefinitely.
- **Send test**: sends a test message to **Saved Messages** to check that Userbot can send messages.

Messages containing commands are deleted after processing. Replies are automatically deleted when the configured time expires.

Commands use the `-` prefix (for example, `-status`). For the complete command list, syntax, and examples, see [Userbot Commands](/TelegramDL/en/userbot-commands).
