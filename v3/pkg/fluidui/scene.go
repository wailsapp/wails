package fluidui

import (
	"errors"
	"fmt"
	"math"
	"slices"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/fluidui/animations"
)

// SceneTransition says how a container that shows one page at a time, such as Pages,
// moves from one page to the next. The pages play Effect, and a component on the page
// being left flies to its counterpart on the page being shown: a card becomes a header,
// a list row becomes a title. SuggestSceneLinks finds those pairs. Links changes them,
// and Parts gives a component its own entrance, so the whole scene can be tuned.
//
// A pair is two components and nothing else: what they hold is not merged, but each
// draws itself, the one fading into the other as their frame moves. Nothing in the
// application changes but which page shows.
type SceneTransition struct {
	// Effect is what the two pages do: TransitionFade, the default, crosses them,
	// TransitionSlide pushes one out as the other comes in, TransitionScale and
	// TransitionBlur settle the new page in, and TransitionNone leaves only the pairs
	// moving.
	Effect TransitionEffect
	// Timing is the whole scene's. Zero is .4 seconds, eased in and out.
	Timing Transition
	// Distance is how far a slide goes, in logical pixels (zero is 48). Angle is the
	// direction the new page comes from, in degrees, where 0 is from the right; going
	// back to an earlier page reverses it. Scale and Blur are as for a component
	// transition.
	Distance, Scale, Blur, Angle, Softness float64
	// NoMorph leaves out the suggested pairs. Links can still add some.
	NoMorph bool
	// Links adds pairs, or changes or switches off suggested ones. A link serves both
	// directions: From may be on either page.
	Links []SceneLink
	// Parts gives components their own effect, delay or timing: a component on the
	// page being shown enters with it, and one on the page being left plays it in
	// reverse.
	Parts []ScenePart
}

// SceneFit says how a component's own drawing fills the moving frame of a pair.
type SceneFit string

const (
	// SceneFitAuto keeps text at its size and moves it, and stretches a component
	// whose shape barely changes. Any other is scaled to the frame's width.
	SceneFitAuto SceneFit = ""
	// SceneFitStretch fills the frame exactly.
	SceneFitStretch SceneFit = "stretch"
	// SceneFitWidth scales to the frame's width, keeping its shape.
	SceneFitWidth SceneFit = "width"
	// SceneFitPosition keeps its size and only moves.
	SceneFitPosition SceneFit = "position"
)

// SceneFade says how the two halves of a pair trade places.
type SceneFade string

const (
	// SceneFadeAuto fades a pair through, and crosses a pair of text over the whole
	// scene, so a title changes for as long as it moves.
	SceneFadeAuto SceneFade = ""
	// SceneFadeAcross crosses the two over the whole scene, so the one becomes the
	// other for as long as the frame moves.
	SceneFadeAcross SceneFade = "across"
	// SceneFadeThrough has the half leaving gone before halfway and the half arriving
	// in just behind it, so a card's contents never show over the other's, at the cost
	// of changing in the first half of the scene.
	SceneFadeThrough SceneFade = "through"
)

// SceneLink is a pair: From on one page flies to To on the other.
type SceneLink struct {
	From, To string
	// Off leaves out a suggested pair, so each plays its page's effect.
	Off    bool
	Fit    SceneFit
	Fade   SceneFade
	Delay  float64
	Timing *Transition
}

// ScenePart is a component's own part in a scene.
type ScenePart struct {
	ID     string
	Effect TransitionEffect
	// Delay is in seconds from the start of the scene: a few parts with growing
	// delays come in one after another.
	Delay                                  float64
	Timing                                 *Transition
	Distance, Scale, Blur, Angle, Softness float64
}

// SceneLinkReason says why a pair was suggested.
type SceneLinkReason string

const (
	// SceneLinkKey: both have the same SceneKey.
	SceneLinkKey SceneLinkReason = "key"
	// SceneLinkName: their IDs are the same once each page's name is taken out, as
	// home-title and settings-title are, and they are the same kind of component.
	SceneLinkName SceneLinkReason = "name"
	// SceneLinkAuthored: a SceneLink made it.
	SceneLinkAuthored SceneLinkReason = "link"
)

