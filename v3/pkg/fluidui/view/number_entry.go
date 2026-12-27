package view

import (
	"math"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/wailsapp/wails/v3/internal/dataobject"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// numberEntry lists the components whose text a number can be typed into: their value
// binds a float64 as well as a string, as a record's price is.
var numberEntry = map[string]bool{"input": true}

// numberChoice lists the components that choose a whole number by its text: a select's
// value binds a record's int field, as a reference to a record with a whole-number key
// is, its items giving each key as text. Any other number still needs a string, in the
// application and in a tool's stand-ins (ManifestBindings), which know an int field by
// its struct's fields in the manifest.
var numberChoice = map[string]bool{"select": true}

// numberAsText is a number property as the text of a field. What is typed stays as it
// is typed, so 1. stays 1. until the next digit, while the number follows it. Text
// that is not a number leaves the number where it was, and an empty field is 0. A
// whole number, as an int field is, takes no fraction: 1.5 waits, as "-" does.
func numberAsText(number boundProperty) boundProperty {
	ref, ok := number.ref.(fluidui.Ref[float64])
	if !ok {
		return number
	}
	whole := number.whole
	text := &typedText[float64]{value: ref,
		format: number.numberText,
		parse: func(typed string) (float64, bool) {
			if strings.TrimSpace(typed) == "" {
				return 0, true
			}
			value, ok := number.readNumber(typed)
			return value, ok && (!whole || value == math.Trunc(value))
		},
		same: func(a, b float64) bool { return a == b }}
	return boundProperty{kind: stringValue, readOnly: number.readOnly, ref: fluidui.Ref[string](text),
		get: func() any { return text.Get() },
		set: func(value any) {
			if typed, ok := value.(string); ok {
				text.Set(typed)
			}
		}, markSecret: number.markSecret, secret: number.secret, typedOver: true, whole: whole}
}

// timeText is a time as the text of a field: a day, as 2026-12-24, or a day and a
// minute, as 2026-12-24 09:30, and nothing for no time. Text that is not yet a time
// stays as it is typed and leaves the time where it was; an empty field is no time.
type timeText = typedText[time.Time]

func newTimeText(moment fluidui.Ref[time.Time]) *timeText {
	return &typedText[time.Time]{value: moment, format: formatTime, parse: parseTime, same: time.Time.Equal}
}

// formatTime is how a field, a table's cell and the canvas show a time, as a data
// file's samples spell one.
func formatTime(moment time.Time) string { return dataobject.FormatTime(moment) }

func parseTime(typed string) (time.Time, bool) {
	if strings.TrimSpace(typed) == "" {
		return time.Time{}, true
	}
	return dataobject.ParseTime(typed)
}

// typedText is a value as the text of a field. typed is what was last typed, and at
// the value it left: the text shows until the value changes from elsewhere, so that
// "-" or "1." is not lost to a redraw.
type typedText[V any] struct {
	value  fluidui.Ref[V]
	format func(V) string
	parse  func(string) (V, bool)
	same   func(V, V) bool

	mu    sync.Mutex
	typed string
	at    V
	has   bool
}

func (t *typedText[V]) Get() string {
	value := t.value.Get()
	t.mu.Lock()
	if t.has && !t.same(value, t.at) {
		t.has = false // the value moved on, so what was typed is gone
	}
	typed, has := t.typed, t.has
	t.mu.Unlock()
	if has {
		return typed
	}
	return t.format(value)
}

func (t *typedText[V]) Set(text string) {
	value, changed := t.parse(text)
	if !changed {
		value = t.value.Get() // not yet a value, such as "-": the value waits for one
	}
	t.mu.Lock()
	t.typed, t.at, t.has = text, value, true
	t.mu.Unlock()
	if changed {
		t.value.Set(value)
	}
}

func (t *typedText[V]) Watch(listener func(string)) func() {
	return t.value.Watch(func(V) { listener(t.Get()) })
}

func parseNumber(text string) (float64, bool) {
	value, err := strconv.ParseFloat(strings.TrimSpace(text), 64)
	return value, err == nil
}
