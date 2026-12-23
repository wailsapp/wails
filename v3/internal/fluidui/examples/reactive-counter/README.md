# Scoped reactive counter

This small FluidUI application keeps retained widgets, callbacks, and GPU drawing.
Signals update two labels through bindings; a memo derives the workspace summary.
The host gives the root scope to `Game.Reactive`, so updates settle on the UI
goroutine and closing the game disposes subscriptions and queued background work.

From `fluidui/`, with prepared dependencies:

```sh
go run -buildvcs=false ./examples/reactive-counter
go test -buildvcs=false ./examples/reactive-counter/app
go run -buildvcs=false ./examples/reactive-counter -selftest -capture /tmp/counter.png
```

`app.Exercise` types a workspace name, increments three times, verifies a derived
summary, and resets the counter. The model test runs it through `uitest.Headless`;
the selftest runs that same function through `uitest.Live`, backed by an
`automation.Session` attached to a real `stage.Stage`. The live test requires
verified hardware, reads back initial and final PNGs, checks that pixels changed,
and checks retained rendering against whole frames. It fails on software fallback.

The test uses synthetic UI input. It does not certify physical keyboard delivery,
IME composition, OS accessibility, or screen-reader interaction. See
[the testing guide](../../docs/testing.md) for the unified command and those
separate acceptance boundaries.

`app/` contains no GPU/windowing imports. Its lifecycle test also removes a bound
label while the application remains open and verifies that pending work is
discarded when the scope closes. Application authors can keep ordinary imperative
callbacks alongside bindings; the renderer and component architecture are unchanged.
