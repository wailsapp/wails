package constructor

import (
	"fmt"
	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"strings"
)

// buildDatabaseInspector renders the database definition in a constructor.json
// file. Nothing generates from it any more; it stays editable so existing
// projects keep their data. Every operation is an undoable document edit, and
// invalid schemas are reported here without rejecting a save.
func (e *Editor) buildDatabaseInspector(parent string, width float64) error {
	root := &fluidui.Widget{ID: "editor:inspector", Parent: parent, Kind: fluidui.FlexKind, Bounds: fluidui.Rect{X: 12, Y: 10, W: width}, Flex: &fluidui.FlexStyle{Direction: fluidui.Column, Width: fluidui.Px(width)}}
	defs := []*fluidui.Widget{root}
	y := 0.0
	addText := func(id, text string, size, height float64, weight int) {
		defs = append(defs, &fluidui.Widget{ID: id, Parent: root.ID, Kind: fluidui.TextKind, Text: text, Size: size, Weight: weight, Flex: absolute(0, y, width, height)})
		y += height + 3
	}
	addButton := func(id, text string, height float64, action func()) {
		defs = append(defs, &fluidui.Widget{ID: id, Parent: root.ID, Kind: fluidui.ButtonKind, Text: text, Variant: fluidui.Outline, Flex: absolute(0, y, width, height), OnEvent: func(ev fluidui.Event) {
			if ev.Type == fluidui.Click {
				action()
			}
		}})
		y += height + 4
	}
	addInput := func(id, label, value string, change func(string)) {
		defs = append(defs, &fluidui.Widget{ID: id + ":label", Parent: root.ID, Kind: fluidui.TextKind, Text: label, Size: 10, Weight: 500, Flex: absolute(0, y, width, 17)})
		y += 19
		field := &fluidui.Widget{ID: id, Parent: root.ID, Kind: fluidui.InputKind, Text: value, Flex: absolute(0, y, width, 30)}
		field.OnEvent = func(ev fluidui.Event) {
			if ev.Type == fluidui.Change {
				change(fmt.Sprint(ev.Value))
			}
		}
		defs = append(defs, field)
		y += 34
	}
	addFlag := func(id, label string, checked bool, change func(bool)) {
		flag := &fluidui.Widget{ID: id, Parent: root.ID, Kind: fluidui.CheckboxKind, Text: label, Checked: checked, Flex: absolute(0, y, width, 24)}
		flag.OnEvent = func(ev fluidui.Event) {
			if ev.Type == fluidui.Change {
				value, _ := ev.Value.(bool)
				change(value)
			}
		}
		defs = append(defs, flag)
		y += 26
	}

	defs = append(defs, e.inspectorTabs(root.ID, width, &y)...)
	addText("database:subtitle", "Saved in constructor.json. Nothing generates from these tables; use wails3 init, dev and build for applications.", 10, 34, 400)
	addButton("database:back", "Back to design inspector", 28, func() {
		e.inspectorTab = "Properties"
		e.inspectorDirty = true
	})
	addButton("database:add-table", "Add table", 30, func() {
		e.databaseAddTable()
	})
	addText("database:help", "Each table has an integer id primary key. Bind a Table or List to a table in its Rows from property.", 10, 42, 400)

	schema, err := e.Document.Project.Database()
	if err != nil {
		addText("database:error", "Could not read database schema: "+err.Error(), 10, 40, 400)
	} else {
		if len(schema.Tables) == 0 {
			addText("database:empty", "No tables yet.", 10, 32, 400)
		}
		for tableIndex, table := range schema.Tables {
			if table == nil {
				continue
			}
			index := tableIndex
			addText(fmt.Sprintf("database:table:%d:title", index), fmt.Sprintf("Table %d · %s", index+1, table.Key()), 12, 22, 600)
			addInput(fmt.Sprintf("database:table:%d:name", index), "Table name", table.Key(), func(value string) {
				e.databaseEdit("Rename database table", func(schema *viewdoc.DatabaseSchema) error {
					if index >= len(schema.Tables) || schema.Tables[index] == nil {
						return fmt.Errorf("table no longer exists")
					}
					schema.Tables[index].Rename(value)
					return nil
				})
			})
			addButton(fmt.Sprintf("database:table:%d:remove", index), "Remove table", 28, func() {
				e.databaseEdit("Remove database table", func(schema *viewdoc.DatabaseSchema) error {
					if index >= len(schema.Tables) {
						return fmt.Errorf("table no longer exists")
					}
					schema.Tables = append(schema.Tables[:index], schema.Tables[index+1:]...)
					return nil
				})
			})
			types := viewdoc.DatabaseTypes()
			for columnIndex, column := range table.Columns {
				if column == nil {
					continue
				}
				columnNumber := columnIndex
				addText(fmt.Sprintf("database:table:%d:column:%d:title", index, columnNumber), fmt.Sprintf("Column %d", columnNumber+1), 10, 18, 500)
				addInput(fmt.Sprintf("database:table:%d:column:%d:name", index, columnNumber), "Column name", column.Name, func(value string) {
					e.databaseEdit("Rename database column", func(schema *viewdoc.DatabaseSchema) error {
						column := databaseColumn(schema, index, columnNumber)
						if column == nil {
							return fmt.Errorf("column no longer exists")
						}
						column.Name = strings.TrimSpace(value)
						return nil
					})
				})
				options := make([]fluidui.SelectOption, len(types))
				for i, columnType := range types {
					options[i] = fluidui.SelectOption{Value: columnType, Label: columnType}
				}
				columnType := &fluidui.Widget{ID: fmt.Sprintf("database:table:%d:column:%d:type", index, columnNumber), Parent: root.ID, Kind: fluidui.SelectKind, Choice: viewdoc.NormalizeDatabaseType(column.Type), Options: options, Flex: absolute(0, y, width, 30)}
				columnType.OnEvent = func(ev fluidui.Event) {
					if ev.Type == fluidui.Change {
						e.databaseEdit("Change database column type", func(schema *viewdoc.DatabaseSchema) error {
							column := databaseColumn(schema, index, columnNumber)
							if column == nil {
								return fmt.Errorf("column no longer exists")
							}
							column.Type = viewdoc.NormalizeDatabaseType(fmt.Sprint(ev.Value))
							return nil
						})
					}
				}
				defs = append(defs, &fluidui.Widget{ID: fmt.Sprintf("database:table:%d:column:%d:type-label", index, columnNumber), Parent: root.ID, Kind: fluidui.TextKind, Text: "Type", Size: 10, Weight: 500, Flex: absolute(0, y, width, 17)})
				y += 19
				defs = append(defs, columnType)
				y += 34
				addFlag(fmt.Sprintf("database:table:%d:column:%d:required", index, columnNumber), "Required", column.Required, func(value bool) {
					e.databaseEdit("Change database column required", func(schema *viewdoc.DatabaseSchema) error {
						column := databaseColumn(schema, index, columnNumber)
						if column == nil {
							return fmt.Errorf("column no longer exists")
						}
						column.Required = value
						return nil
					})
				})
				addFlag(fmt.Sprintf("database:table:%d:column:%d:unique", index, columnNumber), "Unique", column.Unique, func(value bool) {
					e.databaseEdit("Change database column unique", func(schema *viewdoc.DatabaseSchema) error {
						column := databaseColumn(schema, index, columnNumber)
						if column == nil {
							return fmt.Errorf("column no longer exists")
						}
						column.Unique = value
						return nil
					})
				})
				addButton(fmt.Sprintf("database:table:%d:column:%d:remove", index, columnNumber), "Remove column", 26, func() {
					e.databaseEdit("Remove database column", func(schema *viewdoc.DatabaseSchema) error {
						if index >= len(schema.Tables) || columnNumber >= len(schema.Tables[index].Columns) {
							return fmt.Errorf("column no longer exists")
						}
						table := schema.Tables[index]
						table.Columns = append(table.Columns[:columnNumber], table.Columns[columnNumber+1:]...)
						return nil
					})
				})
			}
			addButton(fmt.Sprintf("database:table:%d:add-column", index), "Add column", 28, func() {
				e.databaseEdit("Add database column", func(schema *viewdoc.DatabaseSchema) error {
					if index >= len(schema.Tables) {
						return fmt.Errorf("table no longer exists")
					}
					table := schema.Tables[index]
					table.Columns = append(table.Columns, &viewdoc.DatabaseColumn{Name: databaseColumnName(table, "field"), Type: "text"})
					return nil
				})
			})
			y += 8
		}
		issues := schema.Validate()
		e.DatabaseIssues = issues
		if len(issues) == 0 {
			addText("database:valid", "Schema is valid.", 10, 24, 500)
		} else {
			addText("database:issues-title", fmt.Sprintf("Schema issues (%d)", len(issues)), 11, 22, 600)
			for i, issue := range issues {
				addText(fmt.Sprintf("database:issue:%d", i), "⚠ "+issue.Message, 10, 34, 400)
			}
		}
	}
	root.Flex.Width = fluidui.Percent(100)
	root.Flex.Height = fluidui.Px(y + 16)
	if err := e.installInspector(defs); err != nil {
		return err
	}
	if e.inspectorFocus != "" {
		e.UI.RestoreFocus(e.inspectorFocus)
		e.inspectorFocus = ""
	}
	return nil
}

