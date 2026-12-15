package fluiduidemo

import (
	"fmt"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func (d *Demo) structuralControls() fluidui.Element {
	sample, register := StructuralMorphSample(d.UI, d.status)
	d.structuralInit = register
	return section("structural-controls", "Controls that combine", "Two channels become one master; splitting restores the individual values.", 720, 390, sample)
}

// StructuralMorphSample replaces real controls; the individual controls cease
// to exist while combined. The title is retained, including its editing history.
// Mount the element, then call the returned registration function.
func StructuralMorphSample(app *fluidui.UI, status func(string)) (fluidui.Element, func() error) {
	s := &structuralControlsDemo{app: app, status: status, levels: [2]float64{35, 75}, enabled: [2]bool{true, false}}
	actions := fluidui.FlexRow("structure-actions",
		fluidui.Button("structure-combine", "Combine channels").OnClick(func() { s.change(true) }),
		fluidui.Button("structure-split", "Split channels").Variant(fluidui.Outline).OnClick(func() { s.change(false) }),
	).Gap(8)
	return fluidui.FlexColumn("structure-sample", s.tree(false), actions,
			fluidui.Text("structure-hint", "Adjust both channels together. Select Channel controls in the inspector to save A/B states.").FontSize(12).Muted().Truncate().WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(18), NoShrink: true}),
		).Gap(14).MinWidth(fluidui.Px(0)), func() error {
			return app.RegisterStructuralStates("structure-scene", fluidui.StructuralStates{
				Initial: "channels",
				Build: map[string]func(string) (fluidui.StructuralMorph, error){
					"channels": func(string) (fluidui.StructuralMorph, error) { return s.target(false), nil },
					"master":   func(string) (fluidui.StructuralMorph, error) { return s.target(true), nil },
				},
				OnChange: func(name string) {
					s.grouped = name == "master"
					if s.grouped {
						w, _ := app.Lookup("structure-master")
						s.master = w.Value
					}
				},
			})
		}
}

type structuralControlsDemo struct {
	app     *fluidui.UI
	status  func(string)
	grouped bool
	levels  [2]float64
	enabled [2]bool
	master  float64
}

