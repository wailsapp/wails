package gallery

import . "github.com/wailsapp/wails/v3/pkg/fluidui"

// Gallery supplies an executable collection of controls and callback wiring.
func Gallery(theme Theme) (*UI, func(*Renderer)) {
	app := NewUI()
	add := func(w *Widget) {
		if err := app.Add(w); err != nil {
			panic(err)
		}
	}
	variants := []Variant{Default, Secondary, Outline, Destructive, Ghost, Link}
	for i, v := range variants {
		add(&Widget{ID: string(v), Kind: ButtonKind, Bounds: Rect{32 + float64(i)*120, 80, 108, 36}, Text: string(v), Variant: v})
	}
	add(&Widget{ID: "checkbox", Kind: CheckboxKind, Bounds: Rect{32, 174, 16, 16}})
	add(&Widget{ID: "checked", Kind: CheckboxKind, Bounds: Rect{200, 174, 16, 16}, Checked: true})
	add(&Widget{ID: "switch", Kind: SwitchKind, Bounds: Rect{400, 173, 32, 18.390625}})
	add(&Widget{ID: "switch-on", Kind: SwitchKind, Bounds: Rect{568, 173, 32, 18.390625}, Checked: true})
	add(&Widget{ID: "name", Kind: InputKind, Bounds: Rect{32, 248, 340, 36}, Placeholder: "Your name"})
	add(&Widget{ID: "email", Kind: InputKind, Bounds: Rect{400, 248, 340, 36}, Text: "hello@example.com"})
	add(&Widget{ID: "volume", Kind: SliderKind, Bounds: Rect{32, 340, 340, 20}, Value: 40, Min: 0, Max: 100, Step: 1})
	add(&Widget{ID: "toggle", Kind: ToggleKind, Bounds: Rect{400, 332, 108, 36}, Text: "Toggle", Variant: Outline})
	add(&Widget{ID: "disabled", Kind: ButtonKind, Bounds: Rect{536, 332, 108, 36}, Text: "Disabled", Disabled: true})
	status := "Click a control or use Tab, Space and arrow keys."
	app.OnEvent = func(e Event) {
		if e.Type == Click || e.Type == Change || e.Type == Commit {
			status = eventText(e)
		}
	}
	paint := func(r *Renderer) {
		r.Text(Rect{32, 24, 708, 28}, "Australis · Go + Ebitengine", 22, 600, r.Theme.Foreground, false)
		r.Separator(Rect{32, 140, 708, 1})
		for _, label := range []struct {
			x    float64
			text string
		}{{56, "Accept terms"}, {224, "Checked"}, {444, "Notifications"}, {612, "Enabled"}} {
			r.Label(Rect{label.x, 171, 130, 22}, label.text)
		}
		r.Label(Rect{32, 218, 340, 22}, "Name")
		r.Label(Rect{400, 218, 340, 22}, "Email")
		r.Label(Rect{32, 306, 340, 22}, "Volume")
		r.Progress(Rect{32, 400, 708, 8}, byID(app, "volume").Value/100)
		for i, v := range variants[:4] {
			r.Badge(Rect{32 + float64(i)*108, 440, 96, 22}, string(v), v)
		}
		r.Card(Rect{32, 494, 708, 110})
		r.Label(Rect{56, 514, 660, 22}, "Go events")
		bodyText(r, Rect{56, 546, 660, 26}, status, r.Theme.MutedForeground)
	}
	return app, paint
}
