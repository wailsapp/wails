# Native frame scheduling

A FluidUI `View` with no application `Update` callback sleeps after the toolkit has settled. Native input, window exposure, resizing, accessibility actions and system-preference delivery wake it. Active toolkit animation and unknown custom timers keep updates running. Hidden windows stop GPU work and repaint when shown again.

An application `Update` callback keeps its historical continuous polling unless it supplies `NextUpdate`. The callback returns a duration relative to its invocation:

- `0`: continue at the display update interval.
- Positive: run again at that deadline; earlier input still wakes immediately.
- Negative: wait for native events or `View.Invalidate`.

`NextUpdate` runs on the UI thread after a completed frame. It is consulted only after toolkit work has settled. A timer-backed custom widget can declare its pending state through `Widget.OnStepPending`; an unspecified custom update remains conservative. Foreign embedded surfaces with update callbacks continue polling because their document clocks are not owned by the native toolkit.

A worker can use `UI.Post` to run a callback on the UI thread. After the first frame the desktop host can run a batch between display ticks, so a worker waiting for a result can continue before the next repaint. Each batch takes the callbacks already queued, in order. A callback that posts more work leaves it for a subsequent batch. After eight such batches the next frame takes over, keeping a chain of posts from running continuously between frames. Rendering, input, layout and host update hooks still run in the ordinary frame. A completed post does not guarantee that the result has been painted.

Workers with their own queue can enqueue changes for `View.Update`, then call `View.Invalidate()`. Invalidate is safe from any goroutine; it schedules layout and repaint on the owning UI thread. Mutating widget fields concurrently remains unsupported. Calls after view shutdown are ignored.

```go
pending := make(chan func(), 32)
view.Update = func() bool {
    changed := false
    for {
        select {
        case apply := <-pending:
            apply()
            changed = true
        default:
            return changed
        }
    }
}
view.NextUpdate = func() time.Duration { return -1 }

// Worker goroutine:
pending <- func() { status.Text = "Finished" }
view.Invalidate()
```

`View.Host(uihost.Key{}).FrameObserver`, for this module's tools, receives `stage.FrameMetrics` after renderer submission and the host's idle bookkeeping. These are CPU submission metrics, not GPU completion or input-to-photon measurements. The callback runs on the UI thread.

Native hosts use cancellable deadlines instead of permanently active frame clocks. GTK keeps its native frame clock while continuous animation is active and removes it once idle. macOS 14 and later do the same with a view display link, which follows the window between displays and is paused while the window cannot be seen; a window that wants frames and gets no tick for 250 ms draws anyway, so the application keeps running. Earlier macOS and Windows run a timer at the refresh rate of the window's screen or monitor. A display clock is for what is moving: something invalidated, or something that painted a frame ago. Work that is only being looked at, such as a pending timer, a held button or an `Update` with no deadline, polls at 60 Hz whatever the display can do, and on Linux on its frame clock. A counted run (`FrameLimit`) and an ordinary `wailsui.Session` game stay on a 60 Hz timer on macOS and Windows. A counted run has to finish where a display clock stops, and an ordinary game counts its updates as sixtieths of a second. Wake requests coalesce, callbacks check window lifetime, and pending timers are cancelled before renderer destruction. Ordinary `wailsui.Session` games continue polling unless they implement `NextFrameDelay() time.Duration` and `SetFrameWake(func())` with the same contract. Standalone Ebitengine behaviour is unchanged.

While a window's edge is dragged on macOS, the frame for each new size is drawn inside AppKit's `setFrameSize:`, not on the next display tick, and the tick after it is skipped. The renderer presents with the Core Animation transaction during a live resize, and this is the transaction that holds the new bounds, so the size and its picture reach the screen together. A frame drawn later leaves the layer stretching the previous one to the new bounds for a refresh or more. Content that should stay still moves by part of what the edge moved, then snaps back. Slow frames show it most, and only live resizes pay for it. `wailsui/cmd/pacecheck -liveresize` checks it on the real renderer, with no input posted.

On Windows nothing ties a present to the window's new size, and a frame drawn in `WM_SIZE` still reaches the compositor after the bounds it was drawn for, so a swap chain left to scale stretches the last frame just as a layer does. A hosted window's swap chain is therefore unscaled: the compositor shows the last frame at its own size. Past the end of the buffers it would show black, so they stay larger than the window, as a composition swap chain's do, and each frame fills what it does not cover with the page's colour (`Game.Page`). What a dragged edge uncovers is the page, until the frame for that size arrives, and that frame is drawn in `WM_SIZE` during the drag. GTK needs none of this. On X11 and Wayland a frame is drawn for the size GTK allocated and shown at its own size, so content can trail a moving edge by a frame but is never scaled.

`wailsui/cmd/resizecheck` measures this from outside the window on Windows and on Linux with `-tags resizecheck`, where X11 is needed. One process shows marks at known distances from the edges, and another drags an edge with real input and reads the marks back off the screen. Marks by the fixed edge that move in the ratio of their distances are a stretch.

`wailsui/cmd/nativeperf -demand` exercises idle, native resizing, worker-posted updates and application deadlines. `wailsui/cmd/wakecheck` injects committed text through each OS toolkit boundary and checks the first burst after dormancy, Unicode, hide/show, resize and retained focus. This is native event-path automation, not a physical-keyboard latency benchmark. Run retained-versus-full pixel verification separately with `FLUIDUI_VERIFY_PARTIAL=1`.
