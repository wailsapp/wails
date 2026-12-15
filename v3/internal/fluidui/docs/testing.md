# Application checks from model to live GPU

The `fluidui` command provides a single entry point for the scoped-state and
interaction checks introduced with the reactive API. It does not replace the
renderer, component, accessibility, or platform-specific suites elsewhere in this
module.

Run these commands from `fluidui/`:

```sh
go run -buildvcs=false ./cmd/fluidui check
go run -buildvcs=false ./cmd/fluidui test
go run -buildvcs=false ./cmd/fluidui test -live -capture /tmp/fluidui-counter.png
go run -buildvcs=false ./cmd/fluidui bench -count 5
go run -buildvcs=false ./cmd/fluidui bench -live -count 5
```

`check` verifies the Go executable, module location, and prepared dependency files.
On Linux it checks `DISPLAY`, which the current desktop host uses through X11 or
XWayland. An available display is only permission to attempt initialization;
actual device evidence is obtained inside the running host. The CLI itself has
no windowing imports, so model checks also run with `DISPLAY` unset.

| Command or test | What a pass establishes | What it does not establish |
| --- | --- | --- |
| `fluidui test` | Signal propagation, scope disposal, widget binding lifetime, retained-model interactions, deterministic workload parity | Rendered pixels or platform integration |
| `fluidui test -live` | The same interaction scenario through an automation session; verified hardware; non-identical before/after GPU captures; retained/whole-frame agreement | Physical input delivery, IME behavior, screen-reader acceptance |
| `bench/updates` | CPU update/layout cost, allocations, and observable state equality | GPU cost, power, or user-visible latency |
| `bench/live` | Actual device identity, CPU submission timing, retained damage counts and final state | GPU execution time, compositor cost, or input-to-photon latency |

The live command fails if the device is unknown, a software renderer is selected,
the scenario times out, the window closes early, capture is unavailable, or the
retained rendering verifier reports a discrepancy. Without `-live`, its output
explicitly says that rendering was not run. There is no automatic software
fallback presented as a hardware pass.

## Share an interaction scenario

`uitest.App` resolves stable widget IDs using a value-only snapshot. Its `Press`,
`Type`, and `Wait` operations can run unchanged with either driver. See
[`app.Exercise`](../examples/reactive-counter/app/scenario.go) for the full example.

```go
counter, err := app.New()
if err != nil {
    return err
}
defer counter.Scope.Dispose()
driver := uitest.Headless{UI: counter.UI, Settle: counter.Settle}
return app.Exercise(ctx, driver)
```

The headless driver's `Settle` flushes scoped state and lays out a fixed viewport.
It cannot produce screenshots. The live host attaches `automation.NewSession` to
`Game.Automation`, assigns the scope to `Game.Reactive`, and calls the same
scenario with `uitest.Live{Session: session}` from a separate goroutine. Session
requests are dispatched on the host's update loop. Never call the live driver
from that loop: it would wait for the goroutine it blocks.

Keep assertions on observable state rather than widget pointers shared across
goroutines. Give scenarios a context deadline. When native text measurements are
absent, headless tests need explicit control sizes or a test measurement function
so hit targets have nonzero bounds; real GPU hosts use `Renderer.MeasureWidget`.

## Independent platform acceptance

Automation input goes directly through FluidUI's UI dispatch and uses a virtual
clipboard. A live automation pass must therefore be supplemented by native
keyboard/pointer, IME, focus, scaling, and accessibility checks for the host and OS
being shipped. Existing platform guides and native test suites describe those
checks. Availability of a semantic snapshot does not demonstrate that a screen
reader can traverse and activate the application.

For the measured workload and interpretation of timing results, see
[benchmarks](benchmarks.md).
