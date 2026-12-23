# FluidUI Wails host guide

Read the [FluidUI repository guide](../../AGENTS.md) and the [FluidUI project guide](../AGENTS.md) first. This file scopes the experimental Wails host in `fluidui/wailsui/`.

## Intent

This is an experimental adapter for running FluidUI applications, including native Constructor, inside a Wails-owned window. It explores host lifecycle, events, and rendering interop while the final embedded architecture is developed in Wails v3.

## How to work here

- Treat the module boundary and README as authoritative for current platform support and setup.
- Keep FluidUI renderer behaviour in `fluidui/` and Wails framework behaviour in `v3/`; put only the adapter and host-specific code here.
- This experiment is not FluidUI's own Wails window, which is in `v3/pkg/fluidui/window/`.
- Do not expand or promise cross-platform support without a task that addresses the required platform backends.

## In scope

- FluidUI to Wails host adapter, rendering bridge, and host lifecycle needed by this experiment.

## Out of scope

- Core Wails API changes and FluidUI's own window.
- A generalised reusable rendering plugin API unless the user explicitly changes the embedding intent.
