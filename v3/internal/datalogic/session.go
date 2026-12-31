package datalogic

import (
	"maps"
	"reflect"
	"slices"
	"strings"
	"time"

	"github.com/wailsapp/wails/v3/internal/dataobject"
	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
)

// Constructor's Preview runs a view's data-sources on records held in memory, through
// the rules an application runs. It starts from what the canvas shows, the samples,
// and what the person does in it can be undone, so trying a rule out costs nothing.

// NewSampleMemory holds the records of objects as Preview starts them: the samples of
// every object, whether or not the application seeds its table with them, so that
// Preview opens on the rows the canvas was showing. A sample takes the defaults it
// leaves out, as the canvas shows it with them.
func NewSampleMemory(objects ...*dataobject.Object) (*Memory, error) {
	return NewSampleMemoryAt(nil, objects...)
}

// NewSampleMemoryAt is NewSampleMemory on a clock of its own, which the samples take
// their defaults at: see Memory.SetClock. nil is the time of day.
func NewSampleMemoryAt(clock func() time.Time, objects ...*dataobject.Object) (*Memory, error) {
	seeded := make([]*dataobject.Object, len(objects))
	for i, object := range objects {
		copied := *object
		copied.Seed = true
		seeded[i] = &copied
	}
	m, err := NewMemory(seeded...)
	if err != nil {
		return nil, err
	}
	m.SetClock(clock)
	now := m.Now()
	for _, held := range m.objects {
		defaults := held.logic.Defaults(now)
		for _, row := range held.rows {
			for id, value := range defaults {
				if _, given := row[id]; !given {
					row[id] = value
				}
			}
		}
	}
	return m, nil
}

// Snapshot is what memory holds at one moment, which Restore puts back. Preview keeps
// one from before each change it makes, to undo it.
type Snapshot struct {
	objects map[string]heldRows
}

type heldRows struct {
	rows []map[string]any
	next int
}

// Snapshot copies the records memory holds.
func (m *Memory) Snapshot() Snapshot {
	s := Snapshot{objects: make(map[string]heldRows, len(m.objects))}
	for name, held := range m.objects {
		s.objects[name] = heldRows{rows: cloneRows(held.rows), next: held.next}
	}
	return s
}

// Restore puts back the records of a snapshot. An object the snapshot does not have
// is left as it is.
func (m *Memory) Restore(s Snapshot) {
	for name, rows := range s.objects {
		if held := m.objects[name]; held != nil {
			held.rows, held.next = cloneRows(rows.rows), rows.next
		}
	}
}

func cloneRows(rows []map[string]any) []map[string]any {
	cloned := make([]map[string]any, len(rows))
	for i, row := range rows {
		cloned[i] = maps.Clone(row)
	}
	return cloned
}

// Objects are the names of the data files memory holds records of, sorted.
func (m *Memory) Objects() []string {
	return slices.Sorted(maps.Keys(m.objects))
}

// Find is the record of an object with a key, by field ID, or nil.
func (m *Memory) Find(object string, key any) map[string]any {
	held := m.objects[object]
	if held == nil {
		return nil
	}
	if at := held.find(key); at >= 0 {
		return maps.Clone(held.rows[at])
	}
	return nil
}

// KeyName is the name a view gives an object's key, which each of its rows holds.
func (m *Memory) KeyName(object string) string {
	held := m.objects[object]
	if held == nil {
		return ""
	}
	return dataobject.ViewName(held.key.Name)
}

// Row is a record, by field ID, as a view reads it: each field and computed value by
// its name in a view, as text. Samples are rows of the samples.
func (l *Logic) Row(record map[string]any) map[string]string {
	return l.RowWith(record, nil)
}

// RowWith is Row reading other records from related, as ValueWith does: a reference
// shows the record it points at, and a total adds up the records referring to this
// one. related may be nil.
func (l *Logic) RowWith(record map[string]any, related Related) map[string]string {
	row := map[string]string{}
	for _, field := range l.object.Fields {
		value, given := record[field.ID]
		switch {
		case !given:
		case field.References != "" && related != nil:
			row[dataobject.ViewName(field.Name)] = l.shownFor(field, Values(record), related)
		default:
			row[dataobject.ViewName(field.Name)] = Text(plain(reflect.ValueOf(value)))
		}
	}
	for _, value := range l.computed {
		row[value.view], _ = l.ValueWith(record, value.view, related)
	}
	return row
}

