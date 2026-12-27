package datasource

import (
	"reflect"
	"slices"
	"sync"
	"sync/atomic"

	"github.com/wailsapp/wails/v3/internal/datalogic"
	"github.com/wailsapp/wails/v3/pkg/data"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// arranged is a data-source's rows when the database cannot pick or order them: an
// order by a computed value, or a where. It follows every record of the object, and
// arranges them in Go, through the query Constructor's canvas runs on the samples,
// once each time the records change. Reading it never waits.
type arranged[T any] struct {
	all   *data.Rows[T]
	query *datalogic.Query
	// related is the other objects' records the query's values read, as totals do,
	// which arrange them again when they change.
	related datalogic.Related
	// follow, for a source following another's chosen record, keeps only the records
	// that refer to it, and arranges them again when another is chosen.
	follow *following
	// refreshing keeps one arranging at a time, so the last change wins.
	refreshing sync.Mutex
	// stop ends following the records, which a source that reconnects does, as its
	// rows are then another arrangement's.
	stop func()

	mu       sync.Mutex
	shown    []T
	nextID   int
	watchers map[int]func([]T)
}

// arranging counts the arrangements following their records, for a test to see that
// a source that reconnects lets go of the one it had.
var arranging atomic.Int64

func arrange[T any](all *data.Rows[T], query *datalogic.Query, related datalogic.Related, version fluidui.Ref[uint64], follow *following) *arranged[T] {
	a := &arranged[T]{all: all, query: query, related: related, follow: follow}
	arranging.Add(1)
	// It follows the records before it first arranges them, so a change in between
	// arranges them again rather than being missed.
	cancels := []func(){all.Watch(func([]T) { a.refresh() })}
	if version != nil {
		cancels = append(cancels, version.Watch(func(uint64) { a.refresh() }))
	}
	if follow != nil {
		cancels = append(cancels, follow.key.Watch(func(string) { a.refresh() }))
	}
	a.refresh()
	var once sync.Once
	a.stop = func() {
		once.Do(func() {
			for _, cancel := range cancels {
				cancel()
			}
			arranging.Add(-1)
		})
	}
	return a
}

// refresh arranges the records again, and tells the watchers when what shows changed.
func (a *arranged[T]) refresh() {
	a.refreshing.Lock()
	defer a.refreshing.Unlock()
	shown := a.of(a.all.Get())
	a.mu.Lock()
	if reflect.DeepEqual(a.shown, shown) {
		a.mu.Unlock()
		return
	}
	a.shown = shown
	watchers := make([]func([]T), 0, len(a.watchers))
	for _, watch := range a.watchers {
		watchers = append(watchers, watch)
	}
	a.mu.Unlock()
	for _, watch := range watchers {
		watch(slices.Clone(shown))
	}
}

func (a *arranged[T]) of(records []T) []T {
	values := make([]map[string]any, len(records))
	for i, record := range records {
		values[i] = datalogic.Values(record)
	}
	if a.follow != nil {
		kept := a.follow.keeps(values)
		var keptValues []map[string]any
		var keptRecords []T
		for i, keep := range kept {
			if keep {
				keptValues, keptRecords = append(keptValues, values[i]), append(keptRecords, records[i])
			}
		}
		values, records = keptValues, keptRecords
	}
	indexes := a.query.ApplyWith(values, a.related)
	shown := make([]T, len(indexes))
	for i, index := range indexes {
		shown[i] = records[index]
	}
	return shown
}

// Get returns the records shown, as last arranged.
func (a *arranged[T]) Get() []T {
	a.mu.Lock()
	defer a.mu.Unlock()
	return slices.Clone(a.shown)
}

// Set does nothing: the rows show the database.
func (a *arranged[T]) Set([]T) {}

// Watch calls fn after each change to the records shown.
func (a *arranged[T]) Watch(fn func([]T)) (cancel func()) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.watchers == nil {
		a.watchers = map[int]func([]T){}
	}
	id := a.nextID
	a.nextID++
	a.watchers[id] = fn
	return func() {
		a.mu.Lock()
		defer a.mu.Unlock()
		delete(a.watchers, id)
	}
}
