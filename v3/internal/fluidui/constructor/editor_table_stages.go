package constructor

import (
	"cmp"
	"slices"
	"strings"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
)

// A table bound to a data-source's rows, selected on the canvas, offers its row
// buttons for the data file's status fields as commands, for a person in the palette
// and an agent in one editor_run_command:
//
//	table-status-buttons:<field>   one button per choice, each hidden on the rows at it
//	table-next-stage:<field>       one button that names the next stage and moves to it

func init() { registerEditorCommands((*Editor).tableStageCommands) }

// tableStageCommands are the selected table's status and Next stage buttons, one pair
// for each field of its rows that has choices.
func (e *Editor) tableStageCommands() []EditorCommand {
	node := e.Document.Node(e.Document.Selected)
	if node == nil || node.Type != "table" || e.Preview {
		return nil
	}
	bindings, _ := node.Bindings()
	source := bindings["rows"].Source
	if !strings.HasSuffix(source, ".rows") {
		return nil
	}
	lists := e.previewLists(e.Document.CurrentWindow())
	prefix := strings.TrimSuffix(source, ".rows") + ".choices."
	var fields []string
	for name := range lists {
		if field, ok := strings.CutPrefix(name, prefix); ok && len(lists[name]) > 0 {
			fields = append(fields, field)
		}
	}
	slices.Sort(fields)
	id := node.ID
	var commands []EditorCommand
	for _, field := range fields {
		choices := lists[prefix+field]
		commands = append(commands, EditorCommand{
			ID: "table-status-buttons:" + field, Title: "Add a button per " + field + " to " + id, Group: CommandGroupActions,
			Keywords: []string{"row buttons", "status", "stage", field},
			Run: func() {
				var err error
				updated := e.Document.Update(id, "Add a button per "+field, func(n *viewdoc.Node) {
					if n.Props == nil {
						n.Props = map[string]any{}
					}
					err = viewdoc.AddStatusButtons(n.Props, field, choices)
				})
				e.report(cmp.Or(err, updated))
			},
		})
		next := EditorCommand{
			ID: "table-next-stage:" + field, Title: "Add a Next stage button for " + field + " to " + id, Group: CommandGroupActions,
			Keywords: []string{"row buttons", "next", "stage", field},
			Run: func() {
				var err error
				updated := e.Document.Update(id, "Add a Next stage button", func(n *viewdoc.Node) {
					if n.Props == nil {
						n.Props = map[string]any{}
					}
					err = viewdoc.AddNextStageButton(n.Props, field)
				})
				e.report(cmp.Or(err, updated))
			},
		}
		if len(viewdoc.Stages(choices)) < 2 {
			next.Disabled, next.DisabledReason = true, field+" has fewer than two stages before its outcomes: add a button per "+field+" instead"
		}
		commands = append(commands, next)
	}
	return commands
}
