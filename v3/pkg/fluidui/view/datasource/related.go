package datasource

import (
	"fmt"
	"reflect"
	"sync"

	"github.com/wailsapp/wails/v3/internal/datalogic"
	"github.com/wailsapp/wails/v3/internal/dataobject"
	"github.com/wailsapp/wails/v3/pkg/data"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// A data file's values can read the records of other objects: an order's customer
// through its reference, and its lines' amounts in a total. A data-source holds each
// object they read as a live list of all its records, which its store keeps up to date
// as it does any list, so a view's thread reads them from memory and never waits for
// the database. A write to one of them tells the sources that read it, which make
// their rows again: an order's total follows its lines.

// relatedTable is every record of one object, for other objects' values to read.
type relatedTable struct {
	definition *dataobject.Object
	shape      reflect.Type
	// read gives the list's records by field ID, and stop ends the watch on it.
	read func() []map[string]any
	stop func()
	// list keeps the list alive: a store keeps a list only while something holds it.
	list any

	mu       sync.Mutex
	index    *datalogic.Index
	nextID   int
	watchers map[int]func()
}

// relatedOf holds every record of store, as definition says they are.
func relatedOf[T any](store *data.Store[T], definition *dataobject.Object) (*relatedTable, error) {
	rows, err := store.Rows()
	if err != nil {
		return nil, err
	}
	table := &relatedTable{definition: definition, shape: store.RowType(), list: rows, watchers: map[int]func(){}}
	table.read = func() []map[string]any {
		all := rows.Get()
		records := make([]map[string]any, len(all))
		for i, record := range all {
			records[i] = datalogic.Values(record)
		}
		return records
	}
	table.stop = rows.Watch(func([]T) { table.changed() })
	return table, nil
}

// Index is the records as they are now.
func (t *relatedTable) Index() *datalogic.Index {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.index == nil {
		t.index = datalogic.NewIndex(t.definition, t.read())
	}
	return t.index
}

// object is the data file the records are of.
func (t *relatedTable) object() *dataobject.Object {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.definition
}

// redefine follows a change to the data file that leaves its fields' types as they
// were, such as another display field.
func (t *relatedTable) redefine(definition *dataobject.Object) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.definition != definition {
		t.definition, t.index = definition, nil
	}
}

// changed follows a write: the index is read again when next asked for, and whatever
// reads the records is told.
func (t *relatedTable) changed() {
	t.mu.Lock()
	t.index = nil
	watchers := make([]func(), 0, len(t.watchers))
	for _, watch := range t.watchers {
		watchers = append(watchers, watch)
	}
	t.mu.Unlock()
	for _, watch := range watchers {
		watch()
	}
}

// watch calls fn after each change to the records, on the goroutine that wrote them.
func (t *relatedTable) watch(fn func()) (cancel func()) {
	t.mu.Lock()
	defer t.mu.Unlock()
	id := t.nextID
	t.nextID++
	t.watchers[id] = fn
	return func() {
		t.mu.Lock()
		defer t.mu.Unlock()
		delete(t.watchers, id)
	}
}

// close stops following the store.
func (t *relatedTable) close() {
	if t.stop != nil {
		t.stop()
	}
}

// related opens the related table of an object, as the object runs now. A table that
// does not exist yet is made, and seeded if its data file says so, as a data-source of
// it would.
func (p *Project) related(file string) (*relatedTable, error) {
	known := p.objects[file]
	if known == nil || known.shape == nil {
		return nil, fmt.Errorf("a value reads %s, and there is no %s%s in views/%s", file, file, dataobject.Extension, dataobject.Folder)
	}
	if table := p.tables[file]; table != nil && table.shape == known.shape {
		table.redefine(known.definition)
		return table, nil
	}
	if err := p.database(); err != nil {
		return nil, err
	}
	fresh, err := p.owesSamples(known)
	if err != nil {
		return nil, err
	}
	var table *relatedTable
	if known.shape == known.compiled && !known.takenOver {
		table, err = known.relate(p, fresh)
	} else {
		known.takenOver = true
		var store *data.Store[any]
		if store, err = data.OpenType(p.db, known.table, known.shape); err == nil {
			if fresh {
				err = seed(store, known.definition, known.logic)
			}
			if err == nil {
				table, err = relatedOf(store, known.definition)
			}
		}
	}
	if err != nil {
		return nil, err
	}
	if fresh {
		known.unseeded = ""
	}
	if old := p.tables[file]; old != nil {
		old.close()
	}
	p.tables[file] = table
	return table, nil
}

// reading is what a source of an object needs of the others: the records its values
// read, a version that changes with them, and the choices of its references. The
// returned function stops it following them.
func (p *Project) reading(logic *datalogic.Logic, definition *dataobject.Object) (records datalogic.Related, version fluidui.Ref[uint64], options map[string]fluidui.Ref[[]string], stop func(), err error) {
	reached := logic.Reaches()
	if len(reached) == 0 {
		return nil, nil, nil, func() {}, nil
	}
	tables := map[string]*relatedTable{}
	for _, file := range reached {
		table, err := p.related(file)
		if err != nil {
			return nil, nil, nil, nil, err
		}
		tables[file] = table
	}
	records = datalogic.Indexes(func(file string) *datalogic.Index {
		if table := tables[file]; table != nil {
			return table.Index()
		}
		return nil
	})
	counter := fluidui.NewProperty[uint64](0)
	var mu sync.Mutex
	var count uint64
	stops := make([]func(), 0, len(tables))
	for _, file := range reached {
		stops = append(stops, tables[file].watch(func() {
			mu.Lock()
			count++
			next := count
			mu.Unlock()
			counter.Set(next)
		}))
	}
	for _, field := range definition.ReferenceFields() {
		if table := tables[field.References]; table != nil {
			if options == nil {
				options = map[string]fluidui.Ref[[]string]{}
			}
			options[dataobject.ViewName(field.Name)] = choices{table: table, display: field.Display}
		}
	}
	return records, counter, options, func() {
		for _, stop := range stops {
			stop()
		}
	}, nil
}

// choices are the records of a referenced object, as a select offers them: each
// record's key and what shows for it, in the order of what shows.
type choices struct {
	table   *relatedTable
	display string
}

func (c choices) Get() []string {
	return datalogic.ReferenceOptions(c.table.object(), c.display, c.table.Index().All())
}

// Set does nothing: the choices are the records.
func (choices) Set([]string) {}

func (c choices) Watch(fn func([]string)) (cancel func()) {
	return c.table.watch(func() { fn(c.Get()) })
}
