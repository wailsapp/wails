package fluidui

import (
	"fmt"
	"image/color"
	"slices"
)

// ComponentMorph is an independent layout, surface and palette snapshot of a retained tree.
// Matching IDs and kinds preserve controls, callbacks, focus and editing state.
// Captures also preserve parent correspondence inside the retained root.
// A named StructuralState also selects an app-registered replacement tree.
type ComponentMorph struct {
	Root            string
	StructuralState string `json:",omitempty"`
	Parts           []ComponentMorphPart
}
type ComponentMorphPart struct {
	ID                string
	Kind              Kind
	Parent            string `json:",omitempty"`
	ParentCaptured    bool   `json:",omitempty"`
	Flex              *FlexStyle
	Grid              *GridStyle `json:",omitempty"`
	GridCell          GridCell   `json:",omitempty"`
	GridCaptured      bool       `json:",omitempty"`
	Surface           *SurfaceStyle
	Opacity           *float64
	Transform         *Transform `json:",omitempty"`
	TransformCaptured bool       `json:",omitempty"`
	// Bounds is captured only for nodes without an explicit flex style.
	Bounds *Rect  `json:",omitempty"`
	Theme  *Theme `json:",omitempty"`
	// captured is the surface as it was captured, with the parts of it that were the
	// application's, so that a morph can tell what an edit changed from what a skin
	// supplies. A snapshot that has been through JSON doesn't have it.
	captured *capturedSurface
	// ThemeCaptured distinguishes restoring inheritance (nil Theme) from an
	// older snapshot which did not capture theme overrides.
	ThemeCaptured bool `json:",omitempty"`
}

// Clone returns an independent snapshot suitable for saving or editing.
// Part returns the widget's entry in the snapshot to edit, or nil if it has none. A
// capture holds copies, so an edit changes nothing on screen until MorphComponent:
//
//	target, err := view.CaptureComponentMorph("card")
//	part := target.Part("card")
//	part.Flex.Width = fluidui.Px(420)
//	part.Surface.Radius = 48
//	err = view.MorphComponent("card", target, fluidui.Transition{Duration: .4, Easing: fluidui.EaseInOut})
//
// Surface and Flex are nil where the widget has none, and setting Parent to a
// container under the same root moves the widget there.
func (snapshot *ComponentMorph) Part(id string) *ComponentMorphPart {
	for i := range snapshot.Parts {
		if snapshot.Parts[i].ID == id {
			return &snapshot.Parts[i]
		}
	}
	return nil
}

func (snapshot ComponentMorph) Clone() ComponentMorph {
	out := ComponentMorph{Root: snapshot.Root, StructuralState: snapshot.StructuralState, Parts: make([]ComponentMorphPart, len(snapshot.Parts))}
	for i, part := range snapshot.Parts {
		out.Parts[i] = part
		out.Parts[i].Surface = cloneSurface(part.Surface)
		if c := part.captured; c != nil {
			out.Parts[i].captured = &capturedSurface{surface: cloneSurface(c.surface), parts: c.parts}
		}
		if part.Transform != nil {
			value := *part.Transform
			out.Parts[i].Transform = &value
		}
		out.Parts[i].Grid = cloneGrid(part.Grid)
		if part.Bounds != nil {
			bounds := *part.Bounds
			out.Parts[i].Bounds = &bounds
		}
		if part.Theme != nil {
			theme := *part.Theme
			out.Parts[i].Theme = &theme
		}
		if part.Flex != nil {
			f := *part.Flex
			out.Parts[i].Flex = &f
		}
		if part.Opacity != nil {
			v := *part.Opacity
			out.Parts[i].Opacity = &v
		}
	}
	return out
}

// capturedSurface is what a capture saw of a widget's surface.
type capturedSurface struct {
	surface *SurfaceStyle
	parts   SurfaceParts
}

type componentMorphState struct {
	progress      tween
	timing        Transition
	from, current SurfaceStyle
	parts         SurfaceParts // the parts of a panel this morph paints, instead of its skin
	fromOpacity   float64
	fromTheme     Theme
	themeActive   bool
	fromScreen    *affine
}

