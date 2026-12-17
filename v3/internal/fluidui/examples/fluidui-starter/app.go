// Nimbus is a compact image-adjustment app built only from native FluidUI GPU
// UI. There is no Wails host, webview, HTML/CSS or browser anywhere in it.
//
// app.go owns the widget tree and the application state. main.go owns the
// Ebitengine window and the GPU renderer. The tutorial that walks through this
// file lives in ../../docs/fluidui-tutorial.md.
package main

import (
	"fmt"
	"image/color"
	"strings"

	"github.com/wailsapp/wails/v3/internal/fluidui/borealis"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
)

const (
	defaultExposure   = 18.0
	defaultSaturation = 36.0
	defaultGlow       = 59.0
)

// studio is the complete application model. Every field is written on the UI
// goroutine: constructors run before the window starts, and all later writes
// happen inside widget callbacks or the host's Update function.
type studio struct {
	ui *fluidui.UI

	dark                  bool
	active                string
	exposure, saturation  float64
	glow                  float64
	showGrid, highQuality bool
	preset, profile       string
	exportName            string
	status                *fluidui.Widget
	themeLabel            *fluidui.Widget
	onTheme               func(bool)
	invalidate            func()
}

// newStudio builds the retained widget tree without touching a GPU (tutorial
// section 5). That keeps
// the model testable in a plain `go test` process; main.go attaches the
// renderer afterwards.
func newStudio(dark bool) (*studio, error) {
	s := &studio{
		ui:          fluidui.NewUI(),
		dark:        dark,
		active:      "canvas",
		exposure:    defaultExposure,
		saturation:  defaultSaturation,
		glow:        defaultGlow,
		showGrid:    true,
		highQuality: true,
		preset:      "Nocturne",
		profile:     "Display P3",
		exportName:  "nocturne-01.png",
	}
	s.ui.SetSkin(borealis.Skin())
	status := fluidui.NewText("status", "Ready · native FluidUI", fluidui.TextProps{Truncate: true}).
		WithFlex(fluidui.FlexStyle{Grow: 1, MinWidth: fluidui.Px(0)})
	s.status = status.Widget

	root := fluidui.NewFlex("app", fluidui.FlexStyle{
		Direction: fluidui.Column,
		Width:     fluidui.Percent(100),
		Height:    fluidui.Percent(100),
	}, s.header(), s.body(), s.footer())
	root.Widget.Paint = func(r *fluidui.Renderer, b fluidui.Rect) {
		r.FillVerticalGradient(b, 0, r.Theme.Background, blend(r.Theme.Background, r.Theme.Card, .35))
	}

	// AddTree validates every ID and parent in one pass. The export dialog is a
	// second root; it stays hidden until a button with Trigger: "export-dialog"
	// opens it.
	if err := s.ui.AddTree(root, s.exportDialog()); err != nil {
		return nil, err
	}
	return s, nil
}

