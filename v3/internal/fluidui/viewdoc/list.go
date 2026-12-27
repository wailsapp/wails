package viewdoc

import (
	"cmp"
	"fmt"
	"strings"
	"time"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// A list bound to rows with no row of its own shows one field of each row, the one
// itemColumn names, as a list of text:
//
//	{"type": "list", "props": {"itemColumn": "name", "sortBy": "qty", "sortDesc": true},
//	 "bindings": {"rows": {"source": "jobs.rows", "mode": "oneWay"}}}
//
// It chooses and orders them as a table does, through a TableView: sortBy and
// sortDesc, filterBy, filterOp and filterValue, where, searchBox and rowLimit.

// ReadListView reads a list node's view of its rows: the field it shows, and how it
// chooses and orders them.
func ReadListView(n *Node) (field string, view TableView, issues []Issue) {
	p := Props(NodeProps(n))
	field = fieldOf(p.str("itemColumn"))
	view = TableView{
		SortBy: fieldOf(p.str("sortBy")), SortDesc: p.flag("sortDesc"),
		FilterBy: fieldOf(p.str("filterBy")), FilterOp: strings.TrimSpace(p.str("filterOp")), FilterValue: p.str("filterValue"),
		SearchBox: strings.TrimSpace(p.str("searchBox")), Where: strings.TrimSpace(p.str("where")),
		Limit: int(p.num("rowLimit", 0)), EmptyText: p.str("emptyText"), searchFields: []string{field},
	}
	issues = append(issues, view.readGroups(n, p)...)
	if field == "" {
		issues = append(issues, Issue{NodeID: n.ID, Property: "itemColumn",
			Message: "a list of rows needs a row: put one component inside it, or name the field of each row it shows in itemColumn"})
	}
	return field, view, issues
}

// ListItems are the items a list bound to rows shows of them: the field of each it
// keeps, in its order. search is what its searchBox holds.
func ListItems(n *Node, rows RowReader, search string, eval Expressions) []string {
	items, _ := listItems(n, rows, search, eval, time.Now())
	return items
}

// listItems are ListItems, and the groups they are shown in when the list groups them.
func listItems(n *Node, rows RowReader, search string, eval Expressions, now time.Time) ([]string, []RowGroup) {
	field, view, _ := ReadListView(n)
	if field == "" {
		return nil, nil
	}
	shown := view.Rows(rows.Count, rows.Field, "", search, eval)
	items := make([]string, len(shown))
	for i, row := range shown {
		items[i] = text(rows.read(row), field)
	}
	return items, view.Groups(shown, rows.Field, now)
}

func (b *widgetCompiler) list(n *Node, w *fluidui.Widget, p Props) {
	if len(n.Children) > 0 {
		b.rowList(n, w, p)
		return
	}
	w.Flex.Gap = 0
	items := p.list("items")
	var groups []RowGroup
	if rowsSource(n) != "" {
		_, view, issues := ReadListView(n)
		b.issues = append(b.issues, issues...)
		items = nil
		// Its stand-ins have every field it orders, chooses and groups by, as a
		// chart's and a stat's do.
		if rows, ok := b.boundRowsOf(n, p, RowsFields(n)); ok {
			items, groups = listItems(n, rows, b.designValue(view.SearchBox), b.options.Expressions, b.now())
		}
	} else if source := strings.TrimSpace(p.str("source")); source != "" {
		items = nil
		if rows, ok := b.options.DatabaseRows[source]; ok {
			rows = applyDatabaseView(p, rows)
			column := strings.TrimSpace(p.str("itemColumn"))
			index := 0
			if column != "" {
				_, index = rows.ColumnIndex(column)
			}
			if index >= 0 {
				for _, row := range rows.Rows {
					items = append(items, rows.Cell(row, index))
				}
			}
		}
	}
	if len(items) == 0 {
		// Rows that follow a record nothing has chosen say what to choose.
		said := cmp.Or(b.options.Waiting[rowsSource(n)], p.str("emptyText"))
		b.part(w, "empty", fluidui.TextKind, said, 40)
	}
	if p.flag("selectable") {
		w.Accessibility = &fluidui.AccessibilityOptions{Role: fluidui.AccessibilityList}
	}
	starts := groupStarts(groups)
	for i, label := range items {
		if group, starts := starts[i]; starts {
			b.groupHeading(w, fmt.Sprintf("group%d", i), group, rowsSource(n))
		}
		if p.flag("ordered") {
			label = fmt.Sprintf("%d. %s", i+1, label)
		}
		kind := fluidui.TextKind
		if p.flag("selectable") {
			kind = fluidui.ButtonKind
		}
		item := b.part(w, fmt.Sprintf("item%d", i), kind, label, 36)
		item.Choice = items[i]
		item.Variant = fluidui.Ghost
		item.LabelStart = true
		if p.flag("selectable") {
			item.Accessibility = &fluidui.AccessibilityOptions{Role: fluidui.AccessibilityListItem}
			// A row shows it was chosen whether or not anything is bound to hear it.
			list, choice := w.ID, item.Choice
			item.OnEvent = func(ev fluidui.Event) {
				if ev.Type == fluidui.Click && b.options.UI != nil {
					setListChoice(b.options.UI, list, choice)
				}
			}
		}
		if p.flag("dividers") && i < len(items)-1 {
			b.part(w, fmt.Sprintf("divider%d", i), fluidui.SeparatorKind, "", 1)
		}
	}
}

// listViewProperties are what a list bound to rows takes beyond the catalogue's own.
func listViewProperties(spec *ComponentSpec) {
	spec.Props = append(spec.Props, PropertySpec{Key: "where", Label: "Where", Type: "string", Group: "Content", Default: "",
		Help: "Keep only the rows this holds for, an expression of the row's fields by name, such as qty < reorder."})
	for i, field := range spec.Props {
		if field.Key == "itemColumn" {
			spec.Props[i].Help = "With its rows bound to a data-source's rows and no row inside it, the field of each row the list shows."
		}
	}
}

// ListViewProps are the properties a list bound to rows takes from a database table's:
// an importer carries them across once it binds the list's rows.
var ListViewProps = []string{"itemColumn", "sortBy", "sortDesc", "filterBy", "filterOp", "filterValue", "searchBox", "rowLimit", "where", "groupBy", "groupByPeriod", "groupTotal"}