func clonePaint(p Paint) Paint {
	if p.Gradient != nil {
		g := *p.Gradient
		g.Stops = slices.Clone(g.Stops)
		p.Gradient = &g
	}
	if p.Image != nil {
		image := *p.Image
		p.Image = &image
	}
	return p
}
func cloneSurface(s *SurfaceStyle) *SurfaceStyle {
	if s == nil {
		return nil
	}
	c := *s
	c.Fill = clonePaint(c.Fill)
	c.Border = clonePaint(c.Border)
	c.Shadows = slices.Clone(c.Shadows)
	return &c
}

func (ui *UI) CaptureComponentMorph(root string) (ComponentMorph, error) {
	targets, err := ui.TransitionTargets(root)
	if err != nil {
		return ComponentMorph{}, err
	}
	if root == "" {
		return ComponentMorph{}, fmt.Errorf("morph requires one root widget")
	}
	snapshot := ComponentMorph{Root: root}
	if state := ui.registeredStructure(root); state != nil {
		snapshot.StructuralState = state.current
	}
	for _, target := range targets {
		w := ui.byID[target.ID]
		part := ComponentMorphPart{ID: w.ID, Kind: w.Kind, Parent: w.Parent, ParentCaptured: true, Surface: cloneSurface(w.Surface), ThemeCaptured: true, Grid: cloneGrid(w.Grid), GridCell: w.GridCell, GridCaptured: true, TransformCaptured: true}
		part.captured = &capturedSurface{surface: cloneSurface(w.Surface), parts: w.SurfaceParts}
		if w.Transform != nil {
			value := *w.Transform
			part.Transform = &value
		}
		if w.Theme != nil {
			theme := *w.Theme
			part.Theme = &theme
		}
		if w.Flex == nil {
			bounds := w.Bounds
			part.Bounds = &bounds
		}
		if w.Flex != nil {
			f := *w.Flex
			part.Flex = &f
		}
		if w.Opacity != nil {
			opacity := *w.Opacity
			part.Opacity = &opacity
		}
		snapshot.Parts = append(snapshot.Parts, part)
	}
	return snapshot, nil
}

