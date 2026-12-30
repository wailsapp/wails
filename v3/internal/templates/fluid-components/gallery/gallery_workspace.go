package gallery

import (
	"fmt"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func (d *Demo) workspaceSection() fluidui.Element {
	return section("dock-workspace", "Dockable Workspace", "Move tabs, resize splits and keep your edits", 760, 440)
}

func (d *Demo) addGalleryWorkspace() error {
	notes := fluidui.Textarea().ID("gallery-workspace-notes").Value("Working notes\n\nEdit this text, then move or close its panel.\nYour edits stay when the panel reopens or the layout resets.").
		WithFlex(fluidui.FlexStyle{Grow: 1, MinWidth: fluidui.Px(0), MinHeight: fluidui.Px(120)})
	layers := []fluidui.Element{fluidui.Text("Visible layers").ID("gallery-workspace-layers-caption").FontSize(12).Muted().Truncate().WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(18), NoShrink: true})}
	for i, name := range []string{"Artwork", "Guides", "Background"} {
		id := fmt.Sprintf("gallery-workspace-layer-%d", i)
		check := fluidui.Checkbox().ID(id).Checked(i != 1).OnChange(func(bool) { d.status(name + " visibility changed") })
		check.Widget.Accessibility = &fluidui.AccessibilityOptions{Label: &name}
		layers = append(layers, row(id+"-row", check, fluidui.NewText(name, fluidui.TextProps{Truncate: true}).ID(id+"-label")))
	}
	panels := []fluidui.DockPanel{
		{ID: "gallery-notes", Title: "Notes", MinWidth: 200, Content: workspaceBody("gallery-workspace-notes-body", notes)},
		{ID: "gallery-help", Title: "Help", Unclosable: true, MinWidth: 200, Content: workspaceBody("gallery-workspace-help-body",
			fluidui.NewText("Arrange panels", fluidui.TextProps{Size: 16, Weight: 600, Truncate: true}).ID("gallery-workspace-help-title"),
			fluidui.NewText("Drag tabs to move.", fluidui.TextProps{Truncate: true}).ID("gallery-workspace-help-move"),
			fluidui.NewText("Drop at an edge to split.", fluidui.TextProps{Truncate: true}).ID("gallery-workspace-help-split"),
			fluidui.NewText("Drag dividers to resize.", fluidui.TextProps{Truncate: true}).ID("gallery-workspace-help-resize"),
			fluidui.NewText("Close hides a panel.", fluidui.TextProps{Truncate: true}).ID("gallery-workspace-help-close"),
			fluidui.NewText("Reopen brings it back.", fluidui.TextProps{Truncate: true}).ID("gallery-workspace-help-reopen"),
			fluidui.NewText("Reset keeps your edits.", fluidui.TextProps{Truncate: true}).ID("gallery-workspace-help-reset"))},
		{ID: "gallery-layers", Title: "Layers", MinWidth: 150, Content: workspaceBody("gallery-workspace-layers-body", layers...)},
	}
	ws, err := newWorkspace(panels, fluidui.HorizontalSplit("gallery-workspace-split", .62,
		fluidui.TabGroup("gallery-documents", "gallery-notes", "gallery-notes", "gallery-help"),
		fluidui.TabGroup("gallery-inspector", "gallery-layers", "gallery-layers")))
	if err != nil {
		return err
	}
	initial, err := ws.SaveJSON()
	if err != nil {
		return err
	}
	saved := initial
	action := func(message string, run func() error) func() {
		return func() {
			if err := run(); err != nil {
				d.status(err.Error())
				return
			}
			d.status(message)
		}
	}
	toolbar := row("gallery-workspace-actions",
		fluidui.Button("Remember").ID("gallery-workspace-remember").Variant(fluidui.Secondary).WithTooltip("Remember this arrangement for the session").OnClick(action("Workspace layout remembered for this session", func() error {
			data, err := ws.SaveJSON()
			if err == nil {
				saved = data
			}
			return err
		})),
		fluidui.Button("Restore").ID("gallery-workspace-restore").Variant(fluidui.Secondary).WithTooltip("Restore the remembered arrangement").OnClick(action("Remembered workspace layout restored", func() error { return ws.RestoreJSON(saved) })),
		fluidui.Button("Reset").ID("gallery-workspace-reset").Variant(fluidui.Ghost).WithTooltip("Restore the starting arrangement; keep all edits").OnClick(action("Workspace layout reset; edits retained", func() error { return ws.RestoreJSON(initial) })),
		fluidui.Button("Reopen").ID("gallery-workspace-reopen").Variant(fluidui.Ghost).WithTooltip("Reopen all closed panels").OnClick(action("Closed workspace panels reopened", func() error {
			for _, hidden := range ws.Layout().Hidden {
				for _, id := range hidden.Group.Tabs {
					if err := ws.Reopen(id); err != nil {
						return err
					}
				}
			}
			return nil
		})))
	toolbar.Widget.Parent = "dock-workspace::body"
	toolbar.Widget.Flex.NoShrink = true
	if err := d.UI.AddTree(toolbar); err != nil {
		return err
	}
	if err := ws.Mount(d.UI, fluidui.DockMountOptions{ID: "gallery-workspace", Parent: "dock-workspace::body", Flex: fluidui.FlexStyle{Grow: 1, MinWidth: fluidui.Px(0), MinHeight: fluidui.Px(0)}}); err != nil {
		return err
	}
	d.Workspace = ws
	ws.OnEvent = func(event fluidui.DockEvent) { d.status("Workspace " + string(event.Kind)) }
	return nil
}
