# MCP app automation

The optional `automation` package lets an AI agent inspect and interact with a
running FluidUI app. It uses the [official MCP Go SDK](https://github.com/modelcontextprotocol/go-sdk).
Rendering and hit testing stay in the existing Go/GPU pipeline. There is no C
bridge, OS input injection, screen-recording permission, or external encoder.

## Run the demo

For a self-running presentation with an actual MCP client:

```sh
CGO_ENABLED=0 go run ./cmd/automation-demo
```

The cursor glides between native controls, types, toggles a switch, drags a
slider, and adds and replaces a preview card. Click rings and translucent
keycaps are drawn by the GPU. Keys accumulate in a centered row; each new key
resets the inactivity delay. The row then falls and fades away. The first pass
saves screenshots and a 30 FPS recording in `artifacts/automation-demo`; later
passes replay without recording. `--capture-dir` changes the output directory.
The window uses native Retina density and reports MCP status in its title bar.

To control the component gallery from your own client:

```sh
CGO_ENABLED=0 go run ./cmd/gallery --mcp=127.0.0.1:8765 --capture-dir=artifacts/captures
```

Connect a Streamable HTTP MCP client to `http://127.0.0.1:8765/mcp`. The address
must be a literal loopback IP. The handler also validates the client address,
Host, and Origin. This is an opt-in local development endpoint: local processes
can control the app while it is enabled. Normal gallery launches have no server.

For clients that launch a stdio MCP process:

```sh
CGO_ENABLED=0 go build -o artifacts/gallery-mcp ./cmd/gallery
```

```json
{
  "mcpServers": {
    "fluidui": {
      "command": "/absolute/path/to/fluidui/artifacts/gallery-mcp",
      "args": ["--mcp=stdio", "--capture-dir=/absolute/path/to/captures"]
    }
  }
}
```

Launch in a logged-in graphical desktop session. Logs use stderr, leaving stdout
for the protocol. The app runs while unfocused. macOS selects Retina density by
default: a 772×636 logical window produces a 1544×1272 capture on a 2× display.
Do not pass `--scale=1` on Retina unless a lower-resolution render is intended.

## Tools

| Tool | What it does |
| --- | --- |
| `inspect` | Returns widgets, state, logical screen bounds, viewport and supported declarative kinds. |
| `screenshot` | Waits for a rendered frame; returns an inline PNG, capture resource and file metadata. |
| `start_video` | Starts bounded capture: `fps` 1–30 (default 10), `max_seconds` 1–60 (default 10). |
| `stop_video` | Finalizes the active recording, or retrieves the last automatically stopped recording. Returns a video resource and frame/duration metadata. |
| `input` | Dispatches ordered virtual pointer, keyboard and Unicode text events. |
| `add_components` | Adds a validated list of component definitions in parent-before-child order. |
| `replace_components` | Atomically replaces one component and its entire subtree. |
| `start_tape` (terminal) | Starts recording PTY output, input, query replies and resize events. |
| `stop_tape` (terminal) | Returns the recorded JSONL tape as a downloadable resource. |
| `play_tape` (terminal) | Replays a captured tape through the terminal renderer. |

The standalone terminal adds `start_tape`, `stop_tape` and `play_tape`. A tape
is newline-delimited JSON (`application/x-ndjson`): the versioned header stores
the initial terminal size, then timestamped records store PTY output bytes,
typed input, terminal query replies and resize events. JSON encodes byte arrays
as base64, preserving split ANSI and UTF-8 sequences exactly. `stop_tape`
returns a resource link that can be downloaded with `resources/read`; `play_tape`
replays its output and resizes through the native terminal renderer. Input is
kept in the tape for inspection but is not sent to a shell during visual
playback. A downloaded tape can also be opened with
`cmd/terminal --replay-tape=/path/to/session.jsonl --mcp=127.0.0.1:8765` so it
can be captured again as a screenshot or video.

Run the interactive terminal with automation enabled using:

```sh
go run ./cmd/terminal --mcp=127.0.0.1:8765 --capture-dir=artifacts/terminal
```

The terminal keeps the same screenshot, video and virtual-input tools as other
apps. While MCP automation is attached, use its `input` tool to type; physical
input is reserved for normal launches without an attached automation session.

Captures are available through `resources/read` at the returned
`fluidui://captures/{id}` URI. Only this session's captures can be read. The most
recent eight completed captures are retained; older files are removed. Copy
files elsewhere to keep them. With no capture directory, files live in a private
temporary directory removed at shutdown. A configured directory persists.

Screenshots contain the app framebuffer at render density, including rendered
popups and effects, but no OS window decorations or system pointer. Capture is
explicit: without a screenshot request or recording, the automation adapter does
no readback. Pixel readback necessarily crosses from GPU to CPU; PNG/JPEG encoding
and disk writes run on background goroutines. At most four screenshots may be
pending, and video has a two-frame queue.

Video is standard indexed MJPEG AVI (`video/x-msvideo`), encoded with Go's standard
library. It contains app frames without audio. VLC and FFmpeg can play/decode it.
No FFmpeg installation is needed to record. The first frame fixes its dimensions;
window resizes are fitted with letterboxing. Capture uses a fixed timeline and
repeats prior frames when sampling or encoding falls behind; metadata reports
captured and repeated/dropped frames. Clips automatically stop at the configured
duration. Captures are limited to 8192 pixels per side and 16,000,000 total pixels;
video files are capped at 512 MiB. Reduce the window or render scale if needed.

## Input

Coordinates are **logical app pixels**, including scroll and widget transforms.
Use `inspect` bounds directly; divide screenshot pixel coordinates by render
density before sending them. The virtual device uses normal hit testing, focus,
selection, keyboard shortcuts, scrolling and application callbacks. It cannot
control another application. Physical app input is suspended while automation is
attached; a private in-memory clipboard handles copy/paste shortcuts.

```json
{
  "events": [
    {"type": "click", "x": 90, "y": 120},
    {"type": "text", "text": "Café 👋"},
    {"type": "key", "key": "a", "control": true},
    {"type": "key", "key": "backspace"},
    {"type": "scroll", "x": 100, "y": 300, "delta_y": 120}
  ]
}
```

Event types: `move`, `down`, `up`, `click`, `scroll`, `key`, `text`, `reset`.
Left is the default button; `right` opens context menus through the app's
secondary-pointer API. For dragging, send down, moves, then up. Events can span
calls. `reset` cancels active pointer interaction. Modifier flags are `shift`,
`control`, `alt`, `meta` on each event. Keys use fluidui names: `tab`, `enter`,
`space`, arrows (`left` etc.), `home`, `end`, `page-up`, `page-down`, `backspace`,
`delete`, `escape`, `context-menu`, `f10`, editing shortcut letters `a/c/v/x/y/z`,
and navigation letters `j/n/k/p`. The UI models key activations, not OS scan codes
or separate key-up events. Text is composed Unicode input. A batch accepts at
most 256 events and is validated before dispatch.

For smooth cursor motion, add `duration_ms` to a `move` event:

```json
{"events": [{"type": "move", "x": 320, "y": 240, "duration_ms": 600}]}
```

This interpolates actual pointer input, including hover and dragging, using
the app's animation clock. A move allows at most 3000 ms, and a batch at most
15000 ms in total. Following events wait for the move; the tool returns after
the sequence completes. Other inspection and capture requests stay responsive.
Reduced motion snaps to the destination. Canceling a sequence resets pointer
capture and discards its remaining events.

### Visible input feedback

Enable presentation feedback before starting the app loop:

```go
session.Visuals = automation.NewInputVisuals()
```

The optional overlay shows the virtual cursor, click rings, shortcuts and typed
characters. The arrow has a soft glow and a rotating cyan, blue, violet and pink
border; its tip stays anchored to the actual input coordinates. It appears in
the app and its captures. Leave `Visuals` nil for clean
captures. Keycaps are 50% opaque; rapid keypresses extend one centered row without
restarting existing keys' entrance animations. After 1.2 seconds without a key,
the row accelerates downward and fades over 0.6 seconds. Reduced motion keeps
the feedback still and clears it after the delay. Repainting stops once all
feedback disappears; a visible cursor repaints to animate its border.
Only events dispatched through the session are shown; this is not a system-wide
keyboard monitor.

## Live components

`widgets` is a flat array; a parent must already exist or precede its children.
`bounds` uses lowercase `x/y/w/h`. Top-level properties use snake_case; nested
styles/options use the existing Go field names. Tool schemas describe accepted
properties. `inspect` lists supported declarative kinds; `WidgetSpec` is the Go
representation. For flex lengths, `Unit: 1` means logical pixels and `Unit: 2`
means percent. `Direction: 1` is a column. Unspecified values retain Go defaults.

Call `add_components` with:

```json
{
  "widgets": [
    {
      "id": "agent-panel", "kind": "flex",
      "bounds": {"x": 24, "y": 90, "w": 300, "h": 150},
      "flex": {"Direction": 1, "Gap": 12, "Padding": {"Top": 16, "Left": 16}},
      "surface": {"Radius": 16, "Fill": {"Color": {"R": 220, "G": 240, "B": 250, "A": 255}}}
    },
    {"id": "agent-title", "kind": "label", "parent": "agent-panel", "text": "Added by an agent"},
    {"id": "agent-button", "kind": "button", "parent": "agent-panel", "text": "Try me", "variant": "outline"}
  ]
}
```

Call `replace_components` with `id: "agent-panel"` and a new `widgets` array.
Its first entry must keep that root ID and parent. Descendants may have new IDs.
The replacement retains the root's insertion position. Invalid trees leave the
live UI untouched. Unrelated components retain their pointers, state and Go
callbacks. Generated implementation children shown by inspection must be edited
through their public component owner. Replaced state/callbacks belong to the old
subtree and are discarded; normal built-in interaction and `UI.OnEvent` continue.
Live edits are in-memory changes, not source-file edits or executable Go code.

For Go callers, the core APIs are:

```go
err := app.AddWidgets(parent, child)
err = app.Replace("agent-panel", replacement, replacementChild)
err = app.RemoveTree("agent-panel")
snapshot := app.Inspect()
```

They run on the app's update goroutine. Tree editing validates isolated copies
before committing and reflows the current viewport.

## Attach to another app

```go
session, err := automation.NewSession("artifacts/captures")
if err != nil { return err }
game.Automation = session // *stage.Stage
gpu.SetRunnableOnUnfocused(true)

ctx, cancel := context.WithCancel(context.Background())
defer cancel()
go func() { log.Print(automation.ServeStdio(ctx, session)) }()
err = gpu.RunGame(game)
session.Close() // after the render loop stops
return err
```

Alternatively serve `automation.HTTPHandler(session)` at `/mcp` on a loopback
listener. The existing gallery launcher demonstrates listener lifecycle and
error handling. `automation.NewServer(session)` exposes the MCP server itself
for apps managing their own transport.

Other render adapters can implement the same update/capture hook: call
`Session.Update(ui)` on the UI goroutine; invalidate when it returns true; query
`NeedsFrame(now)` after drawing; supply a fresh RGBA framebuffer copy to
`Capture(pixels, now)`, or call `CaptureFailed(err)`. The transport never touches
the widget tree or GPU directly. Always close the session after rendering stops.
For presentation feedback, call `Session.DrawOverlay(renderer, ui)` after the
app draws and before submitting its frame. `stage.Stage` does this automatically.

## Verification

```sh
CGO_ENABLED=0 go test ./...
# With the MCP gallery above still running:
CGO_ENABLED=0 FLUIDUI_MCP_URL=http://127.0.0.1:8765/mcp \
  FLUIDUI_MCP_ARTIFACTS=/tmp/fluidui-mcp-proof \
  go test ./automation -run TestLiveMCP -count=1 -v
# Or test a client-launched stdio app:
CGO_ENABLED=0 FLUIDUI_MCP_COMMAND="$PWD/artifacts/gallery-mcp" \
  go test ./automation -run TestLiveMCP -count=1 -v
```

The live test uses an official MCP client with no mock handler or renderer. It
adds a container, clicks a checkbox, enters Unicode text, edits it with keyboard
shortcuts, scrolls content, rejects an invalid replacement, replaces the subtree,
and verifies the actual PNG and video pixels before/after. It leaves the
replacement panel visible. Unit tests additionally cover protocol validation,
loopback restrictions, cancellation, atomic editing, generated component
callbacks, bounded queues, recording cadence, resizing and AVI decoding.
