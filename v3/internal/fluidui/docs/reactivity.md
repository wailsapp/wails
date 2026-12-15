# Optional scoped state

`reactive` adds signals, derived values and effects to the existing retained UI.
It has no rendering, window-system or Wails dependency. Existing imperative
controllers remain valid; importing this package does not change their behavior.
The implementation is original FluidUI code and contains no NSGo source.

Create one root per application UI and assign it to `stage.Stage.Reactive`.
`Game.Update` flushes background posts before input, then settles bindings after
input. `Game.Close` disposes the root. Custom hosts call `Flush` on their UI
goroutine before layout and `Dispose` when the application closes.

```go
scope := reactive.New()
count := reactive.NewSignal(scope, 0)
game.Reactive = scope

// Register the label before binding it. Its kind must be fluidui.TextKind.
_, err := binding.Text(scope, game.UI, "count", game.Invalidate, func() string {
    return strconv.Itoa(count.Get())
})
if err != nil {
    return err
}
// In a button callback:
count.Update(func(n int) int { return n + 1 })
```

The runnable [counter example](../examples/reactive-counter) includes imports,
error handling, a real GPU host, background posts and a reusable test scenario.
See [testing](testing.md) and the [measured workloads](benchmarks.md).

## State and scheduling

`NewSignal(scope, value)` accepts comparable Go values. `Get` subscribes the
currently running effect; `Peek` reads without subscribing. Equal `Set` calls do
not notify. Writes update the value immediately, but dependent effects are queued
and coalesced until the next `Flush`. Multiple writes before a flush therefore
produce one binding update with the final value. Effects that themselves write
signals can cause further runs in that flush; an unsettled feedback loop panics
after 10,000 settling rounds. A round can process any number of independent
bindings; the limit detects repeated scheduling, not large interfaces.

`scope.Effect(fn)` runs immediately and returns an idempotent cancellation
function. Each run replaces its dependencies, so conditional reads unsubscribe
from the old branch. Effects have no ordering guarantee: use a memo for dependent
calculations, and keep side effects independent. Scopes are explicit lifetimes;
creating child scopes/effects inside a rerunning effect does not dispose the
previous children automatically.

`NewMemo(scope, compute)` caches a derived value lazily. Its computation must be
pure: do not write signals or create effects/scopes inside it. Reading a dirty
memo refreshes its inputs before returning, including diamond dependencies.
Dependency changes invalidate downstream effects even when the computed value
ends up equal. Cyclic memo reads panic. Roots have independent dependency graphs. Keep related state under one root,
and do not nest effects from different roots: tracking is local to each root.

All state operations, including disposal, belong to the UI goroutine. Only
`scope.Post(fn)` and `scope.Closed()` are safe from other goroutines. For example,
after a worker finishes loading data:

```go
accepted := scope.Post(func() { title.Set(loadedTitle) })
```

`Post` returns false once that scope is disposed. Pending callbacks for disposed
scopes are discarded. A callback posted while draining waits for the next flush.
Post does not wake a sleeping host; a custom event-driven host must arrange a
wakeup. The normal `Game.Update` loop keeps pumping even when painting is on demand.

## Widget lifetime and invalidation

`binding.Text` updates non-editable text and invalidates only on an actual change.
`binding.Widget` supports other properties through an application callback that
reads signals, applies state and returns whether layout/painting needs refreshing.
Pass `game.Invalidate` to refresh retained frames automatically. Use existing
controller/editing methods for controls with selection, undo or other internal
state; assigning an editable widget's text field directly bypasses those methods.

Each binding owns a child scope tied to the current widget incarnation through
`UI.OnRemove`. Removing a subtree or replacing a widget disposes those scopes,
unsubscribes their effects and cancels queued work. Reusing an ID or even the
same widget pointer does not transfer the old binding. Failed transactional tree
edits leave subscriptions intact. Applications can also register removal cleanup
without using reactive state; the returned function cancels that subscription.

`scope.Cleanup(fn)` runs once on disposal, after child disposal and in reverse
registration order within that scope. Disposing a parent recursively disposes its
children. Child ordering is unspecified. Disposed signals retain their last
value but reject subsequent writes; disposed memos retain their last computed value.

Run ownership and scheduling checks with:

```sh
go test -race ./reactive ./binding ./uitest
CGO_ENABLED=0 go test . ./stage
```
