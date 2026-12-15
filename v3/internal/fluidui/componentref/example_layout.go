package componentref

import (
	"fmt"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/flow"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
)

func flexExample() fluidui.Element {
	return fluidui.NewFlex("release", fluidui.FlexStyle{Direction: fluidui.Column, Gap: 16},
		// A row: the title takes the free space and the buttons keep their size.
		fluidui.NewFlex("release-header", fluidui.FlexStyle{AlignItems: fluidui.AlignCenter, Gap: 8},
			fluidui.NewText("release-title", "Release 2.4", fluidui.TextProps{Size: 18, Weight: 600}).WithFlex(fluidui.FlexStyle{Grow: 1}),
			fluidui.NewButton("share", "Share", fluidui.ButtonProps{Variant: fluidui.Ghost, Icons: fluidui.IconSlots{Leading: lucide.Share2}}),
			fluidui.NewButton("publish", "Publish", fluidui.ButtonProps{})),
		// Wrap lets the tags continue on the next line when they run out of room.
		fluidui.NewFlex("release-tags", fluidui.FlexStyle{Wrap: fluidui.Wrap, Gap: 6},
			fluidui.NewBadge("tag-1", "performance", fluidui.Secondary),
			fluidui.NewBadge("tag-2", "accessibility", fluidui.Secondary),
			fluidui.NewBadge("tag-3", "windows", fluidui.Outline),
			fluidui.NewBadge("tag-4", "macos", fluidui.Outline),
			fluidui.NewBadge("tag-5", "linux", fluidui.Outline),
			fluidui.NewBadge("tag-6", "breaking change", fluidui.Destructive)),
		fluidui.NewSeparator("release-rule"),
		// Justify spreads the free space between the items.
		fluidui.NewFlex("release-footer", fluidui.FlexStyle{Justify: fluidui.SpaceBetween, AlignItems: fluidui.AlignCenter},
			fluidui.NewText("release-date", "Released 12 November", fluidui.TextProps{Size: 12}),
			fluidui.NewText("release-size", "18.4 MB", fluidui.TextProps{Size: 12})))
}

func gridExample() fluidui.Element {
	card := func(id, title, value string) fluidui.Element {
		return fluidui.NewCard(id, fluidui.CardProps{Title: title}, fluidui.NewText(id+"-value", value, fluidui.TextProps{Size: 22, Weight: 600}))
	}
	return fluidui.NewGrid("stats", fluidui.GridStyle{
		// Three equal columns.
		Columns: []fluidui.GridTrack{fluidui.FractionTrack(1), fluidui.FractionTrack(1), fluidui.FractionTrack(1)},
	},
		card("visitors", "Visitors", "12,480"),
		card("orders", "Orders", "342"),
		card("revenue", "Revenue", "$9,120"),
		// This card starts in column one and runs to the end of the row.
		fluidui.NewCard("summary", fluidui.CardProps{Title: "Summary"},
			fluidui.NewText("summary-text", "Traffic is up 8% on last week.", fluidui.TextProps{})).
			InGrid(fluidui.GridCell{Column: 1, ColumnSpan: -1})).
		WithFlex(fluidui.FlexStyle{Gap: 12})
}

func scrollAreaExample() fluidui.Element {
	status := fluidui.NewText("scroll-status", "Scroll the list", fluidui.TextProps{})
	list := fluidui.NewFlex("versions", fluidui.FlexStyle{Direction: fluidui.Column, Gap: 4, Padding: fluidui.AllEdges(8)})
	for i := range 30 {
		list = list.WithChildren(fluidui.NewText(fmt.Sprintf("version-%d", i), fmt.Sprintf("Version 2.%d.0", 30-i), fluidui.TextProps{}))
	}
	return fluidui.NewFlex("scroll-example", fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewScrollArea("changelog", fluidui.ScrollAreaProps{
			Variant:  fluidui.Outline,
			OnScroll: func(offset fluidui.ScrollOffset) { status.Widget.Text = fmt.Sprintf("Scrolled %.0f px", offset.Y) },
		}, list).WithFlex(fluidui.FlexStyle{Height: fluidui.Px(180)}),
		status)
}

