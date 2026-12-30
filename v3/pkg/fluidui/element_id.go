package fluidui

import (
	"errors"
	"fmt"
	"reflect"
	"strconv"
	"strings"
	"sync/atomic"
	"unsafe"
)

// An element made without an ID, and not given one with ID, has a placeholder until it
// is added to a window. Then it is given one from where it is in the tree: "@" and
// the path of kinds to it, such as "@flex1/input2", the second input in the first
// flex. IDs that begin with "@" are kept for these, and ID refuses them.
const autoIDPrefix = "@"

// placeholderPrefix begins a placeholder: an ID nobody chose, that a window replaces.
const placeholderPrefix = "@@"

var placeholders atomic.Uint64

// placeholderID is a new placeholder, unlike any other.
func placeholderID() string {
	return placeholderPrefix + strconv.FormatUint(placeholders.Add(1), 10)
}

// ID names the element. A window needs a name for anything it must find again: an
// element code focuses, scrolls to or reads through UI, one a Trigger, CloseTarget or
// For names, one an agent or a test acts on, and one whose state must survive a
// rebuild under wails3 dev even when the elements around it change. Without one, an
// element is named by its place in the tree when it is added, which is enough for
// everything else.
//
// IDs are unique in a window. The parts of a compound element take its ID and a
// suffix, as "name::label". An ID may not be empty or begin with "@".
func (e Element) ID(id string) Element {
	if e.Widget == nil {
		return e
	}
	if err := checkID(id); err != nil {
		e.err = errors.Join(e.err, err)
		return e
	}
	if old := e.Widget.ID; old != id {
		r := newIDResolver(nil)
		r.renames[old] = id
		renameTree(e, r.apply, map[*Widget]bool{})
	}
	return e
}

// renameTree renames an element, its parts and what they hold of each other's IDs.
func renameTree(e Element, rename func(string) string, seen map[*Widget]bool) {
	if e.Widget != nil && !seen[e.Widget] {
		seen[e.Widget] = true
		renameReferences(e.Widget, rename)
	}
	for _, child := range e.Children {
		renameTree(child, rename, seen)
	}
}

// ID names the list: see Element.ID.
func (l ListElement[T]) ID(id string) ListElement[T] {
	l.Element = l.Element.ID(id)
	return l
}

func checkID(id string) error {
	switch {
	case id == "":
		return errors.New("an ID cannot be empty")
	case strings.HasPrefix(id, autoIDPrefix):
		return fmt.Errorf("ID %q begins with %q, which is kept for IDs a window gives", id, autoIDPrefix)
	}
	return nil
}

// idResolver gives elements their IDs as a tree is added: each placeholder, and each
// ID that ID replaced, becomes its final ID, and so does everything named after it.
type idResolver struct {
	renames map[string]string
	used    map[string]bool
	taken   func(string) bool // what the window already has, or nil
}

func newIDResolver(taken func(string) bool) *idResolver {
	return &idResolver{renames: map[string]string{}, used: map[string]bool{}, taken: taken}
}

// placeholderEnd is the length of the placeholder id begins with, or 0.
func placeholderEnd(id string) int {
	if !strings.HasPrefix(id, placeholderPrefix) {
		return 0
	}
	end := len(placeholderPrefix)
	for end < len(id) && id[end] >= '0' && id[end] <= '9' {
		end++
	}
	if end == len(placeholderPrefix) {
		return 0
	}
	return end
}

// isPlaceholder reports whether id is a placeholder, and not the ID of a part of one.
func isPlaceholder(id string) bool { return id != "" && placeholderEnd(id) == len(id) }

// apply is id with a renamed element's ID, or the ID its name begins with, replaced.
// A part named after a placeholder may use any separator, as "@@4:row:2" does.
func (r *idResolver) apply(id string) string {
	if r == nil || len(r.renames) == 0 || id == "" {
		return id
	}
	head, rest := id, ""
	if end := placeholderEnd(id); end > 0 {
		head, rest = id[:end], id[end:]
	} else if i := strings.Index(id, "::"); i >= 0 {
		head, rest = id[:i], id[i:]
	}
	if final, ok := r.renames[head]; ok {
		return final + rest
	}
	return id
}

// name gives w its final ID, before it is built or its children are. parent is the
// final ID of the widget it goes in, and counts numbers its siblings by kind.
func (r *idResolver) name(w *Widget, parent string, counts map[string]int) {
	w.ID = r.apply(w.ID)
	if isPlaceholder(w.ID) {
		old := w.ID
		w.ID = r.place(w, parent, counts)
		r.renames[old] = w.ID
	}
}

// place is an ID from w's place in the tree.
func (r *idResolver) place(w *Widget, parent string, counts map[string]int) string {
	slug := strings.ReplaceAll(kindName(w), " ", "-")
	base := autoIDPrefix
	if parent != "" {
		base += strings.TrimPrefix(parent, autoIDPrefix) + "/"
	}
	for {
		counts[slug]++
		id := base + slug + strconv.Itoa(counts[slug])
		if !r.used[id] && (r.taken == nil || !r.taken(id)) {
			r.used[id] = true
			return id
		}
	}
}

