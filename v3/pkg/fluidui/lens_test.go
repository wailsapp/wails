package fluidui

import (
	"reflect"
	"sync"
	"testing"
)

// boxedField is what a view does with a struct known only as the program runs: the
// struct is in an any, and is copied to change it.
func boxedField[F any](s Ref[any], index int) Ref[F] {
	return Lens(s, func(value any) F {
		return reflect.ValueOf(value).Field(index).Interface().(F)
	}, func(value any, field F) any {
		changed := reflect.New(reflect.TypeOf(value)).Elem()
		changed.Set(reflect.ValueOf(value))
		changed.Field(index).Set(reflect.ValueOf(field))
		return changed.Interface()
	})
}

func boxedPair() reflect.Type {
	return reflect.StructOf([]reflect.StructField{
		{Name: "Left", Type: reflect.TypeFor[string]()},
		{Name: "Right", Type: reflect.TypeFor[string]()},
		{Name: "Tags", Type: reflect.TypeFor[[]string]()},
	})
}

func TestLensReadsAndWritesAStructInAnAny(t *testing.T) {
	pair := NewProperty[any](reflect.New(boxedPair()).Elem().Interface())
	left, right := boxedField[string](pair, 0), boxedField[string](pair, 1)
	var heard []string
	cancel := left.Watch(func(value string) { heard = append(heard, value) })
	defer cancel()
	left.Set("one")
	right.Set("two")
	left.Set("one")
	if left.Get() != "one" || right.Get() != "two" {
		t.Fatal(pair.Get())
	}
	if len(heard) != 1 || heard[0] != "one" {
		t.Fatal(heard)
	}
	tags := boxedField[[]string](pair, 2)
	tags.Set([]string{"a"})
	if got := tags.Get(); len(got) != 1 {
		t.Fatal(got)
	}
}

// It keeps the promise FieldOf makes: two goroutines setting different fields both
// land, because the whole changes in one step on a Property.
func TestLensSettersOnDifferentFieldsBothLand(t *testing.T) {
	for range 200 {
		pair := NewProperty[any](reflect.New(boxedPair()).Elem().Interface())
		left, right := boxedField[string](pair, 0), boxedField[string](pair, 1)
		var wait sync.WaitGroup
		wait.Add(2)
		go func() { defer wait.Done(); left.Set("one") }()
		go func() { defer wait.Done(); right.Set("two") }()
		wait.Wait()
		if left.Get() != "one" || right.Get() != "two" {
			t.Fatal(pair.Get())
		}
	}
}
