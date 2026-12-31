//go:build reference && (linux || darwin || windows)

// These check pixels, so they draw with the Cairo CPU renderer, whose native libraries
// ordinary test runs do not need. Run them with: go test -tags reference

package fluidui

import (
	"bytes"
	"runtime"
	"testing"
)

// Go can move a renderer's owning goroutine between native threads. Pango's
// thread-local default font map must neither replace that renderer's font cache
// nor make independent renderers share a mutable cache across goroutines.
func TestCairoRendererOwnsStableFontMap(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	var api struct {
		LayoutContext  func(uintptr) uintptr `symbol:"pango_layout_get_context"`
		ContextFontMap func(uintptr) uintptr `symbol:"pango_context_get_font_map"`
		DefaultMap     func() uintptr        `symbol:"pango_cairo_font_map_get_default"`
		NewMap         func() uintptr        `symbol:"pango_cairo_font_map_new"`
		SetDefaultMap  func(uintptr)         `symbol:"pango_cairo_font_map_set_default"`
		Ref            func(uintptr) uintptr `symbol:"g_object_ref"`
	}
	if err := bindLibrary(pangoLibrary, &api); err != nil {
		t.Fatal(err)
	}
	newRenderer := func() *Renderer {
		r, err := NewRenderer(300, 80, 1, NeutralLight())
		if err != nil {
			t.Fatal(err)
		}
		return r
	}
	first, second := newRenderer(), newRenderer()
	defer first.Close()
	defer second.Close()
	fontMap := func(r *Renderer) uintptr {
		layout := r.layout("WiiiW moving text", 14, 400)
		defer native.p.Unref(layout)
		return api.ContextFontMap(api.LayoutContext(layout))
	}
	firstMap := fontMap(first)
	if firstMap == fontMap(second) {
		t.Fatal("independent renderers share a mutable native font map")
	}
	paint := func() []byte {
		first.Clear()
		first.Input(Rect{20, 20, 260, 36}, "WiiiW moving text", "", State{})
		return append([]byte(nil), first.Image().Pix...)
	}
	want := paint()
	wantWidth, wantHeight := first.Measure("WiiiW moving text", 14, 400)
	previous := api.Ref(api.DefaultMap())
	defer native.p.Unref(previous)
	replacement := api.NewMap()
	defer native.p.Unref(replacement)
	api.SetDefaultMap(replacement)
	defer api.SetDefaultMap(previous)
	if fontMap(first) != firstMap {
		t.Fatal("renderer switched font maps after the thread default changed")
	}
	width, height := first.Measure("WiiiW moving text", 14, 400)
	if width != wantWidth || height != wantHeight || !bytes.Equal(want, paint()) {
		t.Fatal("thread-default font map changed existing renderer metrics or pixels")
	}
}
