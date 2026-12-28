package view

import (
	"testing"
	"testing/fstest"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// These run in every build: comparing with -tags production shows what the hooks
// cost a development build with recording off. trace_test.go measures recording.

func BenchmarkPropertySet(b *testing.B) {
	benchSet(b, NewBindings())
}

func BenchmarkEventDelivery(b *testing.B) {
	benchDelivery(b, NewBindings())
}

func benchSet(b *testing.B, bindings *Bindings) {
	property := fluidui.NewProperty("a")
	Bind(bindings, "t.value", property)
	values := [2]string{"a", "b"}
	for i := 0; b.Loop(); i++ {
		property.Set(values[i&1])
	}
}

func benchDelivery(b *testing.B, bindings *Bindings) {
	files := fstest.MapFS{"a.view.json": {Data: []byte(wrap(`{"id": "x", "type": "input"}`))}}
	view, err := LoadView(files, "a.view.json", bindings)
	if err != nil {
		b.Fatal(err)
	}
	if _, err := view.mount(); err != nil {
		b.Fatal(err)
	}
	b.Cleanup(view.dispose)
	event := fluidui.Event{Type: fluidui.Change, ID: viewdoc.WidgetID("x"), Value: "text"}
	for b.Loop() {
		view.native.UI.Dispatch(event)
	}
}
