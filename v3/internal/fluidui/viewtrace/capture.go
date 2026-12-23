package viewtrace

import (
	"encoding/json"
	"fmt"
	"math"
	"reflect"
	"strconv"
	"strings"
	"unicode/utf8"
)

// MaxBytes bounds one stored value or text, and so what the buffer can hold.
const MaxBytes = 1024

// listItemCost is charged for each item of a list, so a long list of short
// strings is bounded as well.
const listItemCost = 16

// clipped marks shortened text.
const clipped = "…"

// Capture copies value into a form that is safe to keep and to encode, limited to
// MaxBytes. It holds nothing of the caller's: a cut string would otherwise keep
// all of a long original alive.
func (r *Recorder) Capture(value any) *Value {
	if value == nil {
		return nil
	}
	captured := capture(value)
	if captured.Length > 0 {
		r.truncated.Add(1)
	}
	return &captured
}

func capture(value any) Value {
	switch typed := value.(type) {
	case string:
		return captureText("string", typed)
	case bool:
		return Value{Type: "bool", Data: typed}
	case float64:
		return captureNumber(typed)
	case []string:
		return captureList(typed)
	}
	// A defined type, such as type Mode string.
	reflected := reflect.ValueOf(value)
	switch reflected.Kind() {
	case reflect.String:
		return captureText("string", reflected.String())
	case reflect.Bool:
		return Value{Type: "bool", Data: reflected.Bool()}
	case reflect.Float64:
		return captureNumber(reflected.Float())
	case reflect.Slice:
		if reflected.Type().ConvertibleTo(listType) {
			return captureList(reflected.Convert(listType).Interface().([]string))
		}
	}
	switch reflected.Kind() {
	case reflect.Struct, reflect.Map, reflect.Slice, reflect.Array, reflect.Pointer:
		if captured, ok := captureJSON(value); ok {
			return captured
		}
	}
	// fmt survives a value whose String or Error method panics.
	return captureText("text", fmt.Sprint(value))
}

// captureJSON describes a struct, map, slice or pointer as JSON, which shows every
// field where String might show one name. Whole, a value is kept as JSON itself.
// Shortened, it is the start of the text, which is no longer JSON. It reports false
// for a value JSON cannot carry, or whose methods panic.
func captureJSON(value any) (captured Value, ok bool) {
	defer func() {
		if recover() != nil {
			captured, ok = Value{}, false
		}
	}()
	encoded, err := json.Marshal(value)
	if err != nil {
		return Value{}, false
	}
	if len(encoded) <= MaxBytes {
		return Value{Type: "json", Data: json.RawMessage(encoded)}, true
	}
	return Value{Type: "json", Data: cut(string(encoded), MaxBytes), Length: len(encoded)}, true
}

var listType = reflect.TypeFor[[]string]()

func captureText(kind, text string) Value {
	if len(text) <= MaxBytes {
		return Value{Type: kind, Data: text}
	}
	return Value{Type: kind, Data: cut(text, MaxBytes), Length: len(text)}
}

func captureNumber(number float64) Value {
	if math.IsNaN(number) || math.IsInf(number, 0) {
		return Value{Type: "float64", Data: strconv.FormatFloat(number, 'g', -1, 64)}
	}
	return Value{Type: "float64", Data: number}
}

func captureList(list []string) Value {
	items := make([]string, 0, min(len(list), MaxBytes/listItemCost))
	budget := MaxBytes
	shortened := false
	for _, item := range list {
		budget -= listItemCost
		if budget < 0 {
			shortened = true
			break
		}
		if len(item) > budget {
			items = append(items, cut(item, budget))
			shortened = true
			break
		}
		items = append(items, item)
		budget -= len(item)
	}
	captured := Value{Type: "[]string", Data: items}
	if shortened {
		captured.Length = len(list)
	}
	return captured
}

// Clip limits text such as an error message to MaxBytes.
func (r *Recorder) Clip(text string) string {
	if len(text) <= MaxBytes {
		return text
	}
	r.truncated.Add(1)
	return cut(text, MaxBytes) + clipped
}

// cut copies the start of text, which is longer than limit, without splitting a
// character.
func cut(text string, limit int) string {
	for limit > 0 && !utf8.RuneStart(text[limit]) {
		limit--
	}
	return strings.Clone(text[:limit])
}