// SuggestedSceneLink is a pair as SceneLinks reports it.
type SuggestedSceneLink struct {
	From, To string
	Reason   SceneLinkReason
	// Off says a SceneLink switched it off.
	Off  bool
	Fit  SceneFit
	Fade SceneFade
}

type sceneRole uint8

const (
	sceneEnter sceneRole = iota
	sceneExit
	sceneFlyIn
	sceneFlyOut
)

// sceneState is a scene playing in one container.
type sceneState struct {
	container string
	// widget is the container's widget: one replaced under the scene, as a rebuild
	// does, ends it without touching what replaced it.
	widget  *Widget
	showing string
	started float64
	// ticking is false until the first frame steps the scene, which is when it
	// starts: a window idle until the click that starts it has a clock that last moved
	// when it last drew, and starting from that would skip the scene's first part.
	ticking bool
	// seek, when not negative, holds the scene at that many seconds in.
	seek  float64
	parts []*scenePart
	// pages are the panes leaving, which hide when it ends.
	pages []*sceneLeaving
}

type sceneLeaving struct {
	id                       string
	position                 FlexPosition
	top, right, bottom, left Length
	inert                    bool
}

type scenePart struct {
	scene  *sceneState
	widget string
	role   sceneRole
	page   bool
	spec   ComponentTransitionSpec
	timing Transition
	delay  float64
	// from is where its progress starts: 0 hidden, 1 shown for an entrance or exit;
	// a pair's flight always goes 0 to 1.
	from, value float64
	// A pair's flight starts at fromScreen, and its alpha at alphaFrom.
	fromScreen *affine
	partner    string
	fit        SceneFit
	fade       SceneFade
	alphaFrom  float64
	solver     *animations.SpringSolver
}

// SceneKey names a component for scene transitions: one on the page being left flies
// to the one with the same key on the page being shown.
func (e Element) SceneKey(key string) Element {
	e.Widget.SceneKey = key
	return e
}

func (s SceneTransition) timing() Transition {
	if s.Timing.Duration <= 0 && s.Timing.Spring == nil {
		return Transition{Duration: .4, Easing: EaseInOut}
	}
	return s.Timing
}

func validateSceneTransition(s SceneTransition) error {
	page := ComponentTransitionSpec{Effect: s.Effect, Timing: s.Timing, Distance: s.Distance, Scale: s.Scale, Blur: s.Blur, Angle: s.Angle, Softness: s.Softness}
	if s.Effect == TransitionCustom {
		return errors.New("a scene's pages cannot use a custom shader: give a part one")
	}
	if err := validateComponentTransition(page); err != nil {
		return err
	}
	for _, l := range s.Links {
		if l.From == "" || l.To == "" {
			return errors.New("a scene link needs From and To")
		}
		switch l.Fit {
		case SceneFitAuto, SceneFitStretch, SceneFitWidth, SceneFitPosition:
		default:
			return fmt.Errorf("unknown scene fit %q", l.Fit)
		}
		switch l.Fade {
		case SceneFadeAuto, SceneFadeAcross, SceneFadeThrough:
		default:
			return fmt.Errorf("unknown scene fade %q", l.Fade)
		}
		if err := validSceneDelay(l.Delay, l.Timing); err != nil {
			return err
		}
	}
	for _, p := range s.Parts {
		if p.ID == "" {
			return errors.New("a scene part needs an ID")
		}
		spec := ComponentTransitionSpec{Effect: p.Effect, Distance: p.Distance, Scale: p.Scale, Blur: p.Blur, Angle: p.Angle, Softness: p.Softness}
		if p.Effect == TransitionCustom {
			return fmt.Errorf("scene part %q: custom shaders are a component transition's, not a scene's", p.ID)
		}
		if err := validateComponentTransition(spec); err != nil {
			return fmt.Errorf("scene part %q: %w", p.ID, err)
		}
		if err := validSceneDelay(p.Delay, p.Timing); err != nil {
			return fmt.Errorf("scene part %q: %w", p.ID, err)
		}
	}
	return nil
}

func validSceneDelay(delay float64, timing *Transition) error {
	if !finite(delay) || delay < 0 || delay > 60 {
		return errors.New("a scene delay is between 0 and 60 seconds")
	}
	if timing != nil {
		t := *timing
		if err := validateTransition(&t); err != nil {
			return err
		}
	}
	return nil
}

