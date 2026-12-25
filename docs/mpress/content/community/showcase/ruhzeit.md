---
title: "Ruhzeit"
description: "A private, native macOS break reminder with smart busy detection, fullscreen overlays, and local history"
slug: "community/showcase/ruhzeit"
sourcePath: "community/showcase/ruhzeit.md"
---

![Ruhzeit dashboard showing the next break countdown, history chart, and stats](/assets/showcase-images/ruhzeit-dashboard.webp)

**[Ruhzeit](https://github.com/yuseferi/ruhzeit)** (formerly Pausa) is a **native macOS menu-bar break reminder built with Wails v3.2.0**, Go, AppKit, and Vue. It schedules short and long breaks, automatically pauses the countdown while you are in meetings, playing media, or watching browser video, and renders native AppKit break panels over fullscreen Spaces. Everything stays local: no account, no telemetry, no analytics, and no automatic network requests.

Built on Wails v3 services and runtime events, Ruhzeit keeps its Go scheduler and AppKit bridge in a single bound service while the Vue frontend receives typed snapshots and events. Version 2.4 adds a redesigned twilight-glass interface, quick +5m/+15m snooze actions, and a fullscreen break overlay that covers the menu bar and Dock.

## Key highlights

- **Break scheduling** — configurable short and long breaks, working hours, postpone times, and launch at login.
- **Smart busy detection** — pauses the timer for microphone use (meetings/calls), Now Playing media, and frontend browser video/meeting tabs, then resumes automatically.
- **Native AppKit overlays** — fullscreen panels render above fullscreen Spaces on every monitor, with breathing guidance on long breaks and Postpone / +5m / +15m / Skip actions.
- **Local history and diagnostics** — daily stats, 7/30-day history charts, streaks, and a detection health panel for each busy signal.
- **Private by design** — all configuration and stats are stored locally on the Mac.

![Ruhzeit fullscreen break overlay](/assets/showcase-images/ruhzeit-break-overlay.webp)

![Ruhzeit preferences — detection health and busy-signal settings](/assets/showcase-images/ruhzeit-preferences.webp)

[Website](https://yuseferi.github.io/ruhzeit/) | [View on GitHub](https://github.com/yuseferi/ruhzeit)
