package fluidui

import (
	"fmt"
	"sync/atomic"
)

// SystemWebViewProps requests an OS browser inside retained layout. Native Wails
// hosts provide the browser without exposing services or filesystem bindings.
// HTML and URL are mutually exclusive; JavaScript is disabled by default.
// Live native browsers cannot be sampled by GPU glass/filter effects. During
// rotated, translucent or filtered presentations the native child is hidden.
type SystemWebViewProps struct {
	URL, HTML  string
	JavaScript bool
	// AllowedOrigins extends the initial URL's origin for top-level navigation.
	AllowedOrigins []string
	Radius         float64
	OnError        func(error)
}

type systemWebView struct {
	props    SystemWebViewProps
	instance uint64
}

var systemWebViewSerial atomic.Uint64

// SystemWebViewFrame is a detached native view description. VisibleRegions use
// content coordinates and exclude scroll clipping and higher GPU controls.
type SystemWebViewFrame struct {
	ID             string
	Instance       uint64
	Props          SystemWebViewProps
	Bounds         Rect
	VisibleRegions []Rect
	Focused        bool
}
type SystemWebViewProvider interface{ SystemWebViews() []SystemWebViewFrame }

func NewSystemWebView(props SystemWebViewProps) Element {
	return idNewSystemWebView(placeholderID(), props)
}

// idNewSystemWebView is NewSystemWebView with the ID it is given.
func idNewSystemWebView(id string, props SystemWebViewProps) Element {
	state := &systemWebView{props: props, instance: systemWebViewSerial.Add(1)}
	state.props.AllowedOrigins = append([]string(nil), props.AllowedOrigins...)
	e := idNewEmbeddedSurface(id, EmbeddedSurfaceProps{})
	e.Widget.component.state = state
	label := "Web content"
	e.Widget.Accessibility = &AccessibilityOptions{Label: &label}
	return e
}

// SetSystemWebViewContent navigates without recreating the native browser.
// Call on the UI update thread, like other retained mutations.
func (u *UI) SetSystemWebViewContent(id, url, html string) error {
	w := u.byID[id]
	if w == nil || w.component == nil {
		return fmt.Errorf("unknown system webview %q", id)
	}
	state, ok := w.component.state.(*systemWebView)
	if !ok {
		return fmt.Errorf("widget %q is not a system webview", id)
	}
	if url != "" && html != "" {
		return fmt.Errorf("system webview requires URL or HTML, not both")
	}
	state.props.URL, state.props.HTML = url, html
	return nil
}

func (u *UI) SystemWebViews() []SystemWebViewFrame {
	order := u.paintOrder()
	var frames []SystemWebViewFrame
	for index, w := range order {
		if w.component == nil {
			continue
		}
		state, ok := w.component.state.(*systemWebView)
		if !ok {
			continue
		}
		frame := SystemWebViewFrame{ID: w.ID, Instance: state.instance, Props: state.props, Bounds: u.screenBounds(w), Focused: u.focused == w.ID}
		frame.Props.AllowedOrigins = append([]string(nil), state.props.AllowedOrigins...)
		bounds := intersectAccessibilityBounds(frame.Bounds, u.Viewport)
		available := u.visible(w) && u.enabled(w) && u.systemWebViewOpaque(w)
		// Native browser hit areas must not outlive an unsupported rotated GPU shape.
		matrix := u.widgetMatrix(w, nil)
		available = available && !matrix.projective() && !u.presentationTransform(w).UsesProjection() && matrix.b == 0 && matrix.c == 0 && matrix.a > 0 && matrix.d > 0
		child := w
		for p, depth := u.byID[w.Parent], 0; p != nil && depth <= len(u.widgets); p, depth = u.byID[p.Parent], depth+1 {
			available = available && u.systemWebViewOpaque(p) && !u.presentationTransform(p).UsesProjection()
			if isOverlay(p) {
				break
			}
			clip := p.Kind == CarouselKind || p.Kind == ResizableKind || p.component != nil && p.component.clip || p.Kind == CommandKind || p.Kind == CollapsibleContentKind || p.Kind == ScrollAreaKind
			if clip {
				box := u.screenBounds(p)
				if p.component != nil && p.component.clipArea != nil {
					box = transformedBounds(u.clipBounds(p), u.widgetMatrix(p, nil))
				}
				if p.Kind == ScrollAreaKind {
					box = transformedBounds(u.scrollViewport(p), u.widgetMatrix(p, nil))
				}
				bounds = intersectAccessibilityBounds(bounds, box)
			}
			if p.Kind == ResizableKind && child.Kind != resizableHandleKind {
				bounds = intersectAccessibilityBounds(bounds, transformedBounds(u.worldBounds(child), u.widgetMatrix(p, nil)))
			}
			child = p
		}
		if modal := u.topModal(); modal != nil && !u.descendant(w, modal.ID) {
			available = false
		}
		if available && bounds.W > 0 && bounds.H > 0 {
			frame.VisibleRegions = []Rect{bounds}
			for _, above := range order[index+1:] {
				if !u.visible(above) || u.descendant(above, w.ID) {
					continue
				}
				if isFlexKind(above.Kind) || above.Kind == CollapsibleKind {
					continue
				}
				frame.VisibleRegions = subtractSystemWebViewRects(frame.VisibleRegions, u.screenBounds(above))
			}
			if u.selectMenu != nil {
				for depth := 0; depth <= len(u.selectMenu.levels); depth++ {
					frame.VisibleRegions = subtractSystemWebViewRects(frame.VisibleRegions, u.menuPanelBounds(depth))
				}
			}
		}
		frames = append(frames, frame)
	}
	return frames
}

func subtractSystemWebViewRects(regions []Rect, occluder Rect) []Rect {
	var out []Rect
	for _, rect := range regions {
		cut := intersectAccessibilityBounds(rect, occluder)
		if cut.W <= 0 || cut.H <= 0 {
			out = append(out, rect)
			continue
		}
		for _, part := range []Rect{{rect.X, rect.Y, rect.W, cut.Y - rect.Y}, {rect.X, cut.Y + cut.H, rect.W, rect.Y + rect.H - cut.Y - cut.H}, {rect.X, cut.Y, cut.X - rect.X, cut.H}, {cut.X + cut.W, cut.Y, rect.X + rect.W - cut.X - cut.W, cut.H}} {
			if part.W > 0 && part.H > 0 {
				out = append(out, part)
			}
		}
	}
	return out
}

func (u *UI) systemWebViewOpaque(w *Widget) bool {
	opacity := u.presenceAmount(w) * u.componentOpacity(w)
	if motion, ok := u.motionOpacity(w); ok {
		opacity *= motion
	}
	wipe := u.motionWipe(w)
	filter, _ := u.motionFilter(w)
	opacity, wipe, filter, shader := w.componentComposition(opacity, wipe, filter)
	return opacity >= 1 && wipe == nil && filter.Identity() && shader == nil && !glassSurface(w)
}
