package utilities

import (
	"context"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestExplorerRealFilesAndLazyDirectories(t *testing.T) {
	dir := t.TempDir()
	nested := filepath.Join(dir, "nested")
	if err := os.Mkdir(nested, 0700); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(nested, "hello.txt")
	if err := os.WriteFile(file, []byte("Hello native UI\n世界\n"), 0600); err != nil {
		t.Fatal(err)
	}
	e, err := NewExplorer(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	awaitExplorer(t, e, func() bool { return e.loaded[dir] })
	if len(e.nodes) != 2 {
		t.Fatal("loaded directories recursively", e.nodes)
	}
	if err = e.Tree.Select(nested); err != nil {
		t.Fatal(err)
	}
	if err = e.UI.Focus("files"); err != nil {
		t.Fatal(err)
	}
	e.UI.KeyDown(fluidui.KeyRight, false)
	awaitExplorer(t, e, func() bool { return e.loaded[nested] })
	e.UI.KeyDown(fluidui.KeyRight, false)
	awaitExplorer(t, e, func() bool { return e.Preview.Text() != "" })
	if e.Tree.State().Selected != file || e.Preview.Text() != "Hello native UI\n世界\n" {
		t.Fatal(e.Tree.State(), e.Preview.Text())
	}
	for _, size := range []fluidui.Rect{{W: 1100, H: 720}, {W: 680, H: 420}, {W: 1600, H: 900}} {
		if err = e.UI.Layout(size); err != nil {
			t.Fatal(err)
		}
		for _, id := range []string{"files", "preview"} {
			b, _ := e.UI.Bounds(id)
			if b.W < 30 || b.H < 30 || b.X+b.W > size.W || b.Y+b.H > size.H {
				t.Fatalf("%s at %+v outside %+v", id, b, size)
			}
		}
	}
}

func awaitExplorer(t *testing.T, e *Explorer, ready func() bool) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		e.Poll()
		if ready() {
			return
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatalf("explorer timed out: %s / %s", e.status.Text, e.detail.Text)
}

func TestExplorerRejectsStaleResults(t *testing.T) {
	e, err := NewExplorer(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	old := e.directoryGeneration
	e.Navigate(t.TempDir())
	if e.apply(fileResult{generation: old, path: "old", nodes: []fluidui.TreeNode{{ID: "stale"}}, directory: true}) {
		t.Fatal("old directory applied")
	}
	if e.apply(fileResult{generation: e.previewGeneration - 1, text: "stale"}) {
		t.Fatal("old preview applied")
	}
	if e.Preview.Text() != "" {
		t.Fatal("stale preview replaced current document")
	}
	e.Close()
	e.workers.Wait()
}

func TestPreviewRejectsBinaryAndBoundsText(t *testing.T) {
	file := filepath.Join(t.TempDir(), "data")
	cases := []struct {
		data     string
		fail     bool
		contains string
	}{
		{"abc\x00def", true, ""}, {string([]byte{0xff}), true, ""}, {"hi\n", false, ""},
		{strings.Repeat("é", previewLimit), false, "limited"},
	}
	for _, test := range cases {
		if err := os.WriteFile(file, []byte(test.data), 0600); err != nil {
			t.Fatal(err)
		}
		text, detail, err := readPreview(context.Background(), file)
		if (err != nil) != test.fail {
			t.Fatalf("error=%v", err)
		}
		if len(text) > previewLimit || !strings.Contains(detail, test.contains) {
			t.Fatalf("len=%d detail=%s", len(text), detail)
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, _, err := readPreview(ctx, file); err == nil {
		t.Fatal("cancelled preview succeeded")
	}
}

func TestDirectoryOrderAndErrors(t *testing.T) {
	dir := t.TempDir()
	_ = os.WriteFile(filepath.Join(dir, "a.txt"), []byte("a"), 0600)
	_ = os.Mkdir(filepath.Join(dir, "z-dir"), 0700)
	nodes, err := readDirectory(context.Background(), dir)
	if err != nil || len(nodes) != 2 || !nodes[0].Branch {
		t.Fatal(nodes, err)
	}
	if _, err = readDirectory(context.Background(), filepath.Join(dir, "missing")); err == nil {
		t.Fatal("missing directory succeeded")
	}
	if _, _, err = readPreview(context.Background(), dir); err == nil {
		t.Fatal("directory preview succeeded")
	}
}
