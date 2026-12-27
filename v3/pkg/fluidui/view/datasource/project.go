package datasource

import (
	"errors"
	"fmt"
	"io/fs"
	"log"
	"path"
	"reflect"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/wailsapp/wails/v3/internal/datalogic"
	"github.com/wailsapp/wails/v3/internal/dataobject"
	"github.com/wailsapp/wails/v3/pkg/data"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/view"
)

// Options says which rows of an object a data-source shows.
type Options struct {
	// Order is field and computed value names as a view spells them, each with a
	// leading - to reverse it.
	Order []string
	// Limit is the most rows to show. Zero is no limit.
	Limit int
	// Where is an expression a row must make true to be shown, over its fields and
	// computed values. Empty shows every row.
	//
	// The database orders and limits by fields. Ordering by a computed value, or a
	// Where, reads every row of the object instead, and works each one's values out in
	// Go each time the rows change: a cost in time and memory that grows with the
	// table, fine for the thousands a window shows.
	Where string
	// Follows names another data-source: this one shows only the records whose
	// reference points at that one's current record, as an invoice's lines follow the
	// invoice chosen, and none while nothing is chosen. FollowsBy names the field that
	// references it, when there are two. See details.go.
	Follows, FollowsBy string
}

func (o Options) same(other Options) bool {
	return slices.Equal(o.Order, other.Order) && o.Limit == other.Limit && o.Where == other.Where &&
		o.Follows == other.Follows && o.FollowsBy == other.FollowsBy
}

// Project is a project's objects and data-sources, which the generated Register sets
// up. It does its work as a view loads, when there is somewhere to report what goes
// wrong: Register has no error to return.
type Project struct {
	bindings *view.Bindings
	app      string

	mu          sync.Mutex
	db          *data.DB
	objects     map[string]*object
	connections map[string]*connection
	warned      map[string]bool
	// schedules run the data files' schedules: see schedules.go.
	schedules scheduling
	// tables are the objects other objects' values read, by file. See related.
	tables map[string]*relatedTable
	// choices are the keys of the records data-sources have chosen, by name, which
	// the data-sources that follow them read. See details.go.
	choices map[string]*fluidui.Property[string]
}

// object is one data file, and what it runs on.
type object struct {
	file, table, kind string
	// compiled is the generated struct, and connect binds it. Neither is set for a file
	// the build has not seen.
	compiled reflect.Type
	connect  func(*Project, *connection, string) error
	// open opens the generated struct's store, keeping unique the fields given, and
	// gives what rules and schedules do with it: create records and list them.
	open func(db *data.DB, unique []dataobject.Field) (opened, error)
	// relate holds every record of the compiled struct, for other objects to read,
	// seeding the table first if fresh.
	relate func(p *Project, fresh bool) (*relatedTable, error)
	// shape is what connections should be on, and takenOver means a type made from the
	// file has had the table, so that the compiled struct cannot open it by T.
	shape     reflect.Type
	takenOver bool
	// definition is the data file, and logic its computed values and rules.
	definition *dataobject.Object
	logic      *datalogic.Logic
	// unseeded is the table that did not exist when the object was first connected,
	// until its samples land in it: a seed that fails leaves the table made, and empty.
	unseeded string
}

// connection is one data-source.
type connection struct {
	name, object string
	options      Options
	shape        reflect.Type
	current      func() any
	// fresh means the table did not exist before this connection made it, so it
	// takes the data file's samples if the file says to seed it.
	fresh bool
	// logic is what the source runs of the data file beyond its fields.
	logic *datalogic.Logic
	// release lets go of what the source follows that the next connection replaces.
	release func()
	// stopReading stops the source following the records its values read.
	stopReading func()
	// stopChoosing stops the key of its chosen record following its current one.
	stopChoosing func()
}

// Open starts a project on b. A *data.DB among models is the database, which is how a
// project chooses its own. Otherwise it is data.OpenApp(app), opened when first needed.
func Open(b *view.Bindings, app string, models ...any) *Project {
	p := &Project{bindings: b, app: app, objects: map[string]*object{}, connections: map[string]*connection{}, warned: map[string]bool{}, tables: map[string]*relatedTable{}}
	for _, model := range models {
		if db, ok := model.(*data.DB); ok {
			p.db = db
		}
		if clock, ok := model.(ScheduleClock); ok {
			p.schedules.clock = clock
		}
	}
	p.schedules.ownDatabase = p.db == nil
	b.UseData(p)
	return p
}

