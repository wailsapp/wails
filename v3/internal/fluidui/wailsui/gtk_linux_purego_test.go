//go:build linux && (purego || fluidui) && !gtk3 && !android && !server && !gpuview

package wailsui

import "testing"

// Binding is by name at run time, so a misspelt or missing symbol is found here and
// not when a window opens.
func TestHostBindsEveryGTKCall(t *testing.T) {
	if err := hostAvailable(); err != nil {
		t.Fatal(err)
	}
	for _, binding := range hostBindings() {
		if binding.function == nil || *binding.library == 0 {
			t.Errorf("%s has no library", binding.name)
		}
	}
}

// A drag carries its token as a boxed value that GLib copies and frees itself.
func TestDragTokenIsABoxedCopy(t *testing.T) {
	if err := hostAvailable(); err != nil {
		t.Fatal(err)
	}
	gtype := dragTokenType()
	if gtype == 0 || gtype != dragTokenType() || gtype != g_type_from_name("FluidUIWorkspaceDragToken") {
		t.Fatalf("drag token type = %#x", gtype)
	}
	const token = "workspace/tab-7/héllo"
	text := g_strdup(token)
	var value gValue
	g_value_init(&value, gtype)
	g_value_set_boxed(&value, text)
	held := g_value_get_boxed(cPointerAddress(&value))
	if held == text {
		t.Fatal("the value holds the caller's string, not a copy")
	}
	g_free(text)
	if got := goString(held); got != token {
		t.Fatalf("token = %q, want %q", got, token)
	}
	if g_type_check_value_holds(cPointerAddress(&value), gtype) == 0 {
		t.Fatal("the value does not hold the drag token type")
	}
	if g_type_check_value_holds(cPointerAddress(&value), gdk_file_list_get_type()) != 0 {
		t.Fatal("the value claims to hold a file list")
	}
	g_value_unset(&value)
	if value.gtype != 0 {
		t.Fatal("unset left the value's type")
	}
}

func TestCStringHelpers(t *testing.T) {
	if err := hostAvailable(); err != nil {
		t.Fatal(err)
	}
	if got := takeString(g_strdup("naïve")); got != "naïve" {
		t.Fatalf("takeString = %q", got)
	}
	if goString(0) != "" || takeString(0) != "" {
		t.Fatal("a NULL string is not empty")
	}
	if takeError(0, "fallback") != "fallback" {
		t.Fatal("no GError did not give the fallback")
	}
	// The clipboard's list of formats is split by GLib into a NULL-terminated array.
	list := g_strsplit("text/html\ntext/plain", "\n", -1)
	defer g_strfreev(list)
	first, second, end := *(*uintptr)(cPointer(list)), *(*uintptr)(cPointer(list + 8)), *(*uintptr)(cPointer(list + 16))
	if goString(first) != "text/html" || goString(second) != "text/plain" || end != 0 {
		t.Fatalf("split = %q, %q, end %#x", goString(first), goString(second), end)
	}
}
