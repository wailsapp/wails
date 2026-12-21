// Package commandfixture supplies the same real command controller to native
// adapter probes. It does not replace semantic nodes or bypass action dispatch.
package commandfixture

import "github.com/wailsapp/wails/v3/pkg/fluidui"

const SearchID = "commands::input"

type Fixture struct {
	UI      *fluidui.UI
	Owner   *fluidui.Widget
	Invoked []string
}

func New() (*Fixture, error) {
	f := &Fixture{UI: fluidui.NewUI()}
	command := fluidui.NewCommand(fluidui.CommandProps{Options: fluidui.CommandOptions{
		Groups: []fluidui.CommandGroup{{ID: "file", Heading: "File"}},
		Items: []fluidui.CommandItem{
			{ID: "open", Text: "Open file", Group: "file"},
			{ID: "save", Text: "Save file", Group: "file"},
			{ID: "locked", Text: "Locked action", Group: "file", Disabled: true},
		},
	}, OnSelect: func(selection fluidui.CommandSelection) { f.Invoked = append(f.Invoked, selection.ID) }}).ID("commands").WithBounds(fluidui.Rect{X: 10, Y: 10, W: 320, H: 160})
	f.Owner = command.Widget
	if err := f.UI.AddTree(command); err != nil {
		return nil, err
	}
	if err := f.UI.Layout(fluidui.Rect{W: 400, H: 300}); err != nil {
		return nil, err
	}
	return f, nil
}

func (f *Fixture) Find(widgetID string) (fluidui.AccessibilityNode, bool) {
	for _, node := range f.UI.AccessibilityTree() {
		if node.WidgetID == widgetID {
			return node, true
		}
	}
	return fluidui.AccessibilityNode{}, false
}

func RowID(id string) string { return "commands::a11y:item:" + id }