func (s *studio) header() fluidui.Element {
	brand := fluidui.NewCustom("brand", paintBrand).
		WithFlex(fluidui.FlexStyle{Width: fluidui.Px(34), Height: fluidui.Px(34), NoShrink: true})
	brandCopy := fluidui.NewFlex("brand-copy", fluidui.FlexStyle{Direction: fluidui.Column, Gap: 1, Grow: 1, MinWidth: fluidui.Px(0)},
		fluidui.NewText("title", "Nimbus", fluidui.TextProps{Size: 22, Weight: 700}),
		fluidui.Text("tagline", "FluidUI starter · pure Go FluidUI").FontSize(12).Muted().Truncate().WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(18), NoShrink: true}),
	)
	themeLabel := fluidui.NewText("theme-label", themeName(s.dark), fluidui.TextProps{Truncate: true})
	s.themeLabel = themeLabel.Widget
	divider := fluidui.NewCustom("header-divider", func(r *fluidui.Renderer, b fluidui.Rect) {
		r.Fill(fluidui.Rect{X: b.X, Y: b.Y + (b.H-22)/2, W: 1, H: 22}, 0, r.Theme.Border)
	}).WithFlex(fluidui.FlexStyle{Width: fluidui.Px(1), Height: fluidui.Px(24), NoShrink: true})

	header := fluidui.NewFlex("header", fluidui.FlexStyle{
		Direction: fluidui.Row, Gap: 12, AlignItems: fluidui.AlignCenter, NoShrink: true,
		Height: fluidui.Px(68), Padding: fluidui.Edges{Top: 14, Right: 20, Bottom: 14, Left: 20},
	},
		brand,
		brandCopy,
		fluidui.Text("saved", "Saved just now").FontSize(12).Muted().Truncate().WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(18), NoShrink: true}),
		fluidui.NewButton("undo", "Undo", fluidui.ButtonProps{Variant: fluidui.Ghost, OnClick: func() {
			s.setStatus("Nothing to undo")
		}, Icons: fluidui.IconSlots{Leading: lucide.Undo2}, IconOnly: true}),
		fluidui.NewButton("redo", "Redo", fluidui.ButtonProps{Variant: fluidui.Ghost, OnClick: func() {
			s.setStatus("Nothing to redo")
		}, Icons: fluidui.IconSlots{Leading: lucide.Redo2}, IconOnly: true}),
		divider,
		themeLabel,
		fluidui.Switch("theme").Checked(s.dark).OnChange(s.setDark),
		fluidui.Button("export", "Export").Trigger("export-dialog"),
	)
	header.Widget.Paint = func(r *fluidui.Renderer, b fluidui.Rect) {
		r.FillVerticalGradient(b, 0, r.Theme.Card, blend(r.Theme.Card, r.Theme.Background, .55))
		r.Fill(fluidui.Rect{X: b.X, Y: b.Y + b.H - 1, W: b.W, H: 1}, 0, r.Theme.Border)
	}
	return header
}

// body is the root flex row described in tutorial section 5.
func (s *studio) body() fluidui.Element {
	return fluidui.NewFlex("body", fluidui.FlexStyle{
		Direction: fluidui.Row, Gap: 12, Padding: fluidui.AllEdges(12),
		Grow: 1, MinHeight: fluidui.Px(0),
	}, s.sidebar(), s.center(), s.inspector())
}

