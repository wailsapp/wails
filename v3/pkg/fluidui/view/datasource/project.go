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

	"github.com/wailsapp/wails/v3/internal/dataobject"
	"github.com/wailsapp/wails/v3/pkg/data"
	"github.com/wailsapp/wails/v3/pkg/fluidui/view"
)

// Options says which rows of an object a data-source shows.
type Options struct {
	// Order is field names as a view spells them, each with a leading - to reverse it.
	Order []string
	// Limit is the most rows to show. Zero is no limit.
	Limit int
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
}

// object is one data file, and what it runs on.
type object struct {
	file, table, kind string
	// compiled is the generated struct, and connect binds it. Neither is set for a file
	// the build has not seen.
	compiled reflect.Type
	connect  func(*Project, *connection, string) error
	// shape is what connections should be on, and takenOver means a type made from the
	// file has had the table, so that the compiled struct cannot open it by T.
	shape     reflect.Type
	takenOver bool
}

// connection is one data-source.
type connection struct {
	name, object string
	options      Options
	shape        reflect.Type
	current      func() any
}

// Open starts a project on b. A *data.DB among models is the database, which is how a
// project chooses its own. Otherwise it is data.OpenApp(app), opened when first needed.
func Open(b *view.Bindings, app string, models ...any) *Project {
	p := &Project{bindings: b, app: app, objects: map[string]*object{}, connections: map[string]*connection{}, warned: map[string]bool{}}
	for _, model := range models {
		if db, ok := model.(*data.DB); ok {
			p.db = db
		}
	}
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
	for _, source := range sources {
		wanted := Options{Order: source.Order, Limit: source.Limit}
		known := p.connections[source.Name]
		switch {
		case known != nil && known.object == source.Object && slices.Equal(known.options.Order, wanted.Order) && known.options.Limit == wanted.Limit:
		case production:
			diagnostics = append(diagnostics, view.Diagnostic{Node: source.Node, Message: fmt.Sprintf("the build does not have data-source %s as this view says it: run wails3 edit sync and build again", source.Name)})
		case known != nil:
			known.object, known.options, known.shape = source.Object, wanted, nil
		default:
			p.connections[source.Name] = &connection{name: source.Name, object: source.Object, options: wanted}
		}
	}
	for _, file := range sortedKeys(definitions) {
		if err := p.settle(file, definitions[file], production); err != nil {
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
func (p *Project) settle(file string, definition *dataobject.Object, production bool) error {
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
	if c.shape == known.shape {
		return nil
	}
	if err := p.database(); err != nil {
		return err
	}
	if known.shape == known.compiled && !known.takenOver {
		return known.connect(p, c, known.kind)
	}
	known.takenOver = true
	store, err := data.OpenType(p.db, known.table, known.shape)
	if err != nil {
		return err
	}
	return connectStore(p, c, store, known.kind)
}

// connectStore binds a data-source to a store, whichever way T came about. The record
// being edited goes with it, so that a change to the file does not lose what was typed.
func connectStore[T any](p *Project, c *connection, store *data.Store[T], kind string) error {
	queries, err := c.options.queries(store.RowType())
	if err != nil {
		return err
	}
	source, err := New(store, queries...)
	if err != nil {
		return err
	}
	if c.current != nil {
		if value, ok := carry(c.current(), store.RowType()).(T); ok {
			source.Current.Set(value)
		}
	}
	bind(p.bindings, c.name, kind, source)
	c.shape, c.current = store.RowType(), func() any { return source.Current.Get() }
	return nil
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