// MorphComponent coordinates geometry, surface shape/colors/shadows, palettes and opacity.
// It validates the entire snapshot before changing any node. Interruptions start
// at the displayed geometry and surface; snapshot values are copied on apply.
func (ui *UI) MorphComponent(root string, target ComponentMorph, timing Transition) error {
	if target.StructuralState != "" {
		return ui.morphStructuralSnapshot(root, target, timing)
	}
	if err := ui.ValidateComponentMorph(root, target, timing); err != nil {
		return err
	}
	seen := make(map[string]bool, len(target.Parts))
	for _, part := range target.Parts {
		seen[part.ID] = true
	}
	sharedBefore := ui.captureSharedMorphs(target.Parts)
	var layoutBefore map[*Widget]morphLayoutBefore
	if !ui.ReducedMotion && !ui.snapEffects && (timing.Duration > 0 || timing.Spring != nil) {
		layoutBefore = make(map[*Widget]morphLayoutBefore)
		for _, w := range ui.widgets {
			if !seen[w.ID] && !isOverlay(w) && w.PresentationBounds == nil {
				layoutBefore[w] = morphLayoutBefore{target: w.Bounds, shown: ui.presentationBounds(w)}
			}
		}
	}
	// Resolve every source before changing any parent palette.
	fromThemes := make(map[string]Theme, len(target.Parts))
	for _, part := range target.Parts {
		fromThemes[part.ID] = ui.widgetTheme(ui.byID[part.ID], ui.renderTheme)
	}
	for _, part := range target.Parts {
		w := ui.byID[part.ID]
		if w.effects == nil {
			w.effects = &widgetEffects{}
		}
		if !w.effects.layout.x.initialized {
			w.effects.layout.step(w.Bounds, ui.AnimationTime, Transition{})
		}
		from := ui.shownSurface(w, fromThemes[part.ID])
		if from == nil {
			from = &SurfaceStyle{}
		}
		shown := w.shownParts()
		state := &componentMorphState{timing: copyTiming(timing), from: *from, current: *cloneSurface(from), fromOpacity: ui.componentOpacity(w)}
		state.fromTheme = fromThemes[part.ID]
		state.fromScreen = sharedBefore[part.ID]
		state.themeActive = part.ThemeCaptured && (w.Theme != nil || part.Theme != nil || w.componentMorph != nil && w.componentMorph.themeActive)
		state.progress.step(0, ui.AnimationTime, timing)
		w.componentMorph = state
		w.SurfaceParts = morphParts(w, part)
		w.Surface = cloneSurface(part.Surface)
		state.parts = shown | w.surfaceParts()
		if part.TransformCaptured {
			if !w.effects.transform.values[0].initialized {
				w.effects.transform.step(ui.presentationTransform(w), ui.AnimationTime, Transition{})
			}
			w.Transform = nil
			if part.Transform != nil {
				value := *part.Transform
				w.Transform = &value
			}
			value := copyTiming(timing)
			w.TransformTransition = &value
			ui.stepTransform(w)
		}
		if part.GridCaptured {
			w.Grid, w.GridCell = cloneGrid(part.Grid), part.GridCell
		}
		if part.ThemeCaptured {
			w.Theme = nil
			if part.Theme != nil {
				theme := *part.Theme
				w.Theme = &theme
			}
		}
		if part.Bounds != nil && part.Flex == nil {
			w.Bounds = *part.Bounds
		}
		w.Flex = nil
		if part.Flex != nil {
			f := *part.Flex
			w.Flex = &f
		}
		w.Opacity = nil
		if part.Opacity != nil {
			opacity := *part.Opacity
			w.Opacity = &opacity
		}
	}
	for _, part := range target.Parts {
		if part.ParentCaptured {
			w := ui.byID[part.ID]
			w.Parent, w.parent = part.Parent, ui.byID[part.Parent]
		}
	}
	ui.widgetsGen++
	if err := ui.Layout(ui.Viewport); err != nil {
		return err
	}
	ui.coordinateMorphLayout(layoutBefore, timing)
	if focused := ui.byID[ui.focused]; focused != nil && !ui.focusAvailable(focused) {
		ui.setFocus(nil, false)
	}
	return nil
}

// ValidateComponentMorph checks a saved endpoint without changing any widget, which
// is for loading one before showing it.
func (ui *UI) ValidateComponentMorph(root string, target ComponentMorph, timing Transition) error {
	if target.StructuralState != "" {
		_, _, err := ui.prepareStructuralSnapshot(root, target, timing)
		return err
	}
	if err := validateTransition(&timing); err != nil {
		return err
	}
	if !validRenderBounds(ui.Viewport) {
		return fmt.Errorf("morph requires a laid-out viewport")
	}
	targets, err := ui.TransitionTargets(root)
	if err != nil {
		return err
	}
	if root == "" || target.Root != root || len(target.Parts) != len(targets) {
		return fmt.Errorf("morph snapshot must describe the same retained subtree")
	}
	seen := make(map[string]bool, len(target.Parts))
	for _, part := range target.Parts {
		w := ui.byID[part.ID]
		if w == nil || w.Kind != part.Kind || !ui.descendant(w, root) || seen[part.ID] {
			return fmt.Errorf("morph target %q is missing, duplicated or incompatible", part.ID)
		}
		seen[part.ID] = true
		if err := validateMorphPart(w, part); err != nil {
			return err
		}
	}
	if err := ui.validateMorphParents(root, target.Parts); err != nil {
		return err
	}
	return nil
}