func (s *studio) sidebar() fluidui.Element {
	projectTile := fluidui.NewFlex("project-tile", fluidui.FlexStyle{
		Width: fluidui.Px(34), Height: fluidui.Px(34), NoShrink: true,
		Justify: fluidui.JustifyCenter, AlignItems: fluidui.AlignCenter,
	}, fluidui.NewIcon("project-icon", lucide.Folder, fluidui.IconOptions{}))
	projectTile.Widget.Paint = func(r *fluidui.Renderer, b fluidui.Rect) {
		r.Fill(b, 9, alpha(r.Theme.Primary, 36))
		r.Border(b, 9, 1, alpha(r.Theme.Primary, 72))
	}
	project := fluidui.NewFlex("project", fluidui.FlexStyle{
		Direction: fluidui.Row, Gap: 10, AlignItems: fluidui.AlignCenter, Padding: fluidui.AllEdges(9),
	}, projectTile, fluidui.NewFlex("project-copy", fluidui.FlexStyle{Direction: fluidui.Column, Gap: 1, Grow: 1, MinWidth: fluidui.Px(0)},
		fluidui.NewText("project-name", "Nocturne", fluidui.TextProps{Size: 16, Weight: 600, Truncate: true}),
		fluidui.Text("project-meta", "12 layers · 4096 × 2560").FontSize(12).Muted().Truncate().WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(18), NoShrink: true}),
	))
	project.Widget.Paint = func(r *fluidui.Renderer, b fluidui.Rect) {
		r.Fill(b, 9, alpha(r.Theme.Primary, 14))
		r.Border(b, 9, 1, alpha(r.Theme.Primary, 54))
	}

	nav := fluidui.NewFlex("nav", fluidui.FlexStyle{Direction: fluidui.Column, Gap: 2})
	for _, item := range []struct{ id, label string }{
		{"canvas", "Canvas"}, {"layers", "Layers"}, {"assets", "Assets"}, {"history", "History"},
	} {
		item := item
		variant := fluidui.Ghost
		if item.id == s.active {
			variant = fluidui.Secondary
		}
		nav = nav.WithChildren(fluidui.Button("nav-"+item.id, item.label).Variant(variant).OnClick(func() { s.selectSection(item.id, item.label) }))
	}

	layers := fluidui.NewCollapsible("layers", fluidui.CollapsibleProps{Open: true},
		fluidui.Button("layers::trigger", "Layers").Variant(fluidui.Ghost).Trigger("layers"),
		fluidui.NewCollapsibleContent("layers::content",
			s.layerRow("layer-backdrop", "Backdrop", true),
			s.layerRow("layer-fluidui", "FluidUI glow", true),
			s.layerRow("layer-type", "Type", false),
		),
	)

	notice := fluidui.NewNotification("draft-notice", fluidui.NotificationProps{
		Title:       "Draft saved",
		Description: "Local GPU preview",
		Severity:    fluidui.ToneSuccess,
		OnDismiss:   func() { s.setStatus("Draft notice dismissed") },
	})

	sidebar := fluidui.NewFlex("sidebar", fluidui.FlexStyle{
		Direction: fluidui.Column, Gap: 10, Width: fluidui.Px(212), NoShrink: true,
		Padding: fluidui.AllEdges(12),
	},
		fluidui.Text("workspace-label", "WORKSPACE").FontSize(12).Muted().Truncate().WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(18), NoShrink: true}),
		project,
		fluidui.Text("navigate-label", "NAVIGATE").FontSize(12).Muted().Truncate().WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(18), NoShrink: true}),
		nav,
		fluidui.Text("layers-label", "LAYERS").FontSize(12).Muted().Truncate().WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(18), NoShrink: true}),
		layers,
		spacer("sidebar-spacer", 8),
		notice,
	)
	sidebar.Widget.Paint = func(r *fluidui.Renderer, b fluidui.Rect) {
		r.FillVerticalGradient(b, 12, r.Theme.Card, blend(r.Theme.Card, r.Theme.Background, .45))
		r.Border(b, 12, 1, r.Theme.Border)
	}
	return sidebar
}

func (s *studio) layerRow(id, name string, checked bool) fluidui.Element {
	row := fluidui.NewFlex(id, fluidui.FlexStyle{Gap: 8, AlignItems: fluidui.AlignCenter, Height: fluidui.Px(30), NoShrink: true},
		fluidui.Checkbox(id+"::visible").Checked(checked).OnChange(func(on bool) {
			s.setStatus(fmt.Sprintf("%s visible: %t", name, on))
		}),
		fluidui.NewText(id+"::name", name, fluidui.TextProps{Truncate: true}).WithFlex(fluidui.FlexStyle{Grow: 1, MinWidth: fluidui.Px(0)}),
		fluidui.NewButton(id+"::eye", "Focus "+name, fluidui.ButtonProps{Variant: fluidui.Ghost, OnClick: func() {
			s.setStatus("Focused layer: " + name)
		}, Icons: fluidui.IconSlots{Leading: lucide.Eye}, IconOnly: true}),
	)
	return row
}

