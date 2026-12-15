package gallery

import (
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func (d *Demo) gridLayout() fluidui.Element {
	return section("grid-layout", "Grid layout", "Shared tracks, spanning controls and aligned text baselines", 640, 380, GridLayoutSample(d.UI, d.status))
}

// GridLayoutSample is also used by the native interaction and pixel tests.
func GridLayoutSample(app *fluidui.UI, status func(string)) fluidui.Element {
	name := fluidui.NewInput("grid-project", fluidui.InputProps{Value: "Northern lights"}).Width(fluidui.Percent(100))
	description := fluidui.NewTextarea("grid-description", fluidui.TextareaProps{Value: "A responsive native form. Resize the window or change the label track."}).Height(fluidui.Px(64)).InGrid(fluidui.GridCell{Column: 2, Row: 2, RowSpan: 2})
	form := fluidui.NewGrid("grid-form", fluidui.GridStyle{Columns: []fluidui.GridTrack{fluidui.FixedTrack(112), fluidui.FractionTrack(1)}, AutoRow: fluidui.ContentTrack()},
		fluidui.NewText("grid-name-label", "Project", fluidui.TextProps{Truncate: true}).For("grid-project"), name,
		fluidui.NewText("grid-notes-label", "Notes", fluidui.TextProps{Truncate: true}).For("grid-description"), description,
		fluidui.Text("grid-hint", "Two rows").FontSize(12).Muted().Truncate().WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(18), NoShrink: true}),
		fluidui.FlexRow("grid-form-actions",
			fluidui.Button("grid-label-size", "Wider labels").Variant(fluidui.Secondary).OnClick(func() {
				if w, ok := app.Lookup("grid-form"); ok {
					wide := w.Grid.Columns[0].Value == 112
					if wide {
						w.Grid.Columns[0] = fluidui.FixedTrack(160)
					} else {
						w.Grid.Columns[0] = fluidui.FixedTrack(112)
					}
					if label, ok := app.Lookup("grid-label-size"); ok {
						if wide {
							label.Text = "Compact labels"
						} else {
							label.Text = "Wider labels"
						}
					}
					_ = app.Layout(app.Viewport)
				}
			}),
			fluidui.Button("grid-save", "Save").OnClick(func() {
				if status != nil {
					status("Grid form saved")
				}
			}),
		).Gap(8).InGrid(fluidui.GridCell{Column: 1, Row: 4, ColumnSpan: -1}),
	).Gap(12).Align(fluidui.AlignStart).WithLayoutGroup(fluidui.Transition{Duration: .18, Easing: fluidui.EaseOut})
	baseline := fluidui.FlexRow("grid-baseline",
		fluidui.NewText("grid-price", "42", fluidui.TextProps{Size: 32, Weight: 600}),
		fluidui.NewText("grid-unit", "items in this workspace", fluidui.TextProps{Truncate: true}),
	).Gap(8).Align(fluidui.AlignBaseline)
	return fluidui.FlexColumn("grid-sample", baseline, form).Gap(16).Fill()
}