func validateMorphPart(w *Widget, part ComponentMorphPart) error {
	if part.Transform != nil {
		if err := validateComposition(Composition{Opacity: 1, Transform: *part.Transform}); err != nil {
			return err
		}
	}
	if part.GridCaptured {
		probe := *w
		probe.Grid, probe.GridCell = part.Grid, part.GridCell
		if err := validateGrid(&probe); err != nil {
			return err
		}
	}
	if part.Theme != nil && (!finite(part.Theme.Radius) || part.Theme.Radius < 0) {
		return fmt.Errorf("morph theme radius must be finite and nonnegative")
	}
	if part.Bounds != nil {
		b := *part.Bounds
		if !finite(b.X) || !finite(b.Y) || !finite(b.W) || !finite(b.H) || b.W < 0 || b.H < 0 {
			return fmt.Errorf("invalid morph bounds")
		}
	}
	if part.Flex != nil {
		if err := validateFlex(part.Flex); err != nil {
			return err
		}
	}
	if part.Surface != nil {
		if err := validateSurface(part.Surface); err != nil {
			return err
		}
	}
	if part.Opacity != nil && (!finite(*part.Opacity) || *part.Opacity < 0 || *part.Opacity > 1) {
		return fmt.Errorf("morph opacity must be in [0,1]")
	}
	return nil
}

func (ui *UI) componentOpacity(w *Widget) float64 {
	target := 1.0
	if w.Opacity != nil {
		target = *w.Opacity
	}
	if s := w.componentMorph; s != nil {
		return s.fromOpacity + (target-s.fromOpacity)*clamp(s.progress.value, 0, 1)
	}
	return target
}

// morphParts says which parts of a panel a morph leaves the application owning. They are
// the parts it owned when the snapshot was taken, and the parts edited since, so that a
// morph back to a look the skin had a hand in gives those parts back to the skin.
func morphParts(w *Widget, part ComponentMorphPart) SurfaceParts {
	switch c := part.captured; {
	case part.Surface == nil:
		return 0
	case c != nil && c.surface != nil && c.parts != 0:
		return c.parts | surfaceChanges(c.surface, part.Surface)
	case w.SurfaceParts != 0:
		return w.SurfaceParts | surfaceChanges(w.Surface, part.Surface)
	}
	return 0
}

func (ui *UI) componentSurface(w *Widget) *SurfaceStyle {
	if s := w.componentMorph; s != nil {
		return &s.current
	}
	return w.Surface
}
func (ui *UI) stepComponentMorph(w *Widget) bool {
	s := w.componentMorph
	if s == nil {
		return false
	}
	timing := s.timing
	if ui.ReducedMotion || ui.layoutSnap || ui.snapEffects {
		timing = Transition{}
	}
	changed := s.progress.step(1, ui.AnimationTime, timing)
	if !s.progress.pending() {
		w.componentMorph = nil
		return changed
	}
	target := SurfaceStyle{}
	if w.Surface != nil {
		target = resolveSurface(*w.Surface, ui.widgetTheme(w, ui.renderTheme))
	}
	// A part going back to the skin ends as the skin paints it, in the theme showing.
	if returning := s.parts &^ w.surfaceParts(); returning != 0 && hasPanel(w) {
		skin := s.from
		if w.panelSkin != nil {
			skin = *w.panelSkin
		}
		target = target.with(returning, skin)
	}
	s.current = blendSurface(s.from, target, clamp(s.progress.value, 0, 1))
	return changed
}

