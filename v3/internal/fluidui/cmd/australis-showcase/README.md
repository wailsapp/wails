# australis showcase

A macOS-style app for the base Australis components: a collapsible Finder-style sidebar, one demo per item on the right, and for each demo a live **Preview** and its **Code** (the demo's real Go source, highlighted, with Copy).

```sh
CGO_ENABLED=0 go run -buildvcs=false ./cmd/australis-showcase          # light
CGO_ENABLED=0 go run -buildvcs=false ./cmd/australis-showcase -dark
```

- Sidebar sections (Actions, Forms, Display, Navigation) are `australis.SidebarSection`s; rows have a blue icon and a rounded selection. The toolbar button with the macOS sidebar glyph (or ⌘B) collapses it completely.
- `demos.go` holds one function per demo, built only from `fluidui` base components. The Code tab slices each function out of the embedded `demos.go`, so the code shown is the code that runs.
- `australis.Showcase` is the reusable Preview/Code component; `australis.NewSidebar` and `australis.SidebarToggle` build the sidebar.

To add a demo: write `demoXxx() fluidui.Element` in `demos.go` and add a row to `catalog.go`.

## Verification

```sh
CGO_ENABLED=0 go test ./cmd/australis-showcase ./australis
CGO_ENABLED=0 go run -buildvcs=false ./cmd/australis-showcase -script /tmp/frames
```

`-script` drives the real UI with pointer events: it opens every sidebar row, interacts with demos, opens the Code tab, collapses and expands the sidebar, switches to dark mode, asserts each result and saves frames. It exits non-zero on any failure.
