// Package hints words the mistakes people and tools make in hand-written files:
// the nearest valid name for a typo, and where in a JSON file a problem is.
package hints

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"reflect"
	"slices"
	"strings"
)

// Nearest returns the candidate closest to name, or "" when none is close enough
// to be a typo. Case is ignored, so Preferences.Name finds preferences.name.
func Nearest(name string, candidates []string) string {
	lowered := strings.ToLower(name)
	limit := max(2, len([]rune(name))/3)
	best, bestDistance := "", limit+1
	for _, candidate := range candidates {
		if distance := editDistance(lowered, strings.ToLower(candidate)); distance < bestDistance {
			best, bestDistance = candidate, distance
		}
	}
	return best
}

// NearestWords returns the candidate sharing the most hyphenated words with name,
// or "" when none shares any. It finds what spelling cannot: plus-circle has few
// letters in the right place for circle-plus. Ties go to the shortest candidate,
// then to the earliest.
func NearestWords(name string, candidates []string) string {
	words := strings.Split(strings.ToLower(name), "-")
	best, bestShared := "", 0
	for _, candidate := range candidates {
		shared := 0
		for _, word := range strings.Split(strings.ToLower(candidate), "-") {
			if slices.Contains(words, word) {
				shared++
			}
		}
		if shared > bestShared || shared > 0 && shared == bestShared && len(candidate) < len(best) {
			best, bestShared = candidate, shared
		}
	}
	return best
}

// DidYouMean is the end of a message: "; did you mean label?", or "".
func DidYouMean(name string, candidates []string) string {
	if nearest := Nearest(name, candidates); nearest != "" {
		return "; did you mean " + nearest + "?"
	}
	return ""
}

// NearestNames returns up to three candidates near name, for a name that is not one:
// what aliases maps it to first, as the name another toolkit gives a thing, then the
// candidates a typo away, nearest first, then those that contain name or that name
// contains, as date in date-picker. Case, underscores and spaces are ignored, and a
// candidate that is name itself is never returned.
func NearestNames(name string, candidates []string, aliases map[string]string) []string {
	normal := func(text string) string {
		return strings.NewReplacer("_", "-", " ", "-").Replace(strings.ToLower(strings.TrimSpace(text)))
	}
	key := normal(name)
	if key == "" {
		return nil
	}
	var near []string
	add := func(candidate string) {
		if candidate != "" && normal(candidate) != key && !slices.Contains(near, candidate) && len(near) < 3 {
			near = append(near, candidate)
		}
	}
	if alias, ok := aliases[key]; ok && slices.Contains(candidates, alias) {
		add(alias)
	}
	limit := max(2, len([]rune(key))/3)
	type typo struct {
		name     string
		distance int
	}
	var typos []typo
	for _, candidate := range candidates {
		if distance := editDistance(key, normal(candidate)); distance <= limit && 2*distance < len([]rune(key)) {
			typos = append(typos, typo{candidate, distance})
		}
	}
	slices.SortStableFunc(typos, func(a, b typo) int { return a.distance - b.distance })
	for _, found := range typos {
		add(found.name)
	}
	for _, candidate := range candidates {
		if c := normal(candidate); len(c) >= 3 && (strings.Contains(key, c) || len(key) >= 3 && strings.Contains(c, key)) {
			add(candidate)
		}
	}
	return near
}

// DidYouMeanAny is the end of a message naming the names near: "; did you mean date?",
// "; did you mean input or text?", or "" when there are none.
func DidYouMeanAny(names []string) string {
	switch len(names) {
	case 0:
		return ""
	case 1:
		return "; did you mean " + names[0] + "?"
	}
	return "; did you mean " + strings.Join(names[:len(names)-1], ", ") + " or " + names[len(names)-1] + "?"
}

// editDistance is the Levenshtein distance, counting a swap of neighbours as one.
func editDistance(a, b string) int {
	x, y := []rune(a), []rune(b)
	before, previous, current := make([]int, len(y)+1), make([]int, len(y)+1), make([]int, len(y)+1)
	for j := range previous {
		previous[j] = j
	}
	for i := 1; i <= len(x); i++ {
		current[0] = i
		for j := 1; j <= len(y); j++ {
			cost := 1
			if x[i-1] == y[j-1] {
				cost = 0
			}
			current[j] = min(previous[j]+1, current[j-1]+1, previous[j-1]+cost)
			if i > 1 && j > 1 && x[i-1] == y[j-2] && x[i-2] == y[j-1] {
				current[j] = min(current[j], before[j-2]+1)
			}
		}
		before, previous, current = previous, current, before
	}
	return previous[len(y)]
}

// Nested marks a decoding error from a value with its own UnmarshalJSON. Its
// offsets start at Raw, not at the start of the file.
type Nested struct {
	Raw []byte
	Err error
}

func (e *Nested) Error() string { return e.Err.Error() }
func (e *Nested) Unwrap() error { return e.Err }

// Position converts a byte offset into a 1-based line and column.
func Position(data []byte, offset int) (line, column int) {
	offset = max(0, min(offset, len(data)))
	before := data[:offset]
	line = bytes.Count(before, []byte("\n")) + 1
	return line, offset - bytes.LastIndexByte(before, '\n')
}

// JSON describes a failed decode of data, with its line and column where the
// decoder gives one. The result reads "line 3, column 12: ...".
func JSON(data []byte, err error) string {
	var syntax *json.SyntaxError
	var mismatch *json.UnmarshalTypeError
	switch {
	case errors.As(err, &syntax):
		// Offset counts the bytes read, so the bad byte is the last of them.
		return at(data, int(syntax.Offset)-1) + syntax.Error()
	case errors.As(err, &mismatch):
		offset := int(mismatch.Offset)
		var nested *Nested
		if errors.As(err, &nested) {
			if start := bytes.Index(data, nested.Raw); start >= 0 {
				offset += start
			}
		}
		return at(data, offset-1) + mismatched(mismatch)
	case errors.Is(err, io.ErrUnexpectedEOF):
		return at(data, len(data)) + "the file ends too soon"
	}
	return strings.TrimPrefix(err.Error(), "json: ")
}

func at(data []byte, offset int) string {
	line, column := Position(data, offset)
	return fmt.Sprintf("line %d, column %d: ", line, column)
}

func mismatched(err *json.UnmarshalTypeError) string {
	want := kindName(err.Type)
	if err.Field == "" {
		return fmt.Sprintf("this must be %s, not %s", want, err.Value)
	}
	return fmt.Sprintf("%q must be %s, not %s", err.Field, want, err.Value)
}

func kindName(kind reflect.Type) string {
	for kind.Kind() == reflect.Pointer {
		kind = kind.Elem()
	}
	switch kind.Kind() {
	case reflect.String:
		return "text"
	case reflect.Bool:
		return "true or false"
	case reflect.Slice, reflect.Array:
		return "a list"
	case reflect.Map, reflect.Struct:
		return "an object"
	}
	return "a number"
}
