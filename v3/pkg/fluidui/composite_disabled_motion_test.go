package fluidui

import (
	"image/color"
	"math"
	"testing"
)

type compositeOpacityGPU struct {
	*recordingGPU
	textOpacity, lineOpacity []float64
}

func (g *compositeOpacityGPU) Text(_ Rect, text string, _ float64, _ int, ink color.Color, _ bool, _ float64) {
	if text != "" {
		_, _, _, a := ink.RGBA()
		g.textOpacity = append(g.textOpacity, g.opacity*float64(a)/65535)
	}
}

func (g *compositeOpacityGPU) Line(_ [][2]float64, _ float64, ink color.Color) {
	_, _, _, a := ink.RGBA()
	g.lineOpacity = append(g.lineOpacity, g.opacity*float64(a)/65535)
}

func TestCompositeContentFollowsDisabledFadeAndReducedMotion(t *testing.T) {
	for _, kind := range []Kind{DatePickerKind, TimePickerKind, InputOTPKind, CommandKind, BreadcrumbKind, ContextMenuKind} {
		for _, skinned := range []bool{false, true} {
			name := string(kind) + "/default"
			if skinned {
				name = string(kind) + "/skin"
			}
			t.Run(name, func(t *testing.T) {
				ui := NewUI()
				ui.Motion = &MotionTheme{Control: Transition{Duration: .2, Easing: EaseLinear}}
				if skinned {
					ui.SetSkin(editorFrameSkin{})
				}
				w := &Widget{ID: "composite", Kind: kind, Text: "Value", Bounds: Rect{W: 280, H: 36}}
				switch kind {
				case TimePickerKind:
					w.TimePicker = &TimePickerOptions{Value: TimeOfDay{Hour: 9, Minute: 30}}
				case InputOTPKind:
					w.Text, w.InputOTP = "12", &InputOTPOptions{Groups: []int{3, 3}}
				case CommandKind:
					w.Command = &CommandOptions{Query: "Search"}
				}
				addWidget(t, ui, w)
				disabled := w
				if kind == CommandKind {
					w = ui.byID[w.ID+"::input"]
				}
				before := w.Text
				g := &compositeOpacityGPU{recordingGPU: &recordingGPU{width: 320, height: 100, scale: 1, opacity: 1}}
				r, err := newGPURenderer(320, 100, 1, NeutralLight(), g)
				if err != nil {
					t.Fatal(err)
				}
				t.Cleanup(r.Close)
				ui.StepEffects()
				disabled.Disabled = true
				ui.StepEffects()
				ui.AnimationTime = .1
				ui.StepEffects()
				check := func(textOpacity, lineOpacity float64) {
					t.Helper()
					g.textOpacity, g.lineOpacity = nil, nil
					ui.drawControl(r, w)
					if len(g.textOpacity) == 0 {
						t.Fatal("composite content was not painted")
					}
					for _, got := range g.textOpacity {
						if math.Abs(got-textOpacity) > 1e-12 {
							t.Fatalf("text opacity=%g, want %g", got, textOpacity)
						}
					}
					if kind == DatePickerKind || kind == TimePickerKind || kind == InputOTPKind {
						if len(g.lineOpacity) == 0 {
							t.Fatal("composite icon or separator was not painted")
						}
						for _, got := range g.lineOpacity {
							if math.Abs(got-lineOpacity) > 1e-12 {
								t.Fatalf("icon opacity=%g, want %g", got, lineOpacity)
							}
						}
					}
				}
				lineOpacity := .75
				if kind == TimePickerKind {
					// Time icons preserve their historical .4 alpha endpoint.
					lineOpacity = 178. / 255
				}
				check(.75, lineOpacity)
				ui.ReducedMotion = true
				ui.StepEffects()
				lineOpacity = .5
				if kind == TimePickerKind {
					lineOpacity = 102. / 255
				}
				check(.5, lineOpacity)
				if w.Text != before || ui.StepEffects() || ui.HasPendingTimers() {
					t.Fatal("disabled transition changed content or failed to settle")
				}
			})
		}
	}
}

func TestDialogCloseDisabledFadePreservesEndpoints(t *testing.T) {
	g := &compositeOpacityGPU{recordingGPU: &recordingGPU{width: 100, height: 100, scale: 1, opacity: 1}}
	r, err := newGPURenderer(100, 100, 1, NeutralLight(), g)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(r.Close)
	mid := .5
	for _, tc := range []struct {
		state State
		want  float64
	}{{State{}, .7}, {State{Disabled: true}, .35}, {State{Disabled: true, DisabledProgress: &mid}, .525}} {
		g.lineOpacity = nil
		r.DialogClose(Rect{W: 16, H: 16}, tc.state)
		if len(g.lineOpacity) != 2 {
			t.Fatal("close affordance lost its two strokes")
		}
		for _, got := range g.lineOpacity {
			if math.Abs(got-tc.want) > 1e-12 {
				t.Fatalf("close opacity=%g, want %g", got, tc.want)
			}
		}
	}
}