func resizableExample() fluidui.Element {
	return fluidui.NewResizable("panes", fluidui.ResizableProps{
		Options: fluidui.ResizableOptions{
			WithHandle: true,
			// Sizes are percentages, keyed by the panel's ID.
			Panels: map[string]fluidui.ResizablePanelOptions{
				"folders": {Size: 35, MinSize: 20, MaxSize: 60},
			},
		},
	},
		fluidui.NewCard("folders", fluidui.CardProps{Title: "Folders", Description: "Drag the divider."},
			fluidui.NewText("folders-text", "Inbox, Sent, Drafts", fluidui.TextProps{})),
		fluidui.NewCard("message", fluidui.CardProps{Title: "Message", Description: "Or focus it and use the arrow keys."},
			fluidui.NewText("message-text", "Hello, the new build is ready for review.", fluidui.TextProps{}))).
		WithFlex(fluidui.FlexStyle{Height: fluidui.Px(180)})
}

// A workspace is added to a live UI, inside the element named parent.
func dockWorkspaceExample(u *fluidui.UI, parent string) error {
	// Each panel's content is an ordinary element.
	pad := func(id, text string) fluidui.Element {
		return fluidui.NewFlex(id, fluidui.FlexStyle{Padding: fluidui.AllEdges(12)}, fluidui.NewText(id+"-text", text, fluidui.TextProps{}))
	}
	ws, err := fluidui.NewWorkspace([]fluidui.DockPanel{
		{ID: "files", Title: "Files", Icon: lucide.Folder, Content: pad("files-body", "main.go, notes.md")},
		{ID: "main.go", Title: "main.go", Content: pad("main-body", "package main")},
		{ID: "notes.md", Title: "notes.md", Content: pad("notes-body", "# Release notes")},
		{ID: "console", Title: "Console", Icon: lucide.Terminal, Content: pad("console-body", "$ go build ./...")},
	},
		// A tree of splits and tab groups. Every panel appears in exactly one group.
		fluidui.HorizontalSplit("root", 0.3,
			fluidui.TabGroup("sidebar", "files", "files"),
			fluidui.VerticalSplit("main", 0.65,
				fluidui.TabGroup("editor", "main.go", "main.go", "notes.md"),
				fluidui.TabGroup("bottom", "console", "console"))))
	if err != nil {
		return err
	}
	// Mount adds the workspace, with its tabs and splitters, inside parent.
	return ws.Mount(u, fluidui.WorkspaceProps{ID: "workspace", Parent: parent, Flex: fluidui.FlexStyle{Grow: 1}})
}

func directionExample() fluidui.Element {
	return fluidui.NewDirection("rtl", fluidui.RightToLeft,
		fluidui.NewFlex("rtl-form", fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, Padding: fluidui.AllEdges(8)},
			fluidui.NewText("rtl-label", "اسم المستخدم", fluidui.TextProps{}),
			fluidui.NewInput("rtl-name", fluidui.InputProps{Placeholder: "اكتب اسمك"}),
			// A row runs from the right, and "start" is the right edge.
			fluidui.NewFlex("rtl-actions", fluidui.FlexStyle{Gap: 8},
				fluidui.NewButton("rtl-save", "حفظ", fluidui.ButtonProps{}),
				fluidui.NewButton("rtl-cancel", "إلغاء", fluidui.ButtonProps{Variant: fluidui.Outline}))))
}

func panZoomExample() fluidui.Element {
	var surface *fluidui.PanZoom
	canvas := fluidui.NewPanZoom("canvas", fluidui.PanZoomOptions{
		Viewport: flow.Viewport{X: 40, Y: 30, Zoom: 1},
		MinZoom:  0.25,
		MaxZoom:  4,
	}).Into(&surface).WithFlex(fluidui.FlexStyle{Height: fluidui.Px(260)})
	// The content is an ordinary widget tree; the viewport moves and scales it.
	poster := fluidui.NewCard("poster", fluidui.CardProps{Layout: &fluidui.FlexStyle{Direction: fluidui.Column, Gap: 8, Padding: fluidui.AllEdges(16), Width: fluidui.Px(280)}},
		fluidui.NewTypography("poster-title", "Launch poster", fluidui.TypographyProps{Style: fluidui.Heading4}),
		fluidui.NewText("poster-text", "Scroll to zoom, drag the background to pan.", fluidui.TextProps{}))
	poster.Widget.Transform = surface.ContentTransform()
	surface.SetContent("poster")
	return canvas.WithChildren(poster)
}