func blendSurface(a, b SurfaceStyle, t float64) SurfaceStyle {
	lerp := func(x, y float64) float64 { return x + (y-x)*t }
	out := SurfaceStyle{Radius: lerp(a.Radius, b.Radius), BorderWidth: lerp(a.BorderWidth, b.BorderWidth), Fill: blendPaint(a.Fill, b.Fill, t), Border: blendPaint(a.Border, b.Border, t)}
	for i := 0; i < max(len(a.Shadows), len(b.Shadows)); i++ {
		var x, y BoxShadow
		if i < len(a.Shadows) {
			x = a.Shadows[i]
		}
		if i < len(b.Shadows) {
			y = b.Shadows[i]
		}
		if i >= len(a.Shadows) {
			x = y
			x.Color.A = 0
		}
		if i >= len(b.Shadows) {
			y = x
			y.Color.A = 0
		}
		out.Shadows = append(out.Shadows, BoxShadow{X: lerp(x.X, y.X), Y: lerp(x.Y, y.Y), Blur: lerp(x.Blur, y.Blur), Spread: lerp(x.Spread, y.Spread), Color: mixColor(x.Color, y.Color, t), Inset: y.Inset})
	}
	return out
}
func blendPaint(a, b Paint, t float64) Paint {
	out := Paint{Color: mixColor(a.Color, b.Color, t), Image: blendImage(a.Image, b.Image, t)}
	if a.Gradient == nil && b.Gradient == nil {
		return out
	}
	ga, gb := a.Gradient, b.Gradient
	if ga == nil {
		g := *gb
		g.Stops = []ColorStop{{Offset: 0, Color: a.Color}, {Offset: 1, Color: a.Color}}
		ga = &g
		a.Color = color.NRGBA{} // it is the gradient now, and would show twice
	}
	if gb == nil {
		g := *ga
		g.Stops = []ColorStop{{Offset: 0, Color: b.Color}, {Offset: 1, Color: b.Color}}
		gb = &g
		b.Color = color.NRGBA{}
	}
	out.Color = mixColor(a.Color, b.Color, t)
	lerp := func(x, y float64) float64 { return x + (y-x)*t }
	g := &Gradient{Kind: gb.Kind, X0: gb.X0, Y0: gb.Y0, X1: gb.X1, Y1: gb.Y1}
	if ga.Kind == gb.Kind { // (the coordinates of different kinds mean different things)
		g.X0, g.Y0, g.X1, g.Y1 = lerp(ga.X0, gb.X0), lerp(ga.Y0, gb.Y0), lerp(ga.X1, gb.X1), lerp(ga.Y1, gb.Y1)
	}
	for i := 0; i < max(len(ga.Stops), len(gb.Stops)); i++ {
		x, y := gradientStop(ga, i), gradientStop(gb, i)
		g.Stops = append(g.Stops, ColorStop{Offset: lerp(x.Offset, y.Offset), Color: mixColor(x.Color, y.Color, t)})
	}
	out.Gradient = g
	return out
}

// blendImage changes one image for another by fading out what was there, showing
// the colour and gradient under it at the half way point, and fading in the next.
// Images are not mixed: a paint holds one. The same bitmap stays up throughout,
// with the target's fit and position.
func blendImage(a, b *ImagePaint, t float64) *ImagePaint {
	if a != nil && a.Bitmap == nil {
		a = nil
	}
	if b != nil && b.Bitmap == nil {
		b = nil
	}
	faded := func(p *ImagePaint, amount float64) *ImagePaint {
		out := *p
		out.Fade = 1 - (1-out.Fade)*(1-amount)
		return &out
	}
	switch {
	case a == nil && b == nil:
		return nil
	case a == nil:
		return faded(b, 1-t)
	case b == nil:
		return faded(a, t)
	case a.Bitmap == b.Bitmap:
		out := *b
		out.Fade = a.Fade + (b.Fade-a.Fade)*t
		return &out
	case t < .5:
		return faded(a, 2*t)
	}
	return faded(b, 2-2*t)
}

func gradientStop(g *Gradient, i int) ColorStop {
	if len(g.Stops) == 0 {
		return ColorStop{Color: color.NRGBA{}}
	}
	return g.Stops[min(i, len(g.Stops)-1)]
}

// Neighbours displaced by a morph share its timing, without changing their
// configured transitions or retiming unrelated animations.
type morphLayoutBefore struct{ target, shown Rect }

func (ui *UI) coordinateMorphLayout(before map[*Widget]morphLayoutBefore, timing Transition) {
	for w, previous := range before {
		if w.Bounds == previous.target {
			continue
		}
		if w.effects == nil {
			w.effects = &widgetEffects{}
		}
		e := w.effects
		e.layout = rectTween{}
		e.layout.step(previous.shown, ui.AnimationTime, Transition{})
		t := copyTiming(timing)
		e.morphLayout = &t
		e.layout.step(w.Bounds, ui.AnimationTime, timing)
	}
}
