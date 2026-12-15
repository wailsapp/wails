// Command notes-data is the notes application again, on a database: the struct goes
// from the form to the store with nothing in between.
package main

import (
	"fmt"
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/data"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

// Note is the form, the row, the action's argument and the stored record.
type Note struct {
	ID    string
	Title string
	Body  string
}

func noteID(n Note) string { return n.ID }

func main() {
	db, err := data.OpenApp("wails-notes-data")
	if err != nil {
		log.Fatal(err)
	}
	notes, err := data.Open[Note](db)
	if err != nil {
		log.Fatal(err)
	}
	all, err := notes.Rows()
	if err != nil {
		log.Fatal(err)
	}
	current := fluidui.NewProperty(Note{})

	row := func(n Note) fluidui.Element {
		return fluidui.FlexColumn("row", fluidui.Text("title", n.Title).Weight(600), fluidui.Text("body", n.Body).FontSize(12)).Gap(2)
	}
	editing := fluidui.Computed(current, func(n Note) bool { return n.ID != "" })
	idle := fluidui.Computed(current, func(n Note) bool { return n.ID == "" })
	count := fluidui.Computed(all, func(rows []Note) string { return fmt.Sprint(len(rows), " notes") })
	title := fluidui.FieldOf(current, func(n *Note) *string { return &n.Title })
	body := fluidui.FieldOf(current, func(n *Note) *string { return &n.Body })

	content := func() fluidui.Element {
		return fluidui.FlexRow("root",
			fluidui.FlexColumn("side",
				fluidui.Button("new", "New note").OnClick(func() { current.Set(Note{ID: data.NewID()}) }),
				fluidui.List("notes", all, row).Key(noteID).Select(current).Grow(1),
				fluidui.Text("count", "").BindText(count).FontSize(12),
			).Width(fluidui.Px(280)).NoShrink().Gap(8).Padding(12),
			fluidui.Text("nothing", "Choose a note, or start a new one.").BindVisible(idle).Grow(1).Padding(24),
			fluidui.FormOf("note", current, notes.Put,
				fluidui.Field("title", fluidui.Input("title-input").BindValue(title)).Label("Title").Required(),
				fluidui.Field("body", fluidui.Textarea("body-input").BindValue(body).Height(fluidui.Px(320))).Label("Note"),
				fluidui.FlexRow("actions",
					fluidui.Button("save", "Save"),
					fluidui.Button("delete", "Delete").Variant(fluidui.Destructive).DoWith(fluidui.With(current, notes.Delete)),
				).Gap(8),
			).BindVisible(editing).Grow(1).Padding(24),
		)
	}

	app := application.New(application.Options{
		Name:       "Notes",
		Mac:        application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
		OnShutdown: func() { db.Close() },
	})
	app.Window.NewFluidWindow(application.FluidWindowOptions{
		Title: "Notes", Width: 900, Height: 600,
		Content: window.Content(content),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
