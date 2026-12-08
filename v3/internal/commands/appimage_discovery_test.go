package commands

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestFindGTKFilesInRoots(t *testing.T) {
	root := t.TempDir()
	want := []string{filepath.Join(root, "lib", "WebKitWebProcess"), filepath.Join(root, "lib64", "WebKitWebProcess"), filepath.Join(root, "lib64", "libwebkitgtkinjectedbundle.so")}
	for _, path := range want {
		if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, nil, 0600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Mkdir(filepath.Join(root, "WebKitWebProcess"), 0700); err != nil {
		t.Fatal(err)
	}
	got, err := findGTKFilesInRoots([]string{root}, "", []string{"WebKitWebProcess", "libwebkitgtkinjectedbundle.so"})
	if err != nil || !slices.Equal(got, want) {
		t.Fatalf("files=%v, error=%v; want %v", got, err, want)
	}
	if _, err := findGTKFilesInRoots([]string{root}, "", []string{"missing-process"}); err == nil || !strings.Contains(err.Error(), "missing-process") {
		t.Errorf("missing file error=%v", err)
	}
	if _, err := findGTKFilesInRoots([]string{filepath.Join(root, "absent")}, "", []string{"WebKitWebProcess"}); err == nil || !strings.Contains(err.Error(), "WebKitWebProcess") {
		t.Errorf("missing root error=%v", err)
	}
}

func TestFindGTKFilesInRootsTakesOnlyTheLinkedWebKit(t *testing.T) {
	root := t.TempDir()
	// A machine with all three WebKitGTK APIs installed, laid out as on Debian and Ubuntu.
	var installed []string
	for _, dir := range []string{"webkit2gtk-4.0", "webkit2gtk-4.1", "webkitgtk-6.0"} {
		bundle := "libwebkit2gtkinjectedbundle.so"
		if dir == "webkitgtk-6.0" {
			bundle = "libwebkitgtkinjectedbundle.so"
		}
		installed = append(installed,
			filepath.Join(root, "x86_64-linux-gnu", dir, "WebKitWebProcess"),
			filepath.Join(root, "x86_64-linux-gnu", dir, "WebKitNetworkProcess"),
			filepath.Join(root, "x86_64-linux-gnu", dir, "injected-bundle", bundle))
	}
	for _, path := range installed {
		if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, nil, 0600); err != nil {
			t.Fatal(err)
		}
	}
	gtk4 := []string{"WebKitWebProcess", "WebKitNetworkProcess", "libwebkitgtkinjectedbundle.so"}
	gtk3 := []string{"WebKitWebProcess", "WebKitNetworkProcess", "libwebkit2gtkinjectedbundle.so"}
	for _, c := range []struct {
		webKitDir string
		files     []string
	}{
		{"webkitgtk-6.0", gtk4},
		{"webkit2gtk-4.1", gtk3},
		{"webkit2gtk-4.0", gtk3},
	} {
		got, err := findGTKFilesInRoots([]string{root}, c.webKitDir, c.files)
		if err != nil {
			t.Fatalf("%s: %v", c.webKitDir, err)
		}
		if len(got) != 3 {
			t.Errorf("%s: found %v, want its three files", c.webKitDir, got)
		}
		for _, path := range got {
			if filepath.Base(filepath.Dir(path)) != c.webKitDir && filepath.Base(filepath.Dir(filepath.Dir(path))) != c.webKitDir {
				t.Errorf("%s: found %s, from another WebKitGTK", c.webKitDir, path)
			}
		}
	}

	// A WebKitGTK that isn't installed is reported missing, never made up from another one's files.
	if err := os.RemoveAll(filepath.Join(root, "x86_64-linux-gnu", "webkitgtk-6.0")); err != nil {
		t.Fatal(err)
	}
	if _, err := findGTKFilesInRoots([]string{root}, "webkitgtk-6.0", gtk4); err == nil || !strings.Contains(err.Error(), "WebKitWebProcess") || !strings.Contains(err.Error(), "webkitgtk-6.0") {
		t.Errorf("missing WebKitGTK error=%v", err)
	}
}

func TestLinkedWebKitDir(t *testing.T) {
	for _, c := range []struct{ ldd, want string }{
		{"\tlibwebkitgtk-6.0.so.4 => /usr/lib/x86_64-linux-gnu/libwebkitgtk-6.0.so.4 (0x00007f)\n\tlibgtk-4.so.1 => /usr/lib/x86_64-linux-gnu/libgtk-4.so.1 (0x00007f)", "webkitgtk-6.0"},
		{"\tlibwebkit2gtk-4.1.so.0 => /usr/lib64/libwebkit2gtk-4.1.so.0 (0x00007f)", "webkit2gtk-4.1"},
		{"\tlibwebkit2gtk-4.0.so.37 => /usr/lib/libwebkit2gtk-4.0.so.37 (0x00007f)", "webkit2gtk-4.0"},
		{"\tlibgtk-4.so.1 => /usr/lib/libgtk-4.so.1 (0x00007f)", ""},
	} {
		if got := linkedWebKitDir(c.ldd); got != c.want {
			t.Errorf("linkedWebKitDir(%q) = %q, want %q", c.ldd, got, c.want)
		}
	}
}

func BenchmarkFindGTKFilesInRoots(b *testing.B) {
	root := b.TempDir()
	for directory := range 32 {
		dir := filepath.Join(root, fmt.Sprint(directory))
		if err := os.Mkdir(dir, 0700); err != nil {
			b.Fatal(err)
		}
		for file := range 64 {
			name := fmt.Sprint(file)
			if file == 0 {
				name = "WebKitWebProcess"
			}
			if err := os.WriteFile(filepath.Join(dir, name), nil, 0600); err != nil {
				b.Fatal(err)
			}
		}
	}
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		files, err := findGTKFilesInRoots([]string{root}, "", []string{"WebKitWebProcess"})
		if err != nil || len(files) != 32 {
			b.Fatalf("files=%d, error=%v", len(files), err)
		}
	}
}