// Define says that T is the struct generated from a data file, and its table.
func Define[T any](p *Project, file, table string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	compiled := reflect.TypeFor[T]()
	p.objects[file] = &object{file: file, table: table, kind: compiled.Name(), compiled: compiled, shape: compiled,
		connect: func(p *Project, c *connection, kind string) error {
			store, err := data.OpenTable[T](p.db, table)
			if err != nil {
				return err
			}
			return connectStore(p, c, store, kind)
		},
		open: func(db *data.DB, unique []dataobject.Field) (opened, error) {
			store, err := data.OpenTable[T](db, table)
			if err != nil {
				return opened{}, err
			}
			return openedOf(store, unique)
		},
		relate: func(p *Project, fresh bool) (*relatedTable, error) {
			store, err := data.OpenTable[T](p.db, table)
			if err != nil {
				return nil, err
			}
			definition := p.objects[file].definition
			if fresh {
				if err := seed(store, definition, p.objects[file].logic); err != nil {
					return nil, err
				}
			}
			return relatedOf(store, definition)
		}}
}

// Connect makes the data-source called name, on an object.
func (p *Project) Connect(name, object string, options Options) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.connections[name] = &connection{name: name, object: object, options: options}
}

func (p *Project) database() error {
	if p.db != nil {
		return nil
	}
	db, err := data.OpenApp(p.app)
	if err != nil {
		return err
	}
	p.db = db
	return nil
}

// Prepare connects everything a view may name. See view.DataProvider.
func (p *Project) Prepare(files fs.FS, folder string, sources []view.DataSource, production bool) []view.Diagnostic {
	// Once everything is connected, and the lock let go, as their actions write.
	defer p.startSchedules()
	p.mu.Lock()
	defer p.mu.Unlock()
	var diagnostics []view.Diagnostic
	fail := func(property, format string, args ...any) {
		diagnostics = append(diagnostics, view.Diagnostic{Property: property, Message: fmt.Sprintf(format, args...)})
	}
	definitions, problems := readDefinitions(files, folder)
	for _, problem := range problems {
		fail("data", "%v", problem)
	}
	p.schedules.read = map[string]bool{}
	for file := range definitions {
		p.schedules.read[file] = true
	}
	for _, source := range sources {
		wanted := Options{Order: source.Order, Limit: source.Limit, Where: source.Where, Follows: source.Follows, FollowsBy: source.FollowsBy}
		known := p.connections[source.Name]
		switch {
		case known != nil && known.object == source.Object && known.options.same(wanted):
		case production:
			diagnostics = append(diagnostics, view.Diagnostic{Node: source.Node, Message: fmt.Sprintf("the build does not have data-source %s as this view says it: run wails3 edit sync and build again", source.Name)})
		case known != nil:
			known.object, known.options, known.shape = source.Object, wanted, nil
		default:
			p.connections[source.Name] = &connection{name: source.Name, object: source.Object, options: wanted}
		}
	}
	set := p.compile(definitions)
	for _, file := range sortedKeys(definitions) {
		if err := p.settle(file, definitions[file], set, production); err != nil {
			fail("data", "%v", err)
		}
	}
	for _, file := range sortedKeys(p.objects) {
		if _, read := definitions[file]; read || p.objects[file].compiled == nil {
			continue
		}
		if production {
			fail("data", "the build has a struct for %s, and %s has no such file: run wails3 edit sync and build again", file, dataobject.Folder)
		} else {
			p.warn(file, "the build has a struct for %s, and %s has no such file: wails3 edit sync removes it", file, dataobject.Folder)
		}
	}
	for _, name := range sortedKeys(p.connections) {
		if err := p.connectOne(p.connections[name]); err != nil {
			fail("data", "data-source %s: %v", name, err)
		}
	}
	return diagnostics
}

// settle decides what an object runs on. The generated struct is what ships, and a
// stand-in is only ever for a file that is ahead of it, in a development build.
func (p *Project) settle(file string, definition *dataobject.Object, set *datalogic.Set, production bool) error {
	known := p.objects[file]
	generated := strings.ReplaceAll(file, "-", "_") + "_gen.go"
	if known == nil {
		if production {
			return fmt.Errorf("the build has no struct for %s%s, because %s was not there when it was made: run wails3 edit sync and build again", file, dataobject.Extension, generated)
		}
		known = &object{file: file}
		p.objects[file] = known
	}
	known.table, known.kind = definition.Table, definition.Name
	// The same files keep their logic, so that only a change to one reconnects.
	logic := known.logic
	if set != nil {
		if err := set.Problem(file); err != nil {
			return err
		}
		logic = set.Logic(file)
	}
	known.definition, known.logic = definition, logic
	var differences []string
	if known.compiled != nil {
		differences = definition.Diff(known.compiled)
		if len(differences) == 0 {
			known.shape = known.compiled
			return nil
		}
		if production {
			return fmt.Errorf("%s is stale, as %s: run wails3 edit sync and build again", generated, strings.Join(differences, "; "))
		}
	}
	shape, err := definition.StructType()
	if err != nil {
		return err
	}
	known.shape = shape
	if known.compiled != nil {
		p.warn(file, "%s is ahead of this build, so it is running on a type made from the file until the rebuild (%s)%s", file+dataobject.Extension, strings.Join(differences, "; "), hooksLost(known.compiled))
	}
	return nil
}

