# NanoUI example applications

These FluidUI commands recreate the three runnable examples in
[justrach/nanoui](https://github.com/justrach/nanoui) as native FluidUI apps.
The existing `cmd/nanoui-demo` remains the widget-port showcase.

Run from `fluidui/`:

```sh
go run ./cmd/nanoui-gallery
go run ./cmd/nanoui-counter
go run ./cmd/nanoui-hello
```

Each command accepts `-dark` to start with the dark palette, `-frames N` for a
bounded native render, and `-test-only-software` only with a positive frame
limit. Press `T` in any app to switch the theme.

The Gallery keeps the upstream controls, task list, typography, 10,000-row
virtual list and Liquid Glass material in a native scrollable window. Counter
adds increment, decrement and reset actions. Hello keeps the editable greeting,
todo add/toggle/remove actions, and a once-per-second status heartbeat. The
upstream Hello webview and Zig/JavaScript service bridge are represented by
native Go UI and state instead of adding a second web stack to FluidUI.
