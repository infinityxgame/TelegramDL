# TelegramDL for PhoneBox

Shows your TelegramDL downloads on a [PhoneBox](https://github.com/ersinkoc/phonebox) panel. Two widgets: **downloads**
(list, speed graph, queue and disk) and **summary** (a small tile).

## Install

1. In PhoneBox, open **Settings > General > Plugins** and install the `.zip`.
2. Review what it reads (one pushed value, `telegramdl.status`) and switch it on.
3. Add the widget in **Settings > Layout > Add a widget > Plugins** and save.
4. Open TelegramDL on the same computer. Nothing to set up: it finds PhoneBox by itself within 15 seconds.

It needs a TelegramDL version with PhoneBox support, PhoneBox 0.11.5 or later, and, on the phone, Android 10 or later.

## Privacy

TelegramDL sends data to PhoneBox only while this plugin is switched on, and only inside this computer
(`127.0.0.1`). It sends file names, sizes, progress, speed, counts and free disk space; never paths, chats, accounts
or keys. PhoneBox then shows them on your paired devices. **Show file names** hides the names in the widget.
