package fluiduidemo

import (
	"fmt"
	"strings"

	"github.com/wailsapp/wails/v3/internal/fluidui/borealis"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
)

// NewStudy presents the same native controls in an application and an inspection
// sheet. The stock figures are fixed sample data; no market connection is made.
func NewStudy(dark bool, view string) (*Demo, error) {
	if view == "morphs" {
		return NewMorphs(dark)
	}
	if view == "transitions" {
		return NewTransitions(dark)
	}
	if view != "workspace" && view != "controls" && view != "dynamic" {
		return nil, fmt.Errorf("unknown study %q: choose workspace, controls, dynamic, transitions or morphs", view)
	}
	d := &Demo{UI: fluidui.NewUI(), Dark: dark}
	d.UI.SetSkin(borealis.Skin())
	d.message = studioText("study-status", "Sample data · local session", 12, 400, true).Widget
	stock := newStockStudy(d)
	workspace := stock.workspace()
	controls := studyControls(d)
	dynamic := fluidui.NewScrollArea(fluidui.ScrollAreaProps{}, fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Width: fluidui.Percent(100), Padding: fluidui.AllEdges(24)}, dynamicControls(d)).ID("study-dynamic-board")).ID("study-dynamic-scroll").WithFlex(fluidui.FlexStyle{Grow: 1, MinWidth: fluidui.Px(0), MinHeight: fluidui.Px(0)})
	title := studioText("study-title", "Stocks", 20, 600, false)
	subtitle := studioText("study-description", "Watchlist and market detail", 13, 400, true)
	setView := func(next string) {
		view = next
		workspace.Widget.Hidden, controls.Widget.Hidden = view != "workspace", view != "controls"
		dynamic.Widget.Hidden = view != "dynamic"
		title.Widget.Text, subtitle.Widget.Text = "Stocks", "Watchlist and market detail"
		if view == "controls" {
			title.Widget.Text, subtitle.Widget.Text = "Controls", "A consistent vocabulary for professional applications"
		}
		if view == "dynamic" {
			title.Widget.Text, subtitle.Widget.Text = "Dynamic controls", "Form follows state, selection and relationships"
		}
	}
	setView(view)
	sidebar := studySidebar(d, &view, setView)
	header := fluidui.NewFlex(fluidui.FlexStyle{Height: fluidui.Px(64), NoShrink: true, Padding: fluidui.Edges{Left: 24, Right: 24}, Gap: 12, AlignItems: fluidui.AlignCenter},
		fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 3, Grow: 1, MinWidth: fluidui.Px(0)}, title, subtitle).ID("study-heading"),
		fluidui.Button("About this study").ID("study-about").Variant(fluidui.Outline).Trigger("study-about-dialog")).ID("study-header")
	header.Widget.Paint = studyFlatSurface
	main := fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Grow: 1, MinWidth: fluidui.Px(0), MinHeight: fluidui.Px(0)}, header, workspace, controls, dynamic).ID("study-main")
	footer := fluidui.NewFlex(fluidui.FlexStyle{Height: fluidui.Px(28), NoShrink: true, Padding: fluidui.Edges{Left: 12, Right: 16}, AlignItems: fluidui.AlignCenter}, fluidui.Element{Widget: d.message}).ID("study-footer")
	footer.Widget.Paint = studyFlatSurface
	root := fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column}, fluidui.NewFlex(fluidui.FlexStyle{Grow: 1, MinHeight: fluidui.Px(0)}, sidebar, main).ID("study-body"), footer).ID("study-root")
	root.Widget.Paint = paintRoot
	about := fluidui.NewDialog(fluidui.DialogProps{Title: "Borealis widget study", Description: "An original native interface using shared controls. Stock figures are a fixed sample and orders are previews only."}, fluidui.Button("Close").ID("study-about-close").OnClick(func() { _ = d.UI.CloseOverlay("study-about-dialog") })).ID("study-about-dialog")
	if err := d.UI.AddTree(root, about, studyControlDialog(d), stock.orderDialog()); err != nil {
		return nil, err
	}
	stock.selectStock(stock.stocks[0])
	return d, nil
}

