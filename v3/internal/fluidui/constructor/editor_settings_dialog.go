package constructor

import (
	"fmt"
	"strconv"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// The Settings dialog: how Constructor looks and what its editor and debugger show,
// for every project. Each change applies at once and is kept.
const (
	settingsDialog = "editor:settings"
	settingsBody   = "editor:settings:body"
	settingsFooter = "editor:settings:footer"
	settingsWidth  = 520.
	settingsRowH   = 34.
)

type settingRow struct {
	id, label string
	options   []fluidui.SelectOption // a choice; none is a switch
	fonts     bool                   // a font, whose options are the fonts found
	lights    bool                   // the lights, a button each that opens the light panel
	value     func(Settings) string
	on        func(Settings) bool
	set       func(*Settings, string)
	turn      func(*Settings, bool)
}

func settingRows() []struct {
	title string
	rows  []settingRow
} {
	return []struct {
		title string
		rows  []settingRow
	}{
		{"Appearance", []settingRow{
			{id: "look", label: "Look", options: []fluidui.SelectOption{{Value: lookDigitalWales, Label: "Digital Wales"}, {Value: lookClassic, Label: "Classic"}},
				value: func(s Settings) string { return s.Look }, set: func(s *Settings, v string) { s.Look = v }},
			{id: "appearance", label: "Light or dark", options: []fluidui.SelectOption{{Value: "system", Label: "As the desktop is"}, {Value: "light", Label: "Light"}, {Value: "dark", Label: "Dark"}},
				value: func(s Settings) string { return s.Appearance }, set: func(s *Settings, v string) { s.Appearance = v }},
			{id: "gradients", label: "Brand gradients on highlights", on: func(s Settings) bool { return s.Gradients }, turn: func(s *Settings, on bool) { s.Gradients = on }},
			{id: "lights", label: "Lights", lights: true},
			{id: "text", label: "Text size", options: []fluidui.SelectOption{{Value: "0.9", Label: "Smaller"}, {Value: "1", Label: "As it comes"}, {Value: "1.15", Label: "Larger"}, {Value: "1.3", Label: "Largest"}},
				value: func(s Settings) string { return strconv.FormatFloat(s.TextScale, 'g', -1, 64) },
				set:   func(s *Settings, v string) { s.TextScale, _ = strconv.ParseFloat(v, 64) }},
			{id: "uifont", label: "Interface font, from next start", fonts: true,
				value: func(s Settings) string { return s.InterfaceFont }, set: func(s *Settings, v string) { s.InterfaceFont = v }},
			{id: "motion", label: "Reduce motion", on: func(s Settings) bool { return s.ReduceMotion }, turn: func(s *Settings, on bool) { s.ReduceMotion = on }},
			{id: "tutorials", label: "Tutorials on the Start screen", on: func(s Settings) bool { return !s.HideTutorials }, turn: func(s *Settings, on bool) { s.HideTutorials = !on }},
		}},
		{"Code editor", []settingRow{
			{id: "codefont", label: "Font, from next start", fonts: true,
				value: func(s Settings) string { return s.CodeFont }, set: func(s *Settings, v string) { s.CodeFont = v }},
			{id: "font", label: "Font size", options: fontSizeOptions(),
				value: func(s Settings) string { return strconv.FormatFloat(s.EditorFontSize, 'g', -1, 64) },
				set:   func(s *Settings, v string) { s.EditorFontSize, _ = strconv.ParseFloat(v, 64) }},
			{id: "inline", label: "Values beside the code while paused", on: func(s Settings) bool { return s.InlineValues }, turn: func(s *Settings, on bool) { s.InlineValues = on }},
			{id: "hover", label: "Values under the pointer while paused", on: func(s Settings) bool { return s.HoverValues }, turn: func(s *Settings, on bool) { s.HoverValues = on }},
		}},
		{"Debugger", []settingRow{
			{id: "panics", label: "Pause on panics", on: func(s Settings) bool { return s.PauseOnPanics }, turn: func(s *Settings, on bool) { s.PauseOnPanics = on }},
			{id: "runtime", label: "Show the runtime's goroutines", on: func(s Settings) bool { return s.RuntimeGoroutines }, turn: func(s *Settings, on bool) { s.RuntimeGoroutines = on }},
		}},
	}
}

func fontSizeOptions() []fluidui.SelectOption {
	options := []fluidui.SelectOption{{Value: "0", Label: "As it comes"}}
	for _, size := range []int{11, 12, 13, 14, 15, 16, 18, 20} {
		options = append(options, fluidui.SelectOption{Value: strconv.Itoa(size), Label: fmt.Sprintf("%d pt", size)})
	}
	return options
}

func settingID(id string) string { return settingsDialog + ":" + id }

func (e *Editor) mountSettingsDialog() error {
	height := 0.
	for _, section := range settingRows() {
		height += 34 + float64(len(section.rows))*(settingsRowH+6)
	}
	widgets := []*fluidui.Widget{
		{ID: settingsDialog, Kind: fluidui.DialogKind, Text: "Settings", Dialog: &fluidui.DialogOptions{ContentID: settingsBody, FooterID: settingsFooter, StayOpen: true}},
		{ID: settingsBody, Parent: settingsDialog, Kind: fluidui.FlexKind, Bounds: fluidui.Rect{W: settingsWidth, H: height}, Flex: &fluidui.FlexStyle{Direction: fluidui.Column, Width: fluidui.Px(settingsWidth), Gap: 6}},
		{ID: settingsFooter, Parent: settingsDialog, Kind: fluidui.FlexKind, Bounds: fluidui.Rect{W: settingsWidth, H: 38}, Flex: &fluidui.FlexStyle{Direction: fluidui.Row, Gap: 8}},
	}
	for s, section := range settingRows() {
		top := fluidui.Edges{Top: 10}
		if s == 0 {
			top.Top = 0
		}
		widgets = append(widgets, &fluidui.Widget{ID: settingID("section:" + section.title), Parent: settingsBody, Kind: fluidui.TextKind, Text: section.title, Size: 12, Weight: 600, Tone: fluidui.ToneMuted, Flex: &fluidui.FlexStyle{Height: fluidui.Px(22), Margin: top, NoShrink: true}})
		for _, row := range section.rows {
			row := row
			if row.fonts {
				row.options = e.fontRowOptions(row.id)
			}
			line := &fluidui.Widget{ID: settingID(row.id + ":row"), Parent: settingsBody, Kind: fluidui.FlexKind, Flex: &fluidui.FlexStyle{Direction: fluidui.Row, AlignItems: fluidui.AlignCenter, Gap: 12, Height: fluidui.Px(settingsRowH), Width: fluidui.Percent(100), NoShrink: true}}
			label := &fluidui.Widget{ID: settingID(row.id + ":label"), Parent: line.ID, Kind: fluidui.LabelKind, Text: row.label, Size: 13, Flex: &fluidui.FlexStyle{Grow: 1, MinWidth: fluidui.Px(0)}}
			var control *fluidui.Widget
			if row.lights {
				control = &fluidui.Widget{ID: settingID(row.id), Parent: line.ID, Kind: fluidui.FlexKind, Flex: &fluidui.FlexStyle{Direction: fluidui.Row, Gap: 8, Width: fluidui.Px(200), Height: fluidui.Px(32), NoShrink: true}}
				widgets = append(widgets, line, &fluidui.Widget{ID: settingID(row.id + ":label"), Parent: line.ID, Kind: fluidui.LabelKind, Text: row.label, Size: 13, Flex: &fluidui.FlexStyle{Grow: 1, MinWidth: fluidui.Px(0)}}, control)
				src := e.chromeLights()
				for i := range fluidui.MaxLights {
					chip := e.lightChip(src, settingID(fmt.Sprintf("lights:%d", i)), control.ID, i, func() viewdoc.LightSettings {
						if i < len(e.settings.Lights) {
							return e.settings.Lights[i]
						}
						return viewdoc.LightSettings{}
					})
					chip.Flex = &fluidui.FlexStyle{Width: fluidui.Px(32), Height: fluidui.Px(32), NoShrink: true}
					widgets = append(widgets, chip)
				}
				add := e.lightAdd(src, settingID("lights:add"), control.ID)
				add.Flex = &fluidui.FlexStyle{Width: fluidui.Px(32), Height: fluidui.Px(32), NoShrink: true}
				widgets = append(widgets, add)
				continue
			}
			if row.options != nil || row.fonts {
				control = &fluidui.Widget{ID: settingID(row.id), Parent: line.ID, Kind: fluidui.SelectKind, Options: row.options, Size: 13, Flex: &fluidui.FlexStyle{Width: fluidui.Px(200), Height: fluidui.Px(32), NoShrink: true}, OnEvent: func(ev fluidui.Event) {
					if ev.Type == fluidui.Change {
						value := fmt.Sprint(ev.Value)
						e.changeSettings(func(s *Settings) { row.set(s, value) })
						if row.fonts {
							e.Status = "The font changes when Constructor opens again"
						}
					}
				}}
			} else {
				control = &fluidui.Widget{ID: settingID(row.id), Parent: line.ID, Kind: fluidui.SwitchKind, Flex: &fluidui.FlexStyle{NoShrink: true}, OnEvent: func(ev fluidui.Event) {
					if on, ok := ev.Value.(bool); ok && ev.Type == fluidui.Change {
						e.changeSettings(func(s *Settings) { row.turn(s, on) })
					}
				}}
			}
			label = fluidui.Element{Widget: label}.For(control.ID).Widget
			widgets = append(widgets, line, label, control)
		}
	}
	widgets = append(widgets,
		&fluidui.Widget{ID: settingID("reset"), Parent: settingsFooter, Kind: fluidui.ButtonKind, Text: "Back to how it comes", Variant: fluidui.Outline, Bounds: fluidui.Rect{W: 180, H: 34}, OnEvent: func(ev fluidui.Event) {
			if ev.Type == fluidui.Click {
				e.ApplySettings(DefaultSettings())
				e.saveSettings()
				e.syncSettingsDialog()
			}
		}},
		&fluidui.Widget{ID: settingID("done"), Parent: settingsFooter, Kind: fluidui.ButtonKind, Text: "Done", Bounds: fluidui.Rect{W: 104, H: 34}, OnEvent: func(ev fluidui.Event) {
			if ev.Type == fluidui.Click {
				e.report(e.UI.CloseOverlay(settingsDialog))
			}
		}},
	)
	for _, w := range widgets {
		if err := e.add(w); err != nil {
			return err
		}
	}
	return nil
}

// showSettings opens the dialog on the settings as they are.
func (e *Editor) showSettings() {
	e.syncSettingsDialog()
	e.report(e.UI.OpenOverlay(settingsDialog))
}

func (e *Editor) syncSettingsDialog() {
	for _, section := range settingRows() {
		for _, row := range section.rows {
			w := e.widgets[settingID(row.id)]
			if w == nil {
				continue
			}
			if row.lights {
				continue
			}
			if row.fonts {
				w.Options = e.fontRowOptions(row.id)
			}
			if row.options != nil || row.fonts {
				w.Choice = row.value(e.settings)
			} else {
				w.Checked = row.on(e.settings)
			}
		}
	}
	for i := range fluidui.MaxLights {
		if w := e.widgets[settingID(fmt.Sprintf("lights:%d", i))]; w != nil {
			w.Hidden = i >= len(e.settings.Lights)
		}
	}
	if w := e.widgets[settingID("lights:add")]; w != nil {
		w.Hidden = len(e.settings.Lights) >= fluidui.MaxLights
	}
	e.syncLightPop("chrome")
	if w := e.widgets[settingID("gradients")]; w != nil {
		w.Disabled = e.settings.Look != lookDigitalWales
	}
}

// fontRowOptions are the fonts a font row offers.
func (e *Editor) fontRowOptions(id string) []fluidui.SelectOption {
	interfaceFonts, codeFonts := installedFonts()
	if id == "codefont" {
		return fontOptions(codeFonts, e.settings.CodeFont)
	}
	return fontOptions(interfaceFonts, e.settings.InterfaceFont)
}
