# Native Constructor guide

Read the [repository guide](../../../../AGENTS.md) and the [FluidUI project guide](../AGENTS.md) first. This file scopes the native Constructor model/editor package.

## Intent

This directory contains the native Constructor editor: documents and their history, editor state, property editing and supporting APIs. The project model, component catalogue, validation, the table of what can bind and the compiler are in `../viewdoc`, which `pkg/fluidui/view` imports; an application never links this package. The native app entry point is under `fluidui/cmd/constructor/`.

## How to work here

- Keep project serialisation and migration behaviour deliberate. Maintain compatibility with existing `constructor.json` projects unless a breaking migration is requested.
- Use FluidUI widget patterns for rendering and interaction; avoid coupling the editor to Wails or ASMR internals.
- A run of Constructor that is a test, by hand as well, stays out of the person's recent list and panel layout: pass `-state FOLDER`, or set `WAILS_CONSTRUCTOR_STATE=FOLDER` for `wails3 constructor` and `wails3 edit`. The tests in `cmd/constructor` set it for everything they start.

- Every `Editor` method runs on the UI goroutine. Work off it copies what it needs, and hands its answer back through a channel `Tick` drains, or `debugState.post`.
- What the host gives the editor is `Host` (`host.go`). The tour's methods are on `tourGuide` (`editor_tour.go`) and the debugger's on `debugState` (`debug*.go`), each reaching the editor through a back pointer; a new feature of that size belongs on a type of its own in the same way, not on `Editor`.
- Tests: `task test:constructor` (`-short`) while you work and `task test:constructor:all` before a change lands; a test that takes a second or more starts with `skipSlow(t)`. [`../cmd/constructor/README.md`](../cmd/constructor/README.md) has the live tests and their variables.

## In scope

- Native app-builder model, editor behaviour, component catalogue, persistence, preview, and its tests.

## Out of scope

- The standalone web experiment or its Wails CLI registration.
- Wails host wiring, which belongs in `fluidui/wailsui/` or `v3/` as appropriate.
