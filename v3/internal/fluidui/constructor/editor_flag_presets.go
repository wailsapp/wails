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

// A yes or no field keeps a table's or list's rows by one choice too, as a date field's
// presets do (editor_where_presets.go): the rows it holds for, or those it does not,
// and a table tints the rows it holds for. For a person in the palette and an agent in
// one editor_run_command:
//
//	where-flag:<field>:yes   where-flag:back:no
//	highlight-flag:<field>   highlight-flag:breached
//
// A flag's choice takes the place of the other, and narrows any other where the node
// has; the heading follows (editor_view_headings.go): Spends not paid back.

func init() { registerEditorCommands((*Editor).flagPresetCommands) }

func (e *Editor) flagPresetCommands() []EditorCommand {
	node := e.Document.Node(e.Document.Selected)
	if !boundView(node) || e.Preview || !viewdoc.IsViewFile(e.Path) {
		return nil
	}
	bindings, _ := node.Bindings()
	name, _ := strings.CutSuffix(bindings["rows"].Source, ".rows")
	window := e.Document.CurrentWindow()
	if window == nil {
		return nil
	}
	object := datalogic.PreviewObjects(os.DirFS(filepath.Dir(e.Path)), ".", window.Root)[name]
	if object == nil {
		return nil
	}
	id := node.ID
	var commands []EditorCommand
	for _, field := range object.Fields {
		if field.Type != "bool" {
			continue
		}
		held := dataobject.ViewName(field.Name)
		clauses := []string{held, "not " + held}
		title := field.Title()
		for i, choice := range []struct{ slug, phrase, where string }{{"yes", "that are " + title, held}, {"no", "that are not " + title, "not " + held}} {
			commands = append(commands, EditorCommand{
				ID:    "where-flag:" + field.ID + ":" + choice.slug,
				Title: "Show " + id + "'s rows " + choice.phrase, Group: CommandGroupActions,
				Keywords: []string{"where", "filter", "yes", "no", "tick", title, []string{"ticked", "not ticked"}[i]},
				Run: func() {
					e.report(e.Document.Update(id, "Show rows "+choice.phrase, func(n *viewdoc.Node) {
						if n.Props == nil {
							n.Props = map[string]any{}
						}
						n.Props["where"] = withoutClauses(n.Props["where"], clauses, choice.where)
					}))
				},
			})
		}
		if node.Type != "table" {
			continue
		}
		commands = append(commands, EditorCommand{
			ID:    "highlight-flag:" + field.ID,
			Title: "Highlight " + id + "'s rows that are " + title, Group: CommandGroupActions,
			Keywords: []string{"highlight", "tint", "yes", "no", title},
			Run: func() {
				e.report(e.Document.Update(id, "Highlight rows that are "+title, func(n *viewdoc.Node) {
					if n.Props == nil {
						n.Props = map[string]any{}
					}
					rules := []any{map[string]any{"where": held, "tone": viewdoc.ToneWarning, "label": title}}
					existing, _ := viewdoc.ParseHighlightRules(n.Props["highlight"])
					for _, kept := range existing {
						if kept.Where != held {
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

// withoutClauses is where with more joined to it, once the parts that are one of
// clauses are taken out: a flag's yes in place of its no.
func withoutClauses(value any, clauses []string, more string) string {
	where, _ := value.(string)
	where = strings.TrimSpace(where)
	if slices.Contains(clauses, where) {
		return more
	}
	for _, clause := range clauses {
		for _, form := range []string{"(" + clause + ") and ", " and (" + clause + ")"} {
			where = strings.Replace(where, form, "", 1)
		}
	}
	if inner, found := strings.CutPrefix(where, "("); found && strings.HasSuffix(inner, ")") && !strings.Contains(inner, "(") {
		where = strings.TrimSuffix(inner, ")")
	}
	return datalogic.AndWhere(where, more)
}