// compile compiles the data files together if any of them has changed, since a value
// of one can read the others. It returns nil when none has, so each keeps its logic.
func (p *Project) compile(definitions map[string]*dataobject.Object) *datalogic.Set {
	changed := false
	objects := make([]*dataobject.Object, 0, len(definitions))
	for _, file := range sortedKeys(definitions) {
		definition := definitions[file]
		known := p.objects[file]
		if known == nil || known.definition == nil || !reflect.DeepEqual(known.definition, definition) {
			changed = true
		}
		objects = append(objects, definition)
	}
	for file, known := range p.objects {
		if _, read := definitions[file]; !read && known.definition != nil {
			changed = true // one that has gone changes what the others read
		}
	}
	if !changed {
		return nil
	}
	set, _ := datalogic.CompileSet(objects) // each file's problems are reported as it settles
	return set
}

// hooksLost says what a type made from a file cannot do that the build's can.
func hooksLost(compiled reflect.Type) string {
	var lost []string
	pointer := reflect.PointerTo(compiled)
	for name, hook := range map[string]reflect.Type{"BeforeSave": reflect.TypeFor[data.BeforeSaver](), "BeforeDelete": reflect.TypeFor[data.BeforeDeleter]()} {
		if pointer.Implements(hook) {
			lost = append(lost, name)
		}
	}
	if len(lost) == 0 {
		return ""
	}
	sort.Strings(lost)
	return ". " + strings.Join(lost, " and ") + " will not run until then"
}

// warn logs a problem once. It does not stop anything.
func (p *Project) warn(key, format string, args ...any) {
	message := fmt.Sprintf(format, args...)
	if !p.warned[key+message] {
		p.warned[key+message] = true
		log.Print("data: ", message)
	}
}

func readDefinitions(files fs.FS, folder string) (map[string]*dataobject.Object, []error) {
	paths, err := fs.Glob(files, path.Join(folder, dataobject.Folder, "*"+dataobject.Extension))
	if err != nil {
		return nil, []error{err}
	}
	definitions := map[string]*dataobject.Object{}
	var problems []error
	var all []*dataobject.Object
	for _, name := range paths {
		content, err := fs.ReadFile(files, name)
		if err != nil {
			problems = append(problems, err)
			continue
		}
		definition, err := dataobject.Parse(strings.TrimSuffix(path.Base(name), dataobject.Extension), content)
		if err != nil {
			problems = append(problems, err)
			continue
		}
		definitions[definition.File] = definition
		all = append(all, definition)
	}
	if err := dataobject.Check(all); err != nil {
		problems = append(problems, err)
	}
	if err := datalogic.CheckRules(all); err != nil {
		problems = append(problems, err)
	}
	return definitions, problems
}

