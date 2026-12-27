package importer

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
)

// Data converts what a views project keeps as data rather than in its views: a
// project's tables, its rules, events and timers, and the parts of nodes that read
// or write them. Skip is the converter that carries none of it over and says so.
type Data interface {
	// Project is given the project's data keys that hold anything: "database",
	// "rules", "events" and "timers". It returns the files to write into the views
	// folder, such as data/<object>.data.json, by slash-separated path.
	Project(keys map[string]json.RawMessage) (files map[string][]byte, notes []Note, err error)
	// Node sees each node before its properties are checked, and removes from
	// node.Props, or node.Extra, what it has carried over: for example a table's
	// source, once the table shows a data-source's rows. A property it leaves is
	// reported as NeedsData.
	Node(view string, node *viewdoc.Node) []Note
}

// RootData is a Data converter that also sees each converted view's root, once its
// nodes are done: to put what they need in it, such as the data-sources that a
// view's forms and tables use.
type RootData interface {
	Data
	Root(view string, root *viewdoc.Node) []Note
}

// ConfigData is a Data converter that reads the project's settings before its data,
// for what they say of it, such as the currency its money is in.
type ConfigData interface {
	Data
	Config(config json.RawMessage)
}

// Skip is the Data converter that carries no data over. It reports each table, with
// its columns and sample rows, and each rule, event and timer, so that nothing goes
// without a word.
type Skip struct{}

// The reasons Skip gives: tables become data objects, and rules, events and timers
// whatever runs on them.
const (
	tableReason = "tables are not carried over yet: each becomes a data object in views/data"
	ruleReason  = "rules, events and timers are not carried over yet: they become what runs on the data objects"
)

// Project reports what it was given.
func (Skip) Project(keys map[string]json.RawMessage) (map[string][]byte, []Note, error) {
	var notes []Note
	for _, key := range slices.Sorted(maps.Keys(keys)) {
		raw := keys[key]
		switch key {
		case "database":
			notes = append(notes, skippedTables(raw)...)
		default:
			var list []map[string]any
			if json.Unmarshal(raw, &list) != nil {
				notes = append(notes, Note{Kind: NeedsData, Property: key, Reason: ruleReason})
				continue
			}
			for i, item := range list {
				name := fmt.Sprintf("%s[%d]", key, i)
				for _, field := range []string{"name", "id", "event"} {
					if text, ok := item[field].(string); ok && text != "" {
						name = fmt.Sprintf("%s %q", key, text)
						break
					}
				}
				notes = append(notes, Note{Kind: NeedsData, Property: name, Reason: ruleReason})
			}
		}
	}
	return nil, notes, nil
}

// Node carries nothing over.
func (Skip) Node(string, *viewdoc.Node) []Note { return nil }

// skippedTables writes a note for each table of a project's database.
func skippedTables(raw json.RawMessage) []Note {
	var database struct {
		Tables []struct {
			Name       string            `json:"name"`
			ID         string            `json:"id"`
			Columns    []json.RawMessage `json:"columns"`
			Computed   []json.RawMessage `json:"computedColumns"`
			SampleRows []json.RawMessage `json:"sampleRows"`
		} `json:"tables"`
	}
	if json.Unmarshal(raw, &database) != nil {
		return []Note{{Kind: NeedsData, Property: "database", Reason: tableReason}}
	}
	notes := make([]Note, 0, len(database.Tables))
	for _, table := range database.Tables {
		what := fmt.Sprintf("%d columns", len(table.Columns))
		if len(table.Computed) > 0 {
			what += fmt.Sprintf(", %d computed", len(table.Computed))
		}
		if len(table.SampleRows) > 0 {
			what += fmt.Sprintf(" and %d sample rows", len(table.SampleRows))
		}
		notes = append(notes, Note{Kind: NeedsData, Property: "table " + cmp(table.Name, table.ID), Reason: what + "; " + tableReason})
	}
	return notes
}

// ConditionData is a Data converter that carries a condition counting a table's rows:
// it gives the name of the data-source that holds them in the view, which the view
// then has, or says why it cannot.
type ConditionData interface {
	Data
	CountSource(view string, c viewdoc.Condition) (source, reason string)
}