// center composes the panel, tabs, progress and notification from tutorial
// section 6.
func (s *studio) center() fluidui.Element {
	tabs := fluidui.NewTabs("center-tabs", fluidui.TabsProps{
		Items: []fluidui.TabItem{
			{Value: "canvas", Text: "Canvas", Children: []fluidui.Element{
				fluidui.NewCustom("canvas", s.paintCanvas).WithFlex(fluidui.FlexStyle{
					Width: fluidui.Percent(100), Height: fluidui.Px(280), NoShrink: true,
				}),
				fluidui.Text("canvas-caption", "Grid, glow and palette follow the live FluidUI theme").FontSize(12).Muted().Truncate().WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(18), NoShrink: true}),
			}},
			{Value: "notes", Text: "Notes", Children: []fluidui.Element{
				fluidui.Textarea("notes").Value("Lighting pass 04\nFluidUI gradient banked behind the subject.\nNext: reduce the halo at the lower edge."),
				fluidui.Text("notes-caption", "Retained document state survives tab and theme switches").FontSize(12).Muted().Truncate().WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(18), NoShrink: true}),
			}},
		},
		OnChange: func(value string) { s.setStatus("Tab: " + value) },
	}).WithFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 8})

	progress := fluidui.NewProgress("cache-progress", 1).WithFlex(fluidui.FlexStyle{
		Height: fluidui.Px(6), Grow: 1, MinWidth: fluidui.Px(80),
	})
	cacheRow := fluidui.NewFlex("cache-row", fluidui.FlexStyle{Gap: 10, AlignItems: fluidui.AlignCenter, NoShrink: true},
		progress,
		fluidui.Text("cache-caption", "GPU frame cached").FontSize(12).Muted().Truncate().WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(18), NoShrink: true}),
	)

	notice := fluidui.NewNotification("render-notice", fluidui.NotificationProps{
		Title:       "Preview is live",
		Description: "Shaders rendered on the GPU · no browser involved",
		Severity:    fluidui.ToneInfo,
		OnDismiss:   func() { s.setStatus("Preview notice dismissed") },
	})

	panel := fluidui.NewCard("composition", fluidui.CardProps{
		Title:       "Composition",
		Description: "Nocturne · native GPU preview",
		Actions: []fluidui.Element{
			fluidui.NewToggle("grid-toggle", "Show grid", fluidui.ToggleProps{Pressed: s.showGrid,
				OnChange: s.setGrid, Icons: fluidui.IconSlots{Leading: lucide.LayoutGrid}, IconOnly: true}),
			fluidui.NewButton("fit", "Fit to view", fluidui.ButtonProps{Variant: fluidui.Ghost, OnClick: func() {
				s.setStatus("Canvas fitted to the window")
			}, Icons: fluidui.IconSlots{Leading: lucide.Expand}, IconOnly: true}),
		},
	}, tabs, spacer("composition-spacer", 8), cacheRow, notice).
		WithFlex(fluidui.FlexStyle{Direction: fluidui.Column, Grow: 1, MinHeight: fluidui.Px(0)})

	return fluidui.NewFlex("center", fluidui.FlexStyle{Direction: fluidui.Column, Grow: 1, MinWidth: fluidui.Px(0)}, panel)
}

