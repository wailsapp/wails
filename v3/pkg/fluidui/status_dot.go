package fluidui

import (
	"fmt"
	"image/color"
	"math"
)

// StatusDotProps configures a StatusDot. Tone is its colour: ToneWarning with
// Pulse for an agent that is running, ToneSuccess for one that is idle,
// ToneDestructive for an error and ToneMuted for offline. ToneNone is muted too.
// Label is what the dot means, which the dot itself does not show: it is the
// accessible name and the tooltip. A dot with no Label is decoration.
type StatusDotProps struct {
	Tone Tone
	// Pulse fades the dot in and out, for something in progress. With
	// reduced motion the dot stays solid.
	Pulse bool
	Label string
}

// StatusDot is a small round indicator whose colour says how something is.
type StatusDot struct {
	ui    *UI
	root  *Widget
	tone  Tone
	pulse bool
	label string
}

// statusDotSize is the dot's diameter, in logical pixels.
const statusDotSize = 8

// statusDotPeriod is one fade out and back in, in seconds.
const statusDotPeriod = 1.6

// AddStatusDot is NewStatusDot followed by AddTree.
func (ui *UI) AddStatusDot(id string, props StatusDotProps) (*StatusDot, error) {
	return addMounted[*StatusDot](ui, idNewStatusDot(id, props))
}

// NewStatusDot is an 8px round indicator coloured by props.Tone. It centres
// itself across a row, beside the text it qualifies. Use Into to reach its
// *StatusDot.
//
//	var agent *fluidui.StatusDot
//	fluidui.FlexRow(
//		fluidui.NewStatusDot(fluidui.StatusDotProps{Tone: fluidui.ToneWarning, Pulse: true, Label: "Running"}).Into(&agent),
//		fluidui.Text("Claude Code"),
//	).Gap(8)
//	// when it finishes
//	agent.SetPulse(false)
//	agent.SetTone(fluidui.ToneSuccess)
func NewStatusDot(props StatusDotProps) Element {
	return idNewStatusDot(placeholderID(), props)
}

// idNewStatusDot is NewStatusDot with the ID it is given.
func idNewStatusDot(id string, props StatusDotProps) Element {
	if id == "" {
		return failedElement(id, fmt.Errorf("status dot requires an ID"))
	}
	if !validTone(props.Tone) {
		return failedElement(id, fmt.Errorf("unknown tone %q", props.Tone))
	}
	s := &StatusDot{ui: unmounted, tone: props.Tone, pulse: props.Pulse}
	s.root = &Widget{ID: id, Kind: CustomKind,
		Flex: &FlexStyle{Width: Px(statusDotSize), Height: Px(statusDotSize), NoShrink: true, AlignSelf: AlignCenter}}
	// Pointing at a labelled dot shows its Label, and a press goes through to the
	// row it sits in. It is never a keyboard stop.
	s.root.component = &componentHooks{name: "status dot", paint: func(r *Renderer, _ *Widget, b Rect) { s.paint(r, b) },
		tabStop: func(*UI, *Widget) bool { return false }, hoverOnly: true}
	s.setLabel(props.Label)
	// Only a pulse that shows needs frames; a still dot lets the window sleep.
	pulsing := func(ui *UI, w *Widget) bool { return s.pulse && !ui.ReducedMotion && ui.effectOnscreen(w) }
	s.root.component.step, s.root.component.stepPending = pulsing, pulsing
	return mounted(Element{Widget: s.root}, s, func(ui *UI) { s.ui = ui }, nil)
}

// Root returns the dot's widget.
func (s *StatusDot) Root() *Widget { return s.root }

// Tone returns the dot's colour.
func (s *StatusDot) Tone() Tone { return s.tone }

// SetTone changes the dot's colour. An unknown tone paints as ToneNone does.
func (s *StatusDot) SetTone(tone Tone) { s.tone = tone }

// Pulse reports whether the dot is pulsing.
func (s *StatusDot) Pulse() bool { return s.pulse }

// SetPulse starts or stops the pulse. A dot that does not pulse asks for no frames.
func (s *StatusDot) SetPulse(pulse bool) { s.pulse = pulse }

// Label returns the dot's accessible name and tooltip.
func (s *StatusDot) Label() string { return s.label }

// SetLabel changes the dot's accessible name and tooltip, as its state changes.
func (s *StatusDot) SetLabel(label string) { s.setLabel(label) }

func (s *StatusDot) setLabel(label string) {
	s.label = label
	s.root.Tooltip = label
	if label == "" {
		s.root.OnPointer = nil
		s.root.Accessibility = &AccessibilityOptions{Role: AccessibilityPresentation}
		return
	}
	s.root.OnPointer = func(PointerEvent) bool { return false }
	name := label
	s.root.Accessibility = &AccessibilityOptions{Role: AccessibilityImage, Label: &name}
}

// ink is the dot's colour in theme.
func (s *StatusDot) ink(theme Theme) color.NRGBA {
	if accent, ok := toneAccent(s.tone, theme); ok {
		return accent
	}
	return theme.MutedForeground
}

// opacity is how much of the dot shows at a moment of the pulse: from a little
// under half to whole, eased like breathing.
func (s *StatusDot) opacity() float64 {
	if !s.pulse || s.ui.ReducedMotion {
		return 1
	}
	phase := math.Mod(s.ui.AnimationTime, statusDotPeriod) / statusDotPeriod
	return .45 + .55*(.5+.5*math.Cos(2*math.Pi*phase))
}

func (s *StatusDot) paint(r *Renderer, b Rect) {
	size := min(b.W, b.H, statusDotSize)
	if size <= 0 {
		return
	}
	dot := Rect{X: b.X + (b.W-size)/2, Y: b.Y + (b.H-size)/2, W: size, H: size}
	r.Fill(dot, size/2, alpha(s.ink(r.Theme), s.opacity()))
}
