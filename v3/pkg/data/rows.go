package data

import (
	"errors"
	"reflect"
	"slices"
	"sync"
	"weak"
)

// Rows is a live list of records, kept up to date by the store it came from. It
// holds what the query last returned, in memory, so nothing that reads it waits for
// the database.
//
// It has the methods of fluidui.Ref[[]T], so it binds to a list or table as it is, and
// this package needs nothing from the toolkit:
//
//	all, err := notes.Rows(data.OrderBy("Title"))
//	...
//	fluidui.List(all, row).ID("notes").Key(noteID).Select(current)
//	fluidui.TableOf(all).ID("notes")
//	count := fluidui.Computed(all, func(n []Note) string { return fmt.Sprint(len(n), " notes") })
type Rows[T any] struct {
	store *Store[T]
	plan  plan

	// loading lets one read land at a time. loaded is the version the last one saw.
	loading sync.Mutex
	loaded  uint64

	mu       sync.Mutex
	rows     []T
	nextID   int
	watchers map[int]func([]T)
}

// Rows returns a list of the records a Query selects, loaded and ready to bind. It
// reads the database, so call it before the window opens or in an action. A store
// keeps a list only for as long as something else does, so one that is finished with
// costs nothing.
func (s *Store[T]) Rows(queries ...Query) (*Rows[T], error) {
	if s.tx != nil {
		return nil, errors.New("data: a list shows what has landed, so make it from the store, not the store in a transaction")
	}
	plan, err := s.table.plan(queries)
	if err != nil {
		return nil, err
	}
	list := &Rows[T]{store: s, plan: plan}
	// A write that lands while this loads waits to refresh until it has finished.
	list.loading.Lock()
	defer list.loading.Unlock()
	s.mu.Lock()
	s.lists = append(s.lists, weak.Make(list))
	s.mu.Unlock()
	version := s.version.Load()
	rows, err := s.read(plan.where+plan.order, plan.args)
	if err != nil {
		return nil, err
	}
	list.keep(version, rows)
	return list, nil
}

// RowType returns the struct each record is, which is what lets a table find its
// columns in records of a store from OpenType.
func (r *Rows[T]) RowType() reflect.Type { return r.store.table.row }

// Get returns the records as last read. It never waits for the database, so it is
// safe on the UI thread. The slice is the caller's own, though what its records
// point to is shared.
func (r *Rows[T]) Get() []T {
	r.mu.Lock()
	defer r.mu.Unlock()
	return slices.Clone(r.rows)
}

// Set does nothing, as for fluidui.Computed: a list shows the database, and Put and Delete
// are how to change it.
func (r *Rows[T]) Set([]T) {}

// Watch calls fn after each change to the records, on the goroutine that wrote them.
// A write that leaves the list as it was calls nothing. The returned function stops
// watching.
func (r *Rows[T]) Watch(fn func([]T)) (cancel func()) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.watchers == nil {
		r.watchers = map[int]func([]T){}
	}
	id := r.nextID
	r.nextID++
	r.watchers[id] = fn
	return func() {
		r.mu.Lock()
		defer r.mu.Unlock()
		delete(r.watchers, id)
	}
}

// refresh brings the list up to date with every write that landed before the call.
// If a read that began after those has landed, there is nothing to do.
func (r *Rows[T]) refresh() error {
	wanted := r.store.version.Load()
	r.loading.Lock()
	if r.loaded >= wanted {
		r.loading.Unlock()
		return nil
	}
	version := r.store.version.Load()
	rows, err := r.store.read(r.plan.where+r.plan.order, r.plan.args)
	if err != nil {
		r.loading.Unlock()
		return err
	}
	notify := r.keep(version, rows)
	r.loading.Unlock()
	notify()
	return nil
}

// keep stores what a read saw, holding r.loading, and returns what tells the
// watchers, for after that is released.
func (r *Rows[T]) keep(version uint64, rows []T) (notify func()) {
	r.loaded = version
	r.mu.Lock()
	defer r.mu.Unlock()
	if len(r.rows) == 0 && len(rows) == 0 || reflect.DeepEqual(r.rows, rows) {
		return func() {}
	}
	r.rows = rows
	watchers := make([]func([]T), 0, len(r.watchers))
	for _, watch := range r.watchers {
		watchers = append(watchers, watch)
	}
	return func() {
		for _, watch := range watchers {
			watch(slices.Clone(rows))
		}
	}
}