func (s *studio) inspector() fluidui.Element {
	preset := fluidui.NewField("preset-row", fluidui.FieldProps{Label: "Preset", Horizontal: true}, fluidui.Input("preset-name").Value(s.preset).OnChange(func(value string) {
		s.preset = value
		s.setStatus("Preset: " + value)
	}))
	profile := fluidui.NewField("profile-row", fluidui.FieldProps{Label: "Profile", Horizontal: true}, fluidui.Select("profile").Value(s.profile).Options([]fluidui.SelectOption{
		{Value: "Display P3", Label: "Display P3"},
		{Value: "sRGB", Label: "sRGB"},
	}).OnChange(func(value string) {
		s.profile = value
		s.setStatus("Profile: " + value)
	}))
	exposure := fluidui.NewField("exposure-row", fluidui.FieldProps{Label: "Exposure", Horizontal: true}, fluidui.Slider("exposure").Position(s.exposure).OnChange(func(value float64) {
		s.exposure = value
		s.setStatus(fmt.Sprintf("Exposure: %+.0f", value))
	}).Range(-100, 100))
	saturation := fluidui.NewField("saturation-row", fluidui.FieldProps{Label: "Saturation", Horizontal: true}, fluidui.Slider("saturation").Position(s.saturation).OnChange(func(value float64) {
		s.saturation = value
		s.setStatus(fmt.Sprintf("Saturation: %.0f", value))
	}).Range(0, 100))
	glow := fluidui.NewField("glow-row", fluidui.FieldProps{Label: "Glow", Horizontal: true}, fluidui.Slider("glow").Position(s.glow).OnChange(func(value float64) {
		s.glow = value
		s.setStatus(fmt.Sprintf("Glow: %.0f", value))
	}).Range(0, 100))

	grid := inspectorSwitchRow("grid-row", "Show grid", fluidui.Switch("show-grid").Checked(s.showGrid).OnChange(s.setGrid))
	quality := inspectorSwitchRow("quality-row", "High quality", fluidui.Switch("quality").Checked(s.highQuality).OnChange(func(on bool) {
		s.highQuality = on
		s.setStatus(fmt.Sprintf("High quality: %t", on))
	}))

	actions := fluidui.NewFlex("inspector-actions", fluidui.FlexStyle{Gap: 8, NoShrink: true},
		fluidui.Button("apply", "Apply").Variant(fluidui.Default).OnClick(func() {
			s.setStatus(fmt.Sprintf("Applied %s · exposure %+.0f", s.preset, s.exposure))
		}).WithFlex(fluidui.FlexStyle{Grow: 1, Height: fluidui.Px(32), NoShrink: true}),
		fluidui.Button("reset", "Reset").Variant(fluidui.Ghost).OnClick(s.reset),
	)

	panel := fluidui.NewCard("inspector", fluidui.CardProps{
		Title:       "Inspector",
		Description: "Non-destructive adjustments",
	},
		fluidui.Text("adjust-label", "ADJUSTMENTS").FontSize(12).Muted().Truncate().WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(18), NoShrink: true}),
		preset,
		exposure,
		saturation,
		glow,
		divider("inspector-divider-a"),
		fluidui.Text("output-label", "OUTPUT").FontSize(12).Muted().Truncate().WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(18), NoShrink: true}),
		profile,
		grid,
		quality,
		divider("inspector-divider-b"),
		spacer("inspector-spacer", 8),
		actions,
		fluidui.Text("inspector-hint", "All callbacks run on the UI goroutine").FontSize(12).Muted().Truncate().WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(18), NoShrink: true}),
	).WithFlex(fluidui.FlexStyle{Direction: fluidui.Column, Width: fluidui.Px(300), NoShrink: true, MinHeight: fluidui.Px(0)})
	return panel
}

func (s *studio) footer() fluidui.Element {
	dot := fluidui.NewCustom("status-dot", func(r *fluidui.Renderer, b fluidui.Rect) {
		r.Fill(b, b.W/2, r.Theme.Primary)
	}).WithFlex(fluidui.FlexStyle{Width: fluidui.Px(7), Height: fluidui.Px(7), NoShrink: true})
	footer := fluidui.NewFlex("footer", fluidui.FlexStyle{
		Height: fluidui.Px(32), NoShrink: true, Padding: fluidui.Edges{Left: 16, Right: 16},
		Gap: 10, AlignItems: fluidui.AlignCenter,
	}, dot, fluidui.Element{Widget: s.status}, spacer("footer-spacer", 0), fluidui.Text("hint", "Tab to focus · Enter to activate").FontSize(12).Muted().Truncate().WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(18), NoShrink: true}))
	footer.Widget.Paint = func(r *fluidui.Renderer, b fluidui.Rect) {
		r.Fill(b, 0, r.Theme.Card)
		r.Fill(fluidui.Rect{X: b.X, Y: b.Y, W: b.W, H: 1}, 0, r.Theme.Border)
	}
	return footer
}

