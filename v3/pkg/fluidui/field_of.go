package fluidui

import (
	"reflect"
	"strings"
	"sync"
	"unsafe"
	"weak"
)

// fieldRef is the Ref from FieldOf.
type fieldRef[S, F any] struct {
	ref Ref[S]
	get func(S) F
	set func(S, F) S
	// path names the field for a recording, or is nil when it is not known.
	path func() string
}

// FieldOf presents one field of a struct as a Ref of its own, so a control can
// edit a struct:
//
//	input.BindValue(fluidui.FieldOf(note, func(n *Note) *string { return &n.Title }))
//
// f must only return the address of a field of the value it is given, and may run
// on any goroutine. Set replaces the whole struct in s with only that field
// changed. On a Property, or a FieldOf of one, two goroutines setting different
// fields both land. On a Ref that has only Get and Set the later can undo the
// earlier. Watchers hear only of changes to this field.
func FieldOf[S, F any](s Ref[S], f func(*S) *F) Ref[F] {
	ref := Lens(s, func(value S) F { return *f(&value) }, func(value S, field F) S {
		*f(&value) = field
		return value
	}).(fieldRef[S, F])
	ref.path = func() string { return fieldPath(f) }
	return ref
}

// fieldPath names the field f points to, such as "Prefs.Sleep", by where it lies in
// a struct. It is "" when f does not point into the struct it is given, or needs
// more than a zero value to run.
func fieldPath[S, F any](f func(*S) *F) (path string) {
	defer func() {
		if recover() != nil {
			path = ""
		}
	}()
	var whole S
	field := f(&whole)
	if field == nil {
		return ""
	}
	offset := uintptr(unsafe.Pointer(field)) - uintptr(unsafe.Pointer(&whole))
	if offset >= unsafe.Sizeof(whole) {
		return ""
	}
	var names []string
	kind, want := reflect.TypeFor[S](), reflect.TypeFor[F]()
	for kind.Kind() == reflect.Struct {
		var found *reflect.StructField
		for i := range kind.NumField() {
			member := kind.Field(i)
			if member.Offset <= offset && offset < member.Offset+max(member.Type.Size(), 1) {
				found = &member
				break
			}
		}
		if found == nil {
			return ""
		}
		names = append(names, found.Name)
		offset -= found.Offset
		if offset == 0 && found.Type == want {
			return strings.Join(names, ".")
		}
		kind = found.Type
	}
	return ""
}

// Lens is FieldOf given how to read the part and how to make the whole with it
// changed, for where no pointer to the part can be had: a struct known only as the
// program runs is held in an any, and what is in an any cannot be written to. It
// keeps every promise FieldOf makes.
func Lens[S, F any](s Ref[S], get func(S) F, set func(S, F) S) Ref[F] {
	return fieldRef[S, F]{ref: s, get: get, set: set}
}

func (r fieldRef[S, F]) Get() F { return own(r.get(r.ref.Get())) }

func (r fieldRef[S, F]) Set(value F) { r.setFrom(value, 0) }

func (r fieldRef[S, F]) Watch(fn func(F)) (cancel func()) {
	return r.watchChanges(func(value F, _ uint64) { fn(value) })
}

func (r fieldRef[S, F]) setFrom(value F, cause uint64) {
	value = own(value)
	r.update(func(F) F { return value }, cause)
}

func (r fieldRef[S, F]) update(change func(F) F, cause uint64) {
	whole := func(value S) S { return r.set(value, change(r.get(value))) }
	if ref, ok := r.ref.(updatableRef[S]); ok {
		ref.update(whole, cause)
		return
	}
	setFrom(r.ref, whole(r.ref.Get()), cause)
}

func (r fieldRef[S, F]) watchChanges(fn func(F, uint64)) (cancel func()) {
	var mu sync.Mutex
	last := own(r.get(r.ref.Get()))
	return watchChanges(r.ref, func(value S, change uint64) {
		field := own(r.get(value))
		mu.Lock()
		changed := !same(last, field)
		last = field
		mu.Unlock()
		if changed {
			fn(field, change)
		}
	})
}

// recording speaks for the field: it is named after the whole's name and the field,
// and naming it never renames the whole.
func (r fieldRef[S, F]) recording() recordedRef {
	whole := recordingOf(r.ref)
	if whole == nil {
		return nil
	}
	return fieldRecording{whole: whole, path: r.path, typeName: reflect.TypeFor[S]().Name()}
}

// fieldRecording is a field's side of a recording. The changes are the whole's, so
// a property is recorded under its own name, and the field is known as that name
// and the field's path.
type fieldRecording struct {
	whole    recordedRef
	path     func() string
	typeName string
}

// label names only a whole that has no name yet, after its type, and not after
// the first control bound to one field of it.
func (f fieldRecording) label(name string) {
	if f.whole.labelled() != "" {
		return
	}
	if _, nested := f.whole.(fieldRecording); nested {
		f.whole.label(name)
	} else if f.typeName != "" {
		f.whole.label(f.typeName)
	} else {
		f.whole.label(name)
	}
}

func (f fieldRecording) labelled() string {
	base := f.whole.labelled()
	if base == "" {
		return ""
	}
	path := ""
	if f.path != nil {
		path = f.path()
	}
	if path == "" {
		path = "field"
	}
	return base + "." + path
}

func (f fieldRecording) Secret() bool { return f.whole.Secret() }
func (f fieldRecording) MarkSecret()  { f.whole.MarkSecret() }

func (r fieldRef[S, F]) shownIn(view *UI) { noteShown(r.ref, view) }

func (r fieldRef[S, F]) windows() []weak.Pointer[UI] { return windowsShowing(r.ref) }