// ShowScene shows the child of container named to and hides the one showing, as
// spec says. The others stay mounted and hidden, as Pages keeps them. A nil spec,
// reduced motion, or a container that is not on screen changes page at once. Calling
// it again before a scene ends starts from what is on screen, so going straight back
// reverses it.
func (ui *UI) ShowScene(container, to string, spec *SceneTransition) error {
	c := ui.byID[container]
	if c == nil {
		return fmt.Errorf("unknown scene container %q", container)
	}
	next := ui.byID[to]
	if next == nil || next.Parent != container {
		return fmt.Errorf("%q is not a page of %q", to, container)
	}
	if spec != nil {
		if err := validateSceneTransition(*spec); err != nil {
			return err
		}
	}
	panes := ui.children(container)
	var leaving *Widget
	for _, p := range panes {
		if p != next && !p.Hidden && !ui.sceneLeavingPane(container, p.ID) {
			leaving = p
		}
	}
	old := ui.scenes[container]
	if old != nil && !ui.sceneLive(old) {
		delete(ui.scenes, container)
		old = nil
	}
	instant := spec == nil || ui.ReducedMotion || !ui.visible(c) || c.Bounds.W <= 0 || c.Bounds.H <= 0
	if leaving == nil && old != nil && old.showing != to {
		leaving = ui.byID[old.showing]
	}
	if instant || leaving == nil {
		ui.endScene(container)
		if focused := ui.byID[ui.focused]; focused != nil && !ui.descendant(focused, to) && ui.descendant(focused, container) {
			ui.setFocus(nil, ui.focusVisible)
		}
		for _, p := range panes {
			p.Hidden = p != next
		}
		return nil
	}
	// What is on screen now is where the new scene starts.
	displayed := map[string]affine{}
	alphas := map[string]float64{}
	progress := map[string]float64{}
	if old != nil {
		ui.stepScene(old)
		for _, part := range old.parts {
			w := ui.byID[part.widget]
			if w == nil {
				continue
			}
			if part.role == sceneFlyIn || part.role == sceneFlyOut {
				if m, ok := ui.sceneDisplayed(w, part); ok {
					displayed[w.ID] = m
				}
				alphas[w.ID] = part.alpha()
			} else {
				progress[w.ID] = part.value
			}
		}
		ui.endSceneKeeping(container)
	}
	s := &sceneState{container: container, widget: c, showing: to, started: ui.AnimationTime, seek: -1}
	backwards := slices.Index(panes, next) < slices.Index(panes, leaving)
	page := func(id string, role sceneRole) {
		w := ui.byID[id]
		from := 0.
		if role == sceneExit {
			from = 1
		}
		if v, ok := progress[id]; ok {
			from = v
		}
		effect := spec.Effect
		if effect == "" {
			effect = TransitionFade
		}
		angle := spec.Angle
		if backwards {
			angle += 180
		}
		if role == sceneExit {
			angle += 180
		}
		distance := spec.Distance
		if distance == 0 {
			distance = 48
		}
		part := &scenePart{scene: s, widget: id, role: role, page: true, from: from, value: from, timing: spec.timing(),
			spec: ComponentTransitionSpec{Effect: effect, Distance: distance, Scale: spec.Scale, Blur: spec.Blur, Angle: angle, Softness: spec.Softness}}
		w.scene = part
		s.parts = append(s.parts, part)
	}
	// A pane that was leaving carries on, unless it is the one coming back.
	if old != nil {
		for _, l := range old.pages {
			switch {
			case l.id == to:
				ui.restorePane(next, l)
			case l.id != leaving.ID && ui.byID[l.id] != nil:
				s.pages = append(s.pages, l)
				page(l.id, sceneExit)
			}
		}
	}
	s.pages = append(s.pages, ui.leavePane(leaving))
	next.Hidden = false
	// Keys must not go on to a page that is leaving.
	if focused := ui.byID[ui.focused]; focused != nil && ui.descendant(focused, leaving.ID) {
		ui.setFocus(nil, ui.focusVisible)
	}
	page(leaving.ID, sceneExit)
	page(to, sceneEnter)
	links := ui.sceneLinks(leaving.ID, to, spec)
	for _, l := range links {
		if l.Off {
			continue
		}
		a, b := ui.byID[l.From], ui.byID[l.To]
		if a == nil || b == nil || !ui.visible(a) {
			continue
		}
		timing, delay := spec.timing(), 0.
		for _, authored := range spec.Links {
			if sameLink(authored, l.From, l.To) {
				if authored.Timing != nil {
					timing = *authored.Timing
				}
				delay = authored.Delay
			}
		}
		start, ok := displayed[a.ID]
		if !ok {
			start, ok = ui.sceneScreen(a)
		}
		if !ok {
			continue
		}
		bStart := start
		if m, moving := displayed[b.ID]; moving {
			bStart = m
		}
		fade := l.Fade
		if fade == SceneFadeAuto {
			fade = SceneFadeThrough
			if sceneTextKind(a.Kind) && sceneTextKind(b.Kind) {
				fade = SceneFadeAcross
			}
		}
		out := &scenePart{scene: s, widget: a.ID, role: sceneFlyOut, partner: b.ID, fit: l.Fit, fade: fade, timing: timing, delay: delay, fromScreen: &start, alphaFrom: 1}
		in := &scenePart{scene: s, widget: b.ID, role: sceneFlyIn, partner: a.ID, fit: l.Fit, fade: fade, timing: timing, delay: delay, fromScreen: &bStart}
		if v, ok := alphas[a.ID]; ok {
			out.alphaFrom = v
		}
		if v, ok := alphas[b.ID]; ok {
			in.alphaFrom = v
		}
		a.scene, b.scene = out, in
		s.parts = append(s.parts, out, in)
	}
	for _, p := range spec.Parts {
		w := ui.byID[p.ID]
		if w == nil || w.scene != nil {
			continue
		}
		var role sceneRole
		switch {
		case ui.descendant(w, to):
			role = sceneEnter
		case ui.descendant(w, leaving.ID):
			role = sceneExit
		default:
			continue
		}
		from := 0.
		if role == sceneExit {
			from = 1
		}
		if v, ok := progress[p.ID]; ok {
			from = v
		}
		timing := spec.timing()
		if p.Timing != nil {
			timing = *p.Timing
		}
		angle := p.Angle
		if backwards {
			angle += 180
		}
		part := &scenePart{scene: s, widget: p.ID, role: role, from: from, value: from, timing: timing, delay: p.Delay,
			spec: ComponentTransitionSpec{Effect: p.Effect, Distance: p.Distance, Scale: p.Scale, Blur: p.Blur, Angle: angle, Softness: p.Softness}}
		w.scene = part
		s.parts = append(s.parts, part)
	}
	if ui.scenes == nil {
		ui.scenes = map[string]*sceneState{}
	}
	ui.scenes[container] = s
	ui.stepScene(s)
	return nil
}