func databaseColumn(schema *viewdoc.DatabaseSchema, table, column int) *viewdoc.DatabaseColumn {
	if schema == nil || table < 0 || table >= len(schema.Tables) || schema.Tables[table] == nil {
		return nil
	}
	columns := schema.Tables[table].Columns
	if column < 0 || column >= len(columns) {
		return nil
	}
	return columns[column]
}

func databaseColumnName(table *viewdoc.DatabaseTable, prefix string) string {
	used := map[string]bool{}
	for _, column := range table.Columns {
		used[strings.ToLower(column.Name)] = true
	}
	for i := 1; ; i++ {
		name := fmt.Sprintf("%s_%d", prefix, i)
		if !used[name] {
			return name
		}
	}
}

func (e *Editor) databaseEdit(label string, mutate func(*viewdoc.DatabaseSchema) error) {
	if err := e.Document.UpdateDatabase(label, mutate); err != nil {
		e.Status = err.Error()
		return
	}
	e.DatabaseIssues = e.Document.Project.ValidateDatabase()
	e.inspectorDirty = true
}

func (e *Editor) databaseAddTable() {
	err := e.Document.UpdateDatabase("Add database table", func(schema *viewdoc.DatabaseSchema) error {
		used := map[string]bool{}
		for _, table := range schema.Tables {
			used[strings.ToLower(table.Key())] = true
		}
		name := ""
		for i := 1; ; i++ {
			candidate := fmt.Sprintf("table_%d", i)
			if !used[candidate] {
				name = candidate
				break
			}
		}
		schema.Tables = append(schema.Tables, &viewdoc.DatabaseTable{ID: name, Columns: []*viewdoc.DatabaseColumn{{Name: "name", Type: "text"}}})
		return nil
	})
	if err != nil {
		e.Status = err.Error()
		return
	}
	e.inspectorTab = "Database"
	e.DatabaseIssues = e.Document.Project.ValidateDatabase()
	e.inspectorDirty = true
	e.Status = "Added a database table"
}
