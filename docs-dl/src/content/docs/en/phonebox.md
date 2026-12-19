---
title: PhoneBox Integration
description: View TelegramDL download activity on a PhoneBox panel running on your Android device.
---

TelegramDL can share its download status with [PhoneBox](https://github.com/ersinkoc/phonebox), an application that turns an Android phone into an auxiliary panel for your computer. Once the TelegramDL plugin is installed and enabled in PhoneBox, your downloads appear in widgets on the phone's panel.

No addresses, tokens, or manual connection settings are required: TelegramDL automatically detects PhoneBox running on the same computer.

## Requirements

- A TelegramDL version that includes PhoneBox integration support.
- [PhoneBox 0.11.5 or later](https://github.com/ersinkoc/phonebox/releases).
- A device running **Android 10 or later**.
- PhoneBox installed and connected between the computer and phone, over USB or Wi-Fi.

## Download the plugin

Download the plugin ZIP package:

[**Download TelegramDL for PhoneBox (ZIP)**](https://github.com/infinityxgame/TelegramDL/raw/refs/heads/main/extras/phonebox-plugin/telegramdl-phonebox-1.0.0.zip)

Do not extract the file. PhoneBox installs the ZIP directly from its settings panel.

## Install and enable the plugin

1. Open the PhoneBox settings interface on your computer. It is normally available at [http://127.0.0.1:8765](http://127.0.0.1:8765).
2. Go to **Settings → General → Plugins**.
3. Select **Install** and choose the downloaded `telegramdl-phonebox-1.0.0.zip` file.
4. PhoneBox displays the plugin details and the data it requests to read. Check that the requested value is `telegramdl.status`, then confirm the installation.
5. In the plugins list, switch **TelegramDL** on. Plugins are installed disabled until the user enables them.
6. Go to **Settings → Layout → Add a widget → Plugins**.
7. Add one of the TelegramDL widgets to your layout and save your changes.

## Available widgets

### Downloads

A detailed view of your downloads:

- Active and queued files, including their status and progress.
- Download speed and estimated time remaining when available.
- Speed graph.
- Counts for active, queued, paused, completed, and failed tasks.
- Free disk space and total capacity.
- Recent download history.

Its options let you show or hide file names, include or exclude finished downloads, toggle the speed graph, and change the accent color.

### Summary

A compact tile showing overall progress, total speed, and the number of pending downloads. You can also choose whether to show the file name and change the accent color.

## How it works

While TelegramDL is running, it periodically checks whether PhoneBox is available and whether the **TelegramDL** plugin is enabled. If both conditions are met, it sends download status to the local PhoneBox agent. There is no need to start a connection from Android or configure a port manually.

PhoneBox then delivers the authorized data to panels on paired devices. The flow looks like this:

```mermaid
flowchart LR
    A[TelegramDL on the computer] -->|Download status| B[Local PhoneBox agent]
    B -->|Synced panel| C[Android phone]
    C --> D[Downloads or Summary widget]
```

Communication between TelegramDL and PhoneBox takes place over the local loopback address `127.0.0.1`; this part of the transfer does not leave the computer. PhoneBox is responsible for displaying the information on the paired phone.

TelegramDL updates the data when download status changes and sends periodic checks to keep it current. If you close TelegramDL or disable the plugin, the shared status is cleared or stops being refreshed.

## Privacy

This integration is designed to send information only while the plugin is installed and enabled in PhoneBox.

TelegramDL shares file names, sizes, progress, speed, statuses, and disk-space statistics. **It does not send local file paths, Telegram chat names, Telegram account information, or session keys** through this integration.

PhoneBox needs this data to display it on the paired device. If you do not want file names shown on the panel, turn off **Show file names** in the relevant widget's options. This option hides names in the widget interface; it does not change the data TelegramDL sends to the local PhoneBox agent.

If you disable the plugin in PhoneBox, TelegramDL stops sending its status. If PhoneBox is not installed or running, TelegramDL continues to work normally.

## Troubleshooting

- **The plugin does not appear in PhoneBox:** make sure you installed the ZIP from **Settings → General → Plugins** and that PhoneBox is version 0.11.5 or later.
- **The widget is missing from the catalog:** confirm that the plugin is enabled, then reopen **Settings → Layout → Add a widget → Plugins**.
- **The widget is empty:** open TelegramDL on the same computer, make sure the plugin is enabled, and wait a few seconds for PhoneBox detection and the first status update.
- **The phone does not show an updated panel:** check that the phone is paired and connected to PhoneBox and that the saved layout includes the widget.
- **Integration does not start:** make sure you are using a TelegramDL version that includes PhoneBox support.

For help with installation, phone pairing, or PhoneBox itself, see the [PhoneBox repository and documentation](https://github.com/ersinkoc/phonebox).
