---
title: "Monthly update: December 2026"
description: "Minor releases move to a fortnightly cadence, the GPU-rendered UI is in testing, and Wails v2 enters maintenance."
authors: ["leaanthony"]
tags: ["wails", "v3", "v2", "update"]
date: "2026-12-02"
slug: "blog/monthly-update-december-2026"
image: "/assets/blog-images/christmas-2026.webp"
sourcePath: "blog/monthly-update-december-2026.md"
---

@image{src="/assets/blog-images/christmas-2026.webp" alt="The Wails logo wearing a Santa hat, between a snowy winter cabin with a snowman and an Australian beach at sunset with a barbecue." expand}

Welcome to the first Wails monthly update. Each month we'll share what's changed in how we ship Wails, what we're working on, and anything you should plan for.

## Minor releases are moving to a fortnightly cadence

When we released v3.0.0, we planned to ship a new minor version every week. In practice, that hasn't happened: v3.1.0 came out on 1 November, and there hasn't been another minor release since.

A month is a long time to wait for a non-nightly release. Fixes and features have been landing in nightlies, but if you pin to stable releases, you haven't seen them.

So we're changing the cadence. **Minor releases will now ship every two weeks.** A fortnightly schedule is one we can keep, and it still gets changes to you much sooner than they've been arriving.

Nothing else changes:

- **Nightlies** continue as before, for anyone who wants the latest changes as soon as they land.
- **Hotfixes** still ship as patch releases when something urgent needs fixing.
- **`@latest`** still resolves to the newest stable release, and we still recommend pinning an exact version in production.

See the [release policy](/contributing/release-policy/) for how versions, tags and channels work.

## GPU-rendered UI is in testing

We've been building a GPU-rendered UI toolkit for Wails, and a small group of early testers is now trying it. So far, it's looking good.

It lets you build a native desktop application entirely in Go, with no web frontend. You write the interface in Go, and the GPU draws it inside a Wails window. Your services, events and the rest of Wails work as they do today.

Here's `wails3 setup` rebuilt with the toolkit. It has the same steps, text and behaviour as the web wizard, drawn natively:

@image{light="/assets/screenshots/fluidui/setup-welcome-light.png" dark="/assets/screenshots/fluidui/setup-welcome-dark.png" alt="The Welcome step of the wails3 setup wizard drawn by the FluidUI toolkit, with the Wails logo, a Let's Start button and a sidebar listing the seven setup stages." expand}

*The API is so flexible, you can make your GPU apps look just like your web ones.*

### Built with Go

- **No C compiler on Windows or Linux.** Applications build with CGO disabled. Calls to the platform's graphics APIs go through purego, and text is shaped in Go.
- **Native graphics on each platform.** Metal on macOS, Direct3D 11 on Windows and OpenGL through GTK 4 on Linux. No webview is created for a GPU window.
- **Go runs the interface.** Layout, input and animation run in Go. The GPU draws shapes, shadows, clipping and transparency, and only the parts of a window that change are redrawn.

### What's in the toolkit

- **Components.** Ports of all 64 component families in the shadcn/ui catalogue, from buttons and forms to charts, data tables, sidebars and drawers. Light and dark themes come as standard.
- **Layout.** Flexbox and grid layout engines, with responsive forms and text-baseline alignment.
- **Rich content.** Text editing, syntax highlighting, 1,866 Lucide icons, maps, workflow canvases, video playback and a PDF viewer.
- **Motion.** Springs, keyframes, timelines, gesture-driven animation and 97 ready-made animation presets.
- **Native windows.** Translucent sidebars use frosted glass on macOS and Mica on Windows 11. On Linux, the desktop blurs them where the compositor supports it.

### The tooling around it

- **Templates.** Six application layouts to start from: a translucent sidebar, a tray application, a navbar over a sidebar, a list beside its details, a step-by-step setup and a command launcher.
- **Live inspector.** Select any element in a running app to see its layout, where it was created in your code and common accessibility problems, and edit its properties live.
- **State kept across rebuilds.** Save a Go file under `wails3 dev` and the rebuilt app opens with the same values, tab, scroll position and cursor.
- **Screenshots without a window.** `wails3 shot` draws an application straight to an image. The setup wizard screenshots above were made the same way.
- **Built for AI agents.** Agents can create a project, add components, take screenshots and drive the app with virtual mouse and keyboard input over MCP.
- **Porting existing apps.** A Claude Code skill ports a Wails v3 web frontend (React, Vue, Svelte or plain JavaScript) to a native window. Your Go services stay as they are.

It's still an early preview. File formats may change, and support for phones and tablets is at an early stage. We'll share more once it's ready for you to try.

## Wails v2 is in maintenance mode

When we released v3.0.0, we said v2 isn't going away and would continue to receive critical updates. Here's exactly what that means from now on:

- **No new features.** We won't be adding features to v2, and new feature pull requests won't be accepted. New features belong in v3. Feature pull requests opened before v3.0.0's release on 26 October 2026 will still be reviewed for v2.
- **Bug fixes until 26 April 2027.** We'll continue to fix bugs and accept bug-fix pull requests for v2 for six months after the v3.0.0 release, until 26 April 2027.
- **Security updates continue.** We'll keep shipping security fixes for v2.

If you're still on v2, now's a good time to plan your move. The [v3 migration guide](/migration/v2-to-v3/) covers the changes, and you can ask questions in [Discord](https://discord.gg/JDdSxwjhGf) or [GitHub Discussions](https://github.com/wailsapp/wails/discussions).

Thanks for building with Wails. See you next month!

Happy Christmas to all who celebrate it!
