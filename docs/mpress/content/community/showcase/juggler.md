---
title: "Juggler"
description: "A GUI for local and remote coding agents"
slug: "community/showcase/juggler"
sourcePath: "community/showcase/juggler.md"
---

![Juggler screenshot](/assets/showcase-images/juggler.webp)

[Juggler](https://juggler.studio) is a coding agent with Git, a terminal and live previews beside the conversation. It runs on your laptop or on a headless Linux box. It's built on Wails v3 for macOS, Windows and Linux, and it uses a lot of what Wails offers:

- **Many windows in one process.** Each window is a frameless view of a local or remote agent server. Juggler handles their geometry across multiple screens, plus zoom and single-instance hand-off.
- **Native integration.** It uses application menus and keyboard shortcuts, file dialogs, native file drop that can be switched on and off at runtime, and the self-updater.
- **A webview with no window.** The agent server is a windowless background app, and its tools run in a hidden webview that stays awake while hidden.
- **Testing in Wails webviews.** The browser test suite runs in a pool of offscreen Wails webviews on all three platforms.

Features Juggler needed that Wails didn't yet have are offered upstream as proposals and pull requests.

[Website](https://juggler.studio) | [View on GitHub](https://github.com/juggler-ai/juggler)
