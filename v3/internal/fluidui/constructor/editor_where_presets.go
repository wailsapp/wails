package constructor

import (
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/wailsapp/wails/v3/internal/datalogic"
	"github.com/wailsapp/wails/v3/internal/dataobject"
	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
)

// A table or list bound to a data-source's rows, selected on the canvas, keeps the
// rows of a period by one choice rather than a where typed out: Today, This week, This
// month, Last 30 days or Overdue, of each of its rows' time fields
// (datalogic.DatePresets), for a person in the palette and an agent in one
// editor_run_command:
//
//	where-preset:<field>:<preset>   where-preset:due:this-week
//
// A preset takes the place of another of the same field's, and narrows any other
// where the node has.

func init() { registerEditorCommands((*Editor).wherePresetCommands) }

func (e *Editor) wherePresetCommands() []EditorCommand {
	node := e.Document.Node(e.Document.Selected)
	if node == nil || (node.Type != "table" && node.Type != "list") || e.Preview || !viewdoc.IsViewFile(e.Path) {
		return nil
	}
	bindings, _ := node.Bindings()
	name, bound := strings.CutSuffix(bindings["rows"].Source, ".rows")
	window := e.Document.CurrentWindow()
	if !bound || window == nil {
		return nil
	}
	object := datalogic.PreviewObjects(os.DirFS(filepath.Dir(e.Path)), ".", window.Root)[name]
	if object == nil {
		return nil
	}
	id := node.ID
	var commands []EditorCommand
	for _, field := range object.Fields {
		presets := datalogic.DatePresets(object, field.ID)
		wheres := make([]string, len(presets))
		for i, preset := range presets {
			wheres[i] = preset.Where
		}
		for _, preset := range presets {
			commands = append(commands, EditorCommand{
				ID:    "where-preset:" + field.ID + ":" + strings.ReplaceAll(strings.ToLower(preset.Label), " ", "-"),
				Title: "Show " + id + "'s rows with " + field.Title() + " " + presetPhrase(preset.Label), Group: CommandGroupActions,
				Keywords: []string{"where", "filter", "date", "period", preset.Label, field.Title()},
				Run: func() {
					e.report(e.Document.Update(id, "Show "+preset.Label, func(n *viewdoc.Node) {
						if n.Props == nil {
							n.Props = map[string]any{}
						}
						where, _ := n.Props["where"].(string)
						if slices.Contains(wheres, strings.TrimSpace(where)) {
							where = ""
						}
						n.Props["where"] = datalogic.AndWhere(where, preset.Where)
					}))
				},
			})
		}
	}
	if node.Type == "table" {
		commands = append(commands, e.overdueHighlightCommands(id, object)...)
	}
	return commands
}

// overdueHighlightCommands mark a table's overdue rows, for each of its rows' time
// fields: past and not finished (datalogic.OverdueHighlight), first of its highlights
// so it wins over the others, in place of another Overdue rule.
//
//	highlight-overdue:<field>   highlight-overdue:due
func (e *Editor) overdueHighlightCommands(id string, object *dataobject.Object) []EditorCommand {
	var commands []EditorCommand
	for _, field := range object.Fields {
		rule, ok := datalogic.OverdueHighlight(object, field.ID)
		if !ok {
			continue
		}
		commands = append(commands, EditorCommand{
			ID:    "highlight-overdue:" + field.ID,
			Title: "Highlight " + id + "'s overdue rows by " + field.Title(), Group: CommandGroupActions,
			Keywords: []string{"highlight", "overdue", "late", "tint", field.Title()},
			Run: func() {
				e.report(e.Document.Update(id, "Highlight overdue rows", func(n *viewdoc.Node) {
					if n.Props == nil {
						n.Props = map[string]any{}
					}
					rules := []any{rule}
					existing, _ := viewdoc.ParseHighlightRules(n.Props["highlight"])
					for _, kept := range existing {
						if kept.Label != "Overdue" {
							rules = append(rules, map[string]any{"where": kept.Where, "tone": kept.Tone, "label": kept.Label})
						}
					}
					n.Props["highlight"] = rules
				}))
			},
		})
	}
	return commands
}

// presetPhrase is how a command names a preset after a field: Due on this week, Due on
// in the last 30 days, and Overdue as past and not finished.
func presetPhrase(label string) string {
	switch label {
	case "Overdue":
		return "past, not finished"
	case "Last 30 days":
		return "in the last 30 days"
	}
	return strings.ToLower(label)
}
