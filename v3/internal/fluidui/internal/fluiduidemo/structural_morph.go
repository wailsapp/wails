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
	actions := fluidui.FlexRow(
		fluidui.Button("Combine channels").ID("structure-combine").OnClick(func() { s.change(true) }),
		fluidui.Button("Split channels").ID("structure-split").Variant(fluidui.Outline).OnClick(func() { s.change(false) }),
	).ID("structure-actions").Gap(8)
	return fluidui.FlexColumn(s.tree(false), actions,
			fluidui.Text("Adjust both channels together. Select Channel controls in the inspector to save A/B states.").ID("structure-hint").FontSize(12).Muted().Truncate().WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(18), NoShrink: true}),
		).ID("structure-sample").Gap(14).MinWidth(fluidui.Px(0)), func() error {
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
	title := fluidui.NewInput(fluidui.InputProps{Value: "Studio mix"}).ID("structure-name").Height(fluidui.Px(32))
	titleLabel := "Mix name"
	title.Widget.Accessibility = &fluidui.AccessibilityOptions{Label: &titleLabel}
	var content fluidui.Element
	if grouped {
		master := fluidui.NewDial(fluidui.SliderProps{Value: s.master, OnChange: func(value float64) {
			delta := value - s.master
			for i := range s.levels {
				s.levels[i] = max(0, min(100, s.levels[i]+delta))
			}
			s.master = value
		}}).ID("structure-master").Width(fluidui.Px(76)).Height(fluidui.Px(76))
		masterLabel := "Master level"
		master.Widget.Accessibility = &fluidui.AccessibilityOptions{Label: &masterLabel}
		enabled := fluidui.NewCheckbox(fluidui.CheckboxProps{Checked: s.enabled[0] && s.enabled[1], OnChange: func(on bool) {
			s.enabled = [2]bool{on, on}
			if w, ok := s.app.Lookup("structure-enabled"); ok {
				w.Indeterminate = false
			}
		}}).ID("structure-enabled")
		enabled.Widget.Indeterminate = s.enabled[0] != s.enabled[1]
		enabledLabel := "Enable both channels"
		enabled.Widget.Accessibility = &fluidui.AccessibilityOptions{Label: &enabledLabel}
		content = fluidui.FlexRow(master,
			fluidui.FlexColumn(fluidui.NewText("Master channel", fluidui.TextProps{Truncate: true}).ID("structure-master-title"), fluidui.Text("Adjust both levels together").ID("structure-master-description").FontSize(12).Muted().Truncate().WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(18), NoShrink: true}), fluidui.FlexRow(enabled, fluidui.NewText("Channels enabled", fluidui.TextProps{Truncate: true}).ID("structure-enabled-label").For("structure-enabled")).ID("structure-enabled-row").Gap(8).Align(fluidui.AlignCenter)).ID("structure-master-text").Gap(10),
		).ID("structure-master-panel").Gap(22).Align(fluidui.AlignCenter).Padding(18).Height(fluidui.Px(124)).Width(fluidui.Percent(100))
	} else {
		var channels []fluidui.Element
		for i, label := range []string{"Left channel", "Right channel"} {
			id := fmt.Sprintf("structure-channel-%d", i)
			level := fluidui.NewSlider(fluidui.SliderProps{Value: s.levels[i], OnChange: func(value float64) { s.levels[i] = value }}).ID(id + "-level").Height(fluidui.Px(28))
			levelLabel := label + " level"
			level.Widget.Accessibility = &fluidui.AccessibilityOptions{Label: &levelLabel}
			on := fluidui.NewSwitch(fluidui.SwitchProps{Checked: s.enabled[i], OnChange: func(value bool) { s.enabled[i] = value }}).ID(id + "-enabled")
			enableLabel := "Enable " + label
			on.Widget.Accessibility = &fluidui.AccessibilityOptions{Label: &enableLabel}
			channels = append(channels, fluidui.FlexColumn(
				fluidui.FlexRow(fluidui.NewText(label, fluidui.TextProps{Truncate: true}).ID(id+"-title").Grow(1), on).ID(id+"-heading").Align(fluidui.AlignCenter).Gap(8), level,
			).ID(id).Gap(16).Padding(18).Height(fluidui.Px(124)).Grow(1).Basis(fluidui.Px(0)).MinWidth(fluidui.Px(0)))
		}
		content = fluidui.FlexRow(channels...).ID("structure-individual").Gap(20).Width(fluidui.Percent(100))
	}
	root := fluidui.FlexColumn(title, content).ID("structure-scene").Gap(14).Height(fluidui.Px(170)).Width(fluidui.Percent(100))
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