func sortedKeys[V any](values map[string]V) []string {
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

// connectOne brings a data-source up to date with what its object runs on.
func (p *Project) connectOne(c *connection) error {
	known := p.objects[c.object]
	if known == nil || known.shape == nil {
		return fmt.Errorf("there is no object %q in views/%s", c.object, dataobject.Folder)
	}
	if c.shape == known.shape && c.logic == known.logic {
		return nil
	}
	if err := p.database(); err != nil {
		return err
	}
	fresh, err := p.owesSamples(known)
	if err != nil {
		return err
	}
	c.fresh = fresh
	if known.shape == known.compiled && !known.takenOver {
		return known.connect(p, c, known.kind)
	}
	known.takenOver = true
	if table := p.tables[c.object]; table != nil && table.shape != known.shape {
		delete(p.tables, c.object) // the table it held is on a type the store has left
		table.close()
	}
	store, err := data.OpenType(p.db, known.table, known.shape)
	if err != nil {
		return err
	}
	return connectStore(p, c, store, known.kind)
}

// connectStore binds a data-source to a store, whichever way T came about. The record
// being edited goes with it, so that a change to the file does not lose what was typed.
func connectStore[T any](p *Project, c *connection, store *data.Store[T], kind string) error {
	known := p.objects[c.object]
	// What the database cannot pick or order, Go does, through the query the canvas
	// runs on the samples.
	var query *datalogic.Query
	arrangement := datalogic.Arrangement{Order: c.options.Order, Where: c.options.Where, Limit: c.options.Limit}
	if known != nil && known.logic != nil && known.logic.InGo(arrangement) {
		var err error
		if query, err = known.logic.Query(arrangement); err != nil {
			return err
		}
	}
	// A source following another's chosen record has Go pick its records too.
	var follow *following
	if known != nil {
		var err error
		if follow, err = p.follows(c, known.definition); err != nil {
			return err
		}
		if follow != nil {
			if query, err = followQuery(known.logic, arrangement, query); err != nil {
				return err
			}
		}
	}
	// Go reads every row then, and orders and limits them itself.
	var queries []data.Query
	if query == nil {
		var err error
		if queries, err = c.options.queries(store.RowType()); err != nil {
			return err
		}
	}
	if known != nil && known.logic != nil {
		// The store refuses a taken value inside the write, so that two saves at
		// one moment cannot both get through.
		if err := store.Unique(goNames(store.RowType(), known.logic.Unique())...); err != nil {
			return err
		}
	}
	if c.fresh {
		if err := seed(store, p.objects[c.object].definition, p.objects[c.object].logic); err != nil {
			return err
		}
		c.fresh, p.objects[c.object].unseeded = false, ""
	}
	// What its values read of the other objects, which an arrangement by a total
	// orders by too.
	var (
		related     datalogic.Related
		version     fluidui.Ref[uint64]
		options     map[string]fluidui.Ref[[]string]
		stopReading = func() {}
	)
	if known != nil {
		var err error
		if related, version, options, stopReading, err = p.reading(known.logic, known.definition); err != nil {
			return err
		}
	}
	source, err := New(store, queries...)
	if err != nil {
		stopReading()
		return err
	}
	if c.release != nil {
		c.release()
		c.release = nil
	}
	if query != nil {
		shown := arrange(source.Rows, query, related, version, follow)
		source.shown, c.release = shown, shown.stop
	}
	if known != nil {
		source.logic, source.notify, source.records = known.logic, p.bindings.Toast, &records{p: p}
		source.definition = known.definition
		c.logic = known.logic
		if c.stopReading != nil {
			c.stopReading()
		}
		source.related, source.version, source.options, c.stopReading = related, version, options, stopReading
		if source.picking, err = p.linking(c.object); err != nil {
			return err
		}
	}
	if follow != nil {
		source.waiting = follow.waiting()
	}
	if c.current != nil {
		if value, ok := carry(c.current(), store.RowType()).(T); ok {
			source.Current.Set(value)
		}
	}
	bind(p.bindings, c.name, kind, source)
	if known != nil {
		choose(p, c, source, known.definition)
	}
	if source.picking != nil {
		// A form that edits another record shows what that one picks.
		source.showPicks(source.Current.Get())
		watching, stop := source.Current.Watch(source.showPicks), c.stopReading
		c.stopReading = func() {
			watching()
			if stop != nil {
				stop()
			}
		}
	}
	c.shape, c.current = store.RowType(), func() any { return source.Current.Get() }
	return nil
}

// owesSamples reports whether the table of an object that seeds is to take its
// samples: it does not exist yet, or it did not when the object was first connected
// and no seed of it has landed since. An empty table that has had them is not owed
// them again, as every record may have been deleted.
func (p *Project) owesSamples(known *object) (bool, error) {
	if known.definition == nil || !known.definition.Seed {
		return false, nil
	}
	if known.unseeded == known.table {
		return true, nil
	}
	has, err := p.db.Has(known.table)
	if err != nil || has {
		return false, err
	}
	known.unseeded = known.table
	return true, nil
}

// goNames are fields' names in Go, in a struct with their IDs.
func goNames(shape reflect.Type, fields []dataobject.Field) []string {
	var names []string
	for _, field := range fields {
		for i := range shape.NumField() {
			if fieldID(shape.Field(i)) == field.ID {
				names = append(names, shape.Field(i).Name)
			}
		}
	}
	return names
}

// queries turns what a view says into a Query, with the names Go has.
func (o Options) queries(shape reflect.Type) ([]data.Query, error) {
	var queries []data.Query
	order := make([]string, 0, len(o.Order))
	for _, name := range o.Order {
		spelled, reversed := strings.CutPrefix(name, "-")
		found := ""
		for i := range shape.NumField() {
			if dataobject.ViewName(shape.Field(i).Name) == spelled {
				found = shape.Field(i).Name
			}
		}
		if found == "" {
			return nil, errors.New("order names " + spelled + ", which is not a field")
		}
		if reversed {
			found = "-" + found
		}
		order = append(order, found)
	}
	if len(order) > 0 {
		queries = append(queries, data.OrderBy(order...))
	}
	if o.Limit > 0 {
		queries = append(queries, data.Limit(o.Limit))
	}
	return queries, nil
}

// seed puts a data file's samples in a table it has just made. Each starts as a new
// record does, defaults and all.
func seed[T any](store *data.Store[T], definition *dataobject.Object, logic *datalogic.Logic) error {
	records := make([]T, 0, len(definition.Samples))
	for index, sample := range definition.Samples {
		record := store.Draft()
		if logic != nil {
			record, _ = setValues(record, logic.Defaults(dataobject.Now()))
		}
		given := map[string]any{}
		for name, value := range sample {
			if field, known := definition.Field(name); known {
				given[field.ID] = value
			}
		}
		record, err := setValues(record, given)
		if err == nil && logic != nil {
			// A date that follows another follows the sample's: due after it went out.
			record, err = setValues(record, logic.Follow(record))
		}
		if err != nil {
			return fmt.Errorf("%s%s, sample %d, %w", definition.File, dataobject.Extension, index+1, err)
		}
		if logic != nil {
			record, _ = setValues(record, logic.Normalised(record))
		}
		records = append(records, record)
	}
	return store.PutAll(records)
}

// setValues sets a record's fields from values by field ID, as JSON or a data file's
// defaults give them. A record held as any is copied, since nothing in an any can be
// written to.
func setValues[T any](record T, values map[string]any) (T, error) {
	if len(values) == 0 {
		return record, nil
	}
	held := reflect.ValueOf(&record).Elem()
	if held.Kind() == reflect.Interface {
		if !held.Elem().IsValid() {
			return record, nil
		}
		copied := reflect.New(held.Elem().Type()).Elem()
		copied.Set(held.Elem())
		held = copied
	}
	for i := range held.NumField() {
		value, given := values[fieldID(held.Type().Field(i))]
		if !given {
			continue
		}
		if err := setSample(held.Field(i), value); err != nil {
			return record, fmt.Errorf("%s: %w", held.Type().Field(i).Name, err)
		}
	}
	if typed, ok := held.Interface().(T); ok {
		record = typed
	}
	return record, nil
}

// setSample sets a field from a value as JSON gives it.
func setSample(field reflect.Value, value any) error {
	given := reflect.ValueOf(value)
	switch {
	case value == nil:
		return nil
	case field.Type() == reflect.TypeFor[time.Time]():
		if moment, ok := value.(time.Time); ok {
			field.Set(reflect.ValueOf(moment))
			return nil
		}
		// A day is local midnight, as the canvas and a form show it.
		text, _ := value.(string)
		if moment, ok := dataobject.ParseTime(text); ok {
			field.Set(reflect.ValueOf(moment))
			return nil
		}
		return fmt.Errorf("%v is not a date", value)
	case field.Type() == reflect.TypeFor[[]string]():
		items, _ := value.([]any)
		list := make([]string, len(items))
		for i, item := range items {
			list[i] = fmt.Sprint(item)
		}
		field.Set(reflect.ValueOf(list))
		return nil
	case given.CanConvert(field.Type()) && (given.Kind() == field.Kind() || isNumber(given.Kind()) && isNumber(field.Kind())):
		field.Set(given.Convert(field.Type()))
		return nil
	}
	return fmt.Errorf("%v cannot be a %s", value, field.Type())
}

func isNumber(kind reflect.Kind) bool {
	return kind >= reflect.Int && kind <= reflect.Float64
}

// carry moves a record from one shape to another, field by field, by ID.
func carry(value any, shape reflect.Type) any {
	held := reflect.ValueOf(value)
	if !held.IsValid() || held.Kind() != reflect.Struct {
		return nil
	}
	if held.Type() == shape {
		return value
	}
	fields := map[string]reflect.Value{}
	for i := range held.NumField() {
		fields[fieldID(held.Type().Field(i))] = held.Field(i)
	}
	row := reflect.New(shape).Elem()
	for i := range shape.NumField() {
		if field, ok := fields[fieldID(shape.Field(i))]; ok && field.Type() == shape.Field(i).Type {
			row.Field(i).Set(field)
		}
	}
	return row.Interface()
}

func fieldID(field reflect.StructField) string {
	id, _, _ := strings.Cut(field.Tag.Get("data"), ",")
	if id == "" {
		return field.Name
	}
	return id
}
