---
title: "Experimental features"
description: "A home for in-progress experiments in Wails v3 — what they are, why they exist, and how to give feedback."
slug: "experimental"
sourcePath: "experimental/index.md"
---

@note{type="caution" title="Here be experiments"}
Everything in this section is, by definition, an experiment. Most features here are opt-in and off by default, and all of them may change shape, get renamed, or be removed entirely between releases. Don't build anything load-bearing on them without being ready for churn.

@end

## What "Experimental" means

Wails ships experiments in the open. An experiment is an idea we think is promising enough to put in your hands early — but one we haven't fully committed to yet. We're publishing it *because* we want to learn from real use before deciding whether it becomes a permanent, supported part of Wails.

That means a few things are true of everything in this section:

- **It's opt-in.** Experiments never change the default behaviour of `wails3`. You turn them on deliberately (usually with an environment variable or a build flag), and with them off, nothing about your existing workflow changes. FluidUI is opted into by making a project from a FluidUI template, or with `WAILS_EXP_FLUIDUI=1`. Constructor is the exception: `wails3 constructor` works without either, and running it is the opting in. See [Turn it on](/experimental/fluidui/#turn-it-on).
- **It might not survive.** Some experiments graduate into stable features. Others get reworked beyond recognition, or dropped. We'd rather try things in public and learn fast than ship only what we're already certain about.
- **The API isn't frozen.** Names, flags, defaults and behaviour can shift between releases while an experiment is finding its shape. Release notes will call out the changes, but don't expect the stability guarantees that stable features carry.

## We want your feedback

This is the important part. Experiments live or die by what we hear back from people actually using them. If you try one of these, we genuinely want to know:

- Did it work for your project? Where did it fall down?
- Was it faster / clearer / nicer — or not worth the switch?
- What would have to be true for you to use it by default?

The most useful feedback is concrete: what you ran, what you expected, what actually happened. Each experiment has its own thread in the **Experiments** category on GitHub Discussions.

@container{display="grid" columns="2" gap="1rem"}
@linkcard{title="Experiments Discussions" href="https://github.com/wailsapp/wails/discussions/categories/experiments" description="Find the thread for the experiment you're using and tell us how it worked out, what broke, or what's missing."}
@end

## Current experiments

@container{display="grid" columns="2" gap="1rem"}
@linkcard{title="FluidUI" href="/experimental/fluidui/" description="Build a native desktop application in Go with no web frontend. The interface is one Go file, drawn by the GPU, that an AI agent can see and drive."}
@linkcard{title="Constructor" href="/experimental/constructor/" description="Lay out views visually, wire them to Go, and build and package the application, on the FluidUI toolkit."}
@linkcard{title="Wake" href="/experimental/wake/" description="Try the native YAML build system: create and configure a project in one wizard, build and package it, or review a one-way migration from Taskfiles."}
@linkcard{title="CGO-free builds" href="/experimental/purego/" description="Build macOS and Linux apps with CGO_ENABLED=0: no C toolchain, cross-compile without Docker. Enabled with WAILS_PUREGO=1 or the purego build tag."}
@end
