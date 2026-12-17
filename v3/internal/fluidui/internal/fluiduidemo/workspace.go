package fluiduidemo

import (
	"fmt"
	"image/color"
	"strings"

	"github.com/wailsapp/wails/v3/internal/fluidui/borealis"
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
)

type workspaceStudy struct {
	demo                     *Demo
	scale, offset, intensity float64
	tint                     color.NRGBA
	visible                  [3]bool
	grid                     bool
	history                  *fluidui.Widget
	events                   []string
}

// NewWorkspace is a layout study with real native content. It deliberately
// stops short of an image editor: document controls edit a vector composition.
func NewWorkspace(dark bool) (*Demo, error) {
	d := &Demo{UI: fluidui.NewUI(), Dark: dark}
	d.UI.SetSkin(borealis.Skin())
	study := &workspaceStudy{demo: d, scale: 65, intensity: 85, tint: fluidui.RGB(0x658cff), visible: [3]bool{true, true, true}, grid: true}
	status := fluidui.Text("workspace-status", "Drag a tab to reorder · Drop at an edge to split · Esc cancels · Empty title bar moves a group").FontSize(12).Muted().Truncate().WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(18), NoShrink: true})
	d.message = status.Widget
	history := fluidui.NewText("workspace-history", "Workspace opened", fluidui.TextProps{Size: 12}).WithFlex(fluidui.FlexStyle{Grow: 1, MinHeight: fluidui.Px(120)})
	study.history = history.Widget
	panels := []fluidui.DockPanel{
		{ID: "layers", Title: "Layers", Content: study.layers(), MinWidth: 190},
		{ID: "structure", Title: "Layout", Content: workspaceBody("layout-help", fluidui.NewText("layout-heading", "A workspace that stays yours", fluidui.TextProps{Size: 16, Weight: 600, Truncate: true}), fluidui.Text("help-1", "Drag a tab into another tab bar.").FontSize(12).Muted().Truncate().WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(18), NoShrink: true}), fluidui.Text("help-2", "Drop on an edge to nest a split.").FontSize(12).Muted().Truncate().WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(18), NoShrink: true}), fluidui.Text("help-3", "Drag empty title-bar space to move all tabs.").FontSize(12).Muted().Truncate().WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(18), NoShrink: true}), fluidui.Text("help-4", "Maximize a group; overlapping squares restore it.").FontSize(12).Muted().Truncate().WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(18), NoShrink: true}), fluidui.Text("help-5", "Resize dividers with arrow keys.").FontSize(12).Muted().Truncate().WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(18), NoShrink: true}))},
		{ID: "composition", Title: "Composition", Content: study.canvas(), MinWidth: 240, MinHeight: 160, Unclosable: true},
		{ID: "notes", Title: "Notes", Content: workspaceBody("notes-body", fluidui.NewText("notes-heading", "Working notes", fluidui.TextProps{Size: 16, Weight: 600, Truncate: true}), fluidui.Textarea("workspace-notes").Value("FluidUI / Workspace study\n\nReorder this tab, dock it beside the canvas, or nest it beneath the inspector.\n\nYour text, selection and scroll position stay with this panel.").WithFlex(fluidui.FlexStyle{Grow: 1, MinHeight: fluidui.Px(180)}))},
		{ID: "properties", Title: "Properties", Content: study.properties(), MinWidth: 240},
		{ID: "color", Title: "Colour", Content: workspaceBody("color-body", colorEditor("workspace-color", study.tint, func(c color.NRGBA) { study.tint = c; study.log("Changed composition colour") }))},
		{ID: "assets", Title: "Swatches", Content: study.assets(), MinWidth: 200},
		{ID: "history", Title: "History", Content: workspaceBody("history-body", history)},
		{ID: "navigator", Title: "Navigator", Content: workspaceBody("navigator-body", study.keyed(fluidui.NewCustom("navigator-preview", study.paintComposition).WithFlex(fluidui.FlexStyle{Grow: 1, MinHeight: fluidui.Px(110)})), fluidui.Text("navigator-hint", "Live view of the composition").FontSize(12).Muted().Truncate().WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(18), NoShrink: true})), MinWidth: 160},
		{ID: "brush", Title: "Workspace", Content: workspaceBody("workspace-controls", fluidui.NewText("workspace-settings-title", "Panel behaviour", fluidui.TextProps{Size: 16, Weight: 600, Truncate: true}), fluidui.Text("drag-opacity-info", "Drag preview opacity · 50%").FontSize(12).Muted().Truncate().WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(18), NoShrink: true}), fluidui.Text("retained-info", "Contents stay mounted when moved.").FontSize(12).Muted().Truncate().WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(18), NoShrink: true}), fluidui.Text("nested-info", "Horizontal and vertical nesting.").FontSize(12).Muted().Truncate().WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(18), NoShrink: true}), fluidui.Text("escape-info", "Escape cancels a pending drag.").FontSize(12).Muted().Truncate().WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(18), NoShrink: true})), MinWidth: 200},
	}
	root := fluidui.VerticalSplit("main-rows", .69,
		fluidui.HorizontalSplit("upper-columns", .20, fluidui.TabGroup("layers-group", "layers", "layers", "structure"),
			fluidui.HorizontalSplit("canvas-inspector", .69, fluidui.TabGroup("documents", "composition", "composition", "notes"), fluidui.TabGroup("inspector", "properties", "properties", "color"))),
		fluidui.HorizontalSplit("lower-columns", .55, fluidui.TabGroup("assets-group", "assets", "assets", "history"),
			fluidui.HorizontalSplit("lower-tools", .48, fluidui.TabGroup("navigator-group", "navigator", "navigator"), fluidui.TabGroup("workspace-group", "brush", "brush"))))
	ws, err := newWorkspace(panels, root)
	if err != nil {
		return nil, err
	}
	d.Workspace = ws
	initial, err := ws.SaveJSON()
	if err != nil {
		return nil, err
	}
	saved := append([]byte(nil), initial...)
	act := func(action func() error) func() {
		return func() {
			if err := action(); err != nil {
				d.status(err.Error())
			}
		}
	}
	menu := fluidui.NewDropdownMenu("workspace-menu", "Workspace", fluidui.DropdownMenuProps{Variant: fluidui.Ghost, Options: []fluidui.SelectOption{{Value: "save", Label: "Remember this layout"}, {Value: "restore", Label: "Restore remembered layout"}, {Kind: fluidui.MenuSeparator}, {Value: "reset", Label: "Reset arrangement"}, {Value: "reopen", Label: "Reopen hidden panels"}}, OnAction: func(v string) {
		var err error
		switch v {
		case "save":
			saved, err = ws.SaveJSON()
			d.status("Layout remembered for this session")
		case "restore":
			err = ws.RestoreJSON(saved)
		case "reset":
			err = ws.RestoreJSON(initial)
		case "reopen":
			for _, h := range ws.Layout().Hidden {
				for _, id := range h.Group.Tabs {
					if e := ws.Reopen(id); e != nil {
						err = e
					}
				}
			}
		}
		if err != nil {
			d.status(err.Error())
		}
	}})
	header := fluidui.NewFlex("workspace-header", fluidui.FlexStyle{Height: fluidui.Px(48), NoShrink: true, Padding: fluidui.Edges{Left: 16, Right: 12}, Gap: 12, AlignItems: fluidui.AlignCenter},
		fluidui.NewIcon("workspace-logo", lucide.Layers, fluidui.IconOptions{}), fluidui.NewText("workspace-brand", "FluidUI", fluidui.TextProps{Size: 19, Weight: 700}), menu,
		fluidui.Text("workspace-subtitle", "Workspace study").FontSize(12).Muted().Truncate().WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(18), NoShrink: true}).WithFlex(fluidui.FlexStyle{Grow: 1, MinWidth: fluidui.Px(0)}),
		fluidui.Button("workspace-reset", "Reset layout").Variant(fluidui.Ghost).OnClick(act(func() error { return ws.RestoreJSON(initial) })),
		fluidui.NewText("workspace-theme-label", "Dark", fluidui.TextProps{Truncate: true}), fluidui.Switch("workspace-theme").Checked(dark).OnChange(func(v bool) {
			d.Dark = v
			if d.OnTheme != nil {
				d.OnTheme(v)
			}
		}))
	header.Widget.Paint = func(r *fluidui.Renderer, b fluidui.Rect) {
		r.FillVerticalGradient(b, 0, r.Theme.Card, r.Theme.Background)
		r.Fill(fluidui.Rect{X: b.X, Y: b.Y + b.H - 1, W: b.W, H: 1}, 0, r.Theme.Border)
	}
	fluidui.RegisterPurePaint(uihost.Key{}, header.Widget.Paint)
	shell := fluidui.NewFlex("workspace-app", fluidui.FlexStyle{Direction: fluidui.Column}, header,
		fluidui.NewFlex("workspace-host", fluidui.FlexStyle{Grow: 1, MinHeight: fluidui.Px(0), Padding: fluidui.AllEdges(8)}),
		fluidui.NewFlex("workspace-footer", fluidui.FlexStyle{Height: fluidui.Px(28), NoShrink: true, Padding: fluidui.Edges{Left: 14, Right: 14}, AlignItems: fluidui.AlignCenter}, status))
	if err = d.UI.AddTree(shell); err != nil {
		return nil, err
	}
	if err = ws.Mount(d.UI, fluidui.DockMountOptions{ID: "fluidui-workspace", Parent: "workspace-host", Flex: fluidui.FlexStyle{Grow: 1, MinWidth: fluidui.Px(0), MinHeight: fluidui.Px(0)}}); err != nil {
		return nil, err
	}
	ws.OnEvent = func(e fluidui.DockEvent) {
		study.log(fmt.Sprintf("Layout %s %s", e.Kind, strings.Join(e.PanelIDs, ", ")))
	}
	d.UI.OnEvent = func(e fluidui.Event) {
		if e.Type == fluidui.DockError {
			d.status(fmt.Sprint(e.Value))
		}
	}
	return d, nil
}
func workspaceBody(id string, children ...fluidui.Element) fluidui.Element {
	return fluidui.NewFlex(id, fluidui.FlexStyle{Direction: fluidui.Column, Width: fluidui.Percent(100), Height: fluidui.Percent(100), Gap: 10, Padding: fluidui.AllEdges(14)}, children...)
}
func (s *workspaceStudy) log(message string) {
	s.events = append(s.events, message)
	if len(s.events) > 40 {
		s.events = s.events[len(s.events)-40:]
	}
	s.history.Text = strings.Join(s.events, "\n")
	s.demo.status(message)
}
