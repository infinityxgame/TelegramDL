---
title: Release Notes
description: TelegramDL version history and release changelogs.
---

This page lists the changes included in each TelegramDL release, from newest to oldest.

## Version 2.7.8 · 2026-12-11

#### ✨ New features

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

#### 🚀 Improvements

1. **Immediate speed-limit synchronization**
   - Changes made with `/speed` are immediately reflected in Settings and the sidebar, even when no download is active.