// exportDialog is a real modal overlay. Trigger/CloseTarget are declarative:
// the engine opens and closes it without application-side visibility flags. The
// action queues a demonstration message; -capture in main.go writes the real
// GPU-rendered PNG.
func (s *studio) exportDialog() fluidui.Element {
	return fluidui.NewDialog("export-dialog", fluidui.DialogProps{
		Title:       "Export composition",
		Description: "Queue a PNG preview of the current native composition.",
	},
		fluidui.NewField("export-name-row", fluidui.FieldProps{Label: "File name", Horizontal: true}, fluidui.Input("export-name").Value(s.exportName).OnChange(func(value string) { s.exportName = value })),
		fluidui.NewField("export-quality-row", fluidui.FieldProps{Label: "Quality", Horizontal: true}, fluidui.Slider("export-quality").Position(92).OnChange(func(value float64) { s.setStatus(fmt.Sprintf("Export quality: %.0f", value)) }).Range(10, 100)),
		fluidui.NewFlex("export-actions", fluidui.FlexStyle{Gap: 8, Justify: fluidui.JustifyEnd},
			fluidui.Button("export-cancel", "Cancel").Variant(fluidui.Ghost).CloseTarget("export-dialog"),
			fluidui.Button("export-run", "Queue export").OnClick(func() {
				s.setStatus("Queued export: " + s.exportName)
				_ = s.ui.CloseOverlay("export-dialog")
			}),
		),
	)
}

func (s *studio) selectSection(id, label string) {
	s.active = id
	for _, section := range []string{"canvas", "layers", "assets", "history"} {
		if w, ok := s.ui.Lookup("nav-" + section); ok {
			w.Variant = fluidui.Ghost
			if section == id {
				w.Variant = fluidui.Secondary
			}
		}
	}
	s.setStatus(label + " workspace")
	s.invalidateFrame()
}

// setGrid keeps the inspector switch and the panel's icon toggle in sync. Both
// callbacks run on the UI goroutine, so the retained widgets can be written
// directly and the on-demand host is invalidated once.
func (s *studio) setGrid(on bool) {
	s.showGrid = on
	for _, id := range []string{"grid-toggle", "show-grid"} {
		if w, ok := s.ui.Lookup(id); ok {
			w.Checked = on
		}
	}
	s.setStatus(fmt.Sprintf("Grid: %t", on))
}

// setDark is the runtime theme switch from tutorial section 8.
func (s *studio) setDark(dark bool) {
	s.dark = dark
	if s.themeLabel != nil {
		s.themeLabel.Text = themeName(dark)
	}
	if w, ok := s.ui.Lookup("theme"); ok {
		w.Checked = dark
	}
	if s.onTheme != nil {
		s.onTheme(dark)
	}
	s.setStatus("Theme: " + themeName(dark))
}

// reset is a programmatic widget mutation: it writes model fields and the
// retained widgets, then asks the on-demand host for a full frame. It runs from
// an input callback here, but the explicit invalidation makes the requirement
// obvious and keeps the method safe if a future caller runs it from Tick.
func (s *studio) reset() {
	s.exposure, s.saturation, s.glow = defaultExposure, defaultSaturation, defaultGlow
	s.showGrid, s.highQuality = true, true
	setValue(s.ui, "exposure", s.exposure)
	setValue(s.ui, "saturation", s.saturation)
	setValue(s.ui, "glow", s.glow)
	if w, ok := s.ui.Lookup("show-grid"); ok {
		w.Checked = true
	}
	if w, ok := s.ui.Lookup("grid-toggle"); ok {
		w.Checked = true
	}
	if w, ok := s.ui.Lookup("quality"); ok {
		w.Checked = true
	}
	s.setStatus("Adjustments reset")
	s.invalidateFrame()
}

func (s *studio) setStatus(message string) {
	s.status.Text = message
	s.invalidateFrame()
}

func (s *studio) invalidateFrame() {
	if s.invalidate != nil {
		s.invalidate()
	}
}

func setValue(ui *fluidui.UI, id string, value float64) {
	if w, ok := ui.Lookup(id); ok {
		w.Value = value
	}
}

func themeName(dark bool) string {
	if dark {
		return "Dark"
	}
	return "Light"
}