func sameLink(l SceneLink, from, to string) bool {
	return l.From == from && l.To == to || l.From == to && l.To == from
}

// leavePane takes a pane out of flow, over the one coming in, and makes it inert.
func (ui *UI) leavePane(w *Widget) *sceneLeaving {
	l := &sceneLeaving{id: w.ID, inert: w.Inert}
	if w.Flex != nil {
		l.position, l.top, l.right, l.bottom, l.left = w.Flex.Position, w.Flex.Top, w.Flex.Right, w.Flex.Bottom, w.Flex.Left
		w.Flex.Position, w.Flex.Top, w.Flex.Right, w.Flex.Bottom, w.Flex.Left = Absolute, Px(0), Px(0), Px(0), Px(0)
	}
	w.Inert = true
	return l
}

func (ui *UI) restorePane(w *Widget, l *sceneLeaving) {
	if w.Flex != nil {
		w.Flex.Position, w.Flex.Top, w.Flex.Right, w.Flex.Bottom, w.Flex.Left = l.position, l.top, l.right, l.bottom, l.left
	}
	w.Inert = l.inert
}

func (ui *UI) sceneLeavingPane(container, id string) bool {
	s := ui.scenes[container]
	return s != nil && slices.ContainsFunc(s.pages, func(l *sceneLeaving) bool { return l.id == id })
}

// sceneLive reports whether a scene's container is still the widget it played in.
func (ui *UI) sceneLive(s *sceneState) bool {
	return ui.byID[s.container] == s.widget
}

