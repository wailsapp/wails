// Package stage presents a FluidUI interface through the gpu engine. A Stage takes a
// window's input, lays the interface out and draws it, one frame at a time, and says
// when it needs the next one.
package stage

import (
	"context"
	"fmt"
	"math"
	"os"
	"runtime/trace"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/inpututil"

	"github.com/wailsapp/wails/v3/internal/fluidui/internal/clipboard"
	"github.com/wailsapp/wails/v3/internal/fluidui/internal/windowpolicy"
	"github.com/wailsapp/wails/v3/internal/fluidui/reactive"
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// Stage is one window's interface on the GPU: it implements gpu.Game, which a Wails
// window or gpu.RunGame drives.
type Stage struct {
	frameState
	partialDrawing
	retainedDrawing
	pointerState
	hostInput
	scaleState

	ordered      orderedInputState
	editCommands nativeEditCommands
	touchSync    touchSyncState
	// OnGraphicsRestored repaints application-owned GPU textures after browser
	// context restoration. UI state and CPU-uploaded textures are retained.
	OnGraphicsRestored       func() error
	graphicsGeneration       uint64
	accessibilityPublication accessibilityPublication
	// Preferences optionally follows native appearance, accessibility and locale settings.
	Preferences *PreferenceBinding
	// OnThemeFrame receives each theme shown, for colors resolved ahead of paint.
	OnThemeFrame      func(fluidui.Theme)
	morph             *themeMorph
	now               func() time.Time
	activePreferences *PreferenceBinding

	// Reactive is an optional root owned by this game. Update flushes posted
	// work before input and bindings after input; Close disposes the root.
	// Bindings should use Invalidate when their widget properties change.
	Reactive *reactive.Scope
	// Accessibility is optional. Update drains native actions before input and
	// publishes settled semantics after input and reactive bindings.
	Accessibility AccessibilityAdapter
	FrameLimit    int
	DrawCount     int
	UI            *fluidui.UI
	Renderer      *fluidui.Renderer
	// Paint runs before layout; it may change widget content and styles.
	Paint func(*fluidui.Renderer)
	// PaintPrepared paints application surfaces using the prepared UI layout.
	// Use this instead of Paint when the callback only draws, avoiding reflow.
	PaintPrepared func(*fluidui.Renderer)
	// OnDemand reuses the last GPU frame until input, a component timer, resize,
	// or Invalidate changes it. Leave false for continuously animated Paint callbacks.
	// Programmatic widget mutations in this mode must be followed by Invalidate.
	OnDemand bool
	// PaintOnUpdate reuses completed frames between simulation updates.
	// Input, resize and explicit invalidation still repaint immediately.
	PaintOnUpdate bool
	PaintOnDemand bool
	Tick          func() bool
	// PartialSurface names an embedded surface (a widget id) that the host changes by itself,
	// the way a scrolling page changes while the interface around it stays. With OnDemand, a
	// frame that only InvalidatePaint asked for, and a wheel the surface took, draw that
	// surface and what is painted over it on the last frame's picture instead of the whole
	// interface (UI.DrawSurface): it is the host's word that nothing else changed since
	// the last full frame. Leave empty to draw all of it every time.
	PartialSurface string
	// VerifyPartial draws every frame twice, partially and fully, and logs the frames in
	// which they differ (and shows the full one). For testing; FLUIDUI_VERIFY_PARTIAL=1 sets it.
	VerifyPartial bool
	// Immediate draws every frame whole, even on a backend that can draw only what changed
	// (see retained.go).
	Immediate bool
	// GPUFrame returns the renderer's GPU target after submitting its commands.
	// It is required: Draw never snapshots or uploads a CPU-rendered window image.
	// The renderer owns the returned image. A GPU-only copy retains the completed
	// frame independently of the renderer's next clear or resize. Call Close on exit.
	GPUFrame func() *gpu.Image
	// PresentTarget shows the renderer's own target and keeps no copy of it, which is a
	// picture the size of the window. It is for a host that draws in the renderer only as a
	// frame of this Stage, so that the target holds the last whole frame until the next.
	PresentTarget bool
	FrameObserver func(FrameMetrics)
	// ScriptedInput replaces physical input polling for bounded in-process demos.
	ScriptedInput func(*fluidui.UI) error
	// NativeInputObserver receives key and committed text events polled from the
	// host window before the UI dispatches them. Synthetic automation input does
	// not invoke this observer.
	NativeInputObserver func(NativeInputEvent)
	// UIClock optionally supplies monotonic elapsed time before component timers
	// advance. Nil uses wall time; deterministic captures can supply a fixed time.
	UIClock       func() time.Duration
	Width, Height int
	resize        resizeRequest
	rebuild       bool
	layoutReady   bool
	invalidations uint64
	// ResizeRenderer enables a resizable surface. When both resize callbacks are
	// nil, the logical size stays fixed.
	// The latest dimensions are applied immediately, before input and drawing.
	// The callback may resize and return the existing renderer to retain caches.
	ResizeRenderer func(int, int) (*fluidui.Renderer, error)
	// ResizeRendererWithScale also responds to display density changes, even at
	// unchanged logical dimensions. It takes precedence over ResizeRenderer.
	// Publish the new GPUFrame source only after successful creation. Game closes
	// the previous renderer after accepting the replacement.
	ResizeRendererWithScale func(width, height int, scale float64) (*fluidui.Renderer, error)
	// RenderScale fixes the density when positive; zero follows the window's
	// monitor (clamped to 0.5–2). Used only with ResizeRendererWithScale.
	RenderScale       float64
	layoutError       error
	animationStart    time.Time
	elapsed           time.Duration
	Automation        AppAutomation
	DeviceScaleFactor func() float64
}

// FrameMetrics reports time spent submitting a frame on the CPU. Ebitengine may
// execute GPU commands later; this is neither GPU execution time nor input latency.
type FrameMetrics struct {
	Draw              int
	Update            int
	Repainted         bool
	Partial           bool // the frame drew the PartialSurface alone
	Width, Height     int
	CPUSubmissionTime time.Duration
}

// NativeInputEvent records host window focus and keyboard input at the platform
// boundary. Type is "focus", "key", or "text".
type NativeInputEvent struct {
	Type      string            `json:"type"`
	Key       fluidui.Key       `json:"key,omitempty"`
	Text      string            `json:"text,omitempty"`
	Focused   bool              `json:"focused,omitempty"`
	Modifiers fluidui.Modifiers `json:"modifiers"`
}

var keys = []struct {
	native  gpu.Key
	logical fluidui.Key
}{
	{gpu.KeyMinus, fluidui.KeyMinus}, {gpu.KeyEqual, fluidui.KeyEqual}, {gpu.Key0, fluidui.Key0},
	{gpu.Key1, fluidui.Key1}, {gpu.Key2, fluidui.Key2}, {gpu.Key3, fluidui.Key3}, {gpu.Key4, fluidui.Key4}, {gpu.Key5, fluidui.Key5},
	{gpu.Key6, fluidui.Key6}, {gpu.Key7, fluidui.Key7}, {gpu.Key8, fluidui.Key8}, {gpu.Key9, fluidui.Key9},
	{gpu.KeyComma, fluidui.KeyComma}, {gpu.KeyPeriod, fluidui.KeyPeriod}, {gpu.KeySlash, fluidui.KeySlash},
	{gpu.KeyA, fluidui.KeyA}, {gpu.KeyB, fluidui.KeyB}, {gpu.KeyC, fluidui.KeyC},
	{gpu.KeyD, fluidui.KeyD}, {gpu.KeyE, fluidui.KeyE}, {gpu.KeyF, fluidui.KeyF},
	{gpu.KeyG, fluidui.KeyG}, {gpu.KeyH, fluidui.KeyH}, {gpu.KeyI, fluidui.KeyI},
	{gpu.KeyJ, fluidui.KeyJ}, {gpu.KeyK, fluidui.KeyK}, {gpu.KeyL, fluidui.KeyL},
	{gpu.KeyM, fluidui.KeyM}, {gpu.KeyN, fluidui.KeyN}, {gpu.KeyO, fluidui.KeyO},
	{gpu.KeyP, fluidui.KeyP}, {gpu.KeyQ, fluidui.KeyQ}, {gpu.KeyR, fluidui.KeyR},
	{gpu.KeyS, fluidui.KeyS}, {gpu.KeyT, fluidui.KeyT}, {gpu.KeyU, fluidui.KeyU},
	{gpu.KeyV, fluidui.KeyV}, {gpu.KeyW, fluidui.KeyW}, {gpu.KeyX, fluidui.KeyX},
	{gpu.KeyY, fluidui.KeyY}, {gpu.KeyZ, fluidui.KeyZ},
	{gpu.KeyTab, fluidui.KeyTab}, {gpu.KeyEnter, fluidui.KeyEnter}, {gpu.KeySpace, fluidui.KeySpace},
	{gpu.KeyArrowLeft, fluidui.KeyLeft}, {gpu.KeyArrowRight, fluidui.KeyRight},
	{gpu.KeyArrowUp, fluidui.KeyUp}, {gpu.KeyArrowDown, fluidui.KeyDown},
	{gpu.KeyHome, fluidui.KeyHome}, {gpu.KeyEnd, fluidui.KeyEnd},
	{gpu.KeyPageUp, fluidui.KeyPageUp}, {gpu.KeyPageDown, fluidui.KeyPageDown}, {gpu.KeyInsert, fluidui.KeyInsert},
	{gpu.KeyNumpad0, fluidui.KeyNumpad0}, {gpu.KeyNumpad1, fluidui.KeyNumpad1}, {gpu.KeyNumpad2, fluidui.KeyNumpad2},
	{gpu.KeyNumpad3, fluidui.KeyNumpad3}, {gpu.KeyNumpad4, fluidui.KeyNumpad4}, {gpu.KeyNumpad5, fluidui.KeyNumpad5},
	{gpu.KeyNumpad6, fluidui.KeyNumpad6}, {gpu.KeyNumpad7, fluidui.KeyNumpad7}, {gpu.KeyNumpad8, fluidui.KeyNumpad8},
	{gpu.KeyNumpad9, fluidui.KeyNumpad9}, {gpu.KeyNumpadDecimal, fluidui.KeyNumpadDecimal},
	{gpu.KeyNumpadDivide, fluidui.KeyNumpadDivide}, {gpu.KeyNumpadMultiply, fluidui.KeyNumpadMultiply},
	{gpu.KeyNumpadSubtract, fluidui.KeyNumpadSubtract}, {gpu.KeyNumpadAdd, fluidui.KeyNumpadAdd},
	{gpu.KeyNumpadEnter, fluidui.KeyNumpadEnter}, {gpu.KeyNumpadEqual, fluidui.KeyNumpadEqual},
	{gpu.KeyBackspace, fluidui.KeyBackspace}, {gpu.KeyDelete, fluidui.KeyDelete}, {gpu.KeyEscape, fluidui.KeyEscape},
	{gpu.KeyContextMenu, fluidui.KeyContextMenu},
	{gpu.KeyF1, fluidui.KeyF1}, {gpu.KeyF2, fluidui.KeyF2}, {gpu.KeyF3, fluidui.KeyF3}, {gpu.KeyF4, fluidui.KeyF4},
	{gpu.KeyF5, fluidui.KeyF5}, {gpu.KeyF6, fluidui.KeyF6}, {gpu.KeyF7, fluidui.KeyF7}, {gpu.KeyF8, fluidui.KeyF8},
	{gpu.KeyF9, fluidui.KeyF9}, {gpu.KeyF10, fluidui.KeyF10}, {gpu.KeyF11, fluidui.KeyF11}, {gpu.KeyF12, fluidui.KeyF12},
}

func (g *Stage) Update() (err error) {
	if trace.IsEnabled() {
		defer trace.StartRegion(context.Background(), "fluidui.update").End()
	}
	if g.touchSync.closed {
		return gpu.Termination
	}
	if g.touchSync.busy {
		return fmt.Errorf("reentrant game update")
	}
	g.registerOrderedInput()
	if g.ordered.stream != nil && !g.ordered.stream.Active() {
		return fmt.Errorf("ordered input registration replaced")
	}
	g.touchSync.busy = true
	g.invalidateTouchAtUpdate()
	g.touchSync.inputEpoch = gpu.BrowserInputEpoch()
	defer g.leaveTouchOperation()

	if g.UI != nil && g.UI.TransitionShaderValidator == nil {
		if err := g.UI.SetTransitionShaderValidator(func(shader *fluidui.TransitionShader) error {
			if g.Renderer == nil {
				return fmt.Errorf("renderer is not ready")
			}
			return g.Renderer.ValidateTransitionShader(shader)
		}); err != nil {
			return err
		}
	}
	if g.Reactive != nil {
		g.Reactive.Flush()
	}
	defer func() {
		if err == nil {
			err = g.settleUpdate()
		}
		g.publishEditCommands()
	}()
	if g.layoutError != nil {
		return g.layoutError
	}
	if g.ResizeRendererWithScale != nil {
		width, height := g.Width, g.Height
		if g.resize.pending {
			width, height = g.resize.width, g.resize.height
		}
		g.queueResize(width, height)
		if g.layoutError != nil {
			return g.layoutError
		}
	}
	// Flush before focus/input handling so the displayed layout and hit tests
	// agree, including when a window-manager resize has taken keyboard focus.
	if err := g.flushResize(); err != nil {
		return err
	}
	if err := g.updatePreferences(); err != nil {
		return err
	}
	if err := g.stepThemeMorph(); err != nil {
		return err
	}
	if err := g.drainAccessibility(); err != nil {
		return err
	}
	if !g.clipboardBound {
		if g.UI.Clipboard == nil {
			g.UI.Clipboard = clipboard.New()
		}
		g.clipboardBound = true
	}
	g.frames++
	g.updateComponents()
	if g.UI.Flush() {
		g.Invalidate()
	}
	if g.Tick != nil && g.Tick() {
		g.Invalidate()
	}
	if g.FrameLimit > 0 && g.frames > g.FrameLimit {
		g.endTextInput(false)
		return gpu.Termination
	}
	focused := gpu.IsFocused()
	if !g.focusKnown || g.wasFocused != focused {
		g.UI.SetWindowFocused(focused)
		if g.NativeInputObserver != nil {
			g.NativeInputObserver(NativeInputEvent{Type: "focus", Focused: focused})
		}
		g.focusKnown = true
	}
	if g.wasFocused && !focused {
		g.UI.CancelPointer()
		clear(g.keyRepeats)
		g.endTextInput(false)
		g.Invalidate()
	}
	g.wasFocused = focused
	if g.updateAutomation() {
		return nil
	}
	defer func() {
		// Finding the cursor walks the tree. It stays as it was where the pointer has not
		// moved and nothing has changed under it, which would have asked for a frame.
		if !g.frameValid || !g.cursorApplied {
			applyCursor(g.UI.Cursor())
			g.cursorApplied = true
		}
	}()
	if g.ScriptedInput != nil {
		g.stepScroll(time.Now())
		g.Invalidate()
		return g.ScriptedInput(g.UI)
	}
	g.stepScroll(time.Now())
	x, y := gpu.CursorPosition()
	if files := gpu.DroppedFiles(); files != nil {
		g.UI.DropFiles(float64(x), float64(y), files)
		g.Invalidate()
	}
	scrolled := g.pollScroll(x, y, gpu.IsKeyPressed(gpu.KeyShift), focused)
	if surfaceOnly := g.UI.TakeSurfaceInput(); scrolled && surfaceOnly && g.PartialSurface != "" {
		scrolled = false // (the page took the wheel: it scrolled, the interface did not)
		g.InvalidatePaint()
	}
	g.captureTouchEvents()
	var keysChanged, keysSurface bool
	if focused && g.hasOrderedInput() {
		g.UI.Viewport = fluidui.Rect{W: float64(g.Width), H: float64(g.Height)}
		if err := g.prepareLayout(); err != nil {
			return err
		}
		// Queued edits still belong to the native editor that received them.
		// Pointer focus changes cancel that editor and would discard its tail.
		keysChanged, keysSurface, err = g.updateOrderedKeyboard()
		if err != nil {
			return fmt.Errorf("ordered input: %w", err)
		}
		if g.touchSync.closed {
			return gpu.Termination
		}
	}
	touched := g.pollTouch(focused)
	if touched {
		g.frameValid, g.fullPending = false, true
	}
	if !focused {
		g.discardUnfocusedOrderedKeys()
		g.drainEditCommands(false)
		return g.updateUnfocusedTouchText()
	}
	g.UI.Viewport = fluidui.Rect{W: float64(g.Width), H: float64(g.Height)}
	if err := g.prepareLayout(); err != nil {
		return err
	}
	real := !g.pointerOwned()
	if !touched && real {
		g.updatePointer(x, y)
	}
	g.UI.StepTextSelection(g.inputDelta.Seconds())
	mods := fluidui.Modifiers{Shift: gpu.IsKeyPressed(gpu.KeyShift), Control: gpu.IsKeyPressed(gpu.KeyControl), Alt: gpu.IsKeyPressed(gpu.KeyAlt), Meta: gpu.IsKeyPressed(gpu.KeyMeta)}
	var imeHandled, imeOwnsText bool
	if !g.hasOrderedInput() {
		imeHandled, imeOwnsText, err = g.updateTextInput()
	}
	if err != nil {
		return fmt.Errorf("text input: %w", err)
	}
	inputChanged := g.drainEditCommands(true) || scrolled
	inputChanged = g.UI.SetPointerModifiers(mods) || inputChanged
	// The release of the secondary button is reported, so it can be held to drag.
	g.UI.ReportsSecondaryRelease = true
	if real && inpututil.IsMouseButtonJustPressed(gpu.MouseButtonRight) {
		g.endTextInput(true)
		inputChanged = true
		g.UI.SecondaryPointerDown(float64(x), float64(y))
	}
	if real && inpututil.IsMouseButtonJustReleased(gpu.MouseButtonRight) {
		inputChanged = true
		g.UI.SecondaryPointerUp(float64(x), float64(y))
	}
	if !touched && real && inpututil.IsMouseButtonJustPressed(gpu.MouseButtonLeft) {
		g.endTextInput(true)
		inputChanged = true
		g.UI.PointerDownWithModifiers(float64(x), float64(y), mods)
	}
	if !touched && real && inpututil.IsMouseButtonJustReleased(gpu.MouseButtonLeft) {
		inputChanged = true
		g.UI.PointerUp(float64(x), float64(y))
	}
	if !g.hasOrderedInput() {
		keysChanged, keysSurface = g.updateKeyboard(mods, imeHandled, imeOwnsText)
	}
	if err := g.refreshTextInput(); err != nil {
		return fmt.Errorf("text input: %w", err)
	}
	inputChanged = keysChanged || inputChanged
	if keysSurface && g.PartialSurface != "" {
		g.InvalidatePaint() // (the page took the keys: it changed, the interface did not)
	} else if keysSurface {
		inputChanged = true
	}
	// Either button held is a drag: a panel header is dragged with the secondary one too.
	g.noteInput(x, y, gpu.IsMouseButtonPressed(gpu.MouseButtonLeft) || gpu.IsMouseButtonPressed(gpu.MouseButtonRight), inputChanged)

	return nil
}

func (g *Stage) updateComponents() {
	if g.animationStart.IsZero() {
		g.animationStart = time.Now()
	}
	elapsed := time.Since(g.animationStart)
	if g.UIClock != nil {
		elapsed = g.UIClock()
	}
	elapsed = max(g.elapsed, elapsed)
	g.inputDelta = min(elapsed-g.elapsed, 50*time.Millisecond)
	g.elapsed = elapsed
	if g.UI.Update(g.elapsed) {
		if g.PartialSurface != "" && g.UI.UpdateSurfaceOnly() {
			g.InvalidatePaint() // (the page changed, the interface around it did not)
		} else {
			g.Invalidate()
		}
	}
}

func (g *Stage) Draw(screen *gpu.Image) {
	if g.touchSync.busy {
		return
	}
	g.touchSync.busy = true
	defer g.leaveTouchOperation()

	if err := g.restoreGraphicsResources(); err != nil {
		g.layoutError = err
		return
	}
	drawnOwner := g.UI
	defer func() {
		g.touchSync.drawnOwner, g.touchSync.drawnFrame = drawnOwner, g.frames
		// A continuous FrameObserver may mutate public state after drawing.
		if !g.OnDemand && g.FrameObserver != nil {
			g.touchSync.drawnOwner = nil
		}
	}()
	started := time.Now()
	g.DrawCount++
	repainted := g.needsRasterize()
	partials := g.partialStats.Partial
	g.repaintPixels, g.retainedPartial = 0, false
	if repainted {
		if err := g.renderFrame(); err != nil {
			g.layoutError = err
			return
		}
		g.accessibilityPublication.version++
		g.quiet = 0
	} else if g.quiet++; g.quiet == trimAfter {
		g.trim()
	}
	took := time.Since(started)
	partial := g.partialStats.Partial != partials || g.retainedPartial
	kind := frameNothing
	switch {
	case partial:
		kind = framePartial
	case repainted:
		kind = frameFull
	}
	g.frameStats.note(kind, g.repaintPixels, took)
	if g.FrameObserver != nil {
		g.FrameObserver(FrameMetrics{Draw: g.DrawCount, Update: g.frames, Repainted: repainted, Partial: partial, Width: g.Width, Height: g.Height, CPUSubmissionTime: took})
	}
	g.recordAutomationFrame(repainted, partial, took)
	g.captureAutomationFrame()
}

// trimAfter is how many frames that paint nothing it takes for the window to be at rest.
const trimAfter = 2

// trim has the renderer give up the targets that only a frame being drawn needs.
func (g *Stage) trim() {
	if g.Renderer == nil || !g.Renderer.GPU() {
		return
	}
	_ = g.Renderer.WithGPU(uihost.Key{}, func(b uihost.Backend[fluidui.Rect]) error {
		if backend, ok := b.(interface{ Trim() }); ok {
			backend.Trim()
		}
		return nil
	})
}

// DrawFinalScreen presents the renderer at the display's physical resolution.
// Passing through Ebitengine's logical-size offscreen would discard Retina
// detail before the final upscale, even when the renderer uses a 2x target.

func (g *Stage) renderFrame() error {
	if trace.IsEnabled() {
		defer trace.StartRegion(context.Background(), "fluidui.paint").End()
	}
	if g.GPUFrame == nil {
		return fmt.Errorf("GPU frame provider is required")
	}
	retained := g.retained()
	if retained == nil {
		if drawn, err := g.drawPartial(); drawn || err != nil {
			return err
		}
	}
	g.partialBase = false
	if retained != nil {
		retained.BeginFrame()
		g.retainedEnded = false
		defer func() {
			if !g.retainedEnded { // (an error ended the frame: what it drew is not the picture)
				retained.EndFrame()
				retained.Invalidate()
			}
		}()
	}
	g.Renderer.Clear()
	pointerReady := g.pointerLayoutReady
	if g.Paint != nil {
		g.Paint(g.Renderer)
		g.layoutReady = false
	}
	if err := g.prepareLayout(); err != nil {
		return err
	}
	// Refreshing the pointer after Paint's own layout would repaint, and so lay out
	// again, for ever: a demand-driven frame with Paint would never settle.
	if g.Paint != nil && (g.OnDemand || g.PaintOnDemand) {
		g.pointerLayoutReady = pointerReady
	}
	revision := g.invalidations
	if g.PaintPrepared != nil {
		g.PaintPrepared(g.Renderer)
	}
	g.UI.TrackInk(retained == nil && g.PartialSurface != "" && g.OnDemand)
	g.UI.DrawPrepared(g.Renderer)
	g.drawAutomationOverlay()
	if retained != nil {
		g.endRetained(retained)
		g.retainedEnded = true
	}
	if err := g.submitFrame(); err != nil {
		return err
	}
	if retained == nil {
		scale := g.Renderer.Scale()
		g.repaintPixels = uint64(math.Round(float64(g.Width)*scale) * math.Round(float64(g.Height)*scale))
	}
	g.frameValid = g.layoutReady && revision == g.invalidations && !g.retainedRedraw
	g.paintedUpdate = g.frames
	g.fullPending = g.retainedRedraw
	g.retainedRedraw = false
	if !g.retainedPartial {
		g.partialStats.Full++
	}
	g.partialBase, g.partialWhy = false, ""
	switch {
	case g.PartialSurface == "":
	case !g.frameValid:
		g.partialWhy = "the frame was invalidated while drawing"
	case !g.OnDemand:
		g.partialWhy = "not an on-demand game"
	default:
		g.partialWhy = g.UI.SurfaceBlocker(g.Renderer, g.PartialSurface)
		g.partialBase = g.partialWhy == ""
	}
	return nil
}

func (g *Stage) textureTransform(pixelWidth, pixelHeight int) gpu.GeoM {
	var transform gpu.GeoM
	if g.frameScale > 0 {
		transform.Scale(1/g.frameScale, 1/g.frameScale)
	} else {
		transform.Scale(float64(g.frameSize.X)/float64(pixelWidth), float64(g.frameSize.Y)/float64(pixelHeight))
	}
	return transform
}

func (g *Stage) needsRasterize() bool {
	return !g.frameValid || !g.OnDemand && !g.PaintOnDemand && (!g.PaintOnUpdate || g.paintedUpdate != g.frames)
}

// Input invalidates both layout and painting so hit tests and the next frame
// reflect scrolling, overlays, selection, and content changed by callbacks.
func (g *Stage) updatePointer(x, y int) {
	g.pointerSurface = false
	if g.pointerKnown && x == g.pointerX && y == g.pointerY && g.pointerLayoutReady && !g.pointerDrag {
		return
	}
	hits := g.UI.SurfaceHits()
	g.UI.PointerMove(float64(x), float64(y))
	g.pointerSurface = g.UI.SurfaceHits() != hits
	// A relayout can move a different control under a stationary pointer.
	// Refresh hover painting without needlessly invalidating that layout again.
	if !g.pointerLayoutReady {
		g.frameValid, g.fullPending = false, true
	}
	g.pointerLayoutReady = true
	// What a scroll brings under the pointer can be news to the application too.
	if g.scrollKept && g.UI.HostScrollHeard(uihost.Key{}) {
		g.Invalidate()
	}
	g.scrollKept = false
}

func (g *Stage) noteInput(x, y int, down, changed bool) {
	width, height := g.Width, g.Height
	if g.resize.pending {
		width, height = min(width, g.resize.width), min(height, g.resize.height)
	}
	inside := x >= 0 && y >= 0 && x < width && y < height
	moved := !g.pointerKnown || x != g.pointerX || y != g.pointerY
	if !down {
		g.pointerDrag = false
	} else if inside {
		g.pointerDrag = true
	}
	if changed || g.pointerDrag || moved && (inside || g.pointerInside) {
		if !changed && g.pointerSurface && g.PartialSurface != "" {
			g.InvalidatePaint() // (the pointer moved over the page, which took it: the interface did not change)
		} else {
			g.Invalidate()
		}
	}
	g.pointerX, g.pointerY, g.pointerKnown, g.pointerInside = x, y, true, inside
}

// SkipX11Anchor lets a native host that knows it is not using X11 opt out
// even when an X server is also available (Xwayland).
func (g *Stage) SkipX11Anchor() { g.windowAnchored = true }

func (g *Stage) Layout(outsideWidth, outsideHeight int) (int, int) {
	if g.touchSync.busy {
		return g.Width, g.Height
	}
	g.touchSync.busy = true
	defer g.leaveTouchOperation()

	// Layout runs every frame. A window not yet listed or a busy X server
	// should not cost a fresh XCB connection and window scan on every frame.
	if !g.windowAnchored && !time.Now().Before(g.retryAnchorAt) {
		anchored, err := windowpolicy.AnchorTopLeft(os.Getpid())
		g.windowAnchored = err == nil && anchored
		if !g.windowAnchored {
			g.retryAnchorAt = time.Now().Add(time.Second)
		}
	}
	return g.layout(outsideWidth, outsideHeight)
}

// dispatchTextInput preserves composed characters (including AltGr's Ctrl+Alt)
// while keeping shortcut keypresses out of editable values.
func dispatchTextInput(app *fluidui.UI, text []rune, mods fluidui.Modifiers) {
	app.TextInputWithModifiers(string(text), mods)
}

func (g *Stage) stepAnimations() {
	if g.UI.Flush() {
		g.Invalidate()
	}
	if g.Tick != nil && g.Tick() {
		g.Invalidate()
	}
	for _, step := range []func() bool{g.UI.StepHoverCards, g.UI.StepMenus, g.UI.StepEffects, g.UI.StepTooltips} {
		if step() {
			g.Invalidate()
		}
	}
}

// pointerState is where the host's pointer is, and whether a drag holds it.
type pointerState struct {
	pointerLayoutReady bool
	scrollKept         bool // this update's scroll kept the layout, or ended; the application may yet hear of it
	layoutOwed         bool // a scroll that is not over yet has kept the layout
	pointerX           int
	pointerY           int
	pointerKnown       bool
	pointerInside      bool
	pointerDrag        bool
	cursorApplied      bool // the cursor has been set for what is under the pointer
}

// hostInput is what Stage keeps of the window's keyboard, focus, clipboard, scroll and touch input between updates.
type hostInput struct {
	wasFocused     bool
	focusKnown     bool
	clipboardBound bool
	textInput      *nativeTextInput
	inputDelta     time.Duration
	keyRepeats     map[fluidui.Key]keyRepeatState
	scrollUpdated  time.Time
	scrollEvents   []gpu.ScrollEvent
	touch          touchInput
}