func (s *structuralControlsDemo) tree(grouped bool) fluidui.Element {
	title := fluidui.NewInput("structure-name", fluidui.InputProps{Value: "Studio mix"}).Height(fluidui.Px(32))
	titleLabel := "Mix name"
	title.Widget.Accessibility = &fluidui.AccessibilityOptions{Label: &titleLabel}
	var content fluidui.Element
	if grouped {
		master := fluidui.NewDial("structure-master", fluidui.SliderProps{Value: s.master, OnChange: func(value float64) {
			delta := value - s.master
			for i := range s.levels {
				s.levels[i] = max(0, min(100, s.levels[i]+delta))
			}
			s.master = value
		}}).Width(fluidui.Px(76)).Height(fluidui.Px(76))
		masterLabel := "Master level"
		master.Widget.Accessibility = &fluidui.AccessibilityOptions{Label: &masterLabel}
		enabled := fluidui.NewCheckbox("structure-enabled", fluidui.CheckboxProps{Checked: s.enabled[0] && s.enabled[1], OnChange: func(on bool) {
			s.enabled = [2]bool{on, on}
			if w, ok := s.app.Lookup("structure-enabled"); ok {
				w.Indeterminate = false
			}
		}})
		enabled.Widget.Indeterminate = s.enabled[0] != s.enabled[1]
		enabledLabel := "Enable both channels"
		enabled.Widget.Accessibility = &fluidui.AccessibilityOptions{Label: &enabledLabel}
		content = fluidui.FlexRow("structure-master-panel", master,
			fluidui.FlexColumn("structure-master-text", fluidui.NewText("structure-master-title", "Master channel", fluidui.TextProps{Truncate: true}), fluidui.Text("structure-master-description", "Adjust both levels together").FontSize(12).Muted().Truncate().WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(18), NoShrink: true}), fluidui.FlexRow("structure-enabled-row", enabled, fluidui.NewText("structure-enabled-label", "Channels enabled", fluidui.TextProps{Truncate: true}).For("structure-enabled")).Gap(8).Align(fluidui.AlignCenter)).Gap(10),
		).Gap(22).Align(fluidui.AlignCenter).Padding(18).Height(fluidui.Px(124)).Width(fluidui.Percent(100))
	} else {
		var channels []fluidui.Element
		for i, label := range []string{"Left channel", "Right channel"} {
			id := fmt.Sprintf("structure-channel-%d", i)
			level := fluidui.NewSlider(id+"-level", fluidui.SliderProps{Value: s.levels[i], OnChange: func(value float64) { s.levels[i] = value }}).Height(fluidui.Px(28))
			levelLabel := label + " level"
			level.Widget.Accessibility = &fluidui.AccessibilityOptions{Label: &levelLabel}
			on := fluidui.NewSwitch(id+"-enabled", fluidui.SwitchProps{Checked: s.enabled[i], OnChange: func(value bool) { s.enabled[i] = value }})
			enableLabel := "Enable " + label
			on.Widget.Accessibility = &fluidui.AccessibilityOptions{Label: &enableLabel}
			channels = append(channels, fluidui.FlexColumn(id,
				fluidui.FlexRow(id+"-heading", fluidui.NewText(id+"-title", label, fluidui.TextProps{Truncate: true}).Grow(1), on).Align(fluidui.AlignCenter).Gap(8), level,
			).Gap(16).Padding(18).Height(fluidui.Px(124)).Grow(1).Basis(fluidui.Px(0)).MinWidth(fluidui.Px(0)))
		}
		content = fluidui.FlexRow("structure-individual", channels...).Gap(20).Width(fluidui.Percent(100))
	}
	root := fluidui.FlexColumn("structure-scene", title, content).Gap(14).Height(fluidui.Px(170)).Width(fluidui.Percent(100))
	label := "Channel controls"
	root.Widget.Accessibility = &fluidui.AccessibilityOptions{Label: &label}
	return root
}

func (s *structuralControlsDemo) target(combine bool) fluidui.StructuralMorph {
	target := fluidui.StructuralMorph{Tree: s.tree(combine), Retain: []string{"structure-name"}}
	levels := []string{"structure-channel-0-level", "structure-channel-1-level"}
	switches := []string{"structure-channel-0-enabled", "structure-channel-1-enabled"}
	if combine {
		target.Links = []fluidui.MorphLink{
			{From: levels, To: []string{"structure-master"}, Transfer: func(source, destination []fluidui.MorphValue) error {
				destination[0].Value = (source[0].Value + source[1].Value) / 2
				return nil
			}},
			{From: switches, To: []string{"structure-enabled"}, Transfer: func(source, destination []fluidui.MorphValue) error {
				destination[0].Checked = source[0].Checked && source[1].Checked
				destination[0].Indeterminate = source[0].Checked != source[1].Checked
				return nil
			}},
		}
	} else {
		target.Links = []fluidui.MorphLink{
			{From: []string{"structure-master"}, To: levels, Transfer: func(_, destination []fluidui.MorphValue) error {
				for i := range destination {
					destination[i].Value = s.levels[i]
				}
				return nil
			}},
			{From: []string{"structure-enabled"}, To: switches, Transfer: func(_, destination []fluidui.MorphValue) error {
				for i := range destination {
					destination[i].Checked = s.enabled[i]
				}
				return nil
			}},
		}
	}
	return target
}

func (s *structuralControlsDemo) change(combine bool) {
	name := "channels"
	if combine {
		name = "master"
	}
	if err := s.app.MorphStructuralState("structure-scene", name, fluidui.Transition{Duration: .32, Easing: fluidui.EaseInOut}); err != nil && s.status != nil {
		s.status(err.Error())
	}
}