// endScene puts a container's pages where its scene ends: the one showing shown,
// the others hidden.
func (ui *UI) endScene(container string) {
	s := ui.scenes[container]
	if s == nil {
		return
	}
	for _, l := range s.pages {
		if w := ui.byID[l.id]; w != nil {
			ui.restorePane(w, l)
			if l.id != s.showing {
				w.Hidden = true
			}
		}
	}
	ui.endSceneKeeping(container)
}

// endSceneKeeping forgets a scene's parts, leaving the panes as they are.
func (ui *UI) endSceneKeeping(container string) {
	s := ui.scenes[container]
	if s == nil {
		return
	}
	for _, part := range s.parts {
		if w := ui.byID[part.widget]; w != nil && w.scene == part {
			w.scene = nil
		}
	}
	s.parts = nil
	delete(ui.scenes, container)
}

// SeekScene holds the scene playing in container at seconds in, for an editor's scrub
// bar; a negative time lets it play on from there. It reports the scene's length.
func (ui *UI) SeekScene(container string, seconds float64) (float64, error) {
	s := ui.scenes[container]
	if s == nil {
		return 0, fmt.Errorf("no scene is playing in %q", container)
	}
	length := s.length()
	if seconds < 0 {
		if s.seek >= 0 {
			s.started, s.ticking = ui.AnimationTime-s.seek, true
		}
		s.seek = -1
		return length, nil
	}
	s.seek = min(seconds, length)
	ui.stepScene(s)
	return length, nil
}

// SceneLength is how long the scene playing in container lasts, and false when none is.
func (ui *UI) SceneLength(container string) (float64, bool) {
	if s := ui.scenes[container]; s != nil {
		return s.length(), true
	}
	return 0, false
}

func (s *sceneState) length() float64 {
	length := 0.
	for _, p := range s.parts {
		length = max(length, p.delay+timingLength(p.timing))
	}
	return length
}

func timingLength(t Transition) float64 {
	if t.Spring == nil {
		return t.Duration
	}
	solver := animations.NewSpringSolver(*t.Spring, 0, 1, 0)
	for elapsed := 0.; elapsed < 10; elapsed += 1. / 60 {
		if solver.Settled(elapsed) {
			return elapsed
		}
	}
	return 10
}

func (ui *UI) stepScenes() bool {
	if len(ui.scenes) == 0 {
		return false
	}
	for id, s := range ui.scenes {
		if !s.ticking {
			s.started, s.ticking = ui.AnimationTime, true
		}
		if !ui.sceneLive(s) {
			delete(ui.scenes, id)
			continue
		}
		if ui.ReducedMotion {
			ui.endScene(id)
			continue
		}
		if !ui.stepScene(s) {
			ui.endScene(id)
		}
	}
	// A scene repaints every frame it plays, including while a part waits out its
	// delay, when nothing visibly changes but the clock. One held still asks for none.
	return ui.scenesMoving()
}

// scenesMoving reports whether a scene is playing, and not held still by SeekScene.
func (ui *UI) scenesMoving() bool {
	for _, s := range ui.scenes {
		if s.seek < 0 {
			return true
		}
	}
	return false
}

// stepScene moves each part to the scene's time, and reports whether any is still going.
func (ui *UI) stepScene(s *sceneState) bool {
	elapsed := ui.AnimationTime - s.started
	if !s.ticking {
		elapsed = 0
	}
	if s.seek >= 0 {
		elapsed = s.seek
	}
	going := s.seek >= 0
	for _, p := range s.parts {
		target := 1.
		if p.role == sceneExit {
			target = 0
		}
		u, done := p.curve(elapsed - p.delay)
		p.value = p.from + (target-p.from)*u
		going = going || !done
	}
	return going
}

// curve is a part's eased progress t seconds after it starts, and whether it has ended.
func (p *scenePart) curve(t float64) (float64, bool) {
	if t <= 0 {
		return 0, false
	}
	if p.timing.Spring != nil {
		if p.solver == nil {
			p.solver = animations.NewSpringSolver(*p.timing.Spring, 0, 1, 0)
		}
		v, _ := p.solver.Sample(t)
		if p.solver.Settled(t) {
			return 1, true
		}
		return v, false
	}
	if p.timing.Duration <= 0 || t >= p.timing.Duration {
		return 1, true
	}
	return animations.Apply(p.timing.Easing.curve(), t/p.timing.Duration), false
}

