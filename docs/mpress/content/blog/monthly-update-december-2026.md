---
title: "Monthly update: December 2026"
description: "Minor releases move to a fortnightly cadence, the GPU-rendered UI is in testing, and Wails v2 enters maintenance."
authors: ["leaanthony"]
tags: ["wails", "v3", "v2", "update"]
date: "2026-12-02"
slug: "blog/monthly-update-december-2026"
sourcePath: "blog/monthly-update-december-2026.md"
---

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

We've been working on a GPU-rendered UI for Wails, and it's now being tested. Early results are looking good. We'll share more once it's ready for you to try.

## Wails v2 is in maintenance mode

When we released v3.0.0, we said v2 isn't going away and would continue to receive critical updates. Here's exactly what that means from now on:

- **No new features.** We won't be adding features to v2, and new feature pull requests won't be accepted. New features belong in v3. Feature pull requests opened before v3.0.0's release on 26 October 2026 will still be reviewed for v2.
- **Bug fixes until 28 February 2027.** We'll continue to fix bugs and accept bug-fix pull requests for v2 until the end of February 2027.
- **Security updates continue.** We'll keep shipping security fixes for v2.

If you're still on v2, now's a good time to plan your move. The [v3 migration guide](/migration/v2-to-v3/) covers the changes, and you can ask questions in [Discord](https://discord.gg/JDdSxwjhGf) or [GitHub Discussions](https://github.com/wailsapp/wails/discussions).

Thanks for building with Wails. See you next month!