func studySidebar(d *Demo, view *string, setView func(string)) fluidui.Element {
	brand := fluidui.NewFlex(fluidui.FlexStyle{Gap: 10, Height: fluidui.Px(72), NoShrink: true, AlignItems: fluidui.AlignCenter},
		fluidui.NewIcon(lucide.Layers2, fluidui.IconOptions{}).ID("study-mark").WithFlex(fluidui.FlexStyle{Width: fluidui.Px(24), Height: fluidui.Px(24)}),
		fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 3}, studioText("study-name", "Borealis", 16, 600, false), studioText("study-family", "Widget collection", 11, 400, true)).ID("study-brand-text")).ID("study-brand")
	sidebar := fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Width: fluidui.Px(264), NoShrink: true, Padding: fluidui.Edges{Left: 12, Right: 12, Bottom: 16}, Gap: 6}, brand).ID("study-sidebar")
	nav := func(id, text, target string, icon lucide.Icon) fluidui.Element {
		e := fluidui.Button(text).ID(id).Variant(fluidui.Ghost).OnClick(func() { setView(target) }).WithFlex(fluidui.FlexStyle{Height: fluidui.Px(36), NoShrink: true})
		e.Widget.PaintControl = func(r *fluidui.Renderer, w *fluidui.Widget, state fluidui.ControlState) bool {
			b, t := w.Bounds, r.Theme
			ink := t.MutedForeground
			if *view == target {
				r.Fill(b, 6, t.Accent)
				r.Fill(fluidui.Rect{X: b.X, Y: b.Y + 8, W: 3, H: b.H - 16}, 1.5, t.Primary)
				ink = t.AccentForeground
			} else if state.Hovered {
				r.Fill(b, 6, t.Secondary)
			}
			if state.Focused {
				r.Border(b.Inset(1), 6, 1, t.Ring)
			}
			_ = r.DrawIcon(fluidui.Rect{X: b.X + 11, Y: b.Y + 10, W: 16, H: 16}, icon, fluidui.IconOptions{Color: ink})
			r.Text(fluidui.Rect{X: b.X + 38, Y: b.Y, W: b.W - 46, H: b.H}, w.Text, 13, 500, ink, false)
			return true
		}
		return e
	}
	sidebar.Children = append(sidebar.Children, studioText("study-apps-label", "Application", 11, 500, true).WithFlex(fluidui.FlexStyle{Height: fluidui.Px(26), Margin: fluidui.Edges{Left: 10}}), nav("study-nav-workspace", "Stocks", "workspace", lucide.LayoutGrid),
		studioText("study-controls-label", "Widget collection", 11, 500, true).WithFlex(fluidui.FlexStyle{Height: fluidui.Px(30), Margin: fluidui.Edges{Top: 16, Left: 10}}), nav("study-nav-controls", "Controls", "controls", lucide.SquareMousePointer))
	for _, item := range []struct{ id, title, target string }{{"actions", "Actions", "study-specialized"}, {"editors", "Text and selection", "study-editors"}, {"values", "Values and feedback", "study-specialized"}} {
		item := item
		link := fluidui.Button(item.title).ID("study-nav-" + item.id).Variant(fluidui.Ghost).OnClick(func() {
			setView("controls")
			if w, ok := d.UI.Lookup(item.target); ok {
				_ = d.UI.ScrollTo("study-controls-scroll", 0, w.Bounds.Y)
			}
		}).WithFlex(fluidui.FlexStyle{Height: fluidui.Px(32), NoShrink: true})
		link.Widget.PaintControl = func(r *fluidui.Renderer, w *fluidui.Widget, state fluidui.ControlState) bool {
			b, t := w.Bounds, r.Theme
			if state.Hovered {
				r.Fill(b, 6, t.Secondary)
			}
			if state.Focused {
				r.Border(b.Inset(1), 6, 1, t.Ring)
			}
			r.Text(fluidui.Rect{X: b.X + 38, Y: b.Y, W: b.W - 46, H: b.H}, w.Text, 13, 400, t.MutedForeground, false)
			return true
		}
		sidebar.Children = append(sidebar.Children, link)
	}
	sidebar.Children = append(sidebar.Children, nav("study-nav-dynamic", "Dynamic controls", "dynamic", lucide.Layers2))

	sidebar.Children = append(sidebar.Children, fluidui.NewFlex(fluidui.FlexStyle{Grow: 1}).ID("study-sidebar-spacer"), dividerLine("study-sidebar-rule"),
		fluidui.NewFlex(fluidui.FlexStyle{Gap: 8, AlignItems: fluidui.AlignCenter, Height: fluidui.Px(36)}, fluidui.NewSwitch(fluidui.SwitchProps{Checked: d.Dark, OnChange: d.setDark}).ID("study-theme"), studioText("study-theme-label", "Dark appearance", 12, 400, false)).ID("study-theme-row"), studioText("study-native", "Borealis widget collection", 11, 400, true))
	sidebar.Widget.Paint = func(r *fluidui.Renderer, b fluidui.Rect) {
		r.Fill(b, 0, r.Theme.Sidebar)
		r.Fill(fluidui.Rect{X: b.X + b.W - 1, Y: b.Y, W: 1, H: b.H}, 0, r.Theme.Border)
	}
	return sidebar
}

func studyFlatSurface(r *fluidui.Renderer, b fluidui.Rect) {
	r.Fill(b, 0, r.Theme.Card)
	r.Fill(fluidui.Rect{X: b.X, Y: b.Y + b.H - 1, W: b.W, H: 1}, 0, r.Theme.Border)
}

func studyField(id, label string, control fluidui.Element) fluidui.Element {
	name := label
	control.Widget.Accessibility = &fluidui.AccessibilityOptions{Label: &name}
	return inspectorField(id, label, control)
}

func studyStatus(d *Demo, name string) func(string) {
	return func(value string) { d.status(name + ": " + strings.TrimSpace(value)) }
}