// alpha is a pair's opacity. Across, the two cross evenly over the whole scene. Through, the half leaving is gone before
// halfway and the half arriving comes in just behind it.
func (p *scenePart) alpha() float64 {
	t := clamp(p.value, 0, 1)
	if p.fade == SceneFadeAcross {
		// t is already eased by the scene's timing: easing it again would bunch the
		// change into the middle of the scene.
		if p.role == sceneFlyIn {
			return p.alphaFrom + (1-p.alphaFrom)*t
		}
		return p.alphaFrom * (1 - t)
	}
	if p.role == sceneFlyIn {
		return p.alphaFrom + (1-p.alphaFrom)*smoothstep(.1, .55, t)
	}
	return p.alphaFrom * (1 - smoothstep(0, .45, t))
}

func smoothstep(edge0, edge1, x float64) float64 {
	t := clamp((x-edge0)/(edge1-edge0), 0, 1)
	return t * t * (3 - 2*t)
}

// sceneScreen is a widget's rectangle on screen as a unit-square matrix, leaving out
// what the scene itself does to the pages around it.
func (ui *UI) sceneScreen(w *Widget) (affine, bool) {
	b := ui.worldBounds(w)
	if b.W <= 0 || b.H <= 0 {
		return affine{}, false
	}
	suppressed := ui.sceneSuppress
	ui.sceneSuppress = true
	m := unitRectMatrix(b).then(ui.presentationTransform(w).matrix(b)).then(ui.widgetMatrix(ui.byID[w.Parent], nil))
	ui.sceneSuppress = suppressed
	return m, true
}

// sceneDisplayed is where a pair's widget is drawn, as a unit-square matrix.
func (ui *UI) sceneDisplayed(w *Widget, p *scenePart) (affine, bool) {
	own, ok := ui.sceneScreen(w)
	if !ok {
		return affine{}, false
	}
	var target affine
	if p.role == sceneFlyIn {
		target = own
	} else {
		partner := ui.byID[p.partner]
		if partner == nil {
			return own, true
		}
		if target, ok = ui.sceneScreen(partner); !ok {
			return own, true
		}
	}
	frame := blendAffine(*p.fromScreen, target, clamp(p.value, 0, 1))
	b := ui.worldBounds(w)
	switch ui.sceneFit(w, p) {
	case SceneFitPosition:
		frame.a, frame.b, frame.c, frame.d = b.W, 0, 0, b.H
	case SceneFitWidth:
		scale := frame.a / b.W
		frame.b, frame.c, frame.d = 0, 0, b.H*scale
	}
	return frame, true
}

func (ui *UI) sceneFit(w *Widget, p *scenePart) SceneFit {
	if p.fit != SceneFitAuto {
		return p.fit
	}
	if sceneTextKind(w.Kind) {
		return SceneFitPosition
	}
	partner := ui.byID[p.partner]
	if partner == nil {
		return SceneFitStretch
	}
	a, b := ui.worldBounds(w), ui.worldBounds(partner)
	if a.H <= 0 || b.H <= 0 || math.Abs(math.Log((a.W/a.H)/(b.W/b.H))) < .15 {
		return SceneFitStretch
	}
	return SceneFitWidth
}

func sceneTextKind(k Kind) bool {
	switch k {
	case TextKind, LabelKind, BadgeKind, IconKind, KbdKind:
		return true
	}
	return false
}

func sceneArriving(w *Widget) bool {
	return w != nil && w.scene != nil && w.scene.role == sceneFlyIn
}

func sceneFlying(w *Widget) bool {
	return w != nil && w.scene != nil && (w.scene.role == sceneFlyIn || w.scene.role == sceneFlyOut)
}

// sceneFlyMatrix corrects a pair's widget from where layout puts it to where the
// scene draws it, as sharedMorphMatrix does for a moving control.
func (ui *UI) sceneFlyMatrix(w *Widget) affine {
	identity := affine{a: 1, d: 1}
	if ui.inLayout {
		return identity
	}
	displayed, ok := ui.sceneDisplayed(w, w.scene)
	if !ok {
		return identity
	}
	b := ui.worldBounds(w)
	suppressed := ui.sceneSuppress
	ui.sceneSuppress = true
	local := unitRectMatrix(b).then(ui.presentationTransform(w).matrix(b))
	parent := ui.widgetMatrix(ui.byID[w.Parent], nil)
	ui.sceneSuppress = suppressed
	correction := local.inverted().then(displayed).then(parent.inverted())
	for _, v := range correction.projectiveValues() {
		if !finite(v) {
			return identity
		}
	}
	return correction
}

