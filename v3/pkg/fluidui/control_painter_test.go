package fluidui

import (
	"reflect"
	"testing"
)

func TestControlPainterReceivesWorldBoundsStateAndFallback(t *testing.T) {
	r, backend := gpuRoutingRenderer(t, 400, 240, 1, NeutralDark())
	ui := NewUI()
	var state ControlState
	var bounds Rect
	replace := true
	button := idButton("button", "Action").WithBounds(Rect{X: 10, Y: 20, W: 100, H: 32})
	button.Widget.PaintControl = func(_ *Renderer, w *Widget, s ControlState) bool {
		state = s
		bounds = w.Bounds
		w.Text = "display copy"
		return replace
	}
	if err := ui.AddTree(idFlexRow("parent", button).Width(Px(200)).Height(Px(160)).WithBounds(Rect{X: 40, Y: 30, W: 200, H: 160})); err != nil {
		t.Fatal(err)
	}
	// Manual parent placement lets this test distinguish local and world bounds.
	parent, _ := ui.Lookup("parent")
	parent.Bounds = Rect{X: 40, Y: 30, W: 200, H: 160}
	button.Widget.Bounds = Rect{X: 10, Y: 20, W: 100, H: 32}
	ui.PointerMove(60, 60)
	ui.PointerDown(60, 60)
	ui.drawControl(r, button.Widget)
	if bounds != (Rect{X: 50, Y: 50, W: 100, H: 32}) || !state.Pressed || !state.Hovered {
		t.Fatalf("display state: %+v %+v", bounds, state)
	}
	if button.Widget.Text != "Action" || backend.texts != 0 {
		t.Fatal("painter mutated retained value or failed to replace default")
	}
	ui.PointerUp(60, 60)
	_ = ui.Focus("button")
	replace = false
	ui.drawControl(r, button.Widget)
	if state.Pressed || !state.Focused || backend.texts != 1 {
		t.Fatalf("fallback/focus: %+v, texts=%d", state, backend.texts)
	}
	parent.Disabled = true
	ui.drawControl(r, button.Widget)
	if !state.Disabled {
		t.Fatal("inherited disabled state missing")
	}
}

type controlStateSkin struct {
	DefaultSkin
	state ControlState
}

func (s *controlStateSkin) PaintControl(_ *Renderer, _ *Widget, state ControlState) bool {
	s.state = state
	return true
}

func TestDisabledControlPainterState(t *testing.T) {
	for _, source := range []string{"widget", "parent"} {
		for _, painter := range []string{"custom", "skin"} {
			t.Run(source+"/"+painter, func(t *testing.T) {
				r, _ := gpuRoutingRenderer(t, 200, 100, 1, NeutralLight())
				view := NewUI()
				view.Motion = DefaultMotion()
				probe := &controlStateSkin{}
				control := idToggle("control", "Selected").Pressed().WithBounds(Rect{20, 20, 100, 32})
				if painter == "skin" {
					view.SetSkin(probe)
				} else {
					control.Widget.PaintControl = probe.PaintControl
				}
				parent := idNewFlex("parent", FlexStyle{}, control)
				if err := view.AddTree(parent); err != nil {
					t.Fatal(err)
				}
				view.PointerMove(30, 30)
				view.PointerDown(30, 30)
				if err := view.Focus("control"); err != nil {
					t.Fatal(err)
				}
				view.StepEffects()
				view.drawControl(r, control.Widget)
				if !probe.state.Hovered || !probe.state.Focused || !probe.state.Pressed || probe.state.Progress == nil {
					t.Fatalf("control did not enter interactive state: %+v", probe.state)
				}
				disabled := control.Widget
				if source == "parent" {
					disabled = parent.Widget
				}
				disabled.Disabled = true
				view.drawControl(r, control.Widget)
				state := probe.state
				if !state.Disabled || !state.Checked || state.Hovered || state.Focused || state.Pressed || state.Progress != nil {
					t.Fatalf("disabled painter retained interaction or lost selection: %+v", state)
				}
				disabled.Disabled = false
				view.drawControl(r, control.Widget)
				if !probe.state.Checked || !probe.state.Focused || probe.state.Disabled {
					t.Fatalf("re-enabling lost retained selection or focus: %+v", probe.state)
				}
			})
		}
	}
}