func inspectorSwitchRow(id, label string, control fluidui.Element) fluidui.Element {
	return fluidui.NewFlex(id, fluidui.FlexStyle{Gap: 8, AlignItems: fluidui.AlignCenter, Height: fluidui.Px(28), NoShrink: true},
		fluidui.NewText(id+"::label", label, fluidui.TextProps{Truncate: true}).WithFlex(fluidui.FlexStyle{Width: fluidui.Px(84), NoShrink: true}),
		spacer(id+"::gap", 0),
		control,
	)
}

func divider(id string) fluidui.Element {
	return fluidui.NewCustom(id, func(r *fluidui.Renderer, b fluidui.Rect) {
		r.Fill(b, 0, r.Theme.Border)
	}).WithFlex(fluidui.FlexStyle{Height: fluidui.Px(1), NoShrink: true})
}

func spacer(id string, minimum float64) fluidui.Element {
	return fluidui.NewCustom(id, func(*fluidui.Renderer, fluidui.Rect) {}).
		WithFlex(fluidui.FlexStyle{Grow: 1, MinHeight: fluidui.Px(minimum)})
}

// paintBrand is a paint-only custom surface: it reads the live theme and never
// mutates the UI or retains the renderer.
func paintBrand(r *fluidui.Renderer, b fluidui.Rect) {
	r.Fill(b, 9, r.Theme.Primary)
	r.Fill(fluidui.Rect{X: b.X + 1, Y: b.Y + 1, W: b.W - 2, H: b.H / 2}, 8, color.NRGBA{R: 255, G: 255, B: 255, A: 26})
	ink := r.Theme.PrimaryForeground
	w, h := b.W, b.H
	r.Fill(fluidui.Rect{X: b.X + w*.23, Y: b.Y + h*.26, W: w * .13, H: h * .48}, 2, ink)
	r.Fill(fluidui.Rect{X: b.X + w*.64, Y: b.Y + h*.26, W: w * .13, H: h * .48}, 2, ink)
	r.Polygon([][2]float64{
		{b.X + w*.34, b.Y + h*.26},
		{b.X + w*.45, b.Y + h*.26},
		{b.X + w*.68, b.Y + h*.74},
		{b.X + w*.57, b.Y + h*.74},
	}, ink)
}

