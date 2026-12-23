//go:build reference && (linux || darwin || windows)

package fluidui

import "testing"

func TestCairoUsesRegisteredFont(t *testing.T) {
	if err := RegisterFont("../../internal/fluidui/assets/Inter.ttf"); err != nil {
		t.Fatal(err)
	}
	r, err := NewRenderer(160, 40, 1, NeutralLight())
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	var api struct {
		LayoutContext func(uintptr) uintptr          `symbol:"pango_layout_get_context"`
		LoadFont      func(uintptr, uintptr) uintptr `symbol:"pango_context_load_font"`
		Describe      func(uintptr) uintptr          `symbol:"pango_font_describe"`
		Family        func(uintptr) string           `symbol:"pango_font_description_get_family"`
	}
	if err = bindLibrary(pangoLibrary, &api); err != nil {
		t.Fatal(err)
	}
	layout := r.layout("Registered font", 14, 400)
	defer native.p.Unref(layout)
	description := native.p.FontCreate("Inter 14")
	defer native.p.FontFree(description)
	font := api.LoadFont(api.LayoutContext(layout), description)
	if font == 0 {
		t.Fatal("registered font could not be loaded")
	}
	defer native.p.Unref(font)
	actual := api.Describe(font)
	defer native.p.FontFree(actual)
	if got := api.Family(actual); got != "Inter" {
		t.Fatalf("registered Inter font fell back to %q", got)
	}
}