func TestControlDisplayNestedScopesAndFreshSource(t *testing.T) {
	r, _ := gpuRoutingRenderer(t, 400, 240, 1, NeutralLight())
	r.gpu = &immediateControlDisplayBackend{r.gpu}
	app := NewUI()
	outer := &Widget{ID: "outer", Kind: ButtonKind, Text: "original", Bounds: Rect{X: 12, Y: 20, W: 100, H: 32}}
	inner := &Widget{ID: "inner", Kind: ButtonKind, Text: "nested", Bounds: Rect{X: 150, Y: 20, W: 100, H: 32}}
	addWidget(t, app, outer)
	addWidget(t, app, inner)
	var active *Widget
	inner.PaintControl = func(_ *Renderer, w *Widget, _ ControlState) bool {
		if w == active || w == inner {
			t.Fatal("nested paint reused active/source Widget")
		}
		if active.ID != "outer" || active.Text != "display mutation" {
			t.Fatal("nested draw overwrote outer copy")
		}
		w.Text = "nested mutation"
		return true
	}
	calls := 0
	outer.PaintControl = func(_ *Renderer, w *Widget, _ ControlState) bool {
		calls++
		active = w
		if w == outer {
			t.Fatal("painter received source Widget")
		}
		want := "original"
		if calls == 2 {
			want = "updated"
		}
		if w.Text != want || w.Bounds != outer.Bounds {
			t.Fatalf("stale display: %q %+v", w.Text, w.Bounds)
		}
		w.Text = "display mutation"
		app.drawControl(r, inner)
		if w.ID != "outer" || w.Text != "display mutation" {
			t.Fatal("outer display did not survive recursion")
		}
		return true
	}
	app.drawControl(r, outer)
	if outer.Text != "original" || inner.Text != "nested" {
		t.Fatal("display mutation escaped to source")
	}
	outer.Text = "updated"
	outer.Bounds.X = 31
	app.drawControl(r, outer)
	if calls != 2 || outer.Text != "updated" {
		t.Fatal("source freshness lost")
	}
}
func TestControlDisplayReleaseClearsReferencesAfterPanic(t *testing.T) {
	r, _ := gpuRoutingRenderer(t, 240, 140, 1, NeutralLight())
	r.gpu = &immediateControlDisplayBackend{r.gpu}
	app := NewUI()
	before := r.Theme
	w := &Widget{ID: "panic", Kind: ButtonKind, Text: "held", Bounds: Rect{W: 100, H: 32}, Options: []SelectOption{{Label: "reference"}}}
	addWidget(t, app, w)
	var display *Widget
	w.PaintControl = func(_ *Renderer, copy *Widget, _ ControlState) bool { display = copy; panic("paint failure") }
	func() {
		defer func() {
			if recover() != "paint failure" {
				t.Error("paint panic not preserved")
			}
		}()
		app.drawControl(r, w)
	}()
	if display == nil || !reflect.ValueOf(display).Elem().IsZero() {
		t.Fatal("returned display retains references after panic")
	}
	if r.Theme != before || w.Text != "held" || len(w.Options) != 1 {
		t.Fatal("panic changed renderer or source")
	}
	w.PaintControl = func(_ *Renderer, copy *Widget, _ ControlState) bool {
		if copy.Text != "held" || copy.ID != "panic" {
			t.Fatal("paint after panic saw stale copy")
		}
		return true
	}
	app.drawControl(r, w)
}
func TestControlDisplayFrameFallbackAndCrossUIIsolation(t *testing.T) {
	r, _ := gpuRoutingRenderer(t, 240, 140, 1, NeutralLight())
	r.gpu = &immediateControlDisplayBackend{r.gpu}
	for _, text := range []string{"first", "second"} {
		app := NewUI()
		w := &Widget{ID: "shared-id", Kind: InputKind, Text: text, Bounds: Rect{W: 160, H: 36}}
		addWidget(t, app, w)
		seen := false
		w.PaintFrame = func(_ *Renderer, copy *Widget, _ ControlState) bool {
			seen = true
			if copy == w || copy.Text != text {
				t.Fatal("frame did not receive fresh private copy")
			}
			return true
		}
		app.drawControl(r, w)
		if !seen || w.Text != text {
			t.Fatal("frame callback/source changed")
		}
	}
}

type immediateControlDisplayBackend struct{ gpuBackend }

func (b *immediateControlDisplayBackend) SynchronousDrawingScopes(backend gpuBackend) bool {
	return backend == b
}

type deferredControlDisplayBackend struct {
	gpuBackend
	deferred *[]func()
}

func (b *deferredControlDisplayBackend) Clip(_ Rect, _ float64, draw func()) {
	*b.deferred = append(*b.deferred, draw)
}

type embeddedDeferredControlDisplayBackend struct {
	*immediateControlDisplayBackend
	deferred *[]func()
}

func (b *embeddedDeferredControlDisplayBackend) Clip(_ Rect, _ float64, draw func()) {
	*b.deferred = append(*b.deferred, draw)
}

type noncomparableDeferredControlDisplayBackend struct {
	*immediateControlDisplayBackend
	deferred *[]func()
	values   []int
}

func (b noncomparableDeferredControlDisplayBackend) Clip(_ Rect, _ float64, draw func()) {
	*b.deferred = append(*b.deferred, draw)
}

func TestControlDisplayDeferredBackendRetainsFreshSnapshots(t *testing.T) {
	for _, kind := range []string{"no capability", "embedded capability", "noncomparable embedded value"} {
		t.Run(kind, func(t *testing.T) {
			r, _ := gpuRoutingRenderer(t, 240, 140, 1, NeutralLight())
			queue := new([]func())
			base := r.gpu
			switch kind {
			case "no capability":
				r.gpu = &deferredControlDisplayBackend{gpuBackend: base, deferred: queue}
			case "embedded capability":
				r.gpu = &embeddedDeferredControlDisplayBackend{immediateControlDisplayBackend: &immediateControlDisplayBackend{base}, deferred: queue}
			default:
				r.gpu = noncomparableDeferredControlDisplayBackend{immediateControlDisplayBackend: &immediateControlDisplayBackend{base}, deferred: queue, values: []int{1}}
			}
			app := NewUI()
			w := &Widget{ID: "deferred", Kind: ButtonKind, Text: "first", Bounds: Rect{W: 100, H: 32}}
			addWidget(t, app, w)
			var got []string
			w.PaintControl = func(r *Renderer, display *Widget, _ ControlState) bool {
				r.Clip(display.Bounds, 0, func() { got = append(got, display.ID+":"+display.Text) })
				return true
			}
			app.drawControl(r, w)
			w.Text = "second"
			app.drawControl(r, w)
			if len(got) != 0 || len(*queue) != 2 {
				t.Fatal("custom backend did not defer two scopes")
			}
			for _, draw := range *queue {
				draw()
			}
			if !reflect.DeepEqual(got, []string{"deferred:first", "deferred:second"}) {
				t.Fatalf("deferred copies changed after draw returned: %v", got)
			}
		})
	}
}
