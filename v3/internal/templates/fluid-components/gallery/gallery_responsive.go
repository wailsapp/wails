package gallery

import "github.com/wailsapp/wails/v3/pkg/fluidui"

const galleryCompactWidth = 640

// The compact picker uses the same catalogue and navigation action as the
// desktop rail. All examples remain mounted, preserving edits and selection.
func (d *Demo) compactNavigation() fluidui.Element {
	var choices []fluidui.ComboboxOption
	for _, group := range galleryNavigation {
		for _, item := range group.items {
			choices = append(choices, fluidui.ComboboxOption{Value: item.id, Text: item.label, Keywords: []string{group.label}})
		}
	}
	picker := fluidui.NewCombobox(fluidui.ComboboxProps{
		Placeholder: "Find a section…",
		Options:     fluidui.ComboboxOptions{Options: choices, Selected: "dash-top", AutoHighlight: true, MaxHeight: 300},
		OnChange: func(choice fluidui.ComboboxSelection) {
			if choice.Value != "" {
				if err := d.ShowGallerySection(choice.Value); err == nil {
					d.status("Viewing " + choice.Text)
				}
			}
		},
	}).ID("gallery-section-picker").WithFlex(fluidui.FlexStyle{Width: fluidui.Percent(100), Height: fluidui.Px(40)})
	label := "Gallery section"
	picker.Widget.Accessibility = &fluidui.AccessibilityOptions{Label: &label}
	bar := fluidui.NewFlex(fluidui.FlexStyle{Height: fluidui.Px(66), NoShrink: true, Padding: fluidui.Edges{Left: 12, Right: 12, Top: 16, Bottom: 10}}, picker).ID("compact-navigation")
	bar.Widget.Hidden = true
	return bar
}

func (d *Demo) prepareGalleryLayout(app *fluidui.UI, _ *fluidui.Widget) {
	for _, id := range []string{"gallery-motion", "dynamic-motion"} {
		if control, ok := app.Lookup(id); ok {
			control.Checked = !app.ReducedMotion
		}
	}
	compact := app.Viewport.W < galleryCompactWidth
	focusedID := app.Focused()
	// On a narrow window the logo stands for the name, which keeps the header to one row.
	for _, id := range []string{"sidebar", "gallery-context", "footer-meta", "brand-lockup"} {
		if w, ok := app.Lookup(id); ok {
			w.Hidden = compact
		}
	}
	if w, ok := app.Lookup("compact-navigation"); ok {
		w.Hidden = !compact
	}
	if !compact {
		if picker, ok := app.Lookup("gallery-section-picker"); ok && picker.Open {
			_ = app.CloseCombobox(picker.ID)
		}
	}
	for focused, ok := app.Lookup(focusedID); ok; focused, ok = app.Lookup(focused.Parent) {
		if compact && focused.ID == "sidebar" {
			_ = app.Focus("gallery-section-picker::input")
			break
		}
		if !compact && focused.ID == "compact-navigation" {
			if err := app.Focus("nav-" + d.gallerySection); err != nil {
				_ = app.Focus("catalogue-search")
			}
			break
		}
	}
	// Restore the container styles owned by this responsive adaptation. A structural
	// morph can replace a widget, so baselines are attached to retained identity.
	for w, style := range d.compactStyles {
		if current, ok := app.Lookup(w.ID); !ok || current != w {
			delete(d.compactStyles, w)
			continue
		}
		*w.Flex = style
	}
	if !compact {
		clear(d.compactStyles)
		return
	}
	d.compactStyle("header", func(s *fluidui.FlexStyle) { s.Padding = fluidui.Edges{Left: 12, Right: 12, Top: 8, Bottom: 8} })
	d.compactStyle("brand-lockup", func(s *fluidui.FlexStyle) { s.Grow = 1 })
	d.compactStyle("board", func(s *fluidui.FlexStyle) { s.Padding = fluidui.AllEdges(12); s.Gap = 12 })
	d.compactStyle("footer", func(s *fluidui.FlexStyle) { s.Padding = fluidui.Edges{Left: 12, Right: 12} })
	for _, id := range []string{"gallery-hero", "profile-card", "insights", "services", "schedule", "tasks", "charts", "feature-rail"} {
		d.compactStyle(id, func(s *fluidui.FlexStyle) { s.MinWidth = fluidui.Px(min(260, app.Viewport.W-24)) })
	}
	d.compactStyle("shared-scene", func(s *fluidui.FlexStyle) { s.Direction = fluidui.Column; s.Height = fluidui.Px(512); s.Gap = 12 })
	for _, id := range []string{"shared-source", "shared-destination"} {
		d.compactStyle(id, func(s *fluidui.FlexStyle) {
			s.Basis = fluidui.Px(250)
			s.Grow = 0
			s.NoShrink = true
			s.Padding = fluidui.AllEdges(16)
		})
	}
	d.compactStyle("shared-controls", func(s *fluidui.FlexStyle) { s.Height = fluidui.Px(710) })
	d.compactStyle("structure-individual", func(s *fluidui.FlexStyle) { s.Direction = fluidui.Column; s.Gap = 12 })
	for _, id := range []string{"structure-channel-0", "structure-channel-1"} {
		d.compactStyle(id, func(s *fluidui.FlexStyle) { s.Basis = fluidui.Px(124); s.Grow = 0; s.NoShrink = true })
	}
	if _, exists := app.Lookup("structure-individual"); exists {
		d.compactStyle("structure-scene", func(s *fluidui.FlexStyle) { s.Height = fluidui.Px(310) })
	}
	d.compactStyle("structure-actions", func(s *fluidui.FlexStyle) { s.Wrap = fluidui.Wrap })
	d.compactStyle("structural-controls", func(s *fluidui.FlexStyle) { s.Height = fluidui.Px(550) })
}

func (d *Demo) compactStyle(id string, change func(*fluidui.FlexStyle)) {
	w, ok := d.UI.Lookup(id)
	if !ok || w.Flex == nil {
		return
	}
	if d.compactStyles == nil {
		d.compactStyles = make(map[*fluidui.Widget]fluidui.FlexStyle)
	}
	if _, saved := d.compactStyles[w]; !saved {
		d.compactStyles[w] = *w.Flex
	}
	change(w.Flex)
}
