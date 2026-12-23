package view

import (
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"slices"
	"testing"
)

func TestNumberProperty(t *testing.T) {
	property := fluidui.NewProperty(1.5)
	var seen []float64
	property.Watch(func(value float64) { seen = append(seen, value) })
	property.Set(1.5)
	property.Set(2.5)
	if property.Get() != 2.5 || !slices.Equal(seen, []float64{2.5}) {
		t.Fatalf("value %v, watched %v", property.Get(), seen)
	}
}

func TestListPropertyComparesContents(t *testing.T) {
	property := fluidui.NewProperty([]string{"a", "b"})
	writes := 0
	property.Watch(func([]string) { writes++ })
	property.Set([]string{"a", "b"})
	if writes != 0 {
		t.Fatal("an equal list notified watchers, so a binding would echo")
	}
	property.Set([]string{"a"})
	if writes != 1 {
		t.Fatalf("%d writes", writes)
	}
	property.Set(nil)
	property.Set([]string{})
	if writes != 2 {
		t.Fatalf("empty lists differ: %d writes", writes)
	}
}

func TestListPropertyOwnsItsValue(t *testing.T) {
	source := []string{"a", "b"}
	property := fluidui.NewProperty(source)
	source[0] = "changed by the caller"
	if property.Get()[0] != "a" {
		t.Fatal("fluidui.NewProperty kept the caller's slice")
	}
	held := property.Get()
	held[0] = "changed through Get"
	if property.Get()[0] != "a" {
		t.Fatal("Get exposed the stored slice")
	}
	var watched []string
	property.Watch(func(value []string) { watched = value })
	next := []string{"x"}
	property.Set(next)
	next[0] = "changed after Set"
	if property.Get()[0] != "x" {
		t.Fatal("Set kept the caller's slice")
	}
	watched[0] = "changed by a watcher"
	if property.Get()[0] != "x" {
		t.Fatal("a watcher reached the stored slice")
	}
}

type (
	mode   string
	flag   bool
	ratio  float64
	labels []string
)

func TestDefinedTypesBindAsTheirUnderlyingType(t *testing.T) {
	b := NewBindings()
	text, on, level, rows := fluidui.NewProperty[mode]("a"), fluidui.NewProperty[flag](true), fluidui.NewProperty[ratio](.5), fluidui.NewProperty(labels{"x"})
	Bind(b, "t.mode", text)
	Bind(b, "t.flag", on)
	Bind(b, "t.ratio", level)
	Bind(b, "t.labels", rows)
	for name, want := range map[string]valueKind{"t.mode": stringValue, "t.flag": boolValue, "t.ratio": numberValue, "t.labels": listValue} {
		if got := b.properties[name].kind; got != want {
			t.Fatalf("%s is a %s", name, got)
		}
	}
	if b.properties["t.mode"].get().(string) != "a" || !b.properties["t.flag"].get().(bool) ||
		b.properties["t.ratio"].get().(float64) != .5 || b.properties["t.labels"].get().([]string)[0] != "x" {
		t.Fatal("get did not carry the plain type")
	}
	b.properties["t.mode"].set("b")
	b.properties["t.ratio"].set(.75)
	b.properties["t.labels"].set([]string{"y"})
	if text.Get() != "b" || level.Get() != .75 || rows.Get()[0] != "y" {
		t.Fatal("set did not reach the defined type")
	}
	b.properties["t.ratio"].set("not a number")
	if level.Get() != .75 {
		t.Fatal("a value of the wrong kind was stored")
	}
}