// finish renames what refers to a renamed element: a parent, a label's control, a
// trigger and the rest.
func (r *idResolver) finish(entries []elementEntry) {
	if len(r.renames) == 0 {
		return
	}
	for i := range entries {
		entries[i].parent = r.apply(entries[i].parent)
		renameReferences(entries[i].widget, r.apply)
	}
}

// renameReferences changes every ID a widget holds of another's.
func renameReferences(w *Widget, rename func(string) string) {
	renameLinks(w, rename)
	renameController(w, rename)
}

// renameLinks changes the IDs in a widget's own fields and options.
func renameLinks(w *Widget, rename func(string) string) {
	w.ID = rename(w.ID)
	w.Parent = rename(w.Parent)
	for _, reference := range []*string{&w.Group, &w.Trigger, &w.CloseTarget, &w.labelFor, &w.DragWithin, &w.returnFocus} {
		if *reference != "" {
			*reference = rename(*reference)
		}
	}
	renameOptionIDs(w, rename)
}

// renameController changes the IDs that a widget's controller and state hold.
func renameController(w *Widget, rename func(string) string) {
	if w.component != nil {
		renameHeld(w.component.state, rename)
	}
	if w.mount != nil {
		renameHeld(w.mount.controller, rename)
	}
}

// renameOptionIDs renames the IDs a widget's options name, such as a dialog's
// ContentID or an alert dialog's CancelID: the string fields whose names end in ID,
// and the string slices whose names end in IDs, of each options struct it points to.
// A compound element names its parts from its own ID, so without this, naming one
// with Element.ID after it was made left its options naming the old parts.
func renameOptionIDs(w *Widget, rename func(string) string) {
	v := reflect.ValueOf(w).Elem()
	for i := range v.NumField() {
		field := v.Field(i)
		if field.Kind() != reflect.Pointer || field.IsNil() || field.Type().Elem().Kind() != reflect.Struct ||
			!strings.HasSuffix(field.Type().Elem().Name(), "Options") {
			continue
		}
		options := field.Elem()
		for j := range options.NumField() {
			name, value := options.Type().Field(j).Name, options.Field(j)
			if !value.CanSet() {
				continue
			}
			switch {
			case value.Kind() == reflect.String && strings.HasSuffix(name, "ID"):
				if s := value.String(); s != "" {
					value.SetString(rename(s))
				}
			case value.Kind() == reflect.Slice && value.Type().Elem().Kind() == reflect.String && strings.HasSuffix(name, "IDs"):
				renameSlice(value, rename)
			}
		}
	}
}

// renameHeld renames the IDs a widget's controller or state keeps of its own, such as
// the ID it was made with and those in the options it was given: the strings in the
// struct it points to and in the structs in that, but not what it points to in turn.
// Only a field named as an ID changes (see namesID), so a text that reads like an ID
// does not. A controller that holds IDs elsewhere, as Forms does in its maps and
// forms, renames them itself.
func renameHeld(held any, rename func(string) string) {
	if renamer, ok := held.(interface{ renameIDs(func(string) string) }); ok {
		renamer.renameIDs(rename)
		return
	}
	v := reflect.ValueOf(held)
	if !v.IsValid() || v.Kind() != reflect.Pointer || v.IsNil() || v.Elem().Kind() != reflect.Struct {
		return
	}
	renameStrings(v.Elem(), rename)
}

// namesID reports whether a field of this name holds an ID, or a slice of them.
func namesID(name string) bool {
	return name == "id" || name == "ids" || strings.HasSuffix(name, "ID") || strings.HasSuffix(name, "IDs")
}

func renameStrings(v reflect.Value, rename func(string) string) {
	for i := range v.NumField() {
		field := v.Field(i)
		if field.Kind() != reflect.Struct && !namesID(v.Type().Field(i).Name) {
			continue
		}
		if !field.CanSet() {
			field = reflect.NewAt(field.Type(), unsafe.Pointer(field.UnsafeAddr())).Elem()
		}
		switch field.Kind() {
		case reflect.String:
			if s := field.String(); s != "" {
				if renamed := rename(s); renamed != s {
					field.SetString(renamed)
				}
			}
		case reflect.Struct:
			renameStrings(field, rename)
		case reflect.Slice:
			if field.Type().Elem().Kind() == reflect.String {
				renameSlice(field, rename)
			}
		}
	}
}

// renameSlice renames the IDs in a slice. It changes a copy, because the slice may be
// the application's own.
func renameSlice(ids reflect.Value, rename func(string) string) {
	renamed := reflect.MakeSlice(ids.Type(), ids.Len(), ids.Len())
	changed := false
	for i := range ids.Len() {
		id := ids.Index(i).String()
		if id != "" {
			id = rename(id)
		}
		renamed.Index(i).SetString(id)
		changed = changed || id != ids.Index(i).String()
	}
	if changed {
		ids.Set(renamed)
	}
}
