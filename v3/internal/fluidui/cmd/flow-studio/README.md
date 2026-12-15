# Flow Studio

Flow Studio is a standalone FluidUI application that showcases the native React
Flow port. It is built only from public FluidUI packages (`gpudraw`, `stage`,
`aurora`, `flow`): no browser, webview, JavaScript runtime or Wails host.


## Run

From `fluidui/`, after the standard native dependency preparation:

```sh
CGO_ENABLED=0 go run -buildvcs=false ./cmd/flow-studio
CGO_ENABLED=0 go run -buildvcs=false ./cmd/flow-studio -dark=false
CGO_ENABLED=0 go run -buildvcs=false ./cmd/flow-studio -file ./my-pipeline.flow.json
```

Useful bounded-run flags:

```sh
# Render eight frames and exit.
CGO_ENABLED=0 go run -buildvcs=false ./cmd/flow-studio -frames 8

# Write one verified GPU frame and exit.
CGO_ENABLED=0 go run -buildvcs=false ./cmd/flow-studio -capture /tmp/flow-studio.png

# Exercise persistence without clicking: load a file at startup, or save the
# starting workflow and keep the window open.
CGO_ENABLED=0 go run -buildvcs=false ./cmd/flow-studio -file /tmp/pipeline.flow.json -load
CGO_ENABLED=0 go run -buildvcs=false ./cmd/flow-studio -file /tmp/pipeline.flow.json -save
```

The window verifies the hardware graphics device at startup (OpenGL on Linux,
Metal on macOS, DirectX on Windows) and refuses an implicit software fallback.

## What it demonstrates

- Live canvas: drag to pan, wheel to zoom around the pointer, fit view, node
  dragging, click and Shift-marquee selection, handle-to-handle connections,
  Delete/Backspace removal, snap-ready grid, smooth-step edges, labels, arrow
  markers and an animated dashed retry edge.
- Canvas chrome: dots background, zoom controls at the top-left and a live
  minimap at the bottom-left. The minimap viewport rectangle follows the view.
- Inspection: selecting a node fills the inspector. Title, description, badge,
  icon and accent edits apply to the card live. Duplicate, Focus and Delete
  operate on the current selection.
- Palette: Trigger, HTTP, Transform, Branch, Database, Notify and Approval
  buttons add correctly themed cards in the visible part of the graph.
- Theme: the header switch swaps the complete FluidUI dark/light palette; the
  canvas, cards and chrome follow it.
- Save/load: the sidebar path is editable. Save writes versioned JSON, Load
  restores nodes, edges, viewport, selection, title and theme. Failures leave the
  live graph untouched.
- HTML export: exports the same graph with `flow.HTML`, including the selected
  viewport, edge labels, markers, controls and minimap. The document is static
  and script-free so ASMR or a browser can render it without the editor.

## Controls

| Input | Action |
| --- | --- |
| Drag background | Pan |
| Wheel | Zoom around the pointer |
| Drag node | Move a card |
| Drag handle | Connect two cards |
| Click / Shift-click | Select / toggle selection |
| Shift-drag background | Marquee select |
| Delete / Backspace | Remove selected nodes and edges |
| Double-click node | Focus it at 110% zoom |
| Ctrl/Cmd+S | Save JSON |
| Ctrl/Cmd+O | Load JSON |
| Ctrl/Cmd+E | Export HTML |

The sidebar and inspector each scroll independently when the window is short.

## Save format

The app uses a typed, versioned `workflowDocument` in `document.go`:

```json
{
  "app": "flow-studio",
  "version": 1,
  "title": "Order pipeline",
  "theme": "dark",
  "viewport": { "X": 31, "Y": 47, "Zoom": 1.4 },
  "nodes": [
    {
      "id": "trigger",
      "type": "trigger",
      "position": { "X": 0, "Y": 100 },
      "width": 180,
      "height": 68,
      "data": {
        "Label": "Trigger",
        "Description": "Incoming event",
        "Badge": "EVENT",
        "Icon": "zap",
        "Accent": { "R": 74, "G": 93, "B": 240, "A": 255 }
      }
    }
  ],
  "edges": [
    { "id": "trigger-validate", "source": "trigger", "target": "validate" }
  ],
  "selectedNodes": ["trigger"],
  "selectedEdges": []
}
```

Saves are atomic (temporary file, `fsync`, rename) and the loader checks the
schema version, unique IDs, finite geometry, edge endpoints and selection IDs
before mutating the live graph. The document is intentionally app-specific: it
stores the standard `flow.NodeData` card payload rather than arbitrary `Data`
values. A host with custom node payloads should add its own typed conversion.

## Tests

```sh
cd fluidui
CGO_ENABLED=0 go test -buildvcs=false ./cmd/flow-studio
```

The tests construct the app without a window, lay it out, drive the real widget
callbacks for palette/inspector/save/load/export actions, and check JSON and HTML
round-trips, failed-load preservation and keyboard shortcuts. A separate GPU
capture verifies the composed window:

```sh
CGO_ENABLED=0 go run -buildvcs=false ./cmd/flow-studio -capture captures/flow-studio-dark.png
CGO_ENABLED=0 go run -buildvcs=false ./cmd/flow-studio -dark=false -capture captures/flow-studio-light.png
```

## Files

- `main.go` — Ebitengine/GPU host and bounded capture mode.
- `app.go` — retained widget tree, live canvas, palette and inspector.
- `document.go` — versioned JSON save/load and atomic file writes.
- `sample.go` — starting workflow and node palette definitions.
- `app_test.go`, `document_test.go` — headless interaction and persistence tests.

See [workflows](../../docs/flow.md) for the native canvas and HTML renderer
APIs.
# Local import provenance

Imported under [FluidUI #295](https://github.com/leaanthony/aurora/issues/295)
from the completed DSH “Workflow Demo” chat. Source commits `f11372b74`
(Flow widget) and `aaa2d0bbd` (Flow Studio) were imported individually.
Their original issue numbers were DSH placeholders, not the GitHub tracking
issue for this import.

Integration preserves the existing application/gallery selection, native CSS
demo, and motion renderer helpers. The ASMR engine and browser sources are
unchanged; the optional Flow HTML helpers are additions in the host integration.

On macOS, Flow Studio, the standard FluidUI app, and the motion demo build.
Flow Studio launches with Metal on Apple M4 Max. DSH's test and save/load
reports were reviewed; tests were not rerun for this local import.