// sceneTransform adds an entering or leaving part's movement to t.
func (ui *UI) sceneTransform(w *Widget, t Transform) Transform {
	p := w.scene
	if p == nil || ui.sceneSuppress || p.role == sceneFlyIn || p.role == sceneFlyOut {
		return t
	}
	return transitionTransform(&p.spec, clamp(p.value, 0, 1), t, ui.worldBounds(w))
}

// sceneComposition adds a part's opacity, wipe or filter.
func (ui *UI) sceneComposition(w *Widget, alpha float64, wipe *animations.Wipe, filter Filter, shader *TransitionShaderEffect) (float64, *animations.Wipe, Filter, *TransitionShaderEffect) {
	p := w.scene
	if p == nil {
		return alpha, wipe, filter, shader
	}
	if p.role == sceneFlyIn || p.role == sceneFlyOut {
		return alpha * p.alpha(), wipe, filter, shader
	}
	if ui.sceneSuppress {
		return alpha, wipe, filter, shader
	}
	// One curve each way, so a scene reversed partway does not jump. The page coming
	// in draws over the one leaving, so halfway is not see-through.
	a, wp, f, s := transitionComposition(&p.spec, clamp(p.value, 0, 1), alpha, wipe, filter)
	if s != nil {
		shader = s
	}
	return a, wp, f, shader
}

// SceneLinks lists the pairs a scene from page from to page to would fly: those
// SuggestSceneLinks finds, with spec's links applied.
func (ui *UI) SceneLinks(from, to string, spec SceneTransition) ([]SuggestedSceneLink, error) {
	if ui.byID[from] == nil || ui.byID[to] == nil {
		return nil, fmt.Errorf("unknown page %q or %q", from, to)
	}
	return ui.sceneLinks(from, to, &spec), nil
}

func (ui *UI) sceneLinks(from, to string, spec *SceneTransition) []SuggestedSceneLink {
	var links []SuggestedSceneLink
	if !spec.NoMorph {
		links = ui.suggestSceneLinks(from, to)
	}
	for _, l := range spec.Links {
		a, b := l.From, l.To
		wa, wb := ui.byID[a], ui.byID[b]
		if wa == nil || wb == nil {
			continue
		}
		if ui.descendant(wa, to) && ui.descendant(wb, from) {
			a, b = b, a
		} else if !(ui.descendant(wa, from) && ui.descendant(wb, to)) {
			continue
		}
		i := slices.IndexFunc(links, func(s SuggestedSceneLink) bool { return s.From == a || s.To == b })
		if i >= 0 && links[i].From == a && links[i].To == b {
			links[i].Off, links[i].Fit, links[i].Fade = l.Off, l.Fit, l.Fade
			continue
		}
		if l.Off {
			continue
		}
		if i >= 0 {
			links = slices.Delete(links, i, i+1)
		}
		links = append(links, SuggestedSceneLink{From: a, To: b, Reason: SceneLinkAuthored, Fit: l.Fit, Fade: l.Fade})
	}
	// A component given its own part plays that rather than a suggested flight.
	for i, l := range links {
		if l.Reason != SceneLinkAuthored && slices.ContainsFunc(spec.Parts, func(p ScenePart) bool { return p.ID == l.From || p.ID == l.To }) {
			links[i].Off = true
		}
	}
	return ui.outermostLinks(links)
}

// SuggestSceneLinks pairs the components of two pages that a scene should fly, by
// what they are and never by what they say: the same SceneKey, or else the same kind
// of component with the same ID once each page's own name is taken out of it. A
// component is paired at most once, and one inside a pair goes with it.
func (ui *UI) SuggestSceneLinks(from, to string) []SuggestedSceneLink {
	return ui.outermostLinks(ui.suggestSceneLinks(from, to))
}

// outermostLinks leaves out a pair inside another that flies, which goes with it.
func (ui *UI) outermostLinks(links []SuggestedSceneLink) []SuggestedSceneLink {
	var kept []SuggestedSceneLink
	for _, l := range links {
		inside := slices.ContainsFunc(links, func(o SuggestedSceneLink) bool {
			return !o.Off && o.From != l.From && ui.descendant(ui.byID[l.From], o.From)
		})
		if !inside {
			kept = append(kept, l)
		}
	}
	return kept
}

