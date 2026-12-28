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
	status := fluidui.Text("Drag a tab to reorder · Drop at an edge to split · Esc cancels · Empty title bar moves a group").ID("workspace-status").FontSize(12).Muted().Truncate().WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(18), NoShrink: true})
	d.message = status.Widget
	history := fluidui.NewText("Workspace opened", fluidui.TextProps{Size: 12}).ID("workspace-history").WithFlex(fluidui.FlexStyle{Grow: 1, MinHeight: fluidui.Px(120)})
	study.history = history.Widget
	panels := []fluidui.DockPanel{
		{ID: "layers", Title: "Layers", Content: study.layers(), MinWidth: 190},
		{ID: "structure", Title: "Layout", Content: workspaceBody("layout-help", fluidui.NewText("A workspace that stays yours", fluidui.TextProps{Size: 16, Weight: 600, Truncate: true}).ID("layout-heading"), fluidui.Text("Drag a tab into another tab bar.").ID("help-1").FontSize(12).Muted().Truncate().WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(18), NoShrink: true}), fluidui.Text("Drop on an edge to nest a split.").ID("help-2").FontSize(12).Muted().Truncate().WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(18), NoShrink: true}), fluidui.Text("Drag empty title-bar space to move all tabs.").ID("help-3").FontSize(12).Muted().Truncate().WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(18), NoShrink: true}), fluidui.Text("Maximize a group; overlapping squares restore it.").ID("help-4").FontSize(12).Muted().Truncate().WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(18), NoShrink: true}), fluidui.Text("Resize dividers with arrow keys.").ID("help-5").FontSize(12).Muted().Truncate().WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(18), NoShrink: true}))},
		{ID: "composition", Title: "Composition", Content: study.canvas(), MinWidth: 240, MinHeight: 160, Unclosable: true},
		{ID: "notes", Title: "Notes", Content: workspaceBody("notes-body", fluidui.NewText("Working notes", fluidui.TextProps{Size: 16, Weight: 600, Truncate: true}).ID("notes-heading"), fluidui.Textarea().ID("workspace-notes").Value("FluidUI / Workspace study\n\nReorder this tab, dock it beside the canvas, or nest it beneath the inspector.\n\nYour text, selection and scroll position stay with this panel.").WithFlex(fluidui.FlexStyle{Grow: 1, MinHeight: fluidui.Px(180)}))},
		{ID: "properties", Title: "Properties", Content: study.properties(), MinWidth: 240},
		{ID: "color", Title: "Colour", Content: workspaceBody("color-body", colorEditor("workspace-color", study.tint, func(c color.NRGBA) { study.tint = c; study.log("Changed composition colour") }))},
		{ID: "assets", Title: "Swatches", Content: study.assets(), MinWidth: 200},
		{ID: "history", Title: "History", Content: workspaceBody("history-body", history)},
		{ID: "navigator", Title: "Navigator", Content: workspaceBody("navigator-body", study.keyed(fluidui.NewCustom(study.paintComposition).ID("navigator-preview").WithFlex(fluidui.FlexStyle{Grow: 1, MinHeight: fluidui.Px(110)})), fluidui.Text("Live view of the composition").ID("navigator-hint").FontSize(12).Muted().Truncate().WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(18), NoShrink: true})), MinWidth: 160},
		{ID: "brush", Title: "Workspace", Content: workspaceBody("workspace-controls", fluidui.NewText("Panel behaviour", fluidui.TextProps{Size: 16, Weight: 600, Truncate: true}).ID("workspace-settings-title"), fluidui.Text("Drag preview opacity · 50%").ID("drag-opacity-info").FontSize(12).Muted().Truncate().WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(18), NoShrink: true}), fluidui.Text("Contents stay mounted when moved.").ID("retained-info").FontSize(12).Muted().Truncate().WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(18), NoShrink: true}), fluidui.Text("Horizontal and vertical nesting.").ID("nested-info").FontSize(12).Muted().Truncate().WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(18), NoShrink: true}), fluidui.Text("Escape cancels a pending drag.").ID("escape-info").FontSize(12).Muted().Truncate().WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(18), NoShrink: true})), MinWidth: 200},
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
	menu := fluidui.NewDropdownMenu("Workspace", fluidui.DropdownMenuProps{Variant: fluidui.Ghost, Options: []fluidui.SelectOption{{Value: "save", Label: "Remember this layout"}, {Value: "restore", Label: "Restore remembered layout"}, {Kind: fluidui.MenuSeparator}, {Value: "reset", Label: "Reset arrangement"}, {Value: "reopen", Label: "Reopen hidden panels"}}, OnAction: func(v string) {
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
	}}).ID("workspace-menu")
	header := fluidui.NewFlex(fluidui.FlexStyle{Height: fluidui.Px(48), NoShrink: true, Padding: fluidui.Edges{Left: 16, Right: 12}, Gap: 12, AlignItems: fluidui.AlignCenter},
		fluidui.NewIcon(lucide.Layers, fluidui.IconOptions{}).ID("workspace-logo"), fluidui.NewText("FluidUI", fluidui.TextProps{Size: 19, Weight: 700}).ID("workspace-brand"), menu,
		fluidui.Text("Workspace study").ID("workspace-subtitle").FontSize(12).Muted().Truncate().WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(18), NoShrink: true}).WithFlex(fluidui.FlexStyle{Grow: 1, MinWidth: fluidui.Px(0)}),
		fluidui.Button("Reset layout").ID("workspace-reset").Variant(fluidui.Ghost).OnClick(act(func() error { return ws.RestoreJSON(initial) })),
		fluidui.NewText("Dark", fluidui.TextProps{Truncate: true}).ID("workspace-theme-label"), fluidui.Switch().ID("workspace-theme").Checked(dark).OnChange(func(v bool) {
			d.Dark = v
			if d.OnTheme != nil {
				d.OnTheme(v)
			}
		})).ID("workspace-header")
	header.Widget.Paint = func(r *fluidui.Renderer, b fluidui.Rect) {
		r.FillVerticalGradient(b, 0, r.Theme.Card, r.Theme.Background)
		r.Fill(fluidui.Rect{X: b.X, Y: b.Y + b.H - 1, W: b.W, H: 1}, 0, r.Theme.Border)
	}
	fluidui.RegisterPurePaint(uihost.Key{}, header.Widget.Paint)
	shell := fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column}, header,
		fluidui.NewFlex(fluidui.FlexStyle{Grow: 1, MinHeight: fluidui.Px(0), Padding: fluidui.AllEdges(8)}).ID("workspace-host"),
		fluidui.NewFlex(fluidui.FlexStyle{Height: fluidui.Px(28), NoShrink: true, Padding: fluidui.Edges{Left: 14, Right: 14}, AlignItems: fluidui.AlignCenter}, status).ID("workspace-footer")).ID("workspace-app")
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
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Width: fluidui.Percent(100), Height: fluidui.Percent(100), Gap: 10, Padding: fluidui.AllEdges(14)}, children...).ID(id)
}
func (s *workspaceStudy) log(message string) {
	s.events = append(s.events, message)
	if len(s.events) > 40 {
		s.events = s.events[len(s.events)-40:]
	}
	s.history.Text = strings.Join(s.events, "\n")
	s.demo.status(message)
}
