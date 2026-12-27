package viewdoc

import (
	"bytes"
	"fmt"
	"image"
	"image/png"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// dumpWidgets writes what a compiled tree holds. A Paint function cannot be
// compared, so a property read only while painting is listed in readLater.
func dumpWidgets(widgets []*fluidui.Widget) string {
	var out strings.Builder
	for _, w := range widgets {
		dumpValue(&out, reflect.ValueOf(*w), 0)
		out.WriteByte('\n')
	}
	return out.String()
}

func dumpValue(out *strings.Builder, value reflect.Value, depth int) {
	if depth > 6 {
		return
	}
	switch value.Kind() {
	case reflect.Func, reflect.Chan, reflect.UnsafePointer:
	case reflect.Pointer, reflect.Interface:
		if !value.IsNil() {
			out.WriteByte('*') // A bitmap has nothing exported to show.
			dumpValue(out, value.Elem(), depth+1)
		}
	case reflect.Struct:
		if date, ok := value.Interface().(time.Time); ok {
			fmt.Fprint(out, date)
			return
		}
		for i := range value.NumField() {
			if value.Type().Field(i).IsExported() {
				out.WriteString(value.Type().Field(i).Name + "=")
				dumpValue(out, value.Field(i), depth+1)
				out.WriteByte(' ')
			}
		}
	case reflect.Slice, reflect.Array:
		for i := range value.Len() {
			dumpValue(out, value.Index(i), depth+1)
			out.WriteByte(',')
		}
	case reflect.Map:
		for _, key := range value.MapKeys() {
			fmt.Fprint(out, key, ":")
			dumpValue(out, value.MapIndex(key), depth+1)
			out.WriteByte(',')
		}
	default:
		fmt.Fprint(out, value)
	}
}

// otherValue returns a valid value that differs from the current one.
func otherValue(field PropertySpec, current any) any {
	switch field.Type {
	case "bool":
		on, _ := current.(bool)
		return !on
	case "number":
		value := 7.
		if field.Min != nil {
			value = *field.Min + 3
		}
		if field.Max != nil {
			value = min(value, *field.Max)
		}
		if sameValue(value, current) {
			value--
		}
		return value
	case "select":
		for _, option := range field.Options {
			if option != fmt.Sprint(current) {
				return option
			}
		}
	case "icon":
		if current == "heart" {
			return "star"
		}
		return "heart"
	case "css":
		return "33px"
	case "color":
		return "#123456"
	case "list":
		return []any{"Qq", "Rr"}
	case "json":
		return []any{[]any{"Qq", "Rr"}}
	}
	return "Different words"
}

// readLater names the properties that work and leave the compiled tree alone,
// with why. Everything else a view file is offered must change what is built, so
// a property the runtime ignores cannot join the catalogue unnoticed.
var readLater = map[string]string{
	"heading.align":      "paint",
	"text.align":         "paint",
	"text.muted":         "paint",
	"code.block":         "paint",
	"image.alt":          "paint",
	"accordion.group":    "on the OpenChange event",
	"list.rowKey":        "by the view, when it makes the list's rows",
	"list.sampleRows":    "by the canvas, which has no bound rows to show",
	"go-element.slot":    "by the view, when it asks for the Element",
	"app-menu.showOnMac": "by a view running on macOS, the only place it applies",
	"data-source.object": "by the view, as it loads, to connect the object",
	"data-source.name":   "by the view, as it loads, to connect the object",
	"data-source.order":  "by the view, as it loads, to connect the object",
	"data-source.limit":  "by the view, as it loads, to connect the object",
	"data-source.where":  "by the view, as it loads, to connect the object",
	// TestALinesTableFollowsTheOrderChosen covers these.
	"data-source.follows":   "by the view, as it loads, to follow another data-source's record",
	"data-source.followsBy": "by the view, as it loads, to follow another data-source's record",
	"table.rowKey":          "by the view, when a pressed row chooses its record",
	"titlebar.draggable":    "read by pkg/fluidui for the drag regions",
	"event-log.event":       "read by AppendLog",
	"event-log.maxItems":    "read by AppendLog",
	"event-log.timestamps":  "read by AppendLog",
	"event-log.showData":    "read by AppendLog",
	"form.reset":            "after a submit; see TestResetClearsTheForm",
	"button.buttonType":     "by the form around it; see TestSubmitButtonRule",
	"sidebar.side":          "by the row around it; see TestRightHandSidebarDrawsOnTheRight",
	// A table bound to rows reads these as it shows them; TestTheCanvasShowsABoundTable…
	// and the data-source's table parity tests cover them (table_view.go).
	"table.filterBy": boundRows, "table.filterOp": boundRows, "table.filterValue": boundRows, "table.searchBox": boundRows,
	"table.sortBy": boundRows, "table.sortDesc": boundRows, "table.rowLimit": boundRows, "table.rowDelete": boundRows,
	"table.rowToggle": boundRows, "table.rowEdit": boundRows, "table.where": boundRows, "table.filterValueFrom": boundRows,
	"table.filterEmpty": boundRows, "table.filterEmptyText": boundRows, "table.columnFormats": boundRows,
	"table.highlight": boundRows, "table.rowActions": boundRows, "table.rowActionsSet": boundRows, "table.rowActionsShowWhen": boundRows, "table.rowActionIcons": boundRows,
	"table.groupBy": boundRows, "table.groupByPeriod": boundRows, "table.groupTotal": boundRows,
	// A stat, a chart or a list bound to rows reads these as it shows them; the
	// data-source's parity tests cover them (stat.go, chart.go, list.go).
	"list.itemColumn": shownRows, "list.filterBy": shownRows, "list.filterOp": shownRows, "list.filterValue": shownRows,
	"list.searchBox": shownRows, "list.sortBy": shownRows, "list.sortDesc": shownRows, "list.rowLimit": shownRows, "list.where": shownRows,
	"list.groupBy": shownRows, "list.groupByPeriod": shownRows, "list.groupTotal": shownRows,
	"stat.aggregate": shownRows, "stat.column": shownRows, "stat.expression": shownRows, "stat.where": shownRows, "stat.filterBy": shownRows,
	"stat.filterOp": shownRows, "stat.filterValue": shownRows, "stat.format": shownRows, "stat.currency": shownRows, "stat.decimals": shownRows,
	"chart.x": shownRows, "chart.bucket": shownRows, "chart.where": shownRows, "chart.sort": shownRows, "chart.limit": shownRows,
	"chart.format": shownRows, "chart.currency": shownRows, "chart.decimals": shownRows,
	// A form in a dialog closes it once a save to its data-source works.
	"form.closeDialogOnSubmit": "after a save; see TestAFormInADialogClosesItOnceTheSaveWorks",
	// TestEveryFieldRuleRefusesAValue covers these and every other rule.
	"input.requiredMessage":    "when the field fails",
	"textarea.requiredMessage": "when the field fails",
	"date.requiredMessage":     "when the field fails",
}

const boundRows = "by a table bound to rows, as it shows them"

const shownRows = "by a stat, chart or list bound to rows, as it shows them"

func TestEveryOfferedPropertyChangesWhatIsBuilt(t *testing.T) {
	var encoded bytes.Buffer
	if err := png.Encode(&encoded, image.NewRGBA(image.Rect(0, 0, 2, 2))); err != nil {
		t.Fatal(err)
	}
	picture, err := fluidui.DecodeBitmap(&encoded)
	if err != nil {
		t.Fatal(err)
	}
	resolve := func(string) (*fluidui.Bitmap, error) { return picture, nil }
	build := func(t *testing.T, n *Node) string {
		root := &Node{ID: "page", Type: "page", Children: []*Node{n}}
		if n.Type == "page" {
			root = n
		}
		if n.Type == "tab" {
			root.Children = []*Node{{ID: "tabs", Type: "tabs", Children: []*Node{n}}}
		}
		theme := fluidui.NeutralLight()
		widgets, _, err := BuildWidgetsWithOptions(&Window{Width: 800, Height: 600, Root: root}, "", RenderOptions{Theme: &theme, UI: fluidui.NewUI(), ResolveImage: resolve})
		if err != nil {
			t.Fatal(err)
		}
		return dumpWidgets(widgets)
	}
	for _, spec := range Components() {
		if !spec.Runtime {
			continue
		}
		t.Run(spec.Type, func(t *testing.T) {
			for _, field := range RuntimeProps(spec) {
				key := spec.Type + "." + field.Key
				if _, later := readLater[key]; later {
					continue
				}
				node, err := NewNode(spec.Type, "n")
				if err != nil {
					t.Fatal(err)
				}
				if spec.Type == "grid" {
					node.Children = []*Node{{ID: "a", Type: "text"}, {ID: "b", Type: "text"}, {ID: "c", Type: "text"}}
				}
				for name, value := range prerequisites[key] {
					node.Props[name] = value
				}
				changed := otherValue(field, node.Props[field.Key])
				if value, chosen := chosenValues[key]; chosen {
					changed = value
				}
				if field.Key == PropVisibleWhen || field.Key == PropEnabledWhen {
					// A condition that does not hold: a window this view is not.
					changed = map[string]any{"window": "elsewhere", "open": true}
				}
				before := build(t, node)
				node.Props[field.Key] = changed
				if build(t, node) == before {
					t.Errorf("%s: %v changes nothing; honour it, or add it to runtimeIgnored", field.Key, changed)
				}
			}
		})
	}
}

// prerequisites are what a property needs around it to have an effect.
var prerequisites = map[string]map[string]any{
	"card.description":   {"title": "Title"},
	"dialog.description": {"title": "Title"},
	"sheet.description":  {"title": "Title"},
	"table.emptyText":    {"rows": []any{}},
	"list.emptyText":     {"items": []any{}},
	"pagination.page":    {"pages": 20.},
	"skeleton.lines":     {"shape": "text"},
	"skeleton.size":      {"shape": "block"},
	"spacer.size":        {"grow": false},
	"image.fit":          {"src": "a.png"},
	"image.rounded":      {"src": "a.png"},
	// macOS hides an app menu unless it is shown there, so a condition hides nothing.
	"app-menu.visibleWhen": {"showOnMac": true},
}

// chosenValues replace otherValue where only some values reach the widgets.
var chosenValues = map[string]any{"tabs.active": 1., "pages.active": 1., "grid.columns": 3., "grid.columnWidths": "2:3", "resizable.sizes": []any{"25", "75"}, "carousel.active": 1.}

func TestReadLaterStaysHonest(t *testing.T) {
	for key := range readLater {
		typeName, property, _ := strings.Cut(key, ".")
		spec, ok := Component(typeName)
		if !ok || !slices.ContainsFunc(RuntimeProps(spec), func(field PropertySpec) bool { return field.Key == property }) {
			t.Errorf("%s is not offered", key)
		}
	}
}
