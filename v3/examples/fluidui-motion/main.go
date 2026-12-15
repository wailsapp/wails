package main

import (
	"fmt"
	"image/color"
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/animations"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

var (
	indigo = color.NRGBA{R: 82, G: 104, B: 232, A: 255}
	rose   = color.NRGBA{R: 214, G: 70, B: 120, A: 255}
	teal   = color.NRGBA{R: 24, G: 150, B: 140, A: 255}
	white  = color.NRGBA{R: 255, G: 255, B: 255, A: 255}
)

// tour is the application. screen is the window's UI. What acts on a widget by its ID
// goes through it, and belongs on the UI thread, which is where OnClick runs.
type tour struct {
	screen *fluidui.UI
	status fluidui.Property[string]
}

// show puts a failure on screen.
func (t *tour) show(err error) {
	if err != nil {
		t.status.Set(err.Error())
	}
}

// tile is a coloured box to animate.
func tile(id, label string, fill color.NRGBA) fluidui.Element {
	return fluidui.NewFlex(id, fluidui.FlexStyle{Direction: fluidui.Column, Width: fluidui.Px(180), Height: fluidui.Px(96), Padding: fluidui.AllEdges(14), NoShrink: true},
		fluidui.Text(id+"-label", label).Color(white).Weight(600),
	).WithSurface(fluidui.SurfaceStyle{Radius: 14, Fill: fluidui.Paint{Color: fill}})
}

func page(id, heading, intro string, children ...fluidui.Element) fluidui.Element {
	return fluidui.FlexColumn(id+"-page",
		fluidui.Text(id+"-heading", heading).FontSize(22).Weight(700),
		fluidui.Text(id+"-intro", intro).Muted(),
		fluidui.FlexColumn(id+"-body", children...).Gap(16).Grow(1),
	).Gap(8).Grow(1)
}

func row(id string, children ...fluidui.Element) fluidui.Element {
	return fluidui.FlexRow(id, children...).Gap(8).Wrap()
}

// presets plays any of the 97 named animations on a widget that is already there.
func (t *tour) presets() fluidui.Element {
	play := func(name string) {
		if spec, ok := fluidui.AnimationPreset(name); ok {
			t.show(t.screen.Animate("preset-tile", spec))
		}
	}
	buttons := row("preset-buttons")
	for _, name := range []string{"bounce", "rubberBand", "tada", "wobble", "heartBeat", "backInLeft"} {
		buttons = buttons.WithChildren(fluidui.Button("preset-"+name, name).Variant(fluidui.Outline).OnClick(func() { play(name) }))
	}
	var everything []fluidui.SelectOption
	for _, name := range fluidui.AnimationPresetNames() {
		everything = append(everything, fluidui.SelectOption{Value: name, Label: name})
	}
	return page("presets", "Presets", "Name one, on the way in or on a widget that is on screen.",
		fluidui.FlexRow("preset-stage", tile("preset-tile", "Preset", indigo).WithAnimationPreset("fadeInUp")).Height(fluidui.Px(150)).Align(fluidui.AlignCenter),
		buttons,
		fluidui.Select("preset-all").Options(everything).Placeholder("All 97").OnChange(play).Width(fluidui.Px(220)),
	)
}

// presence shows the three ways in and out. A chip enters as it is added and leaves with
// RemoveAnimated. A property hides the card by its exit. Hover and press are overlays.
func (t *tour) presence() fluidui.Element {
	chips := 3
	chip := func(n int) fluidui.Element {
		return tile(fmt.Sprintf("chip-%d", n), fmt.Sprint("Chip ", n), teal).WithWidth(fluidui.Px(96)).WithMotion(&fluidui.MotionSpec{
			Initial:    animations.NewProps().WithOpacity(0).WithY(24),
			Animate:    animations.NewProps().WithOpacity(1),
			Exit:       animations.NewProps().WithOpacity(0).WithScale(.6),
			Transition: animations.TweenTransition(.35, animations.EaseOut),
		})
	}
	shown := fluidui.NewProperty(true)
	leaving := (&fluidui.MotionSpec{
		Initial:    animations.NewProps().WithOpacity(0).WithX(-60),
		Animate:    animations.NewProps().WithOpacity(1),
		Transition: animations.SpringTransition(animations.SpringGentle()),
	}).ExitPreset("fadeOutDown", fluidui.AnimationPresetOptions{Duration: .4})
	hovering := &fluidui.MotionSpec{
		Animate:    animations.NewProps().WithScale(1),
		WhileHover: animations.NewProps().WithScale(1.08),
		WhileTap:   animations.NewProps().WithScale(.94),
		Transition: animations.TweenTransition(.14, animations.EaseOut),
	}
	return page("presence", "Enter and exit", "Motion changes what is painted. Layout and input stay where they are until it ends.",
		fluidui.FlexRow("chips", chip(1), chip(2), chip(3)).Gap(8).Height(fluidui.Px(104)).
			WithLayoutGroup(fluidui.Transition{Duration: .25, Easing: fluidui.EaseInOut}),
		row("chip-buttons",
			fluidui.Button("chip-add", "Add").OnClick(func() {
				chips++
				t.show(t.screen.AddChildTree("chips", chip(chips)))
			}),
			fluidui.Button("chip-remove", "Remove").Variant(fluidui.Outline).OnClick(func() {
				if chips > 0 {
					t.show(t.screen.RemoveAnimated(fmt.Sprintf("chip-%d", chips)))
					chips--
				}
			}),
		),
		fluidui.FlexRow("presence-tiles",
			tile("bound-tile", "BindVisible", indigo).WithMotion(leaving).BindVisible(shown),
			tile("hover-tile", "Hover or press", rose).WithMotion(hovering),
		).Gap(12).Height(fluidui.Px(104)),
		fluidui.Button("bound-toggle", "Toggle").Variant(fluidui.Outline).OnClick(func() { shown.Set(!shown.Get()) }),
	)
}

// waveShader is a custom transition in Kage, Ebitengine's shading language: a wavy edge
// that crosses the component. Kage compiles to Metal, HLSL or GLSL for each platform.
const waveShader = `func Transition(uv vec2, progress float, params vec4, color vec4) vec4 {
	edge := uv.x + sin(uv.y*12.0)*params.x
	return color * (1.0 - smoothstep(progress-0.08, progress+0.08, edge))
}`

// transitions runs effects on the pixels of a component, which keeps its place in the
// layout and goes inert while it is out.
func (t *tour) transitions() fluidui.Element {
	timing := fluidui.Transition{Duration: .7, Easing: fluidui.EaseInOut}
	shown := fluidui.NewProperty(true)
	buttons := row("effect-buttons")
	effect := func(id, label string, spec fluidui.ComponentTransitionSpec) {
		spec.Timing = timing
		buttons = buttons.WithChildren(fluidui.Button(id, label).Variant(fluidui.Outline).OnClick(func() {
			t.show(t.screen.ConfigureComponentTransition("effect-tile", spec))
			shown.Set(!shown.Get())
		}))
	}
	for _, e := range []fluidui.TransitionEffect{fluidui.TransitionFade, fluidui.TransitionSlide, fluidui.TransitionScale, fluidui.TransitionBlur, fluidui.TransitionWipe,
		fluidui.TransitionIris, fluidui.TransitionDissolve, fluidui.TransitionPixelate, fluidui.TransitionRipple} {
		effect("effect-"+string(e), string(e), fluidui.ComponentTransitionSpec{Effect: e})
	}
	effect("effect-shader", "own shader", fluidui.ComponentTransitionSpec{Effect: fluidui.TransitionCustom,
		Shader: &fluidui.TransitionShader{Name: "Wave", Source: waveShader, Parameters: [4]float32{.06}}})
	return page("transitions", "Transitions", "Press an effect to hide the tile with it, and again to bring it back.",
		tile("effect-tile", "Component transition", teal).WithWidth(fluidui.Px(420)).WithHeight(fluidui.Px(200)).
			WithComponentTransition(fluidui.ComponentTransitionSpec{Effect: fluidui.TransitionFade, Timing: timing}).BindVisible(shown),
		buttons,
	)
}

// morphs changes the look of a component by name, and moves a control to another parent.
// The field keeps what is typed in it through both.
func (t *tour) morphs() fluidui.Element {
	look := fluidui.NewProperty("small")
	moved := false
	panel := func(id string, children ...fluidui.Element) fluidui.Element {
		return fluidui.FlexColumn(id, children...).Width(fluidui.Px(240)).Height(fluidui.Px(120)).Padding(12).Gap(8).
			WithSurface(fluidui.SurfaceStyle{Radius: 10, BorderWidth: 1, Border: fluidui.Paint{Color: color.NRGBA{R: 128, G: 128, B: 140, A: 90}}})
	}
	return page("morphs", "Morphing", "Size, radius, colour, shadow and opacity all move together.",
		fluidui.FlexRow("morph-stage",
			tile("morph-tile", "Morph me", indigo).WithMorphStates(fluidui.MorphStates{
				Initial: "small",
				Timing:  fluidui.Transition{Duration: .5, Easing: fluidui.EaseInOut},
				States: map[string]func(*fluidui.ComponentMorph){
					"small": nil,
					"large": func(m *fluidui.ComponentMorph) {
						tile := m.Part("morph-tile")
						tile.Flex.Width, tile.Flex.Height = fluidui.Px(400), fluidui.Px(150)
						tile.Surface.Radius = 48
						tile.Surface.Fill = fluidui.Paint{Color: rose}
						tile.Surface.Shadows = fluidui.Elevation(3)
					},
				},
			}).BindMorphState(look),
		).Height(fluidui.Px(160)),
		fluidui.Button("morph-toggle", "Change state").Variant(fluidui.Outline).OnClick(func() {
			if look.Get() == "small" {
				look.Set("large")
			} else {
				look.Set("small")
			}
		}),
		fluidui.FlexRow("shared-root",
			panel("shared-left", fluidui.Input("shared-field").Placeholder("Type, then move me")),
			panel("shared-right", fluidui.Text("shared-title", "Inspector").Muted()),
		).Gap(12),
		fluidui.Button("shared-move", "Move across").Variant(fluidui.Outline).OnClick(func() {
			target, err := t.screen.CaptureComponentMorph("shared-root")
			if err != nil {
				t.show(err)
				return
			}
			moved = !moved
			target.Part("shared-field").Parent = map[bool]string{true: "shared-right", false: "shared-left"}[moved]
			t.show(t.screen.MorphComponent("shared-root", target, fluidui.Transition{Duration: .6, Easing: fluidui.EaseInOut}))
		}),
	)
}

// structure changes which controls exist: two sliders become one and back, and Transfer
// says what happens to their values, because only the application knows.
func (t *tour) structure() fluidui.Element {
	timing := fluidui.Transition{Duration: .5, Easing: fluidui.EaseInOut}
	split := func(left, right float64) fluidui.Element {
		return fluidui.FlexColumn("channels",
			fluidui.Slider("left").Position(left).Fluid(),
			fluidui.Slider("right").Position(right).Fluid(),
		).Gap(12).Width(fluidui.Px(360))
	}
	join := fluidui.MorphLink{
		From: []string{"left", "right"}, To: []string{"master"},
		Transfer: func(from, to []fluidui.MorphValue) error {
			to[0].Value = (from[0].Value + from[1].Value) / 2
			return nil
		},
	}
	part := fluidui.MorphLink{
		From: []string{"master"}, To: []string{"left", "right"},
		Transfer: func(from, to []fluidui.MorphValue) error {
			to[0].Value, to[1].Value = from[0].Value-20, from[0].Value+20
			return nil
		},
	}
	return page("structure", "Structural morph", "Two sliders combine into one, and split again.",
		split(20, 80),
		row("structure-buttons",
			fluidui.Button("structure-join", "Combine").OnClick(func() {
				t.show(t.screen.MorphStructure("channels", fluidui.StructuralMorph{
					Tree:  fluidui.FlexColumn("channels", fluidui.Slider("master").Fluid()).Width(fluidui.Px(360)),
					Links: []fluidui.MorphLink{join},
				}, timing))
			}),
			fluidui.Button("structure-split", "Split").Variant(fluidui.Outline).OnClick(func() {
				t.show(t.screen.MorphStructure("channels", fluidui.StructuralMorph{Tree: split(0, 0), Links: []fluidui.MorphLink{part}}, timing))
			}),
		),
	)
}

// words moves text a character at a time, wipes a panel in, and animates a filter.
func (t *tour) words() fluidui.Element {
	wipe := func(progress float64) animations.Props {
		return animations.NewProps().WithWipe(animations.Wipe{Shape: animations.WipeCircle, OriginX: .5, OriginY: .5, Progress: progress})
	}
	return page("words", "Text, wipes and filters", "Each is a MotionSpec, so ReplayMotion plays it again.",
		fluidui.Text("flying-text", "Motion, natively.").FontSize(40).Weight(700).WithMotion(&fluidui.MotionSpec{
			Animate: animations.NewProps(),
			Text: &fluidui.TextMotion{
				Split:      animations.SplitGraphemes,
				From:       animations.NewProps().WithOpacity(0).WithY(30).WithRotate(-8),
				To:         animations.NewProps(),
				Transition: animations.TweenTransition(.5, animations.EaseOut),
				Stagger:    .04,
			},
		}),
		fluidui.FlexRow("effect-row",
			tile("wipe-tile", "Wipe", indigo).WithMotion(&fluidui.MotionSpec{
				Initial: wipe(0), Animate: wipe(1), Transition: animations.TweenTransition(.7, animations.EaseInOut),
			}),
			tile("filter-tile", "Filter", rose).WithMotion(&fluidui.MotionSpec{
				Initial:    animations.NewProps().WithBlur(10).WithSaturation(0),
				Animate:    animations.NewProps().WithBlur(0).WithSaturation(1),
				Transition: animations.TweenTransition(.9, animations.EaseOut),
			}),
		).Gap(12),
		fluidui.Button("words-replay", "Replay").OnClick(func() {
			for _, id := range []string{"flying-text", "wipe-tile", "filter-tile"} {
				t.show(t.screen.ReplayMotion(id))
			}
		}),
	)
}

// particles draws a field of particles on the GPU from a clock, with a pane of glass over it.
func (t *tour) particles() fluidui.Element {
	var now float64
	shape := fluidui.NewProperty("helix")
	field := fluidui.NewCustom("field", func(r *fluidui.Renderer, b fluidui.Rect) {
		r.MotionField(b, fluidui.MotionField{Shape: shape.Get(), Count: 1800, Time: now, Trails: true, Grid: true})
	}).WithFlex(fluidui.FlexStyle{Position: fluidui.Absolute, Left: fluidui.Px(0), Top: fluidui.Px(0), Right: fluidui.Px(0), Bottom: fluidui.Px(0)}).
		OnFrame(func(seconds float64) bool {
			now = seconds
			return true
		})
	buttons := row("shape-buttons")
	for _, name := range []string{"helix", "orbit", "wave", "wails"} {
		buttons = buttons.WithChildren(fluidui.Button("shape-"+name, name).Variant(fluidui.Outline).OnClick(func() { shape.Set(name) }))
	}
	return page("particles", "Particles and glass", "The field paints from a clock, so reduced motion holds it still.",
		fluidui.FlexRow("field-stage",
			field,
			fluidui.FlexColumn("glass-pane",
				fluidui.Text("glass-title", "Liquid glass").FontSize(20).Weight(700).Color(white),
				fluidui.Text("glass-text", "It refracts what is behind it.").Color(white),
			).Width(fluidui.Px(260)).Height(fluidui.Px(120)).Padding(18).Gap(6).WithGlass(fluidui.GlassOptions{Radius: 22}),
		).Height(fluidui.Px(330)).Padding(32).Grow(1),
		buttons,
	)
}

func (t *tour) content() fluidui.Element {
	nav := fluidui.NewNav("presets")
	return fluidui.FlexRow("root",
		fluidui.NewSidebar("rail", fluidui.SidebarOptions{
			Width:  190,
			Active: "presets",
			Items: []fluidui.SidebarItem{
				{Value: "presets", Text: "Presets"},
				{Value: "presence", Text: "Enter and exit"},
				{Value: "transitions", Text: "Transitions"},
				{Value: "morphs", Text: "Morphing"},
				{Value: "structure", Text: "Structural morph"},
				{Value: "words", Text: "Text and wipes"},
				{Value: "particles", Text: "Particles and glass"},
			},
			OnNavigate: func(page string) { nav.Set(page) },
			Footer: []fluidui.Element{
				fluidui.FlexRow("reduced-row",
					fluidui.Switch("reduced").OnChange(func(on bool) { t.screen.ReducedMotion = on }),
					fluidui.Text("reduced-label", "Reduce motion").Muted(),
				).Gap(8),
			},
		}).NoShrink(),
		fluidui.FlexColumn("main",
			fluidui.Pages("pages", nav).
				Page("presets", t.presets()).
				Page("presence", t.presence()).
				Page("transitions", t.transitions()).
				Page("morphs", t.morphs()).
				Page("structure", t.structure()).
				Page("words", t.words()).
				Page("particles", t.particles()).Grow(1),
			fluidui.Text("status", "").BindText(&t.status).Muted(),
		).Grow(1).Gap(8).Padding(20),
	)
}

func main() {
	t := &tour{}
	app := application.New(application.Options{
		Name: "fluidui-motion",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidWindow(application.FluidWindowOptions{
		Title: "fluidui-motion", Width: 980, Height: 640,
		Content: window.Content(t.content,
			window.WithView(func(v *window.View) { t.screen = v.UI })),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
