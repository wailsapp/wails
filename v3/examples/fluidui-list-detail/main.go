package main

import (
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

// Contact is one entry in the list. Replace it with what your application lists.
type Contact struct {
	ID, Name, Role, Email, Phone string
}

var contacts = []Contact{
	{"ada", "Ada Lovelace", "Analyst", "ada@example.com", "+44 20 7946 0001"},
	{"grace", "Grace Hopper", "Compiler author", "grace@example.com", "+1 202 555 0102"},
	{"alan", "Alan Turing", "Mathematician", "alan@example.com", "+44 20 7946 0003"},
	{"katherine", "Katherine Johnson", "Navigator", "katherine@example.com", "+1 757 555 0104"},
	{"edsger", "Edsger Dijkstra", "Programmer", "edsger@example.com", "+31 20 555 0105"},
}

func find(id string) Contact {
	for _, c := range contacts {
		if c.ID == id {
			return c
		}
	}
	return Contact{Name: "Nobody chosen"}
}

func main() {
	selected := fluidui.NewProperty(contacts[0].ID)
	field := func(get func(Contact) string) fluidui.Ref[string] {
		return fluidui.Computed(selected, func(id string) string { return get(find(id)) })
	}
	name, role := field(func(c Contact) string { return c.Name }), field(func(c Contact) string { return c.Role })
	email, phone := field(func(c Contact) string { return c.Email }), field(func(c Contact) string { return c.Phone })

	content := func() fluidui.Element {
		var nodes []fluidui.TreeNode
		for _, c := range contacts {
			nodes = append(nodes, fluidui.TreeNode{ID: c.ID, Text: c.Name, Icon: lucide.User, Detail: c.Role})
		}
		list := fluidui.FlexColumn(
			fluidui.Text("Contacts").ID("list-title").Weight(600).Padding(4, 8),
			fluidui.NewTreeView(fluidui.TreeViewOptions{Nodes: nodes, Selected: contacts[0].ID, RowHeight: 36}).ID("list").
				BindValue(selected).Grow(1),
		).ID("list-pane").Gap(8).Padding(12)

		row := func(id, label string, value fluidui.Ref[string]) fluidui.Element {
			return fluidui.FlexRow(
				fluidui.Text(label).ID(id+"-label").Muted().Width(fluidui.Px(80)),
				fluidui.Text("").ID(id+"-value").BindText(value),
			).ID(id).Gap(12)
		}
		detail := fluidui.FlexColumn(
			fluidui.Text("").ID("name").BindText(name).FontSize(24).Weight(600),
			fluidui.Text("").ID("role").BindText(role).Muted(),
			fluidui.NewSeparator().ID("rule").Margin(8, 0),
			row("email", "Email", email),
			row("phone", "Phone", phone),
		).ID("detail-pane").Gap(8).Padding(24)

		return fluidui.NewResizable(fluidui.ResizableProps{
			Options: fluidui.ResizableOptions{
				WithHandle: true,
				Panels:     map[string]fluidui.ResizablePanelOptions{"list-pane": {Size: 34, MinSize: 20, MaxSize: 60}},
			},
		}, list, detail).ID("split").Fill()
	}

	app := application.New(application.Options{
		Name: "fluidui-list-detail",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "fluidui-list-detail", Width: 860, Height: 560, MinWidth: 560, MinHeight: 360,
		Content: window.Content(content),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