// suggestSceneLinks is every pair, including those inside others.
func (ui *UI) suggestSceneLinks(from, to string) []SuggestedSceneLink {
	fromNames, toNames := ui.sceneNames(from), ui.sceneNames(to)
	var links []SuggestedSceneLink
	used := map[string]bool{}
	pair := func(a, b *Widget, reason SceneLinkReason) {
		if used[a.ID] || used[b.ID] {
			return
		}
		used[a.ID], used[b.ID] = true, true
		links = append(links, SuggestedSceneLink{From: a.ID, To: b.ID, Reason: reason})
	}
	keys := func(names []sceneName) map[string][]*Widget {
		m := map[string][]*Widget{}
		for _, n := range names {
			if n.w.SceneKey != "" {
				m[n.w.SceneKey] = append(m[n.w.SceneKey], n.w)
			}
		}
		return m
	}
	toKeys := keys(toNames)
	for _, n := range fromNames {
		if n.w.SceneKey == "" {
			continue
		}
		if matches := toKeys[n.w.SceneKey]; len(matches) == 1 {
			pair(n.w, matches[0], SceneLinkKey)
		}
	}
	byName := func(names []sceneName) map[string][]*Widget {
		m := map[string][]*Widget{}
		for _, n := range names {
			if n.name != "" {
				m[n.name] = append(m[n.name], n.w)
			}
		}
		return m
	}
	toByName, fromByName := byName(toNames), byName(fromNames)
	for _, n := range fromNames {
		if n.name == "" || len(fromByName[n.name]) != 1 {
			continue
		}
		if matches := toByName[n.name]; len(matches) == 1 && matches[0].Kind == n.w.Kind {
			pair(n.w, matches[0], SceneLinkName)
		}
	}
	return links
}

type sceneName struct {
	w    *Widget
	name string
}

// sceneNames is each component on a page with the page's own name taken out of its
// ID: on the page "pages::home", home-title is "-title". An ID with nothing of the
// page's name in it has no name to pair by.
func (ui *UI) sceneNames(page string) []sceneName {
	tokens := sceneTokens(page)
	var names []sceneName
	for _, w := range ui.widgets {
		if w.ID == page || !ui.descendant(w, page) || ui.generatedEditChild(w) || ui.fillsPage(w, page) {
			continue
		}
		name := ""
		for _, token := range tokens {
			if replaced, ok := replaceWord(w.ID, token); ok {
				name = replaced
				break
			}
		}
		names = append(names, sceneName{w: w, name: name})
	}
	return names
}

// replaceWord marks each place word stands on its own in id, between separators such
// as - and ::, so the page "a" is found in "a-card" but not in "card".
func replaceWord(id, word string) (string, bool) {
	separator := func(i int) bool {
		if i < 0 || i >= len(id) {
			return true
		}
		c := id[i]
		return !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9')
	}
	var b strings.Builder
	found := false
	for i := 0; i < len(id); {
		if strings.HasPrefix(id[i:], word) && separator(i-1) && separator(i+len(word)) {
			b.WriteByte(0)
			i += len(word)
			found = true
			continue
		}
		b.WriteByte(id[i])
		i++
	}
	return b.String(), found
}

// fillsPage reports a component that is all its page holds: the only child of the
// page, or of one that is. Flying it would be the page moving, so what is inside it
// is paired instead.
func (ui *UI) fillsPage(w *Widget, page string) bool {
	for current := w; current != nil && current.ID != page; current = ui.byID[current.Parent] {
		if len(ui.children(current.Parent)) != 1 {
			return false
		}
	}
	return true
}

// sceneTokens are the forms of a page's name to look for in its components' IDs,
// longest first: "pages::home" gives "pages::home" and "home".
func sceneTokens(page string) []string {
	tokens := []string{page}
	if i := strings.LastIndex(page, "::"); i >= 0 && i+2 < len(page) {
		tokens = append(tokens, page[i+2:])
	}
	return tokens
}

// ScenePlaying reports whether a scene is playing in container.
func (ui *UI) ScenePlaying(container string) bool {
	return ui.scenes[container] != nil
}

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}