// paintCanvas is the custom-painted surface from tutorial section 7. It reads model state
// and renderer theme every frame, so a slider, grid toggle or theme switch is
// visible without rebuilding the widget tree.
func (s *studio) paintCanvas(r *fluidui.Renderer, b fluidui.Rect) {
	t := r.Theme
	exposure := s.exposure / 100 * .06
	base := blend(t.Background, t.Primary, .10+exposure)
	if !t.Dark {
		base = blend(t.Background, t.Primary, .05+exposure)
	}
	r.FillVerticalGradient(b, 12, base, t.Background)
	r.Border(b, 12, 1, t.Border)

	inner := b.Inset(1)
	if s.showGrid {
		const step = 32
		for x := inner.X + step; x < inner.X+inner.W-8; x += step {
			r.Fill(fluidui.Rect{X: x, Y: inner.Y + 12, W: 1, H: inner.H - 24}, 0, alpha(t.Border, 70))
		}
		for y := inner.Y + step; y < inner.Y+inner.H-8; y += step {
			r.Fill(fluidui.Rect{X: inner.X + 12, Y: y, W: inner.W - 24, H: 1}, 0, alpha(t.Border, 70))
		}
	}

	cx, cy := b.X+b.W*.52, b.Y+b.H*.54
	halo := min(b.W, b.H) * .40
	glow := .30 + s.glow/100*.70
	saturation := .45 + s.saturation/100*.55
	for _, band := range []struct {
		dx, dy, scale float64
		ink           color.NRGBA
	}{
		{-.18, -.10, 1.00, t.Chart[0]},
		{.15, .02, .82, t.Chart[4]},
		{-.02, .19, .64, t.Chart[2]},
	} {
		x, y := cx+halo*band.dx, cy+halo*band.dy
		radius := halo * band.scale
		r.Fill(fluidui.Rect{X: x - radius, Y: y - radius, W: radius * 2, H: radius * 2}, radius, alpha(band.ink, uint8(26*glow*saturation)))
	}

	core := halo * .46
	r.Fill(fluidui.Rect{X: cx - core, Y: cy - core, W: core * 2, H: core * 2}, core, alpha(t.Primary, uint8(46*glow)))
	r.FillVerticalGradient(fluidui.Rect{X: cx - core*.62, Y: cy - core*.62, W: core * 1.24, H: core * 1.24}, core*.62,
		alpha(blend(t.Primary, t.PrimaryForeground, .30), 240), alpha(blend(t.Chart[4], t.Background, .18), 240))
	r.Border(fluidui.Rect{X: cx - core*.78, Y: cy - core*.78, W: core * 1.56, H: core * 1.56}, core*.78, 1, alpha(t.Ring, 150))

	ribbon := fluidui.Rect{X: inner.X + inner.W*.06, Y: cy - inner.H*.18, W: inner.W * .88, H: inner.H * .075}
	r.Fill(ribbon, ribbon.H/2, alpha(t.Chart[0], uint8(58*glow)))
	ribbon2 := fluidui.Rect{X: inner.X + inner.W*.16, Y: cy + inner.H*.20, W: inner.W * .70, H: inner.H * .045}
	r.Fill(ribbon2, ribbon2.H/2, alpha(t.Chart[4], uint8(46*glow)))

	if s.highQuality {
		for _, p := range [][2]float64{{.12, .18}, {.24, .33}, {.81, .22}, {.72, .70}, {.89, .55}, {.17, .76}} {
			r.Fill(fluidui.Rect{X: b.X + b.W*p[0], Y: b.Y + b.H*p[1], W: 2, H: 2}, 1, alpha(t.Foreground, 110))
		}
		r.Border(fluidui.Rect{X: cx - halo*.98, Y: cy - halo*.98, W: halo * 1.96, H: halo * 1.96}, halo*.98, 1, alpha(t.Border, 120))
	}

	for _, corner := range [][2]float64{{.04, .05}, {.96, .05}, {.04, .95}, {.96, .95}} {
		x, y := b.X+b.W*corner[0], b.Y+b.H*corner[1]
		r.Fill(fluidui.Rect{X: x - 7, Y: y, W: 14, H: 1}, 0, alpha(t.MutedForeground, 130))
		r.Fill(fluidui.Rect{X: x, Y: y - 7, W: 1, H: 14}, 0, alpha(t.MutedForeground, 130))
	}

	r.Text(fluidui.Rect{X: inner.X + 20, Y: inner.Y + 16, W: inner.W - 40, H: 18}, "FLUIDUI STUDY 01 / "+strings.ToUpper(s.preset), 10, 700, t.MutedForeground, false)
	r.Text(fluidui.Rect{X: inner.X + 20, Y: inner.Y + 34, W: inner.W - 40, H: 30}, "Nocturne", 20, 700, t.Foreground, false)
	r.Text(fluidui.Rect{X: inner.X + 20, Y: inner.Y + inner.H - 40, W: inner.W - 40, H: 20}, "4096 × 2560 · "+s.profile, 11, 500, t.MutedForeground, false)
	r.Text(fluidui.Rect{X: inner.X + inner.W - 132, Y: inner.Y + inner.H - 40, W: 112, H: 20}, "GPU · Manrope", 11, 500, alpha(t.MutedForeground, 180), true)
}

// blend mixes two opaque theme colours. Alpha is mixed too so translucent paint
// stays intentional.
func blend(a, b color.NRGBA, t float64) color.NRGBA {
	t = max(0, min(1, t))
	mix := func(x, y uint8) uint8 {
		return uint8(float64(x)*(1-t) + float64(y)*t + .5)
	}
	return color.NRGBA{R: mix(a.R, b.R), G: mix(a.G, b.G), B: mix(a.B, b.B), A: mix(a.A, b.A)}
}

// alpha replaces a colour's alpha channel.
func alpha(c color.NRGBA, a uint8) color.NRGBA {
	c.A = a
	return c
}