// Record reads a row a view shows, by its names in a view, back into a record of the
// object by field ID, each value typed as its field is. Computed values, which are
// stored nowhere, are left out, and so is a field the row does not hold or a value
// that is not one of its field's.
func (l *Logic) Record(row map[string]string) map[string]any {
	record := map[string]any{}
	for _, field := range l.object.Fields {
		text, given := row[dataobject.ViewName(field.Name)]
		if !given {
			continue
		}
		if value, err := FromText(field, text); err == nil {
			record[field.ID] = value
		}
	}
	return record
}

// FromText is what a control's text is for a field: a number, a yes or no, a date, or
// text. Empty is nothing, for a field that is not text.
func FromText(field dataobject.Field, text string) (any, error) {
	if field.Type == "bool" {
		switch strings.ToLower(strings.TrimSpace(text)) {
		case "yes", "true", "1", "on":
			return true, nil
		case "", "no", "false", "0", "off":
			return false, nil
		}
	}
	if field.Type != "string" && strings.TrimSpace(text) == "" {
		return nil, nil
	}
	return Convert(field, text)
}

// ViewRows are what the tables and lists of a view bound to a data-source's rows show
// of the records memory holds, by the name they bind (tasks.rows): each in the order
// and number the data-source asks for, through the query an application uses. A
// data-source of an object memory does not hold shows nothing.
func (m *Memory) ViewRows(root *viewdoc.Node) map[string][]map[string]string {
	return m.ViewRowsFor(root, nil)
}

// ViewRowsFor is ViewRows with current the record each data-source of the view has
// chosen, by its name, as Preview keeps them: a data-source following another shows
// the records that refer to the one its master has chosen, and none while it has none.
func (m *Memory) ViewRowsFor(root *viewdoc.Node, current map[string]map[string]any) map[string][]map[string]string {
	rows := map[string][]map[string]string{}
	for _, source := range m.Sources(root) {
		held := m.objects[source.Object]
		query, err := held.logic.Query(Arrangement{Order: splitOrder(source.Order), Where: source.Where, Limit: source.Limit})
		if err != nil {
			continue
		}
		keep := m.following(root, source, current)
		var records []map[string]any
		for _, record := range held.rows {
			if keep(record) {
				records = append(records, record)
			}
		}
		shown := []map[string]string{}
		related := m.Reading()
		for _, index := range query.ApplyWith(records, related) {
			shown = append(shown, held.logic.RowWith(records[index], related))
		}
		rows[source.Name+".rows"] = shown
	}
	return rows
}

// ViewSource is a data-source node of a view whose object memory holds.
type ViewSource struct {
	// Name is what its names begin with, and Object its data file.
	Name, Object string
	Order, Where string
	Limit        int
	// Follows names the data-source whose chosen record this one shows the records
	// of, and FollowsBy the field that references it, when there are two.
	Follows, FollowsBy string
}

// Sources are the data-sources of a view whose objects memory holds, in the view's
// order.
func (m *Memory) Sources(root *viewdoc.Node) []ViewSource {
	var sources []ViewSource
	if root == nil {
		return nil
	}
	root.Walk(func(node *viewdoc.Node) bool {
		if node.Type != viewdoc.DataSourceType {
			return true
		}
		props := viewdoc.NodeProps(node)
		source := ViewSource{}
		source.Object, _ = props["object"].(string)
		source.Name, _ = props["name"].(string)
		source.Order, _ = props["order"].(string)
		source.Where, _ = props["where"].(string)
		limit, _ := props["limit"].(float64)
		source.Limit, source.Where = int(limit), strings.TrimSpace(source.Where)
		source.Follows, source.FollowsBy = propText(props, "follows"), propText(props, "followsBy")
		if m.objects[source.Object] == nil {
			return true
		}
		if source.Name == "" {
			source.Name = source.Object + "s" // as pkg/fluidui/view names it
		}
		sources = append(sources, source)
		return true
	})
	return sources
}
