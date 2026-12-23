package fluidui

import (
	"slices"
	"testing"
)

type note struct {
	Title string
	Tags  []string
}

func TestAPropertyHoldsAnyType(t *testing.T) {
	number := NewProperty(3)
	number.Set(4)
	if number.Get() != 4 {
		t.Fatalf("got %d", number.Get())
	}
	record := NewProperty(note{Title: "a", Tags: []string{"x"}})
	writes := 0
	record.Watch(func(note) { writes++ })
	record.Set(note{Title: "a", Tags: []string{"x"}})
	if writes != 0 {
		t.Fatal("a struct Go cannot compare notified watchers of an equal value")
	}
	record.Set(note{Title: "a", Tags: []string{"y"}})
	if writes != 1 || record.Get().Tags[0] != "y" {
		t.Fatalf("%d writes, %+v", writes, record.Get())
	}
	var empty Property[any]
	empty.Set(nil)
	empty.Set([]int{1})
	empty.Set([]int{1})
	if value := empty.Get().([]int); value[0] != 1 {
		t.Fatalf("%v", value)
	}
}

func TestAPropertyOwnsItsSlice(t *testing.T) {
	notes := []note{{Title: "a"}}
	property := NewProperty(notes)
	notes[0].Title = "changed"
	if property.Get()[0].Title != "a" {
		t.Fatal("the property shares the caller's slice")
	}
	property.Get()[0].Title = "changed"
	if property.Get()[0].Title != "a" {
		t.Fatal("Get shares the property's slice")
	}
	if got := NewProperty[[]int](nil).Get(); got != nil {
		t.Fatalf("a nil slice came back as %v", got)
	}
	writes := 0
	empty := NewProperty[[]int](nil)
	empty.Watch(func([]int) { writes++ })
	empty.Set([]int{})
	if writes != 0 {
		t.Fatal("empty slices differ")
	}
}

func TestAPropertyIsARef(t *testing.T) {
	var ref Ref[string] = NewProperty("a")
	var seen []string
	cancel := ref.Watch(func(value string) { seen = append(seen, value) })
	ref.Set("b")
	cancel()
	ref.Set("c")
	if !slices.Equal(seen, []string{"b"}) || ref.Get() != "c" {
		t.Fatalf("%v %s", seen, ref.Get())
	}
}

func TestMappedPresentsAnotherType(t *testing.T) {
	type mode string
	property := NewProperty(mode("light"))
	ref := Mapped[mode, string](property, func(m mode) string { return string(m) }, func(s string) mode { return mode(s) })
	var seen []string
	cancel := ref.Watch(func(value string) { seen = append(seen, value) })
	defer cancel()
	ref.Set("dark")
	property.Set("system")
	if property.Get() != "system" || ref.Get() != "system" || !slices.Equal(seen, []string{"dark", "system"}) {
		t.Fatalf("%s %s %v", property.Get(), ref.Get(), seen)
	}
	readOnly := Mapped[mode, int](property, func(m mode) int { return len(m) }, nil)
	readOnly.Set(1)
	if readOnly.Get() != len("system") {
		t.Fatal("a read-only Ref was written")
	}
}
