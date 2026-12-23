package main

import (
	"io"
	"os"
	"path/filepath"
	"testing"
)

func TestCaptureRequiresLiveDriver(t *testing.T) {
	if _, err := parseOptions("test", []string{"-capture", "counter.png"}, io.Discard); err == nil {
		t.Fatal("model-only test accepted a GPU capture request")
	}
	opts, err := parseOptions("test", []string{"-live", "-capture", "counter.png"}, io.Discard)
	if err != nil || !opts.live || opts.capture != "counter.png" {
		t.Fatalf("live capture options: %+v, %v", opts, err)
	}
}

func TestModuleRootFindsOwningModule(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "go.mod"), []byte("module github.com/wailsapp/wails/v3/internal/fluidui\n"), 0600); err != nil {
		t.Fatal(err)
	}
	child := filepath.Join(root, "examples", "counter")
	if err := os.MkdirAll(child, 0700); err != nil {
		t.Fatal(err)
	}
	got, err := moduleRoot(child)
	if err != nil || got != root {
		t.Fatalf("moduleRoot=%q, %v; want %q", got, err, root)
	}
	if err := os.WriteFile(filepath.Join(root, "go.mod"), []byte("module unrelated\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := moduleRoot(child); err == nil {
		t.Fatal("accepted an unrelated module")
	}
}

func TestModuleRootAcceptsGoModFormatting(t *testing.T) {
	for name, content := range map[string]string{
		"CRLF":             "module github.com/wailsapp/wails/v3/internal/fluidui\r\n\r\ngo 1.26.5\r\n",
		"comment":          "// Native UI module\nmodule github.com/wailsapp/wails/v3/internal/fluidui // retained renderer\n",
		"whitespace":       "\n\tmodule\t  github.com/wailsapp/wails/v3/internal/fluidui \t\n",
		"quoted":           "module \"github.com/wailsapp/wails/v3/internal/fluidui\"\n",
		"no final newline": "module github.com/wailsapp/wails/v3/internal/fluidui",
	} {
		t.Run(name, func(t *testing.T) {
			root := t.TempDir()
			if err := os.WriteFile(filepath.Join(root, "go.mod"), []byte(content), 0600); err != nil {
				t.Fatal(err)
			}
			got, err := moduleRoot(root)
			if err != nil || got != root {
				t.Fatalf("moduleRoot=%q, %v; want %q", got, err, root)
			}
		})
	}
}

func TestModuleRootRejectsMismatchedNestedModule(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "go.mod"), []byte("module github.com/wailsapp/wails/v3/internal/fluidui\n"), 0600); err != nil {
		t.Fatal(err)
	}
	nested := filepath.Join(root, "integrations", "other")
	child := filepath.Join(nested, "cmd", "app")
	if err := os.MkdirAll(child, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(nested, "go.mod"), []byte("// module github.com/wailsapp/wails/v3/internal/fluidui\nmodule example.com/other\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if got, err := moduleRoot(child); err == nil {
		t.Fatalf("crossed a nested module boundary to %q", got)
	}
}
