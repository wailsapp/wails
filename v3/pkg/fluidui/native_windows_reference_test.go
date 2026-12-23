//go:build reference && windows

package fluidui

import (
	"path/filepath"
	"strings"
	"testing"
	"unsafe"
)

func TestWindowsPangoUsesRegisteredFont(t *testing.T) {
	fontPath, err := filepath.Abs("../../internal/fluidui/assets/Inter.ttf")
	if err != nil {
		t.Fatal(err)
	}
	if err = RegisterFont(fontPath); err != nil {
		t.Fatal(err)
	}
	r, err := NewRenderer(100, 50, 1, NeutralLight())
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	var pango struct {
		LoadFont func(uintptr, uintptr) uintptr `symbol:"pango_context_load_font"`
	}
	var fcFont struct {
		Pattern func(uintptr) uintptr `symbol:"pango_fc_font_get_pattern"`
	}
	var fc struct {
		GetString func(uintptr, string, int32, **byte) int32 `symbol:"FcPatternGetString"`
	}
	if err := bindLibrary(pangoLibrary, &pango); err != nil {
		t.Fatal(err)
	}
	if err := bindLibrary("libpangoft2-1.0-0.dll", &fcFont); err != nil {
		t.Fatal(err)
	}
	if err := bindLibrary(fontconfigLibrary, &fc); err != nil {
		t.Fatal(err)
	}
	desc := native.p.FontCreate("Inter 14")
	defer native.p.FontFree(desc)
	font := pango.LoadFont(r.pangoContext, desc)
	if font == 0 {
		t.Fatal("Pango could not load Inter")
	}
	defer native.p.Unref(font)
	pattern := fcFont.Pattern(font)
	if pattern == 0 {
		t.Fatal("Windows Pango used a backend that ignores registered Fontconfig fonts")
	}
	var name *byte
	if fc.GetString(pattern, "file", 0, &name) != 0 || name == nil {
		t.Fatal("font file unavailable")
	}
	length := 0
	for *(*byte)(unsafe.Add(unsafe.Pointer(name), length)) != 0 {
		length++
	}
	actual := filepath.Clean(unsafe.String(name, length))
	if !strings.EqualFold(actual, filepath.Clean(fontPath)) {
		t.Fatalf("Pango substituted %q for registered font %q", actual, fontPath)
	}
	if err := RegisterFont(filepath.Join(t.TempDir(), "missing.ttf")); err == nil {
		t.Fatal("missing font was accepted")
	}
}
